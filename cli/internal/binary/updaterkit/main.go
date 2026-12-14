package updaterkit

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"time"
)

// Main is the kxf-updater program:
//
//	(none)   the KXF Updater window (applications menu): installed applications and updates
//	run      the service (Windows SCM, systemd --user, LaunchAgent): check and apply updates
//	session  Windows only: started at login, asks the user and restarts applications
//	check    one cycle in the foreground, with the log on stderr
func Main(args []string) int {
	if len(args) == 0 {
		return ui() // opened from the applications menu
	}
	switch args[0] {
	case "ui":
		return ui()
	case "run":
		return run()
	case "session":
		return session()
	case "check":
		u := newUpdater(os.Stderr, true)
		u.Startup()
		u.Check(context.Background())
		return 0
	}
	fmt.Fprintln(os.Stderr, "usage: kxf-updater [ui|run|session|check]")
	return 2
}

func base() string {
	if b := os.Getenv("KXF_UPDATE_BASE"); b != "" {
		return b
	}
	return "https://github.com"
}

func logFile(dir string) io.Writer {
	if os.MkdirAll(dir, 0o755) != nil {
		return io.Discard
	}
	path := filepath.Join(dir, "updater.log")
	if info, err := os.Stat(path); err == nil && info.Size() > 5<<20 {
		_ = os.Rename(path, path+".1")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return io.Discard
	}
	return f
}

func withSignals() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt)
}

var httpClient = &http.Client{Timeout: 10 * time.Minute}
