//go:build linux

package binary

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"kaxafirme/kxf/internal/binary/native"
)

func TestStartInstalledOpensTheApplication(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	mark := filepath.Join(t.TempDir(), "opened")
	s := native.Spec{Project: "demo", Target: "app", Version: "1", Mode: "application"}
	if err := native.Install(s, []byte("#!/bin/sh\necho \"$2\" > \"$1\"\n"), false, ""); err != nil {
		t.Fatal(err)
	}
	if err := startInstalled(s, []string{mark, "hello"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 50; i++ {
		if b, _ := os.ReadFile(mark); strings.TrimSpace(string(b)) == "hello" {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("the installed application was not started")
}
