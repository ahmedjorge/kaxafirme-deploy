package updaterkit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// In a repository shared by several artifacts the latest release belongs to whoever published last: an
// installation with a channel reads its own target's manifest and downloads from that target's tag.
func TestChannelReadsTheTargetManifestInASharedRepository(t *testing.T) {
	s := newSigner(t)
	dir := t.TempDir()
	binary := filepath.Join(dir, "app", "kxf-demo-app")
	_ = os.MkdirAll(filepath.Dir(binary), 0o755)
	_ = os.WriteFile(binary, []byte("v1"), 0o755)
	var r Receipt
	r.Spec.Project, r.Spec.Target, r.Spec.Version, r.Spec.Mode = "demo", "app", "1.0.0", "application"
	r.Spec.Repository, r.Spec.RootSHA256, r.Spec.Channel = "owner/releases", s.pin(), "app-latest"
	r.Binary, r.File = binary, filepath.Join(dir, "app", "kxf-install.json")
	b, _ := json.Marshal(r)
	_ = os.WriteFile(r.File, b, 0o644)
	asset := []byte("v2")
	sum := sha256.Sum256(asset)
	own := Manifest{Schema: "kxf-update/v1", Project: "demo", Version: "1.1.0", Tag: "app-v1.1.0", Repository: "owner/releases",
		Targets: map[string]TargetRelease{"app": {Policy: "auto", Urgency: "normal", Platforms: map[string]Asset{"linux-amd64": {Name: "demo-app-linux-amd64", SHA256: hex.EncodeToString(sum[:]), Size: 2}}}}}
	other := Manifest{Schema: "kxf-update/v1", Project: "other", Version: "9.0.0", Tag: "tool-v9.0.0", Repository: "owner/releases",
		Targets: map[string]TargetRelease{"tool": {Policy: "auto", Urgency: "normal", Platforms: map[string]Asset{}}}}
	serve := func(mux *http.ServeMux, prefix string, m Manifest) {
		data, _ := json.Marshal(m)
		sig := s.sign(data)
		mux.HandleFunc(prefix+"kxf-update.json", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(data) })
		mux.HandleFunc(prefix+"kxf-update.json.sig", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(sig) })
	}
	mux := http.NewServeMux()
	serve(mux, "/owner/releases/releases/latest/download/", other)
	serve(mux, "/owner/releases/releases/download/app-latest/", own)
	mux.HandleFunc("/owner/releases/releases/download/app-v1.1.0/demo-app-linux-amd64", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(asset) })
	srv := httptest.NewServer(mux)
	defer srv.Close()
	sys := &fakeSystem{receipts: []Receipt{r}}
	u := &Updater{Sys: sys, Base: srv.URL, StateDir: filepath.Join(dir, "state"), ApprovalDir: filepath.Join(dir, "state", "approvals"),
		HTTP: srv.Client(), Now: time.Now, Interactive: true}
	u.Check(context.Background())
	if got, _ := os.ReadFile(binary); string(got) != "v2" {
		t.Fatalf("the channel's update was not installed: %s, state %+v", got, u.LoadState("kxf-demo-app"))
	}
}
