package updaterkit

import (
	"debug/buildinfo"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

// Removing the KXF Updater itself:
//
//	kxf-updater uninstall-updater            asks: the updater only, or the updater and every KXF application
//	kxf-updater uninstall-updater --updater-only|--apps [--yes]
//
// «Updater only» removes the update service, the login agent (tray), the KXF Updater menu
// entries and the kxf runtime CLI; the applications keep working (their shortcuts start the
// KXF Launcher, which stays) but are no longer updated. «Updater and applications» first runs
// the uninstaller of each installed application, then removes the updater, the launcher and
// the update state.

// errCancelled: the user closed the question without choosing.
var errCancelled = errors.New("cancelled")

func uninstallUpdaterMain(args []string) int {
	consoleOutput()
	apps, choose, yes := false, true, false
	for _, a := range args {
		switch a {
		case "--apps", "--all":
			apps, choose = true, false
		case "--updater-only":
			apps, choose = false, false
		case "--yes", "-y":
			yes = true
		case "--help", "-h":
			fmt.Print(uninstallUsage)
			return 0
		default:
			if !strings.HasPrefix(a, "--kxf-") { // internal options of the Windows elevated step
				fmt.Fprintf(os.Stderr, "kxf-updater: unknown option %q\n\n%s", a, uninstallUsage)
				return 2
			}
		}
	}
	if handled, code := removalStep(args); handled {
		return code
	}
	if choose {
		var err error
		if apps, err = chooseRemoval(installedTitles()); err != nil {
			return 0
		}
		yes = true // the choice was the confirmation
	}
	if !yes && !confirmRemoval(apps) {
		return 0
	}
	err := RemoveUpdater(apps, os.Stdout)
	finishRemoval(apps, err)
	if err != nil {
		fmt.Fprintln(os.Stderr, "kxf-updater:", err)
		return 1
	}
	return 0
}

const uninstallUsage = `kxf-updater uninstall-updater [--updater-only | --apps] [--yes]

  (no option)      ask: remove the KXF Updater only, or it and every KXF application
  --updater-only   remove the update service, tray, menu entries and the kxf runtime CLI;
                   the applications stay installed (without automatic updates)
  --apps           uninstall every KXF application, then the KXF Updater
  --yes            do not ask for confirmation
`

func installedTitles() []string {
	var out []string
	for _, r := range newUpdater(io.Discard, true).Sys.Receipts() {
		out = append(out, r.title())
	}
	return out
}

// RemoveUpdater removes the KXF Updater and, with apps, every installed KXF application first.
func RemoveUpdater(apps bool, out io.Writer) error {
	var failed []string
	if apps {
		for _, r := range newUpdater(io.Discard, true).Sys.Receipts() {
			if r.Uninstaller == "" {
				failed = append(failed, r.title()+": "+text("no-uninstaller"))
				continue
			}
			fmt.Fprintf(out, "%s %s…\n", text("removing"), r.title())
			cmd := exec.Command(r.Uninstaller, "--uninstall")
			cmd.Stdout, cmd.Stderr = out, out
			if err := cmd.Run(); err != nil {
				failed = append(failed, r.title()+": "+err.Error())
			}
		}
	}
	// With an application left (not removed, or its uninstaller failed), the KXF Launcher stays:
	// its shortcuts start it.
	keepLauncher := !apps || len(newUpdater(io.Discard, true).Sys.Receipts()) > 0
	fmt.Fprintf(out, "%s KXF Updater…\n", text("removing"))
	if err := removeUpdater(keepLauncher, apps && !keepLauncher); err != nil {
		failed = append(failed, "KXF Updater: "+err.Error())
	}
	if len(failed) > 0 {
		return errors.New(strings.Join(failed, "; "))
	}
	return nil
}

// isRuntimeCopy reports whether the program at path is the kxf runtime CLI (a copy of this
// program), never the developer kxf. It reads the file: the removal may run as administrator and
// the file is in a folder of the user, so it is never executed.
func isRuntimeCopy(path string) bool {
	info, err := buildinfo.ReadFile(path)
	return err == nil && info.Path == "kxf-updater"
}
