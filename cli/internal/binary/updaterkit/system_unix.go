//go:build !windows

package updaterkit

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// UserSystem is the updater on Linux and macOS: a per-user service (systemd --user or a
// LaunchAgent) that manages the user's KXF installations and talks to the user directly.
type UserSystem struct{ Home string }

func (s UserSystem) Receipts() []Receipt {
	if runtime.GOOS == "darwin" {
		return readReceipts(filepath.Join(s.Home, "Applications", "kxf-*.app", "kxf-install.json"))
	}
	return readReceipts(filepath.Join(s.Home, ".local", "share", "kxf-*", "kxf-install.json"))
}

func (UserSystem) Platform() string { return runtime.GOOS + "-" + runtime.GOARCH }

func (s UserSystem) service(action, name string) error {
	if runtime.GOOS == "darwin" {
		plist := filepath.Join(s.Home, "Library", "LaunchAgents", name+".plist")
		verb := map[string]string{"stop": "unload", "start": "load"}[action]
		return exec.Command("launchctl", verb, plist).Run()
	}
	return exec.Command("systemctl", "--user", action, name+".service").Run()
}

func (s UserSystem) StopService(name string) error  { return s.service("stop", serviceUnit(name)) }
func (s UserSystem) StartService(name string) error { return s.service("start", serviceUnit(name)) }

// serviceUnit turns the receipt's service path (unit or plist file) into its name.
func serviceUnit(service string) string {
	base := filepath.Base(service)
	return strings.TrimSuffix(strings.TrimSuffix(base, ".service"), ".plist")
}

func pids(binary string) []int {
	var out []int
	if runtime.GOOS == "darwin" {
		b, _ := exec.Command("pgrep", "-f", "^"+binary).Output()
		for _, f := range strings.Fields(string(b)) {
			if n, err := strconv.Atoi(f); err == nil {
				out = append(out, n)
			}
		}
		return out
	}
	entries, _ := os.ReadDir("/proc")
	for _, e := range entries {
		n, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		exe, err := os.Readlink(filepath.Join("/proc", e.Name(), "exe"))
		if err != nil {
			continue
		}
		exe = strings.TrimSuffix(exe, " (deleted)")
		if exe == binary || exe == binary+".old" {
			out = append(out, n)
		}
	}
	return out
}

func (UserSystem) Running(binary string) bool { return len(pids(binary)) > 0 }

func (UserSystem) Restart(binary string) error {
	for _, p := range pids(binary) {
		_ = syscall.Kill(p, syscall.SIGTERM)
	}
	for i := 0; i < 50 && len(pids(binary)) > 0; i++ {
		time.Sleep(200 * time.Millisecond)
	}
	cmd := exec.Command(binary)
	if runtime.GOOS == "darwin" {
		cmd = exec.Command("open", filepath.Dir(filepath.Dir(filepath.Dir(binary))))
	}
	cmd.Dir = filepath.Dir(binary)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func (UserSystem) Ask(title, text string) (bool, bool) {
	if runtime.GOOS == "darwin" {
		out, err := exec.Command("osascript", "-e", `display dialog "`+escape(text)+`" with title "`+escape(title)+`" buttons {"Mais tarde","Atualizar"} default button "Atualizar" giving up after 600`).Output()
		if err != nil {
			return false, true
		}
		s := string(out)
		if strings.Contains(s, "gave up:true") {
			return false, false
		}
		return strings.Contains(s, "Atualizar"), true
	}
	for _, tool := range [][]string{{"zenity", "--question", "--title", title, "--text", text, "--timeout", "600"}, {"kdialog", "--title", title, "--yesno", text}} {
		if _, err := exec.LookPath(tool[0]); err != nil {
			continue
		}
		err := exec.Command(tool[0], tool[1:]...).Run()
		if err == nil {
			return true, true
		}
		if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() == 5 { // zenity timeout
			return false, false
		}
		return false, true
	}
	return false, false // no dialog tool: keep the update pending
}

func (UserSystem) Notify(title, text string) {
	if runtime.GOOS == "darwin" {
		_ = exec.Command("osascript", "-e", `display notification "`+escape(text)+`" with title "`+escape(title)+`"`).Run()
		return
	}
	if _, err := exec.LookPath("notify-send"); err == nil {
		_ = exec.Command("notify-send", "-i", "system-software-update", title, text).Run()
	}
}

func escape(s string) string { return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) }

// ServiceRunning reports whether the user service (systemd unit or LaunchAgent) runs.
func (UserSystem) ServiceRunning(name string) bool {
	unit := serviceUnit(name)
	if runtime.GOOS == "darwin" {
		out, err := exec.Command("launchctl", "list", unit).Output()
		return err == nil && strings.Contains(string(out), `"PID"`)
	}
	return exec.Command("systemctl", "--user", "is-active", "--quiet", unit+".service").Run() == nil
}
