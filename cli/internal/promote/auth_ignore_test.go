package promote

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const testDockerConfig = `{"auths":{"https://index.docker.io/v1/":{"auth":"dGVzdDp0ZXN0"}}}`

func TestAuthCopyNeverLeavesCredentialsVisibleToGit(t *testing.T) {
	for _, tc := range []struct {
		name      string
		git       bool
		files     map[string]string
		tracked   string
		readonly  bool
		wantCode  int
		wantOut   string
		untouched bool
	}{
		{name: "new project", git: true, wantOut: "Added /.kaxf/"},
		{name: "outside git", wantOut: "Added /.kaxf/"},
		{name: "rule exists", git: true, files: map[string]string{".gitignore": "/.kaxf/\r\n"}, untouched: true},
		{name: "no final newline", git: true, files: map[string]string{".gitignore": "node_modules"}, wantOut: "Added /.kaxf/"},
		{name: "later exception", git: true, files: map[string]string{".gitignore": "/.kaxf/\n!/.kaxf/\n"}, wantOut: "Added /.kaxf/"},
		{name: "already tracked", git: true, files: map[string]string{".kaxf/old/config.json": "{}"},
			tracked: ".kaxf", wantCode: 1, wantOut: "git rm -r --cached .kaxf"},
		{name: "gitignore cannot be written", git: true, readonly: true, wantCode: 1, wantOut: "Could not protect"},
		{name: "old root credentials", git: true, files: map[string]string{"config.json": testDockerConfig},
			tracked: "config.json", wantOut: "git rm --cached config.json"},
		{name: "unrelated root config", git: true, files: map[string]string{"config.json": `{"port":1}`, ".gitignore": "/.kaxf/\n"}, untouched: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, home := t.TempDir(), t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
			git := func(args ...string) error {
				cmd := exec.Command("git", args...)
				cmd.Dir = dir
				return cmd.Run()
			}
			write := func(root, name, body string) {
				t.Helper()
				p := filepath.Join(root, name)
				if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			write(home, ".kaxf/acme/config.json", testDockerConfig)
			if tc.git {
				if err := git("init", "-q"); err != nil {
					t.Fatal(err)
				}
			}
			for name, body := range tc.files {
				write(dir, name, body)
			}
			if tc.tracked != "" {
				if err := git("add", "-f", tc.tracked); err != nil {
					t.Fatal(err)
				}
			}
			if tc.readonly {
				// A directory in its place fails for every user, root included.
				if err := os.Mkdir(filepath.Join(dir, ".gitignore"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			before, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))

			var out bytes.Buffer
			c := NewCtx(dir, "", os.Getenv, nil, &out, &out)
			code := Guard(func() int { return c.CmdAuth([]string{"copy", "acme"}) })
			if code != tc.wantCode || !strings.Contains(out.String(), tc.wantOut) {
				t.Fatalf("code %d, want %d with %q: %s", code, tc.wantCode, tc.wantOut, &out)
			}
			target := filepath.Join(".kaxf", "acme", "config.json")
			copied := fileExists(filepath.Join(dir, target))
			if copied != (tc.wantCode == 0) {
				t.Fatalf("credentials written = %v with exit code %d", copied, code)
			}
			if copied && tc.git && git("check-ignore", "-q", target) != nil {
				t.Fatal("git does not ignore the copied credentials")
			}
			if tc.tracked == "config.json" && git("check-ignore", "-q", "--no-index", "config.json") != nil {
				t.Fatal("git does not ignore the old root credentials")
			}
			after, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
			if tc.untouched && !bytes.Equal(before, after) {
				t.Fatalf(".gitignore changed without need: %q", after)
			}
		})
	}
}
