package updaterkit

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type signer struct {
	key        *rsa.PrivateKey
	leaf, root []byte
}

func newSigner(t *testing.T) signer {
	rootKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	now := time.Now()
	rt := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "root"}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	root, err := x509.CreateCertificate(rand.Reader, rt, rt, &rootKey.PublicKey, rootKey)
	if err != nil {
		t.Fatal(err)
	}
	parsed, _ := x509.ParseCertificate(root)
	lt := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "product"}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature}
	leaf, err := x509.CreateCertificate(rand.Reader, lt, parsed, &key.PublicKey, rootKey)
	if err != nil {
		t.Fatal(err)
	}
	return signer{key, leaf, root}
}

func (s signer) pin() string { h := sha256.Sum256(s.root); return hex.EncodeToString(h[:]) }

func (s signer) sign(data []byte) []byte {
	d := sha256.Sum256(data)
	sig, _ := rsa.SignPKCS1v15(rand.Reader, s.key, crypto.SHA256, d[:])
	b, _ := json.Marshal(map[string]string{"algorithm": "RSA-SHA256", "sha256": hex.EncodeToString(d[:]), "signature": base64.StdEncoding.EncodeToString(sig), "certificate": base64.StdEncoding.EncodeToString(s.leaf), "root": base64.StdEncoding.EncodeToString(s.root)})
	return b
}

type fakeSystem struct {
	receipts                  []Receipt
	running                   bool
	answer, answered          bool
	asked, restarted, stopped int
	notified                  int
}

func (f *fakeSystem) Receipts() []Receipt             { return f.receipts }
func (f *fakeSystem) Platform() string                { return "linux-amd64" }
func (f *fakeSystem) StopService(string) error        { f.stopped++; return nil }
func (f *fakeSystem) StartService(string) error       { return nil }
func (f *fakeSystem) Running(string) bool             { return f.running }
func (f *fakeSystem) Restart(string) error            { f.restarted++; return nil }
func (f *fakeSystem) Ask(string, string) (bool, bool) { f.asked++; return f.answer, f.answered }
func (f *fakeSystem) Notify(string, string)           { f.notified++ }

type fixture struct {
	u      *Updater
	sys    *fakeSystem
	binary string
}

// setup installs v1 of "demo/app" and publishes v2 with the given policy.
func setup(t *testing.T, policy, urgency string, tamper func(*Manifest, []byte) []byte) fixture {
	s := newSigner(t)
	dir := t.TempDir()
	binary := filepath.Join(dir, "app", "kxf-demo-app")
	_ = os.MkdirAll(filepath.Dir(binary), 0o755)
	_ = os.WriteFile(binary, []byte("v1"), 0o755)
	receipt := filepath.Join(dir, "app", "kxf-install.json")
	var r Receipt
	r.Spec.Project, r.Spec.Target, r.Spec.Version, r.Spec.Mode = "demo", "app", "1.0.0", "application"
	r.Spec.Repository, r.Spec.RootSHA256 = "owner/demo", s.pin()
	r.Binary, r.File = binary, receipt
	b, _ := json.Marshal(r)
	_ = os.WriteFile(receipt, b, 0o644)
	asset := []byte("v2")
	sum := sha256.Sum256(asset)
	m := Manifest{Schema: "kxf-update/v1", Project: "demo", Version: "1.1.0", Tag: "v1.1.0", Repository: "owner/demo",
		Targets: map[string]TargetRelease{"app": {Policy: policy, Urgency: urgency, Platforms: map[string]Asset{"linux-amd64": {Name: "demo-app-linux-amd64", SHA256: hex.EncodeToString(sum[:]), Size: 2}}}}}
	if tamper != nil {
		asset = tamper(&m, asset)
	}
	data, _ := json.Marshal(m)
	sig := s.sign(data)
	mux := http.NewServeMux()
	mux.HandleFunc("/owner/demo/releases/latest/download/kxf-update.json", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(data) })
	mux.HandleFunc("/owner/demo/releases/latest/download/kxf-update.json.sig", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(sig) })
	mux.HandleFunc("/owner/demo/releases/download/v1.1.0/demo-app-linux-amd64", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(asset) })
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	sys := &fakeSystem{receipts: []Receipt{r}}
	u := &Updater{Sys: sys, Base: srv.URL, StateDir: filepath.Join(dir, "state"), ApprovalDir: filepath.Join(dir, "state", "approvals"), HTTP: srv.Client(), Now: time.Now, Interactive: true}
	return fixture{u, sys, binary}
}

func (f fixture) version(t *testing.T) string {
	b, _ := os.ReadFile(f.binary)
	return string(b)
}

