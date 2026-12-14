package sign

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"time"

	"github.com/sassoftware/relic/v8/lib/pkcs7"
	"github.com/sassoftware/relic/v8/lib/pkcs9"
)

// unavailableError means KXF could not be reached at all (network, DNS, 502-504): the request
// was not refused, so a build may decide to fall back to a local certificate.
type unavailableError struct{ err error }

func (e *unavailableError) Error() string { return "KaxaFirme indisponível: " + e.err.Error() }
func (e *unavailableError) Unwrap() error { return e.err }

type identity struct {
	name string
	leaf *x509.Certificate
	root *x509.Certificate
}

type client struct {
	base, token string
	http        *http.Client
	// local is set for the bridge to the local installation, which may register products.
	local bool
}

// statusError is a non-2xx answer of the KaxaFirme API.
type statusError struct {
	code    int
	message string
}

func (e *statusError) Error() string {
	return fmt.Sprintf("KaxaFirme respondeu %d: %s", e.code, e.message)
}

// identity returns the product certificate. Through the local installation bridge a product
// that does not exist yet is registered automatically (named after its identifier), so a
// project can sign its first build without manual setup in Settings → Signing.
func (c *client) identity(ctx context.Context, product string) (*identity, error) {
	id, err := c.certificate(ctx, product)
	var status *statusError
	if err == nil || !c.local || !errors.As(err, &status) || status.code != http.StatusNotFound {
		return id, err
	}
	var ignored any
	if err := c.call(ctx, http.MethodPut, "/api/signing/products/"+url.PathEscape(product), map[string]string{"name": product}, &ignored); err != nil {
		return nil, fmt.Errorf(signText("cannot register signing product %s automatically: %w"), product, err)
	}
	return c.certificate(ctx, product)
}

func newClient(base, token string, timeout time.Duration) *client {
	return &client{base: base, token: token, http: &http.Client{Timeout: timeout}}
}

func (c *client) call(ctx context.Context, method, path string, body, result any) error {
	var payload io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return err
		}
		payload = bytes.NewReader(encoded)
	}
	request, err := http.NewRequestWithContext(ctx, method, c.base+path, payload)
	if err != nil {
		return err
	}
	request.Header.Set("Authorization", "Bearer "+c.token)
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", "kxf-sign")
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := c.http.Do(request)
	if err != nil {
		var local *localSigningError
		if errors.As(err, &local) {
			return local
		}
		return &unavailableError{err}
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return &unavailableError{err}
	}
	if response.StatusCode >= 200 && response.StatusCode < 300 {
		return json.Unmarshal(raw, result)
	}
	var failure struct {
		Message any `json:"message"`
	}
	_ = json.Unmarshal(raw, &failure)
	message := fmt.Sprint(failure.Message)
	if failure.Message == nil {
		message = http.StatusText(response.StatusCode)
	}
	err = &statusError{code: response.StatusCode, message: message}
	if response.StatusCode == http.StatusBadGateway || response.StatusCode == http.StatusServiceUnavailable || response.StatusCode == http.StatusGatewayTimeout {
		return &unavailableError{err}
	}
	return err
}

// certificate returns the product's current signing certificate and the KXF root it chains to.
func (c *client) certificate(ctx context.Context, product string) (*identity, error) {
	var result struct {
		Name        string `json:"name"`
		Certificate string `json:"certificate"`
		Root        string `json:"root"`
	}
	if err := c.call(ctx, http.MethodGet, "/api/signing/products/"+url.PathEscape(product)+"/certificate", nil, &result); err != nil {
		return nil, err
	}
	leaf, err := parseCertificate(result.Certificate)
	if err != nil {
		return nil, fmt.Errorf("certificado do produto inválido: %w", err)
	}
	root, err := parseCertificate(result.Root)
	if err != nil {
		return nil, fmt.Errorf("certificado raiz inválido: %w", err)
	}
	if err := leaf.CheckSignatureFrom(root); err != nil {
		return nil, fmt.Errorf("o certificado do produto não foi emitido pela raiz KXF: %w", err)
	}
	if now := time.Now(); now.After(leaf.NotAfter) || now.Before(leaf.NotBefore) {
		return nil, errors.New("o certificado do produto não está dentro da validade")
	}
	if _, ok := leaf.PublicKey.(*rsa.PublicKey); !ok {
		return nil, errors.New("o certificado do produto não usa RSA")
	}
	name := result.Name
	if name == "" {
		name = product
	}
	return &identity{name: name, leaf: leaf, root: root}, nil
}

