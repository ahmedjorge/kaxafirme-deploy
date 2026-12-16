package native

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// registerTray starts the tray client of a program installed as a service at every login of
// the user, and now. A service runs outside the user's desktop (another account, session 0
// on Windows), so it cannot show a tray icon itself.
func registerTray(r *Record) {
	s := r.Spec
	if s.Mode == "application" || len(s.TrayArgs) == 0 {
		return
	}
	program, full := roleEntry(*r, "tray", s.TrayArgs...)
	switch runtime.GOOS {
	case "windows":
		name := title(s)
		if run("reg.exe", "add", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "/v", name, "/t", "REG_SZ", "/d", winquote(program)+" "+winArgs(full), "/f") != nil {
			return
		}
		r.Tray = name
	case "linux":
		h, e := os.UserHomeDir()
		if e != nil {
			return
		}
		p := filepath.Join(h, ".config", "autostart", id(s)+"-tray.desktop")
		if write(p, []byte("[Desktop Entry]\nType=Application\nName="+title(s)+"\nExec="+desktopExec(program, full)+"\nX-GNOME-Autostart-enabled=true\nNoDisplay=true\n"), 0644) != nil {
			return
		}
		r.Tray = p
	default:
		return
	}
	cmd := exec.Command(program, full...)
	detach(cmd)
	if cmd.Start() == nil {
		_ = cmd.Process.Release()
	}
}

func unregisterTray(r Record) {
	if r.Tray == "" {
		return
	}
	switch runtime.GOOS {
	case "windows":
		_ = run("reg.exe", "delete", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "/v", r.Tray, "/f")
		// Close the running tray client so the binary can be removed.
		_ = run("taskkill.exe", "/F", "/FI", "IMAGENAME eq "+filepath.Base(r.Binary), "/FI", "SESSION ne 0")
	case "linux":
		if strings.HasSuffix(r.Tray, "-tray.desktop") && strings.Contains(r.Tray, "autostart") {
			_ = os.Remove(r.Tray)
		}
	}
}

func desktopQuote(s string) string {
	if !strings.ContainsAny(s, " \t\"'\\$`") {
		return s
	}
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", "$", `\$`).Replace(s) + `"`
}
