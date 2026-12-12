package main

import (
	"bytes"
	"strings"
	"testing"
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
