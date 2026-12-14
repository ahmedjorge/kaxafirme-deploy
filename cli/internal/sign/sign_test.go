package sign

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sassoftware/relic/v8/lib/authenticode"
)

// fakeKXF is the KaxaFirme signing API in front of an in-memory CA; it records what it signed.
type fakeKXF struct {
	server   *httptest.Server
	leafKey  *rsa.PrivateKey
	leafPEM  string
	rootPEM  string
	requests []map[string]string
	tamper   bool
}

func certPEM(der []byte) string {
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

func newFakeKXF(t *testing.T) *fakeKXF {
	t.Helper()
	rootKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	leafKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	now := time.Now()
	rootTemplate := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Test Root", Organization: []string{"Test"}}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(24 * time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	rootDER, err := x509.CreateCertificate(rand.Reader, rootTemplate, rootTemplate, &rootKey.PublicKey, rootKey)
	if err != nil {
		t.Fatal(err)
	}
	root, _ := x509.ParseCertificate(rootDER)
	leafTemplate := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "Test Product", Organization: []string{"Test"}}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(12 * time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageCodeSigning}}
	leafDER, err := x509.CreateCertificate(rand.Reader, leafTemplate, root, &leafKey.PublicKey, rootKey)
	if err != nil {
		t.Fatal(err)
	}
	fake := &fakeKXF{leafKey: leafKey, leafPEM: certPEM(leafDER), rootPEM: certPEM(rootDER)}
	mux := http.NewServeMux()
	authorized := func(w http.ResponseWriter, r *http.Request) bool {
		if r.Header.Get("Authorization") == "Bearer kxf_test" {
			return true
		}
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]string{"message": "Token inválido."})
		return false
	}
	mux.HandleFunc("GET /api/signing/products/{slug}/certificate", func(w http.ResponseWriter, r *http.Request) {
		if !authorized(w, r) {
			return
		}
		if r.PathValue("slug") != "product" {
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]string{"message": "Este token não pode assinar este produto."})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"name": "Test Product", "certificate": fake.leafPEM, "root": fake.rootPEM})
	})
	mux.HandleFunc("POST /api/signing/sign", func(w http.ResponseWriter, r *http.Request) {
		if !authorized(w, r) {
			return
		}
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		fake.requests = append(fake.requests, body)
		digest, _ := base64.StdEncoding.DecodeString(body["digest"])
		key := fake.leafKey
		if fake.tamper {
			key, _ = rsa.GenerateKey(rand.Reader, 2048)
		}
		signature, _ := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest)
		_ = json.NewEncoder(w).Encode(map[string]string{"signature": base64.StdEncoding.EncodeToString(signature)})
	})
	fake.server = httptest.NewServer(mux)
	t.Cleanup(fake.server.Close)
	return fake
}

