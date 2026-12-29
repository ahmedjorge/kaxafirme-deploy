package sign

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestSigningTokenIsReusedAndReplacedOnlyWhenRefused(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is required")
	}
	dir := t.TempDir()
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := exec.Command("git", "-C", dir, "init", "-q").Run(); err != nil {
		t.Fatal(err)
	}
	write("promote.yml", "current_stage: dev\n")
	write(".env.dev", "OTHER=1\n")
	cache := projectTokenFile(dir, "my-app")
	if cache == nil || cache.key != "KXF_LOCAL_SIGN_TOKEN_MY_APP" {
		t.Fatalf("token file: %+v", cache)
	}
	if exec.Command("git", "-C", dir, "check-ignore", "-q", ".env.dev").Run() != nil {
		t.Fatal("the environment file could be committed")
	}
	issued, revoked := 0, ""
	run := func(_ context.Context, input []byte) ([]byte, error) {
		var r map[string]any
		if err := json.Unmarshal(input, &r); err != nil {
			t.Fatal(err)
		}
		reply := map[string]any{"status": 200, "body": "{}"}
		if r["token"] == "" {
			issued++
			reply["issued"] = "kxf_" + strings.Repeat("a", issued)
		} else if r["token"] == revoked {
			reply["status"] = 401
		}
		return json.Marshal(reply)
	}
	get := func() {
		transport := &dockerTransport{run: run, product: "my-app", timeout: time.Second, cache: cache}
		request, _ := http.NewRequest(http.MethodGet, "http://kxf.local/x", nil)
		response, err := transport.RoundTrip(request)
		if err != nil || response.StatusCode != 200 {
			t.Fatal(response, err)
		}
	}
	get()
	get()
	if issued != 1 {
		t.Fatalf("issued %d tokens for two commands", issued)
	}
	revoked = cache.load()
	get()
	data, err := os.ReadFile(filepath.Join(dir, ".env.dev"))
	if err != nil || issued != 2 || string(data) != "OTHER=1\nKXF_LOCAL_SIGN_TOKEN_MY_APP=kxf_aa\n" {
		t.Fatalf("revoked token not replaced: %d %q %v", issued, data, err)
	}
	info, _ := os.Stat(filepath.Join(dir, ".env.dev"))
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v", info.Mode())
	}
}
