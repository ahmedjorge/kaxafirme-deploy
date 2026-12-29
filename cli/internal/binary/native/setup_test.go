package native

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestSelfServiceProgramIsSetUpAndRemoved(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("uses a shell script as the program")
	}
	t.Setenv("HOME", t.TempDir())
	s := Spec{Project: "demo", Target: "app", Mode: "application"}
	program, err := programPath(s)
	if err != nil {
		t.Fatal(err)
	}
	if err = RunRemove(s); err != nil {
		t.Fatalf("not installed: %v", err)
	}
	done := filepath.Join(t.TempDir(), "done")
	script := []byte("#!/bin/sh\n# " + string(selfServiceMarker()) + "\n[ \"$1\" = kxf-setup ] && touch " + shQuote(done) + " && exit 0\nexit 3\n")
	if err = write(program, script, 0o755); err != nil {
		t.Fatal(err)
	}
	if err = RunSetup(s, script); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(done); err != nil {
		t.Fatal(err)
	}
	if err = RunRemove(s); err == nil {
		t.Fatal("a failed step must be reported")
	}
	// Without the marker the program is never started.
	plain := []byte("#!/bin/sh\nexit 3\n")
	if err = write(program, plain, 0o755); err != nil {
		t.Fatal(err)
	}
	if err = RunSetup(s, plain); err != nil {
		t.Fatal(err)
	}
	if err = RunRemove(s); err != nil {
		t.Fatal(err)
	}
}

// The KXF programs carry this code and must not be taken for a self-service program.
func TestSourcesDoNotCarryTheMarkerAsOneText(t *testing.T) {
	code, err := os.ReadFile("setup.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range bytes.Split(code, []byte("\n")) {
		if bytes.Contains(line, selfServiceMarker()) {
			t.Fatalf("marker written whole: %s", line)
		}
	}
}
