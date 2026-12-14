package native

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
)

// The KXF updater is shared by every KXF application of the computer (Windows) or of the
// user (Linux, macOS): a service that checks the releases of the installed applications.

func updaterPath() (string, error) {
	h, e := os.UserHomeDir()
	if e != nil {
		return "", e
	}
	switch runtime.GOOS {
	case "windows":
		pf := os.Getenv("ProgramFiles")
		if pf == "" {
			return "", errors.New(Text("ProgramFiles is missing; run from a Windows session"))
		}
		return filepath.Join(pf, "KXF", "kxf-updater", "kxf-updater.exe"), nil
	case "darwin":
		return filepath.Join(h, "Library", "Application Support", "KXF", "kxf-updater"), nil
	default:
		return filepath.Join(h, ".local", "share", "kxf-updater", "kxf-updater"), nil
	}
}

// UpdaterCurrent reports whether the installed updater is this exact program.
func UpdaterCurrent(program []byte) bool {
	p, e := updaterPath()
	if e != nil || len(program) == 0 {
		return true
	}
	b, e := os.ReadFile(p)
	return e == nil && bytes.Equal(b, program)
}

// InstallUpdater installs (or replaces) the updater and runs it as a service. On Windows it
// needs administrator rights; the login agent is registered by RegisterUpdaterSession.
func InstallUpdater(program, icon []byte) error {
	if len(program) == 0 {
		return nil
	}
	if runtime.GOOS == "linux" {
		defer updaterLauncher(icon) // the menu entry, also for an updater already current
	}
	if UpdaterCurrent(program) {
		return nil
	}
	p, e := updaterPath()
	if e != nil {
		return e
	}
	h, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		_ = run("sc.exe", "stop", "kxf-updater")
		old := p + ".old"
		_ = os.Remove(old)
		_ = os.Rename(p, old)
		if e = write(p, program, 0755); e != nil {
			return e
		}
		state := filepath.Join(os.Getenv("ProgramData"), "KXF", "updates", "approvals")
		if e = os.MkdirAll(state, 0755); e == nil {
			// Users record their answers (user-decide) for the service.
			_ = run("icacls.exe", state, "/grant", "*S-1-5-32-545:(OI)(CI)M")
		}
		if run("sc.exe", "query", "kxf-updater") != nil {
			if e = run("sc.exe", "create", "kxf-updater", "binPath=", winquote(p)+" run", "start=", "auto", "DisplayName=", "KXF Updater"); e != nil {
				return e
			}
			_ = run("sc.exe", "description", "kxf-updater", "Atualizações automáticas das aplicações KaxaFirme (KXF) / KXF application updates")
			_ = run("sc.exe", "failure", "kxf-updater", "reset=", "86400", "actions=", "restart/10000/restart/60000/restart/300000")
		}
		return run("sc.exe", "start", "kxf-updater")
	case "darwin":
		if e = write(p, program, 0755); e != nil {
			return e
		}
		plist := filepath.Join(h, "Library", "LaunchAgents", "kxf-updater.plist")
		_ = run("launchctl", "unload", plist)
		if e = write(plist, []byte(`<?xml version="1.0"?><plist version="1.0"><dict><key>Label</key><string>kxf-updater</string><key>ProgramArguments</key><array><string>`+xml(p)+`</string><string>run</string></array><key>RunAtLoad</key><true/><key>KeepAlive</key><true/></dict></plist>`), 0644); e != nil {
			return e
		}
		return run("launchctl", "load", plist)
	default:
		tmp := p + ".new"
		if e = write(tmp, program, 0755); e != nil {
			return e
		}
		if e = os.Rename(tmp, p); e != nil {
			return e
		}
		unit := filepath.Join(h, ".config", "systemd", "user", "kxf-updater.service")
		if e = write(unit, []byte("[Unit]\nDescription=KXF Updater (KaxaFirme application updates)\n[Service]\nExecStart=\""+p+"\" run\nRestart=always\nRestartSec=30\n[Install]\nWantedBy=default.target\n"), 0644); e != nil {
			return e
		}
		if e = run("systemctl", "--user", "daemon-reload"); e != nil {
			return e
		}
		if e = run("systemctl", "--user", "enable", "kxf-updater.service"); e != nil {
			return e
		}
		return run("systemctl", "--user", "restart", "kxf-updater.service")
	}
}

// RegisterUpdaterSession starts the Windows login agent of the updater for the current user
// (it asks about updates and restarts applications); elsewhere the service does it.
func RegisterUpdaterSession() error {
	if runtime.GOOS != "windows" {
		return nil
	}
	p, e := updaterPath()
	if e != nil {
		return e
	}
	if _, e = os.Stat(p); e != nil {
		return nil // the updater service could not be installed (no administrator rights)
	}
	if e = run("reg.exe", "add", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "/v", "KXF Updater", "/t", "REG_SZ", "/d", winquote(p)+" session", "/f"); e != nil {
		return e
	}
	updaterLauncher(nil)
	return Launch(Record{Binary: p, Spec: Spec{}, Service: ""}, "session")
}

// updaterLauncher adds «KXF Updater» to the applications menu: the window that lists the KXF
// applications of the computer and installs their updates.
func updaterLauncher(icon []byte) {
	p, e := updaterPath()
	if e != nil {
		return
	}
	switch runtime.GOOS {
	case "windows":
		lnk := filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", "KXF Updater.lnk")
		_ = powershell("$s=(New-Object -ComObject WScript.Shell).CreateShortcut(" + ps(lnk) + ");$s.TargetPath=" + ps(p) + ";$s.IconLocation=" + ps(p+",0") + ";$s.Description=" + ps("Atualizações das aplicações KaxaFirme (KXF)") + ";$s.Save()")
	case "linux":
		h, e := os.UserHomeDir()
		if e != nil {
			return
		}
		iconPath := filepath.Join(filepath.Dir(p), "kxf-updater.png")
		if len(icon) > 0 {
			_ = write(iconPath, icon, 0644)
		}
		// The tray icon starts at every login, and now.
		if write(filepath.Join(h, ".config", "autostart", "kxf-updater-tray.desktop"), []byte("[Desktop Entry]\nType=Application\nName=KXF Updater\nExec="+desktopQuote(p)+" session\nIcon="+iconPath+"\nNoDisplay=true\nX-GNOME-Autostart-enabled=true\n"), 0644) == nil {
			_ = Launch(Record{Binary: p}, "session")
		}
		_ = write(filepath.Join(h, ".local", "share", "applications", "kxf-updater.desktop"), []byte("[Desktop Entry]\nType=Application\nName=KXF Updater\nName[pt]=Atualizações KaxaFirme\nComment=KaxaFirme application updates\nComment[pt]=Atualizações das aplicações KaxaFirme\nExec="+desktopQuote(p)+"\nIcon="+iconPath+"\nCategories=System;Settings;\nTerminal=false\n"), 0644)
	}
}
