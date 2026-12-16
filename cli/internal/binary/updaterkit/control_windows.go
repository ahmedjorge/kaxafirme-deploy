//go:build windows

package updaterkit

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// ExeIcon extracts the icon of the installed program (the KXF logo resource) as a PNG data URL.
func (WindowsSystem) ExeIcon(binary string) string {
	out, err := powershell("Add-Type -AssemblyName System.Drawing;$i=[System.Drawing.Icon]::ExtractAssociatedIcon(" + quote(binary) + ");$b=$i.ToBitmap();$m=New-Object System.IO.MemoryStream;$b.Save($m,[System.Drawing.Imaging.ImageFormat]::Png);[Convert]::ToBase64String($m.ToArray())")
	s := strings.TrimSpace(string(out))
	if err != nil || s == "" {
		return ""
	}
	return "data:image/png;base64," + s
}

func (WindowsSystem) LogPath(r Receipt) string {
	if r.Service == "" {
		return ""
	}
	p := filepath.Join(os.Getenv("ProgramData"), "KXF", r.Service, "service.log")
	if _, err := os.Stat(p); err != nil {
		return ""
	}
	return p
}

// elevated runs a PowerShell command as administrator (the user confirms in the UAC prompt).
func elevated(command string) error {
	_, err := powershell("$p=Start-Process powershell.exe -Verb RunAs -WindowStyle Hidden -Wait -PassThru -ArgumentList @('-NoProfile','-Command'," + quote(command) + ");exit $p.ExitCode")
	if err != nil {
		return errors.New("the operation was cancelled or failed (administrator rights are needed)")
	}
	return nil
}

func (s WindowsSystem) Control(r Receipt, action string) error {
	start := func(name string, args ...string) error {
		cmd := exec.Command(name, args...)
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000008}
		return cmd.Start()
	}
	switch action {
	case "open":
		program, args := r.Command() // through the KXF Launcher
		cmd := exec.Command(program, args...)
		cmd.Dir = filepath.Dir(r.Binary)
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000008}
		return cmd.Start()
	case "stop-app":
		_, err := powershell("Get-Process | Where-Object { $_.Path -eq " + quote(r.Binary) + " -and $_.SessionId -ne 0 } | Stop-Process -Force")
		return err
	case "restart-app":
		return s.Restart(r.Binary)
	case "start-service", "stop-service", "restart-service":
		if r.Service == "" {
			return errors.New("no service")
		}
		verb := map[string]string{"start-service": "Start-Service", "stop-service": "Stop-Service -Force", "restart-service": "Restart-Service -Force"}[action]
		return elevated(verb + " -Name " + quote(r.Service))
	case "logs":
		if p := s.LogPath(r); p != "" {
			return start("notepad.exe", p)
		}
		return start("explorer.exe", filepath.Dir(r.Binary))
	case "folder":
		return start("explorer.exe", "/select,", r.Binary)
	case "uninstall":
		if r.Uninstaller == "" {
			return errors.New("no uninstaller")
		}
		return start(r.Uninstaller)
	}
	return errors.New("unknown action: " + action)
}
