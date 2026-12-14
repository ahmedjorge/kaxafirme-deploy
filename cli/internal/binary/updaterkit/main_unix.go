//go:build !windows

package updaterkit

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

func stateDir() string {
	h, _ := os.UserHomeDir()
	if runtime.GOOS == "darwin" {
		return filepath.Join(h, "Library", "Application Support", "KXF", "updater")
	}
	if x := os.Getenv("XDG_STATE_HOME"); x != "" {
		return filepath.Join(x, "kxf-updater")
	}
	return filepath.Join(h, ".local", "state", "kxf-updater")
}

func newUpdater(log io.Writer, _ bool) *Updater {
	h, _ := os.UserHomeDir()
	dir := stateDir()
	return &Updater{Sys: UserSystem{Home: h}, Base: base(), StateDir: dir, ApprovalDir: filepath.Join(dir, "approvals"), HTTP: httpClient, Log: log, Now: time.Now, Interactive: true}
}

// run is the per-user service: it talks to the user directly.
func run() int {
	ctx, cancel := withSignals()
	defer cancel()
	newUpdater(logFile(stateDir()), true).Loop(ctx, time.Minute)
	return 0
}

func session() int { return 0 } // Linux/macOS: the service already runs in the user's session