func parseCertificate(text string) (*x509.Certificate, error) {
	block, _ := pem.Decode([]byte(text))
	if block == nil || block.Type != "CERTIFICATE" {
		return nil, errors.New("PEM em falta")
	}
	return x509.ParseCertificate(block.Bytes)
}

// remoteSigner is the product key as the signing library sees it: a key that can only sign,
// by asking KXF. The answer is checked against the certificate before it is used.
type remoteSigner struct {
	ctx        context.Context
	client     *client
	product    string
	leaf       *x509.Certificate
	file       string
	fileSHA256 string
}

func (s *remoteSigner) Public() crypto.PublicKey { return s.leaf.PublicKey }

func (s *remoteSigner) Sign(_ io.Reader, digest []byte, opts crypto.SignerOpts) ([]byte, error) {
	if opts == nil || opts.HashFunc() != crypto.SHA256 || len(digest) != 32 {
		return nil, errors.New("só são assinados resumos SHA-256")
	}
	if _, pss := opts.(*rsa.PSSOptions); pss {
		return nil, errors.New("RSA-PSS não é suportado")
	}
	var result struct {
		Signature string `json:"signature"`
	}
	request := map[string]string{
		"product": s.product, "hash": "sha256", "digest": base64.StdEncoding.EncodeToString(digest),
		"file": filepath.Base(s.file), "fileSha256": s.fileSHA256,
	}
	if err := s.client.call(s.ctx, http.MethodPost, "/api/signing/sign", request, &result); err != nil {
		return nil, err
	}
	signature, err := base64.StdEncoding.DecodeString(result.Signature)
	if err != nil {
		return nil, errors.New("assinatura devolvida inválida")
	}
	if err := rsa.VerifyPKCS1v15(s.leaf.PublicKey.(*rsa.PublicKey), crypto.SHA256, digest, signature); err != nil {
		return nil, errors.New("a assinatura devolvida não corresponde ao certificado do produto")
	}
	return signature, nil
}

// timestamper asks an RFC 3161 service to countersign the signature, so it stays valid after
// the certificate expires or is renewed.
type timestamper struct {
	url     string
	timeout time.Duration
}

func (t *timestamper) Timestamp(ctx context.Context, req *pkcs9.Request) (*pkcs7.ContentInfoSignedData, error) {
	var last error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * 2 * time.Second)
		}
		message, request, err := pkcs9.NewRequest(t.url, req.Hash, hashOf(req))
		if err != nil {
			return nil, err
		}
		response, err := (&http.Client{Timeout: t.timeout}).Do(request.WithContext(ctx))
		if err != nil {
			last = err
			continue
		}
		body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
		response.Body.Close()
		if err != nil || response.StatusCode != http.StatusOK {
			last = fmt.Errorf("HTTP %d", response.StatusCode)
			continue
		}
		token, err := message.ParseResponse(body)
		if err != nil {
			last = err
			continue
		}
		return token, nil
	}
	return nil, fmt.Errorf("o serviço de carimbo de tempo %s falhou: %w", t.url, last)
}

func hashOf(req *pkcs9.Request) []byte {
	hash := req.Hash.New()
	hash.Write(req.EncryptedDigest)
	return hash.Sum(nil)
}
