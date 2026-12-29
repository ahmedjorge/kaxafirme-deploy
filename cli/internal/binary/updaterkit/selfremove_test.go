//go:build linux

package updaterkit

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func touch(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}

// runtimeProgram is a Go program of the module kxf-updater, as the kxf runtime is.
func runtimeProgram(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	touch(t, filepath.Join(dir, "go.mod"), "module kxf-updater\n\ngo 1.22\n")
	touch(t, filepath.Join(dir, "main.go"), "package main\n\nfunc main() {}\n")
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags", "-s -w", "-o", "out", ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOWORK=off", "GOFLAGS=")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("go toolchain: %v %s", err, out)
	}
	b, err := os.ReadFile(filepath.Join(dir, "out"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestRemoveUpdaterKeepsLauncherForInstalledApps(t *testing.T) {
	runtimeKXF := runtimeProgram(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, ".local", "state"))
	t.Setenv("PATH", "/nonexistent") // no systemctl: the service steps are skipped
	dir := filepath.Join(home, ".local", "share", "kxf-updater")
	files := map[string]string{
		filepath.Join(dir, "kxf-updater"):                                                       "x",
		filepath.Join(dir, "kxf-updater.png"):                                                   "x",
		filepath.Join(home, ".config", "autostart", "kxf-updater-tray.desktop"):                 "x",
		filepath.Join(home, ".local", "share", "applications", "kxf-updater.desktop"):           "x",
		filepath.Join(home, ".local", "share", "applications", "kxf-updater-uninstall.desktop"): "x",
		filepath.Join(home, ".config", "systemd", "user", "kxf-updater.service"):                "x",
		filepath.Join(home, ".local", "bin", "kxf"):                                             runtimeKXF,
		filepath.Join(home, ".local", "bin", "kaxf"):                                            "#!/bin/sh\necho 'kxf 9.9 developer'\n",
	}
	for p, b := range files {
		touch(t, p, b)
	}
	launcher := filepath.Join(dir, "kxf-launcher")
	touch(t, launcher, "x")
	touch(t, filepath.Join(stateDir(), "state.json"), "{}")

	if err := removeUpdater(true, false); err != nil {
		t.Fatal(err)
	}
	for p := range files {
		_, err := os.Stat(p)
		if filepath.Base(p) == "kaxf" {
			if err != nil {
				t.Fatalf("a kxf that is not the runtime copy was removed: %s", p)
			}
			continue
		}
		if err == nil {
			t.Errorf("still there: %s", p)
		}
	}
	if _, err := os.Stat(launcher); err != nil {
		t.Fatal("updater only: the launcher of the installed applications must stay")
	}
	if _, err := os.Stat(stateDir()); err != nil {
		t.Fatal("updater only: the update state stays")
	}

	if err := removeUpdater(false, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("with the applications: the launcher and its folder are removed")
	}
	if _, err := os.Stat(stateDir()); !os.IsNotExist(err) {
		t.Fatal("with the applications: the update state is removed")
	}
}