func TestAutoPolicyInstallsAndRestarts(t *testing.T) {
	f := setup(t, "auto", "normal", nil)
	f.sys.running = true
	f.u.Check(context.Background())
	if f.version(t) != "v2" || f.sys.restarted != 1 || f.u.LoadState("kxf-demo-app").Status != "applied" {
		t.Fatalf("binary=%s restarted=%d state=%+v", f.version(t), f.sys.restarted, f.u.LoadState("kxf-demo-app"))
	}
	b, _ := os.ReadFile(f.sys.receipts[0].File)
	if !json.Valid(b) || !contains(string(b), `"Version": "1.1.0"`) {
		t.Fatalf("receipt not updated: %s", b)
	}
}

func TestUserDecideAsksAndRespectsTheAnswer(t *testing.T) {
	f := setup(t, "user-decide", "normal", nil)
	f.sys.answer, f.sys.answered = false, true
	f.u.Check(context.Background())
	if f.version(t) != "v1" || f.u.LoadState("kxf-demo-app").Status != "declined" {
		t.Fatal("declined update was installed")
	}
	f.u.Check(context.Background())
	if f.sys.asked != 1 {
		t.Fatalf("asked again after a refusal: %d", f.sys.asked)
	}
	g := setup(t, "user-decide", "normal", nil)
	g.sys.answer, g.sys.answered = true, true
	g.u.Check(context.Background())
	if g.version(t) != "v2" {
		t.Fatal("approved update was not installed")
	}
	h := setup(t, "user-decide", "normal", nil) // nobody answered: stays pending
	h.u.Check(context.Background())
	if h.version(t) != "v1" || h.u.LoadState("kxf-demo-app").Status != "pending-approval" {
		t.Fatal("unanswered update not pending")
	}
}

func TestAutoLaterWaitsForTheNextStart(t *testing.T) {
	f := setup(t, "auto-later", "normal", nil)
	f.sys.running = true
	f.u.Check(context.Background())
	if f.version(t) != "v1" || f.u.LoadState("kxf-demo-app").Status != "staged" {
		t.Fatal("auto-later applied while running")
	}
	f.sys.running = false
	f.u.Startup()
	if f.version(t) != "v2" || f.sys.restarted != 0 {
		t.Fatal("auto-later not applied at start")
	}
}

func TestCriticalUrgencyIsInstalledAtOnce(t *testing.T) {
	f := setup(t, "user-decide", "critical", nil)
	f.u.Check(context.Background())
	if f.version(t) != "v2" || f.sys.asked != 0 {
		t.Fatal("critical update not installed at once")
	}
}

func TestRejectsTamperedArtifactsAndForeignRoots(t *testing.T) {
	f := setup(t, "auto", "normal", func(_ *Manifest, _ []byte) []byte { return []byte("evil") })
	f.u.Check(context.Background())
	if f.version(t) != "v1" {
		t.Fatal("tampered artifact installed")
	}
	g := setup(t, "auto", "normal", nil)
	g.sys.receipts[0].Spec.RootSHA256 = hex.EncodeToString(make([]byte, 32))
	g.u.Check(context.Background())
	if g.version(t) != "v1" {
		t.Fatal("manifest under another root accepted")
	}
	h := setup(t, "auto", "normal", func(m *Manifest, a []byte) []byte { m.Repository = "other/repo"; return a })
	h.u.Check(context.Background())
	if h.version(t) != "v1" {
		t.Fatal("manifest of another repository accepted")
	}
}

func TestVersionsAndPolicies(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"v8.38.86.7", "v8.38.86.6", true}, {"1.10.0", "1.9.9", true}, {"1.0.0", "1.0.0", false}, {"1.0.0", "1.0.1", false}, {"nightly", "dev", true}} {
		if Newer(c.a, c.b) != c.want {
			t.Fatalf("Newer(%s,%s)", c.a, c.b)
		}
	}
	if Effective(TargetRelease{Policy: "auto-later", Urgency: "critical"}) != "auto" || Effective(TargetRelease{}) != "user-decide" {
		t.Fatal("effective policy")
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || filepathContains(s, sub))
}

func filepathContains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// The service updates an application that the session agent restarts: the session agent
// announces it once, however many passes it makes, and the service then records it as applied.
func TestSessionAnnouncesAServiceUpdateOnce(t *testing.T) {
	f := setup(t, "auto", "normal", nil)
	f.u.Interactive = false
	f.u.Check(context.Background())
	if st := f.u.LoadState("kxf-demo-app"); st.Status != "restart" {
		t.Fatalf("state after the service applied: %+v", st)
	}
	session := *f.u
	session.Interactive = true
	f.sys.running = true
	for range 5 {
		session.Session()
	}
	if f.sys.notified != 1 || f.sys.restarted != 1 {
		t.Fatalf("notified=%d restarted=%d, want 1 and 1", f.sys.notified, f.sys.restarted)
	}
	// The receipt now names the version installed: the service sees nothing newer and keeps the mark.
	f.sys.receipts[0].Spec.Version = "1.1.0"
	f.u.Check(context.Background())
	if st := f.u.LoadState("kxf-demo-app"); st.Status != "applied" {
		t.Fatalf("state after the session restarted it: %+v", st)
	}
}
