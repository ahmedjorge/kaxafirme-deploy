//go:build windows

package updaterkit

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
)

func stateDir() string { return filepath.Join(os.Getenv("ProgramData"), "KXF", "updates") }

func newUpdater(log io.Writer, interactive bool) *Updater {
	dir := stateDir()
	return &Updater{Sys: WindowsSystem{}, Base: base(), StateDir: dir, ApprovalDir: filepath.Join(dir, "approvals"), HTTP: httpClient, Log: log, Now: time.Now, Interactive: interactive}
}

type service struct{}

func (service) Execute(_ []string, requests <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	status <- svc.Status{State: svc.StartPending}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		newUpdater(logFile(stateDir()), false).Loop(ctx, 2*time.Minute)
		close(done)
	}()
	running := svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	status <- running
	for r := range requests {
		switch r.Cmd {
		case svc.Interrogate:
			status <- running
		case svc.Stop, svc.Shutdown:
			status <- svc.Status{State: svc.StopPending}
			cancel()
			select {
			case <-done:
			case <-time.After(10 * time.Second):
			}
			return false, 0
		}
	}
	cancel()
	return false, 0
}

func run() int {
	if ok, _ := svc.IsWindowsService(); ok {
		if err := svc.Run("kxf-updater", service{}); err != nil {
			return 1
		}
		return 0
	}
	ctx, cancel := withSignals()
	defer cancel()
	newUpdater(os.Stderr, false).Loop(ctx, time.Minute)
	return 0
}

// session runs in the user's login session (HKCU Run): every minute it asks about pending
// updates and restarts the applications that the service updated.
func session() int {
	// One session agent (and tray icon) per user session.
	if h, err := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr(`Local\KXFUpdaterSession`)); err == windows.ERROR_ALREADY_EXISTS {
		return 0
	} else if h != 0 {
		defer windows.CloseHandle(h)
	}
	u := newUpdater(logFile(filepath.Join(os.Getenv("LOCALAPPDATA"), "KXF")), true)
	u.Offer = openPending // on-demand updates: one window with every new version
	runTray(u, func() {
		// At every start of the session agent, the on-demand updates waiting (postponed ones
		// too) are shown in the «new versions» window.
		time.Sleep(20 * time.Second)
		u.OfferAtStart()
		for {
			u.Session()
			time.Sleep(time.Minute)
		}
	})
	select {} // the icon was closed: the session agent keeps asking and restarting
}
