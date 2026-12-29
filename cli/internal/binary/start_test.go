//go:build linux

package binary

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// A build started before (another version in dist) is found and stopped with its children.
func TestStartStopsPreviousInstance(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	_ = os.MkdirAll(src, 0o755)
	_ = os.WriteFile(filepath.Join(src, "go.mod"), []byte("module sleeper\n\ngo 1.22\n"), 0o644)
	_ = os.WriteFile(filepath.Join(src, "main.go"), []byte("package main\n\nimport \"time\"\n\nfunc main() { time.Sleep(time.Minute) }\n"), 0o644)
	dist := t.TempDir()
	old := filepath.Join(dist, "v1", "p-app-v1-linux-amd64")
	build := exec.Command("go", "build", "-o", old, ".")
	build.Dir = src
	build.Env = append(os.Environ(), "GOWORK=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Skip("cannot build the helper:", err, string(out))
	}
	cmd := exec.Command(old)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go cmd.Wait()
	time.Sleep(200 * time.Millisecond)
	pidFile := filepath.Join(dist, ".kxf-start", "app.pid")
	found := previousInstances(dist, "p-app-*-linux-amd64", pidFile)
	if len(found) != 1 || found[0] != cmd.Process.Pid {
		t.Fatalf("found %v, want %d", found, cmd.Process.Pid)
	}
	if err := stopInstance(found[0]); err != nil {
		t.Fatal(err)
	}
	if processAlive(cmd.Process.Pid) {
		t.Fatal("still running")
	}
}
