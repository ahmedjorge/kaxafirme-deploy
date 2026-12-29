package binary

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func signingServer(t *testing.T) (func(string) string, *atomic.Int32) {
	t.Helper()
	key, e := rsa.GenerateKey(rand.Reader, 2048)
	if e != nil {
		t.Fatal(e)
	}
	rootKey, e := rsa.GenerateKey(rand.Reader, 2048)
	if e != nil {
		t.Fatal(e)
	}
	root := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "KXF Test CA"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	rootDER, e := x509.CreateCertificate(rand.Reader, root, root, &rootKey.PublicKey, rootKey)
	if e != nil {
		t.Fatal(e)
	}
	leaf := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "product"}, NotBefore: root.NotBefore, NotAfter: root.NotAfter, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageCodeSigning}}
	leafDER, e := x509.CreateCertificate(rand.Reader, leaf, root, &key.PublicKey, rootKey)
	if e != nil {
		t.Fatal(e)
	}
	var count atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test" {
			http.Error(w, "unauthorized", 401)
			return
		}
		if r.Method == "GET" {
			_ = json.NewEncoder(w).Encode(map[string]string{"name": "product", "certificate": string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: leafDER})), "root": string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: rootDER}))})
			return
		}
		var req map[string]string
		if e := json.NewDecoder(r.Body).Decode(&req); e != nil {
			http.Error(w, e.Error(), 400)
			return
		}
		digest, _ := base64.StdEncoding.DecodeString(req["digest"])
		sig, e := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest)
		if e != nil {
			http.Error(w, e.Error(), 400)
			return
		}
		count.Add(1)
		_ = json.NewEncoder(w).Encode(map[string]string{"signature": base64.StdEncoding.EncodeToString(sig)})
	}))
	t.Cleanup(srv.Close)
	return func(k string) string {
		switch k {
		case "KXF_URL":
			return srv.URL
		case "KXF_SIGN_TOKEN":
			return "test"
		case "KXF_SIGN_TIMESTAMP_URL":
			return ""
		}
		return ""
	}, &count
}
func put(t *testing.T, dir, name, data string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if e := os.MkdirAll(filepath.Dir(p), 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(p, []byte(data), 0644); e != nil {
		t.Fatal(e)
	}
}
func TestBuildReleaseReuseFailureAndSelectiveCleanup(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "kaxf.yml", `project: sample
bin:
  product: product
  platforms: [linux-amd64]
  targets:
    one: {dir: ., main: .}
    two: {dir: ., main: .}
`)
	put(t, dir, "go.mod", "module sample\n\ngo 1.22\n")
	put(t, dir, "main.go", "package main\nfunc main() {}\n")
	put(t, dir, "VERSION", "1.2.3\n")
	env, count := signingServer(t)
	o := options{action: "build", jobs: 2}
	if e := execute(dir, o, env, strings.NewReader(""), io.Discard, io.Discard); e != nil {
		t.Fatal(e)
	}
	c, e := load(dir)
	if e != nil {
		t.Fatal(e)
	}
	p := Platform{"linux", "amd64"}
	jobs := []job{{"one", p}, {"two", p}}
	if count.Load() != 2 {
		t.Fatalf("signed %d", count.Load())
	}
	for _, j := range jobs {
		if !ready(filepath.Join(releases(c), "1.2.3", artifact(c, j.Name, "1.2.3", p)), c, "1.2.3", j) {
			t.Fatal("signed artifact not reusable")
		}
	}
	if e = buildAll(dir, c, "1.2.3", jobs, 2, env, io.Discard, io.Discard, false); e != nil {
		t.Fatal(e)
	}
	if count.Load() != 2 {
		t.Fatal("rebuilt existing artifacts")
	}
	put(t, dir, "VERSION", "1.2.4\n")
	put(t, dir, "main.go", "invalid Go")
	if e = execute(dir, o, env, strings.NewReader(""), io.Discard, io.Discard); e == nil {
		t.Fatal("accepted failed build")
	}
	if !ready(filepath.Join(releases(c), "1.2.3", artifact(c, "one", "1.2.3", p)), c, "1.2.3", jobs[0]) {
		t.Fatal("failed build removed previous version")
	}
	put(t, dir, "main.go", "package main\nfunc main() {}\n")
	denied := func(key string) string {
		if key == "KXF_SIGN_TOKEN" {
			return "invalid-test-token"
		}
		return env(key)
	}
	if e = execute(dir, o, denied, strings.NewReader(""), io.Discard, io.Discard); e == nil {
		t.Fatal("accepted unsigned build")
	}
	if !ready(filepath.Join(releases(c), "1.2.3", artifact(c, "one", "1.2.3", p)), c, "1.2.3", jobs[0]) {
		t.Fatal("signing failure removed previous version")
	}
	o.names = []string{"one"}
	if e = execute(dir, o, env, strings.NewReader(""), io.Discard, io.Discard); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(filepath.Join(releases(c), "1.2.3", artifact(c, "one", "1.2.3", p))); !os.IsNotExist(e) {
		t.Fatal("old target not removed")
	}
	put(t, releases(c), "1.2.4/unrelated.txt", "keep")
	if e = clean(dir, c, []string{"one"}, nil); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(filepath.Join(releases(c), "1.2.4/unrelated.txt")); e != nil {
		t.Fatal("removed unrelated file")
	}
	if !ready(filepath.Join(releases(c), "1.2.3", artifact(c, "two", "1.2.3", p)), c, "1.2.3", jobs[1]) {
		t.Fatal("removed unselected target")
	}
}
func TestInstallerCrossCompilation(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("host test uses Linux fixture")
	}
	t.Setenv("KXF_SIGN_TIMESTAMP_URL", "")
	env, _ := signingServer(t)
	dir := t.TempDir()
	c := Config{Project: "sample"}
	c.Bin.Product = "product"
	target := Target{}
	target.Installer.Mode = "application"
	target.Installer.Flexible = true
	c.Bin.Targets = map[string]Target{"app": target}
	for _, p := range []Platform{{"linux", "amd64"}, {"darwin", "arm64"}, {"windows", "amd64"}} {
		j := job{"app", p}
		put(t, releases(c), filepath.Join("1", artifact(c, "app", "1", p)), "payload")

		if e := installer(dir, c, "1", j, installerKinds, env, io.Discard, io.Discard); e != nil {
			t.Fatal(e)
		}
		for _, kind := range installerKinds {
			if _, e := os.Stat(filepath.Join(releases(c), "1", installerName(c, "app", "1", p, kind))); e != nil {
				t.Fatalf("%s installer missing: %v", kind, e)
			}
		}
	}
	// Validate the Windows service host source independently of remote signing.
	tmp := t.TempDir()
	put(t, tmp, "go.mod", "module host\n\ngo 1.26.2\nrequire golang.org/x/sys v0.51.0\n")
	put(t, tmp, "main.go", serviceSource)
	cmd := exec.Command("go", "build", "-mod=mod", "-o", filepath.Join(tmp, "host.exe"), ".")
	cmd.Dir = tmp
	cmd.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0", "GOWORK=off")
	if b, e := cmd.CombinedOutput(); e != nil {
		t.Fatalf("Windows service host: %v\n%s", e, b)
	}
}
