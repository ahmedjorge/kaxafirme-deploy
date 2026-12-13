package promote

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The help texts are the public contract of bin/promote: the Go copy must not drift from the Bash source.
func TestHelpTextsMatchBashSource(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "..", "..", "bin", "src", "promote-help.sh"))
	if err != nil {
		t.Skip("bin/src/promote-help.sh not available")
	}
	text := string(src)
	funcs := map[string]string{"usage": "show_usage", "build": "show_build_help", "pull": "show_pull_help", "next": "show_next_help",
		"plan": "show_plan_help", "stage": "show_stage_help", "publish": "show_publish_help", "republish": "show_republish_help",
		"status": "show_status_help", "downgrade": "show_downgrade_help", "stages": "show_stages_help", "normalize": "show_normalize_help",
		"auth": "show_auth_help", "run": "show_run_help", "stop": "show_stop_help", "dev": "show_dev_help", "watch": "show_watch_help"}
	for key, fn := range funcs {
		i := strings.Index(text, fn+"() {")
		if i < 0 {
			t.Errorf("%s not found in promote-help.sh", fn)
			continue
		}
		const marker = "cat << 'EOF'\n"
		j := strings.Index(text[i:], marker) + i + len(marker)
		e := strings.Index(text[j:], "\nEOF\n") + j
		if want := text[j : e+1]; helpTexts[key] != want {
			t.Errorf("help %q drifted from bin/src/promote-help.sh: regenerate help_texts.go", key)
		}
	}
}

// heredocs returns the body of every `cat << 'TAG' ... TAG` block of a Bash source file, in order.
func heredocs(t *testing.T, file string) []string {
	t.Helper()
	src, err := os.ReadFile(filepath.Join("..", "..", "..", "bin", "src", file))
	if err != nil {
		t.Skipf("bin/src/%s not available", file)
	}
	var out []string
	text := string(src)
	for {
		i := strings.Index(text, "cat << '")
		if i < 0 {
			return out
		}
		text = text[i+len("cat << '"):]
		tag := text[:strings.Index(text, "'")]
		start := strings.Index(text, "\n") + 1
		end := strings.Index(text[start:], "\n"+tag+"\n")
		if end < 0 {
			return out
		}
		out = append(out, text[start:start+end+1])
		text = text[start+end:]
	}
}

// Every other help text of the port (the ones outside promote-help.sh) must equal the Bash heredoc it was
// copied from.
func TestSeparateHelpTextsMatchBashSource(t *testing.T) {
	cases := []struct {
		name, file string
		index      int
		got        string
	}{
		{"run", "promote-run.sh", 0, runHelp},
		{"stop", "promote-run.sh", 1, stopHelp},
		{"dev", "promote-run.sh", 2, devHelp},
		{"watch", "promote-watch.sh", 0, watchHelp},
		{"context", "promote-context.sh", 0, contextHelp},
		{"check", "promote-check.sh", 0, checkHelp},
		{"declare secret", "promote-declare.sh", 0, declareSecretHelp},
		{"declare", "promote-declare.sh", 1, declareHelp},
		{"init", "promote-init.sh", 0, initHelp},
		{"env", "promote-env.sh", 0, envHelp},
		{"install", "promote-install.sh", 0, installHelp},
		{"auth create", "promote-auth.sh", 0, authCreateHelp},
		{"auth copy", "promote-auth.sh", 1, authCopyHelp},
		{"auth list", "promote-auth.sh", 2, authListHelp},
		{"auth setup", "promote-auth.sh", 3, authSetupHelp},
	}
	for _, c := range cases {
		blocks := heredocs(t, c.file)
		if c.index >= len(blocks) {
			t.Errorf("%s: heredoc #%d not found in %s", c.name, c.index, c.file)
			continue
		}
		if blocks[c.index] != c.got {
			t.Errorf("help %q drifted from %s (block %d)", c.name, c.file, c.index)
		}
	}
}
