package updaterkit

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"
)

// Main is the kxf-updater program:
//
//	(none)   the KXF Updater window (applications menu): installed applications and updates
//	ui --pending  the «new versions» window: on-demand updates waiting for the user
//	run      the service (Windows SCM, systemd --user, LaunchAgent): check and apply updates
//	session  Windows only: started at login, asks the user and restarts applications
//	check    one cycle in the foreground, with the log on stderr
//	uninstall-updater [--updater-only|--apps]  remove the KXF Updater (and the applications)
//	ui --remove  the «Uninstall KXF Updater» choice (menu entry / Apps & features)
//
// Started as kxf-launcher (a copy of this program), or with `launch`/`uninstall`, it is the
// KXF Launcher (launcher.go).
func Main(args []string) int {
	if self, err := os.Executable(); err == nil {
		name := strings.TrimSuffix(strings.ToLower(filepath.Base(self)), ".exe")
		if strings.HasPrefix(name, "kxf-launcher") {
			return launcherMain(args)
		}
		if name == "kxf" || name == "kaxf" {
			return runtimeCLI(args)
		}
	}
	if len(args) > 0 && args[0] == "service" {
		consoleOutput()
		return ServiceCLI(args[1:], os.Stdout, os.Stderr)
	}
	if len(args) > 0 && (args[0] == "launch" || args[0] == "uninstall") {
		return launcherMain(args)
	}
	if len(args) == 0 {
		return ui(false) // opened from the applications menu
	}
	switch args[0] {
	case "uninstall-updater":
		return uninstallUpdaterMain(args[1:])
	case "ui":
		if len(args) > 1 && args[1] == "--remove" {
			return removeView()
		}
		return ui(len(args) > 1 && args[1] == "--pending")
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
	fmt.Fprintln(os.Stderr, "usage: kxf-updater [ui [--pending|--remove]|run|session|check|uninstall-updater [--updater-only|--apps]]")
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

// runtimeCLI is the kxf that installers put in the PATH (a copy of this program): the
// commands of the computer where KXF applications are installed. The full kxf (bin,
// promote, sign…) is the developer CLI and is never replaced by it.
func runtimeCLI(args []string) int {
	consoleOutput()
	usage := "kxf — KaxaFirme (KXF) runtime\n\n" +
		"  kxf service <command>   list|status|start|stop|restart|update|check|logs|open|control|uninstall\n" +
		"  kxf updater             open the KXF Updater window\n" +
		"  kxf updater uninstall [--updater-only|--apps] [--yes]\n" +
		"                          remove the KXF Updater only, or it and every KXF application\n" +
		"  kxf version             print the version\n\n" + ServiceUsage
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, usage)
		return 2
	}
	switch args[0] {
	case "uninstall-updater": // the elevated step of `kxf updater uninstall` started as kxf
		return uninstallUpdaterMain(args[1:])
	case "service", "services":
		return ServiceCLI(args[1:], os.Stdout, os.Stderr)
	case "updater":
		if len(args) > 1 && args[1] == "uninstall" {
			return uninstallUpdaterMain(args[2:])
		}
		return ui(len(args) > 1 && args[1] == "--pending")
	case "version", "--version", "-v":
		fmt.Println("kxf runtime " + kxfVersion())
		return 0
	case "help", "--help", "-h":
		fmt.Print(usage)
		return 0
	}
	fmt.Fprintf(os.Stderr, "kxf: %q is not available in the KXF runtime (installed with KXF applications); it belongs to the developer kxf CLI.\n\n%s", args[0], usage)
	return 2
}

// Version is the KXF Updater program version (set by kxf bin when it builds it).
var Version = "dev"

// Stamp identifies the build of the kxf that generated the installer (set by kxf bin); installers
// read it from the file to never replace a newer KXF program.
var Stamp = ""

// kxfVersion is the version the reduced kxf answers with: the one of the kxf that built it.
func kxfVersion() string {
	if _, rest, ok := strings.Cut(Stamp, "["); ok {
		if v, _, ok := strings.Cut(rest, "|"); ok {
			return v
		}
	}
	return Version
}
