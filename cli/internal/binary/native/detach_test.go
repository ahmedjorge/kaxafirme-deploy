package native

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestInside(t *testing.T) {
	for _, c := range []struct {
		path, dir string
		want      bool
	}{{"/a/b/c", "/a/b", true}, {"/a/b", "/a/b", false}, {"/a/bc/x", "/a/b", false}, {"/x", "", false}} {
		if got := inside(c.path, c.dir); got != c.want {
			t.Fatalf("inside(%q, %q) = %v", c.path, c.dir, got)
		}
	}
}

// Programs running from the installation folder are stopped before it is removed.
func TestStopProcessesInFolder(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("uses /proc")
	}
	dir := t.TempDir()
	sleep, err := exec.LookPath("sleep")
	if err != nil {
		t.Skip(err)
	}
	b, _ := os.ReadFile(sleep)
	bin := filepath.Join(dir, "app")
	if err = os.WriteFile(bin, b, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, "60")
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	time.Sleep(200 * time.Millisecond)
	stopProcesses(dir)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		_ = cmd.Process.Kill()
		t.Fatal("process from the installation folder still running")
	}
	if err = removeAll(dir); err != nil {
		t.Fatal(err)
	}
}

func TestDetachOnlyFromInstallationFolder(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv(detachedEnv, "")
	s := Spec{Project: "p", Target: "t", Mode: "application"}
	if DetachUninstaller(s, "/usr/bin/true", false) {
		t.Fatal("an installer outside the installation folder was detached")
	}
}
