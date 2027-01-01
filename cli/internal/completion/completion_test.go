package completion

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestPromoteAuthCompletion(t *testing.T) {
	repo, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"no-home", "no-script", "delegated"} {
		for _, tc := range []struct {
			name, words, want string
			cword             int
		}{
			{"subcommands", "auth ''", "create copy setup list ls -h --help", 3},
			{"prefix", "auth co", "copy", 3},
			{"setup", "auth setup --f", "--force", 4},
			{"copy", "auth copy kxf-te", "kxf-test-user", 4},
			{"create", "auth create --h", "--help", 4},
			{"list", "auth list --h", "--help", 4},
		} {
			t.Run(tc.name+"/"+mode, func(t *testing.T) {
				dir := t.TempDir()
				if err := os.MkdirAll(filepath.Join(dir, ".promote", "kxf-test-user"), 0700); err != nil {
					t.Fatal(err)
				}
				lookup := "kxf() { return 1; }\n"
				if mode == "no-script" {
					lookup = "kxf() { printf '%s\\n' \"$HOME\"; }\n"
				} else if mode == "delegated" {
					lookup = "kxf() { printf '%s\\n' \"$KXF_TEST_REPO\"; }\n"
				}
				script := Bash + "\n" + lookup + "COMP_WORDS=(kaxf promote " + tc.words + ")\nCOMP_CWORD=" + strconv.Itoa(tc.cword) + "\n_kxf\nprintf '%s\\n' \"${COMPREPLY[@]}\"\n"
				cmd := exec.Command("bash", "--noprofile", "--norc", "-c", script)
				cmd.Dir = dir
				cmd.Env = append(os.Environ(), "HOME="+dir, "KXF_TEST_REPO="+repo)
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("completion: %v: %s", err, out)
				}
				if got := strings.Join(strings.Fields(string(out)), " "); got != tc.want {
					t.Fatalf("got %q, want %q", got, tc.want)
				}
			})
		}
	}
}

func TestRootCompletion(t *testing.T) {
	for _, tc := range []struct {
		words, want string
		cword       int
	}{
		{"kaxf au", "auth", 1},
		{"kaxf sel", "self", 1},
		{"kaxf self re", "redeploy", 2},
		{"kxf auth ''", "create copy setup list ls -h --help", 2},
		{"kaxf auth co", "copy", 2},
		{"kaxf auth setup --f", "--force", 3},
		{"kxf env g", "generate", 2},
		{"kxf env r", "resolve", 2},
		{"kxf env resolve --b", "--browser", 3},
		{"kxf context s", "serve", 2},
		{"kxf dev --w", "--watch", 2},
		{"kxf watch --p", "--path", 2},
	} {
		t.Run(tc.words, func(t *testing.T) {
			script := Bash + "\nkxf() { return 1; }\nCOMP_WORDS=(" + tc.words + ")\nCOMP_CWORD=" + strconv.Itoa(tc.cword) + "\n_kxf\nprintf '%s\\n' \"${COMPREPLY[@]}\"\n"
			out, err := exec.Command("bash", "--noprofile", "--norc", "-c", script).CombinedOutput()
			if err != nil {
				t.Fatalf("completion: %v: %s", err, out)
			}
			if got := strings.Join(strings.Fields(string(out)), " "); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
