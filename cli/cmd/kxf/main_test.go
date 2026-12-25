package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func call(args ...string) (int, string, string) {
	var out, errOut bytes.Buffer
	code := run(args, func(string) string { return "" }, strings.NewReader(""), &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestVersionAndHelp(t *testing.T) {
	if code, out, _ := call("version"); code != 0 || strings.TrimSpace(out) != version {
		t.Fatalf("version: %d %q", code, out)
	}
	if code, out, _ := call("help"); code != 0 || !strings.Contains(out, "kxf promote") {
		t.Fatalf("help: %d %q", code, out)
	}
}

func TestUnknownCommandAndNoArgsAreUsageErrors(t *testing.T) {
	if code, _, _ := call(); code != 2 {
		t.Fatalf("no args: %d", code)
	}
	if code, _, errOut := call("nope"); code != 2 || !strings.Contains(errOut, "unknown command") {
		t.Fatalf("unknown: %d %q", code, errOut)
	}
}

func TestCompletionCoversBothNames(t *testing.T) {
	code, out, _ := call("completion", "bash")
	if code != 0 || !strings.Contains(out, "complete -F _kxf kxf") || !strings.Contains(out, "complete -F _kxf kaxf") {
		t.Fatalf("completion: %d %q", code, out)
	}
}

func TestRootProjectCommandsAreRouted(t *testing.T) {
	for _, command := range []string{"auth", "init", "run", "stop", "dev", "watch", "check", "env", "context"} {
		if code, out, _ := call(command, "--help"); code != 0 || !strings.Contains(out, "kxf "+command) {
			t.Fatalf("%s: %d: %s", command, code, out)
		}
	}
}

func TestEnvResolveIsRouted(t *testing.T) {
	if code, out, _ := call("env", "resolve", "--help"); code != 0 || !strings.Contains(out, "kxf env resolve [<stage>]") {
		t.Fatalf("%d: %s", code, out)
	}
	if code, _, errOut := call("env", "resolve", "template"); code != 2 || !strings.Contains(errOut, "stage inválido") {
		t.Fatalf("%d: %s", code, errOut)
	}
}

func TestCommandCompletionFooter(t *testing.T) {
	for _, args := range [][]string{{"version"}, {"completion", "bash"}, {"nope"}, nil} {
		_, out, errOut := call(args...)
		if strings.Count(errOut, "Tempo de execução:") != 1 || !strings.Contains(errOut, "Terminado em:") {
			t.Fatalf("%v: missing or repeated footer: %q", args, errOut)
		}
		if strings.Contains(out, "Tempo de execução:") {
			t.Fatalf("%v: footer leaked into stdout: %q", args, out)
		}
	}
}

func TestCompletionTimeAndLanguage(t *testing.T) {
	started := time.Date(2026, 12, 17, 23, 59, 58, 0, time.FixedZone("test", 2*60*60))
	finished := started.Add(2450 * time.Millisecond)
	for _, tt := range []struct {
		name string
		env  map[string]string
		want string
	}{
		{"default", nil, "Tempo de execução: 2.45s | Terminado em:"},
		{"english", map[string]string{"KXF_LANG": "en-US", "LC_ALL": "pt_PT.UTF-8"}, "Execution time: 2.45s | Finished at:"},
		{"portuguese", map[string]string{"KXF_LANG": "pt-PT", "LANG": "en_US.UTF-8"}, "Tempo de execução: 2.45s | Terminado em:"},
		{"lc-all", map[string]string{"LC_ALL": "en_US.UTF-8", "LANG": "pt_PT.UTF-8"}, "Execution time: 2.45s | Finished at:"},
		{"lang", map[string]string{"LANG": "pt_PT.UTF-8"}, "Tempo de execução: 2.45s | Terminado em:"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			printCompletion(&out, func(key string) string { return tt.env[key] }, started, finished)
			want := "\n" + tt.want + " 2026-12-18 00:00:00 +02:00\n"
			if out.String() != want {
				t.Fatalf("got %q, want %q", out.String(), want)
			}
		})
	}
}
