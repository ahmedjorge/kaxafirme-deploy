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
