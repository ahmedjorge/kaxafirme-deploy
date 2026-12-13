// kxf-sign signs Windows executables (Authenticode, SHA-256, RFC 3161 timestamp) with a
// code-signing key that never leaves the KaxaFirme (KXF) agent holding it.
//
// The file is digested and the signature structure is assembled here, on the build machine;
// only the 32-byte digest travels to KXF, which records who signed what and asks the agent for
// the RSA signature. Nothing but the digest and the file name leaves the build.
//
//	KXF_URL=https://kxf.example KXF_SIGN_TOKEN=kxf_... kxf sign --product flowcore dist/win32/bin/*.exe
package sign

import (
	"context"
	"crypto"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sassoftware/relic/v8/lib/authenticode"
	"github.com/sassoftware/relic/v8/lib/certloader"
)

const defaultTimestampURL = "http://timestamp.digicert.com"

// Exit codes a build script can tell apart: KXF being unreachable is the one case where a
// script may fall back to its local certificate; everything else is a real failure.
const (
	exitFailed      = 1
	exitUsage       = 2
	exitUnavailable = 3
)

type options struct {
	url, token, product, name, moreInfo, timestampURL, rootOut string
	verifyOnly                                                 bool
	timeout                                                    time.Duration
	files                                                      []string
}

// Main runs kxf-sign with the given arguments and returns the process exit code.
func Main(args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	opts, err := parseArgs(args, getenv)
	if err != nil {
		fmt.Fprintln(stderr, "kxf-sign:", err)
		return exitUsage
	}
	if err := run(context.Background(), opts, stdout); err != nil {
		fmt.Fprintln(stderr, "kxf-sign:", err)
		var unavailable *unavailableError
		if errors.As(err, &unavailable) {
			return exitUnavailable
		}
		return exitFailed
	}
	return 0
}

func parseArgs(args []string, env func(string) string) (options, error) {
	var opts options
	flags := flag.NewFlagSet("kxf-sign", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&opts.url, "url", env("KXF_URL"), "KXF address (KXF_URL)")
	flags.StringVar(&opts.product, "product", env("KXF_SIGN_PRODUCT"), "product registered in KXF (KXF_SIGN_PRODUCT)")
	flags.StringVar(&opts.name, "name", "", "program name shown in the signature (default: the product name)")
	flags.StringVar(&opts.moreInfo, "info-url", "", "address shown in the signature")
	timestamp := env("KXF_SIGN_TIMESTAMP_URL")
	if _, set := os.LookupEnv("KXF_SIGN_TIMESTAMP_URL"); !set {
		timestamp = defaultTimestampURL
	}
	flags.StringVar(&opts.timestampURL, "timestamp-url", timestamp, `RFC 3161 timestamp service ("" disables the timestamp)`)
	flags.StringVar(&opts.rootOut, "root-out", "", "also write the KXF root certificate (DER .cer) to this path, for the installer to import")
	flags.BoolVar(&opts.verifyOnly, "verify", false, "only verify that the files are signed by the product's KXF certificate")
	flags.DurationVar(&opts.timeout, "timeout", 60*time.Second, "timeout of each request")
	if err := flags.Parse(args); err != nil {
		return opts, fmt.Errorf("%v\nuso: kxf-sign --product <produto> [--root-out raiz.cer] <ficheiro.exe>...", err)
	}
	opts.token = env("KXF_SIGN_TOKEN")
	opts.url = strings.TrimRight(strings.TrimSpace(opts.url), "/")
	if opts.url == "" {
		return opts, errors.New("defina KXF_URL (ou --url) com o endereço do KaxaFirme")
	}
	if opts.token == "" {
		return opts, errors.New("defina KXF_SIGN_TOKEN com um token de assinatura do KaxaFirme")
	}
	if opts.product == "" {
		return opts, errors.New("indique o produto com --product")
	}
	for _, pattern := range flags.Args() {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			return opts, fmt.Errorf("padrão inválido %q: %v", pattern, err)
		}
		if len(matches) == 0 {
			return opts, fmt.Errorf("nenhum ficheiro corresponde a %q", pattern)
		}
		opts.files = append(opts.files, matches...)
	}
	if len(opts.files) == 0 && opts.rootOut == "" {
		return opts, errors.New("indique pelo menos um ficheiro para assinar")
	}
	return opts, nil
}

func run(ctx context.Context, opts options, out io.Writer) error {
	client := newClient(opts.url, opts.token, opts.timeout)
	identity, err := client.certificate(ctx, opts.product)
	if err != nil {
		return err
	}
	if opts.rootOut != "" {
		if err := os.MkdirAll(filepath.Dir(opts.rootOut), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(opts.rootOut, identity.root.Raw, 0o644); err != nil {
			return err
		}
	}
	name := opts.name
	if name == "" {
		name = identity.name
	}
	cert := &certloader.Certificate{
		Leaf:         identity.leaf,
		Certificates: []*x509.Certificate{identity.leaf, identity.root},
	}
	if opts.timestampURL != "" {
		cert.Timestamper = &timestamper{url: opts.timestampURL, timeout: opts.timeout}
	}
	for _, path := range opts.files {
		if !opts.verifyOnly {
			cert.PrivateKey = &remoteSigner{ctx: ctx, client: client, product: opts.product, leaf: identity.leaf, file: path}
			if err := signFile(ctx, path, cert, &authenticode.OpusParams{Description: name, URL: opts.moreInfo}); err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
		}
		if err := verifyFile(path, identity, opts.timestampURL != "" && !opts.verifyOnly); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		fmt.Fprintf(out, "assinado: %s (%s)\n", path, identity.leaf.Subject.CommonName)
	}
	if len(opts.files) > 0 {
		fmt.Fprintf(out, "%d ficheiro(s) com assinatura KXF válida\n", len(opts.files))
	}
	return nil
}

// signFile adds the signature to the file, or replaces the one it has. The file is only
// touched once the whole signature exists, so a failed request leaves it as it was.
func signFile(ctx context.Context, path string, cert *certloader.Certificate, params *authenticode.OpusParams) error {
	file, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer file.Close()
	digest, err := authenticode.DigestPE(file, crypto.SHA256, false)
	if err != nil {
		return fmt.Errorf("não é um executável Windows válido: %w", err)
	}
	if signer, ok := cert.PrivateKey.(*remoteSigner); ok {
		if signer.fileSHA256, err = hashFile(path); err != nil {
			return err
		}
	}
	patch, _, err := digest.Sign(ctx, cert, params)
	if err != nil {
		return err
	}
	return patch.Apply(file, path)
}

// verifyFile fails unless the file carries an intact signature by this product's certificate
// that chains to the KXF root.
func verifyFile(path string, identity *identity, requireTimestamp bool) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	signatures, err := authenticode.VerifyPE(file, false)
	if err != nil {
		return fmt.Errorf("sem assinatura válida: %w", err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(identity.root)
	for _, signature := range signatures {
		if signature.Certificate == nil || !signature.Certificate.Equal(identity.leaf) {
			continue
		}
		if signature.ImageHashFunc != crypto.SHA256 {
			return errors.New("a assinatura não usa SHA-256")
		}
		if requireTimestamp && signature.CounterSignature == nil {
			return errors.New("a assinatura não tem carimbo de tempo")
		}
		if _, err := identity.leaf.Verify(x509.VerifyOptions{Roots: roots, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageCodeSigning}}); err != nil {
			return fmt.Errorf("o certificado não pertence à raiz KXF: %w", err)
		}
		return nil
	}
	return errors.New("não está assinado pelo certificado KXF deste produto")
}

func hashFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}
