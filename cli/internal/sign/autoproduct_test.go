package sign

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A product missing on the local installation is registered once and then used; an
// explicitly configured (remote) instance is never changed by the CLI.
func TestLocalBridgeRegistersMissingProduct(t *testing.T) {
	fake := newFakeKXF(t)
	for _, local := range []bool{true, false} {
		registered, puts := false, 0
		mux := http.NewServeMux()
		mux.HandleFunc("GET /api/signing/products/product/certificate", func(w http.ResponseWriter, r *http.Request) {
			if !registered {
				w.WriteHeader(http.StatusNotFound)
				_ = json.NewEncoder(w).Encode(map[string]string{"message": "Produto de assinatura não encontrado."})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]string{"name": "product", "certificate": fake.leafPEM, "root": fake.rootPEM})
		})
		mux.HandleFunc("PUT /api/signing/products/product", func(w http.ResponseWriter, r *http.Request) {
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["name"] != "product" {
				t.Fatalf("unexpected product name %q", body["name"])
			}
			puts++
			registered = true
			_, _ = w.Write([]byte(`{}`))
		})
		srv := httptest.NewServer(mux)
		defer srv.Close()
		server := srv.URL
		c := newClient(server, "kxf_test", time.Second)
		c.local = local
		_, err := c.identity(context.Background(), "product")
		if local && (err != nil || puts != 1) {
			t.Fatalf("local bridge: err=%v puts=%d", err, puts)
		}
		if !local && (err == nil || puts != 0) {
			t.Fatalf("explicit instance modified: err=%v puts=%d", err, puts)
		}
	}
}

func TestDeskDiscovery(t *testing.T) {
	root, state := t.TempDir(), t.TempDir()
	env := map[string]string{"KAXAFIRME_ROOT": root, "XDG_DATA_HOME": state, "ProgramData": state}
	getenv := func(k string) string { return env[k] }
	up := func() bool { return true }
	if c, err := findDesk("product", "", time.Second, getenv, up); c != nil || err != nil {
		t.Fatalf("no installation must not be reported: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "backend", "dist", "src"), 0755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(root, "backend", "dist", "src", "main.js"), nil, 0644)
	if c, err := findDesk("product", "", time.Second, getenv, func() bool { return false }); c != nil || err != nil {
		t.Fatalf("stopped installation must be skipped: %v", err)
	}
	if _, err := findDesk("product", "", time.Second, getenv, up); err == nil {
		t.Fatal("missing secrets must fail closed")
	}
	_ = os.MkdirAll(filepath.Join(root, "config"), 0755)
	_ = os.WriteFile(filepath.Join(root, "config", "state-dir"), []byte(state+"\n"), 0644)
	_ = os.WriteFile(filepath.Join(state, "secrets.env"), []byte("POSTGRES_PASSWORD='p'\n"), 0600)
	c, err := findDesk("product", "", time.Second, getenv, up)
	if err != nil || c == nil || !c.local {
		t.Fatalf("desk bridge: %v", err)
	}
}
