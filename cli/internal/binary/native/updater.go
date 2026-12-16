package native

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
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
	if runtime.GOOS == "darwin" {
		defer updaterUninstallEntry()
	}
	defer installCLI(program) // kxf (service …) in the PATH
	if runtime.GOOS == "windows" {
		// Elevated here: the machine's Apps & features entry, also for an updater already current
		// (installed by an older setup that only wrote the user's entry, or none).
		defer func() {
			if p, e := updaterPath(); e == nil {
				if _, e = os.Stat(p); e == nil && updaterUninstallKey(`HKLM`, p) == nil {
					_ = run("reg.exe", "delete", `HKCU\`+updaterUninstallSubkey, "/f")
				}
			}
		}()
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

// UpdaterInstalled reports whether the KXF Updater (shared by the KXF applications) is installed.
func UpdaterInstalled() bool {
	p, e := updaterPath()
	if e != nil {
		return false
	}
	_, e = os.Stat(p)
	return e == nil
}

// RemoveUpdater starts the KXF Updater's own removal of itself only (the applications stay):
// it asks for administrator rights when needed and reports the result in its own message.
func RemoveUpdater() error {
	p, e := updaterPath()
	if e != nil {
		return e
	}
	return Launch(Record{Binary: p}, "uninstall-updater", "--updater-only", "--yes")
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
		updaterUninstallEntry()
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
		updaterUninstallEntry()
		_ = write(filepath.Join(h, ".local", "share", "applications", "kxf-updater.desktop"), []byte("[Desktop Entry]\nType=Application\nName=KXF Updater\nName[pt]=Atualizações KaxaFirme\nComment=KaxaFirme application updates\nComment[pt]=Atualizações das aplicações KaxaFirme\nExec="+desktopQuote(p)+"\nIcon="+iconPath+"\nCategories=System;Settings;\nTerminal=false\n"), 0644)
	}
}

// updaterUninstallEntry adds «Uninstall KXF Updater» (applications menu and, on Windows, Apps &
// features): it asks whether to remove the KXF Updater only or it and every KXF application
// (kxf-updater ui --remove, updaterkit/selfremove.go).
func updaterUninstallEntry() {
	p, e := updaterPath()
	if e != nil {
		return
	}
	h, e := os.UserHomeDir()
	if e != nil {
		return
	}
	label := Text("Uninstall") + " KXF Updater"
	switch runtime.GOOS {
	case "windows":
		lnk := filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", label+".lnk")
		_ = powershell("$s=(New-Object -ComObject WScript.Shell).CreateShortcut(" + ps(lnk) + ");$s.TargetPath=" + ps(p) + ";$s.Arguments='ui --remove';$s.IconLocation=" + ps(p+",0") + ";$s.Description=" + ps(label) + ";$s.Save()")
		// The updater is a machine service (Program Files): its entry in Apps & features is the
		// machine's (HKLM), seen by every user. Without administrator rights it is the user's.
		if updaterUninstallKey(`HKLM`, p) == nil {
			_ = run("reg.exe", "delete", `HKCU\`+updaterUninstallSubkey, "/f") // no duplicate entry
		} else {
			_ = updaterUninstallKey(`HKCU`, p)
		}
	case "darwin":
		_ = write(filepath.Join(h, "Applications", label+".command"), []byte("#!/bin/sh\nexec "+shQuote(p)+" uninstall-updater\n"), 0755)
	default:
		icon := filepath.Join(filepath.Dir(p), "kxf-updater.png")
		_ = write(filepath.Join(h, ".local", "share", "applications", "kxf-updater-uninstall.desktop"), []byte("[Desktop Entry]\nType=Application\nName="+label+"\nExec="+desktopQuote(p)+" uninstall-updater\nIcon="+icon+"\nCategories=System;Settings;\nTerminal=false\n"), 0644)
	}
}

// updaterUninstallSubkey is the Apps & features entry of the KXF Updater, under HKLM or HKCU.
const updaterUninstallSubkey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\kxf-updater`

// updaterUninstallKey writes the Apps & features entry of the KXF Updater under root (HKLM needs
// administrator rights). The error is the first value that could not be written.
func updaterUninstallKey(root, p string) error {
	key := root + `\` + updaterUninstallSubkey
	for _, v := range [][2]string{{"DisplayName", "KXF Updater"}, {"Publisher", "KaxaFirme (KXF)"}, {"DisplayIcon", p}, {"InstallLocation", filepath.Dir(p)}, {"UninstallString", winquote(p) + " ui --remove"}, {"QuietUninstallString", winquote(p) + " uninstall-updater --updater-only --yes"}} {
		if e := run("reg.exe", "add", key, "/v", v[0], "/t", "REG_SZ", "/d", v[1], "/f"); e != nil {
			return e
		}
	}
	for _, v := range []string{"NoModify", "NoRepair"} {
		if e := run("reg.exe", "add", key, "/v", v, "/t", "REG_DWORD", "/d", "1", "/f"); e != nil {
			return e
		}
	}
	return nil
}

// installCLI puts the KXF runtime CLI (`kxf service …`, a copy of the updater program) in
// the user's PATH as kxf and kaxf. A kxf that is not a runtime copy (the developer CLI) is
// never replaced nor shadowed: then nothing is installed.
func installCLI(program []byte) {
	if len(program) == 0 {
		return
	}
	dir, e := cliDir()
	if e != nil {
		return
	}
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	for _, name := range []string{"kxf", "kaxf"} {
		target := filepath.Join(dir, name+ext)
		if found, err := exec.LookPath(name); err == nil && !samePath(found, target) && !runtimeCopy(found) {
			continue // the developer kxf answers this name
		}
		if b, err := os.ReadFile(target); err == nil && !bytes.Equal(b, program) && !runtimeCopy(target) {
			continue
		}
		_ = placeProgram(target, program)
	}
	if runtime.GOOS == "windows" {
		// The folder joins the user's PATH (new terminals see it).
		_ = powershell("$p=[Environment]::GetEnvironmentVariable('Path','User');$d=" + ps(dir) + ";if(-not (($p -split ';') -contains $d)){[Environment]::SetEnvironmentVariable('Path',($(if($p){$p+';'}else{''})+$d),'User')}")
	}
}

// cliDir is where the runtime CLI goes: ~/.local/bin (Linux, macOS) or
// %LOCALAPPDATA%\Programs\KXF\bin (Windows, added to the user's PATH).
func cliDir() (string, error) {
	if runtime.GOOS == "windows" {
		local := os.Getenv("LOCALAPPDATA")
		if local == "" {
			return "", os.ErrNotExist
		}
		return filepath.Join(local, "Programs", "KXF", "bin"), nil
	}
	h, e := os.UserHomeDir()
	if e != nil {
		return "", e
	}
	return filepath.Join(h, ".local", "bin"), nil
}

// runtimeCopy reports whether the program at path is the KXF runtime (and not the developer
// kxf): it answers `version` with "kxf runtime".
func runtimeCopy(path string) bool {
	cmd := exec.Command(path, "version")
	hide(cmd)
	out, err := cmd.Output()
	return err == nil && strings.HasPrefix(strings.TrimSpace(string(out)), "kxf runtime")
}
