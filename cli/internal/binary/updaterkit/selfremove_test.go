//go:build linux

package updaterkit

import (
	"os"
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

func TestRemoveUpdaterKeepsLauncherForInstalledApps(t *testing.T) {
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
		filepath.Join(home, ".local", "bin", "kxf"):                                             "#!/bin/sh\necho 'kxf runtime 1.2.0'\n",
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