// windowsExe builds a tiny real PE with the Go toolchain running the tests.
func windowsExe(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	source := filepath.Join(dir, "main.go")
	if err := os.WriteFile(source, []byte("package main\nfunc main() { println(\"kxf\") }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dir, "app.exe")
	command := exec.Command("go", "build", "-o", exe, source)
	command.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0", "GOFLAGS=-mod=mod")
	command.Dir = dir
	if output, err := command.CombinedOutput(); err != nil {
		t.Skipf("cannot build a Windows executable here: %v\n%s", err, output)
	}
	return exe
}

func testOptions(fake *fakeKXF, files ...string) options {
	return options{url: fake.server.URL, token: "kxf_test", product: "product", timeout: 20 * time.Second, files: files, timestampURL: os.Getenv("KXF_TEST_TIMESTAMP_URL")}
}

func TestSignsWithTheRemoteKeySendingOnlyTheDigest(t *testing.T) {
	fake := newFakeKXF(t)
	exe := windowsExe(t)
	original, _ := os.ReadFile(exe)
	opts := testOptions(fake, exe)
	opts.rootOut = filepath.Join(t.TempDir(), "config", "root.cer")
	var out bytes.Buffer
	if err := run(context.Background(), opts, &out); err != nil {
		t.Fatal(err)
	}
	signed, _ := os.ReadFile(exe)
	if len(signed) <= len(original) {
		t.Fatal("the file did not grow with a signature")
	}
	file, _ := os.Open(exe)
	defer file.Close()
	signatures, err := authenticode.VerifyPE(file, false)
	if err != nil || len(signatures) != 1 {
		t.Fatalf("signature does not verify: %v", err)
	}
	if signatures[0].Certificate.Subject.CommonName != "Test Product" || signatures[0].ImageHashFunc != crypto.SHA256 {
		t.Fatalf("unexpected signer: %+v", signatures[0].Certificate.Subject)
	}
	if signatures[0].OpusInfo == nil {
		t.Fatal("no program description in the signature")
	}
	if len(fake.requests) != 1 {
		t.Fatalf("expected one signing request, got %d", len(fake.requests))
	}
	request := fake.requests[0]
	digest, _ := base64.StdEncoding.DecodeString(request["digest"])
	if request["product"] != "product" || request["hash"] != "sha256" || request["file"] != "app.exe" || len(digest) != 32 || len(request["fileSha256"]) != 64 {
		t.Fatalf("signing request: %v", request)
	}
	encoded, _ := json.Marshal(request)
	if len(encoded) > 400 {
		t.Fatalf("the request carries more than a digest: %d bytes", len(encoded))
	}
	rootDER, err := os.ReadFile(opts.rootOut)
	if err != nil {
		t.Fatal(err)
	}
	if root, err := x509.ParseCertificate(rootDER); err != nil || root.Subject.CommonName != "Test Root" {
		t.Fatalf("root certificate file: %v", err)
	}
	if !strings.Contains(out.String(), "1 ficheiro(s) com assinatura KXF válida") {
		t.Fatalf("output: %s", out.String())
	}
	// Signing again replaces the signature instead of stacking another one.
	if err := run(context.Background(), testOptions(fake, exe), &out); err != nil {
		t.Fatal(err)
	}
	verify := testOptions(fake, exe)
	verify.verifyOnly = true
	if err := run(context.Background(), verify, &out); err != nil {
		t.Fatalf("verify: %v", err)
	}
	if len(fake.requests) != 2 {
		t.Fatalf("verification must not ask for a signature: %d requests", len(fake.requests))
	}
}

func TestRefusesWrongAnswersAndUnsignedFiles(t *testing.T) {
	fake := newFakeKXF(t)
	exe := windowsExe(t)
	original, _ := os.ReadFile(exe)
	verify := testOptions(fake, exe)
	verify.verifyOnly = true
	if err := run(context.Background(), verify, &bytes.Buffer{}); err == nil {
		t.Fatal("an unsigned file passed verification")
	}
	fake.tamper = true
	err := run(context.Background(), testOptions(fake, exe), &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "não corresponde ao certificado") {
		t.Fatalf("a signature by another key was accepted: %v", err)
	}
	if after, _ := os.ReadFile(exe); !bytes.Equal(after, original) {
		t.Fatal("the file changed although signing failed")
	}
	fake.tamper = false
	text := filepath.Join(t.TempDir(), "notes.exe")
	_ = os.WriteFile(text, []byte("not a PE"), 0o644)
	if err := run(context.Background(), testOptions(fake, text), &bytes.Buffer{}); err == nil {
		t.Fatal("a file that is not an executable was signed")
	}
}

func TestTellsRefusalFromUnavailability(t *testing.T) {
	fake := newFakeKXF(t)
	exe := windowsExe(t)
	denied := testOptions(fake, exe)
	denied.token = "kxf_wrong"
	err := run(context.Background(), denied, &bytes.Buffer{})
	var unavailable *unavailableError
	if err == nil || errors.As(err, &unavailable) || !strings.Contains(err.Error(), "401") {
		t.Fatalf("a refused token must be a plain failure: %v", err)
	}
	other := testOptions(fake, exe)
	other.product = "other"
	if err := run(context.Background(), other, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "não pode assinar este produto") {
		t.Fatalf("product restriction: %v", err)
	}
	down := testOptions(fake, exe)
	down.url = "http://127.0.0.1:1"
	down.timeout = 2 * time.Second
	if err := run(context.Background(), down, &bytes.Buffer{}); !errors.As(err, &unavailable) {
		t.Fatalf("an unreachable KXF must be reported as unavailable: %v", err)
	}
}

func TestArguments(t *testing.T) {
	env := func(values map[string]string) func(string) string {
		return func(key string) string { return values[key] }
	}
	exe := filepath.Join(t.TempDir(), "a.exe")
	_ = os.WriteFile(exe, nil, 0o644)
	full := map[string]string{"KXF_URL": "https://kxf.example/", "KXF_SIGN_TOKEN": "kxf_x"}
	opts, err := parseArgs([]string{"--product", "flowcore", filepath.Join(filepath.Dir(exe), "*.exe")}, env(full))
	if err != nil || opts.url != "https://kxf.example" || len(opts.files) != 1 || opts.timestampURL != defaultTimestampURL {
		t.Fatalf("parse: %+v %v", opts, err)
	}
	for name, test := range map[string]struct {
		args []string
		env  map[string]string
	}{
		"no token":   {[]string{"--product", "p", exe}, map[string]string{"KXF_URL": "u"}},
		"no product": {[]string{exe}, full},
		"no files":   {[]string{"--product", "p"}, full},
		"no match":   {[]string{"--product", "p", filepath.Join(filepath.Dir(exe), "*.dll")}, full},
	} {
		if _, err := parseArgs(test.args, env(test.env)); err == nil {
			t.Fatalf("%s: accepted", name)
		}
	}
	for _, values := range []map[string]string{{}, {"KXF_SIGN_TOKEN": "local-token"}} {
		if _, err := parseArgs([]string{"--product", "p", exe}, env(values)); err != nil {
			t.Fatalf("local Docker defaults rejected: %v", err)
		}
	}
}
