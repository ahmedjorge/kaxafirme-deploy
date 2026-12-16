//go:build !windows

package updaterkit

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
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
	u := newUpdater(logFile(stateDir()), true)
	u.Offer = openPending // on-demand updates: one window with every new version
	u.Loop(ctx, time.Minute)
	return 0
}

// session on Linux and macOS is the login agent of the tray icon (the service, a systemd
// user unit or LaunchAgent, does the updates and asks the user itself).
func session() int {
	// One tray icon per user: the lock is released when the process ends.
	if os.MkdirAll(stateDir(), 0o755) == nil {
		if f, err := os.OpenFile(filepath.Join(stateDir(), "session.lock"), os.O_CREATE|os.O_RDWR, 0o600); err == nil {
			if syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
				return 0
			}
			defer f.Close()
		}
	}
	u := newUpdater(logFile(stateDir()), true)
	u.Offer = openPending
	runTray(u, func() {
		// At every start of the KXF Updater in the session, the on-demand updates waiting
		// (postponed ones too) are shown in the «new versions» window.
		time.Sleep(20 * time.Second)
		u.OfferAtStart()
		select {}
	})
	return 0
}
