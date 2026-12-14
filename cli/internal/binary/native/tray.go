package native

import (
	"os"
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
	args := make([]string, len(s.TrayArgs))
	switch runtime.GOOS {
	case "windows":
		for i, a := range s.TrayArgs {
			args[i] = winquote(a)
		}
		name := title(s)
		if run("reg.exe", "add", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "/v", name, "/t", "REG_SZ", "/d", winquote(r.Binary)+" "+strings.Join(args, " "), "/f") != nil {
			return
		}
		r.Tray = name
	case "linux":
		h, e := os.UserHomeDir()
		if e != nil {
			return
		}
		for i, a := range s.TrayArgs {
			args[i] = desktopQuote(a)
		}
		p := filepath.Join(h, ".config", "autostart", id(s)+"-tray.desktop")
		if write(p, []byte("[Desktop Entry]\nType=Application\nName="+title(s)+"\nExec="+desktopQuote(r.Binary)+" "+strings.Join(args, " ")+"\nX-GNOME-Autostart-enabled=true\nNoDisplay=true\n"), 0644) != nil {
			return
		}
		r.Tray = p
	default:
		return
	}
	_ = Launch(*r, s.TrayArgs...)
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
