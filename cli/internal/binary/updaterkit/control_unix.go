//go:build !windows

package updaterkit

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
)

func (UserSystem) LogPath(r Receipt) string {
	if r.Service == "" {
		return ""
	}
	return "journal"
}

func (s UserSystem) Control(r Receipt, action string) error {
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	start := func(name string, args ...string) error {
		cmd := exec.Command(name, args...)
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		return cmd.Start()
	}
	switch action {
	case "open":
		program, args := r.Command() // through the KXF Launcher
		return start(program, args...)
	case "stop-app":
		for _, pid := range pids(r.Binary) {
			if p, err := os.FindProcess(pid); err == nil {
				_ = p.Signal(syscall.SIGTERM)
			}
		}
		return nil
	case "restart-app":
		return s.Restart(r.Binary)
	case "start-service":
		return s.StartService(r.Service)
	case "stop-service":
		return s.StopService(r.Service)
	case "restart-service":
		_ = s.StopService(r.Service)
		return s.StartService(r.Service)
	case "logs":
		if runtime.GOOS == "darwin" || r.Service == "" {
			return start(opener, filepath.Dir(r.Binary))
		}
		out, _ := exec.Command("journalctl", "--user", "-u", serviceUnit(r.Service)+".service", "-n", "2000", "--no-pager").CombinedOutput()
		p := filepath.Join(os.TempDir(), serviceUnit(r.Service)+".log")
		if err := os.WriteFile(p, out, 0o600); err != nil {
			return err
		}
		return start(opener, p)
	case "folder":
		return start(opener, filepath.Dir(r.Binary))
	case "uninstall":
		if r.Uninstaller == "" {
			return errors.New("no uninstaller")
		}
		return start(r.Uninstaller)
	}
	return errors.New("unknown action: " + action)
}
