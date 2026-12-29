//go:build !windows

package updaterkit

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
)

func hideWindow(*exec.Cmd) {}

func removalStep([]string) (bool, int) { return false, 0 }

// updaterBinary is where native.InstallUpdater puts the program.
func updaterBinary() string {
	h, _ := os.UserHomeDir()
	if runtime.GOOS == "darwin" {
		return filepath.Join(h, "Library", "Application Support", "KXF", "kxf-updater")
	}
	return filepath.Join(h, ".local", "share", "kxf-updater", "kxf-updater")
}

// chooseRemoval asks in a system dialog (zenity, kdialog, AppleScript) or, without one, in the
// terminal; true means «the updater and the applications».
func chooseRemoval(apps []string) (bool, error) {
	title, question := text("remove-title"), text("remove-question")
	if len(apps) > 0 {
		question += "\n\n" + text("remove-installed") + "\n  • " + strings.Join(apps, "\n  • ")
	} else {
		question += "\n\n" + text("remove-none")
	}
	one, all := text("remove-updater"), text("remove-apps")
	var out []byte
	var err error
	switch {
	case runtime.GOOS == "darwin":
		out, err = exec.Command("osascript", "-e", `choose from list {`+appleQuote(one)+`, `+appleQuote(all)+`} with title `+appleQuote(title)+` with prompt `+appleQuote(question)+` default items {`+appleQuote(one)+`}`).Output()
		if strings.TrimSpace(string(out)) == "false" {
			return false, errCancelled
		}
	case os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != "":
		if has("zenity") {
			out, err = exec.Command("zenity", "--list", "--radiolist", "--title", title, "--text", question, "--width", "560", "--height", "360",
				"--column", "", "--column", "", "--hide-header", "TRUE", one, "FALSE", all).Output()
		} else if has("kdialog") {
			out, err = exec.Command("kdialog", "--title", title, "--radiolist", question, one, one, "on", all, all, "off").Output()
		} else {
			return terminalChoice(title, question, one, all)
		}
	default:
		return terminalChoice(title, question, one, all)
	}
	if err != nil {
		return false, errCancelled
	}
	answer := strings.TrimSpace(string(out))
	if answer == "" {
		return false, errCancelled
	}
	return answer == all, nil
}

func terminalChoice(title, question, one, all string) (bool, error) {
	fmt.Printf("%s\n\n%s\n\n  1) %s\n  2) %s\n\n[1/2, Enter = %s]: ", title, question, one, all, "cancel")
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	switch strings.TrimSpace(line) {
	case "1":
		return false, nil
	case "2":
		return true, nil
	}
	return false, errCancelled
}

func confirmRemoval(apps bool) bool {
	q := text("remove-confirm-updater")
	if apps {
		q = text("remove-confirm-all")
	}
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" && runtime.GOOS != "darwin" {
		fmt.Print(q + " [y/N]: ")
		line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		line = strings.ToLower(strings.TrimSpace(line))
		return line == "y" || line == "yes" || line == "s" || line == "sim"
	}
	return confirm(text("remove-title"), q)
}

func finishRemoval(apps bool, err error) {
	msg := text("removed-updater")
	if apps {
		msg = text("removed-all")
	}
	if err != nil {
		msg = text("remove-failed") + "\n" + err.Error()
	}
	fmt.Println(msg)
	if os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != "" || runtime.GOOS == "darwin" {
		dialog(text("remove-title"), msg)
	}
}

func removeUpdater(keepLauncher, purge bool) error {
	h, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	bin := updaterBinary()
	dir := filepath.Dir(bin)
	switch runtime.GOOS {
	case "darwin":
		plist := filepath.Join(h, "Library", "LaunchAgents", "kxf-updater.plist")
		_ = exec.Command("launchctl", "unload", plist).Run()
		_ = os.Remove(plist)
		_ = os.Remove(filepath.Join(h, "Applications", "Desinstalar KXF Updater.command"))
		_ = os.Remove(filepath.Join(h, "Applications", "Uninstall KXF Updater.command"))
	default:
		unit := filepath.Join(h, ".config", "systemd", "user", "kxf-updater.service")
		_ = exec.Command("systemctl", "--user", "disable", "--now", "kxf-updater.service").Run()
		_ = os.Remove(unit)
		_ = exec.Command("systemctl", "--user", "daemon-reload").Run()
		for _, f := range []string{
			filepath.Join(h, ".config", "autostart", "kxf-updater-tray.desktop"),
			filepath.Join(h, ".local", "share", "applications", "kxf-updater.desktop"),
			filepath.Join(h, ".local", "share", "applications", "kxf-updater-uninstall.desktop"),
		} {
			_ = os.Remove(f)
		}
	}
	// The login agent (tray) and the window of the updater; never this process.
	for _, pid := range pids(bin) {
		if pid != os.Getpid() {
			_ = syscall.Kill(pid, syscall.SIGTERM)
		}
	}
	// The user's folder and, for an installation made as root, the machine's; never a full kxf.
	for _, folder := range []string{filepath.Join(h, ".local", "bin"), "/usr/local/bin"} {
		if folder == "/usr/local/bin" && os.Geteuid() != 0 {
			continue
		}
		for _, name := range []string{"kaxf", "kxf"} {
			p := filepath.Join(folder, name)
			if isRuntimeCopy(p) {
				_ = os.Remove(p)
			}
		}
	}
	if err := os.Remove(bin); err != nil && !os.IsNotExist(err) {
		return err
	}
	_ = os.Remove(bin + ".old")
	_ = os.Remove(filepath.Join(dir, "kxf-updater.png"))
	if !keepLauncher {
		_ = os.Remove(filepath.Join(dir, "kxf-launcher"))
		_ = os.Remove(filepath.Join(dir, "kxf-launcher.old"))
		_ = os.Remove(dir) // only when empty
	}
	if purge {
		_ = os.RemoveAll(stateDir())
	}
	return nil
}

// removeView: the «Uninstall KXF Updater» menu entry asks in a system dialog.
func removeView() int { return uninstallUpdaterMain(nil) }
