package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{{"1.0.0", "1.0.0", 0}, {"v1.2", "1.2.0.0", 0}, {"1.10.0", "1.9.9", 1}, {"0.0.0.0", "0.0.0.1", -1}, {"2.0.0-rc1", "1.9", 1}}
	for _, c := range cases {
		if got := compareVersions(c.a, c.b); got != c.want {
			t.Errorf("compare(%s,%s)=%d want %d", c.a, c.b, got, c.want)
		}
	}
}

func makeZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	path := filepath.Join(t.TempDir(), "p.zip")
	f, _ := os.Create(path)
	zw := zip.NewWriter(f)
	for n, c := range files {
		w, _ := zw.Create(n)
		w.Write([]byte(c))
	}
	zw.Close()
	f.Close()
	b, _ := os.ReadFile(path)
	return b
}

func TestExtractZipRejectsSlipAndSkipsProtected(t *testing.T) {
	dir := t.TempDir()
	zp := filepath.Join(dir, "bad.zip")
	os.WriteFile(zp, makeZip(t, map[string]string{"../evil.txt": "x"}), 0o644)
	if err := extractZip(zp, filepath.Join(dir, "s")); err == nil {
		t.Fatal("esperava erro de zip-slip")
	}
	os.WriteFile(zp, makeZip(t, map[string]string{"bin/a.exe": "a", "data/db": "no", "config/supervisor.json": "no"}), 0o644)
	st := filepath.Join(dir, "ok")
	if err := extractZip(zp, st); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(st, "data", "db")); err == nil {
		t.Fatal("data/ não devia ser extraído")
	}
	if _, err := os.Stat(filepath.Join(st, "bin", "a.exe")); err != nil {
		t.Fatal(err)
	}
}

func TestApplyStageRollback(t *testing.T) {
	root, stage := t.TempDir(), t.TempDir()
	os.MkdirAll(filepath.Join(root, "bin"), 0o755)
	os.WriteFile(filepath.Join(root, "bin", "old.exe"), []byte("old"), 0o755)
	os.WriteFile(filepath.Join(root, "kaxafirme-desk"), []byte("oldmain"), 0o755)
	os.MkdirAll(filepath.Join(stage, "bin"), 0o755)
	os.WriteFile(filepath.Join(stage, "bin", "new.exe"), []byte("new"), 0o755)
	// "kaxafirme-desk" no stage é uma pasta → o destino (ficheiro) existe, mas o rename de dir sobre ficheiro falha
	os.MkdirAll(filepath.Join(stage, "zz", "x"), 0o755)
	os.WriteFile(filepath.Join(stage, "zz", "x", "f"), []byte("1"), 0o644)
	os.WriteFile(filepath.Join(root, "zz"), []byte("ficheiro a bloquear MkdirAll"), 0o644)
	if _, err := applyStage(stage, root); err == nil {
		t.Fatal("esperava falha")
	}
	if b, _ := os.ReadFile(filepath.Join(root, "bin", "old.exe")); string(b) != "old" {
		t.Fatalf("bin não revertido: %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "zz")); string(b) != "ficheiro a bloquear MkdirAll" {
		t.Fatalf("zz não revertido: %q", b)
	}
}

func TestEndToEndUpdate(t *testing.T) {
	pkg := makeZip(t, map[string]string{"bin/kaxafirme-supervisor": "v2", "launcher-new": "main2", "config/supervisor.template.json": `{"root":"${ROOT}"}`, "data/x": "no"})
	sum := sha256.Sum256(pkg)
	asset := "kaxafirme-desk-2.0.0-" + platform + ".zip"
	var srv *httptest.Server
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/acme/releases/releases", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode([]map[string]any{
			{"tag_name": "other-v9.0.0"},
			{"tag_name": "kaxafirme-desk-v1.5.0", "prerelease": true},
			{"tag_name": "kaxafirme-desk-v2.0.0", "assets": []map[string]string{
				{"name": asset, "browser_download_url": srv.URL + "/dl/" + asset},
				{"name": "SHA256SUMS", "browser_download_url": srv.URL + "/dl/SHA256SUMS"}}},
			{"tag_name": "kaxafirme-desk-v1.0.0"},
		})
	})
	mux.HandleFunc("/dl/"+asset, func(w http.ResponseWriter, r *http.Request) { w.Write(pkg) })
	var sums string
	mux.HandleFunc("/dl/SHA256SUMS", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, sums) })
	srv = httptest.NewServer(mux)
	defer srv.Close()
	t.Setenv("KAXAFIRME_UPDATE_API", srv.URL)

	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "bin"), 0o755)
	os.MkdirAll(filepath.Join(root, "data"), 0o755)
	os.WriteFile(filepath.Join(root, "bin", "kaxafirme-supervisor"), []byte("v1"), 0o755)
	os.WriteFile(filepath.Join(root, "data", "keep"), []byte("keep"), 0o644)
	os.WriteFile(filepath.Join(root, "version.json"), []byte(`{"project":"kaxafirme-desk","version":"1.0.0","repo":"acme/releases"}`), 0o644)
	p := Paths{Root: root}

	in, rel := findUpdate(p)
	if rel == nil || rel.version != "2.0.0" {
		t.Fatalf("release errada: %+v", rel)
	}
	sums = "deadbeef  " + asset + "\n"
	if err := applyUpdate(p, *in, rel, func(string) {}); err == nil {
		t.Fatal("sha256 errado devia falhar")
	}
	if b, _ := os.ReadFile(filepath.Join(root, "bin", "kaxafirme-supervisor")); string(b) != "v1" {
		t.Fatal("instalação alterada apesar do sha256 inválido")
	}
	sums = hex.EncodeToString(sum[:]) + "  " + asset + "\n"
	if err := applyUpdate(p, *in, rel, func(string) {}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "bin", "kaxafirme-supervisor")); string(b) != "v2" {
		t.Fatal("binário não atualizado")
	}
	if b, _ := os.ReadFile(filepath.Join(root, "data", "keep")); string(b) != "keep" {
		t.Fatal("data/ alterado")
	}
	if b, _ := os.ReadFile(filepath.Join(root, "config", "supervisor.json")); string(b) != fmt.Sprintf(`{"root":"%s"}`, filepath.ToSlash(root)) {
		t.Fatalf("supervisor.json: %s", b)
	}
	if got, _ := readInstalled(p); got.Version != "2.0.0" {
		t.Fatalf("version.json: %+v", got)
	}
	if _, rel := findUpdate(p); rel != nil {
		t.Fatal("já atualizado não devia devolver release")
	}
}
