package native

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// uninstallerName is the copy of the installer kept in the installation directory; started
// without options it opens the setup wizard, which offers «Uninstall».
func uninstallerName() string {
	if runtime.GOOS == "windows" {
		return "uninstall.exe"
	}
	return "uninstall"
}

func uninstallKey(s Spec) string {
	return `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\` + id(s)
}

func uninstallLauncher(s Spec) (string, error) {
	h, e := os.UserHomeDir()
	if e != nil {
		return "", e
	}
	switch runtime.GOOS {
	case "windows":
		return filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", displayFile(Spec{Project: s.Project, Target: s.Target, Title: Text("Uninstall") + " " + title(s)}, "")+".lnk"), nil
	case "darwin":
		return filepath.Join(h, "Applications", displayFile(Spec{Project: s.Project, Target: s.Target, Title: Text("Uninstall") + " " + title(s)}, "")+".command"), nil
	default:
		return filepath.Join(h, ".local", "share", "applications", id(s)+"-uninstall.desktop"), nil
	}
}

func copyFile(src, dst string) error {
	in, e := os.Open(src)
	if e != nil {
		return e
	}
	defer in.Close()
	if e = os.MkdirAll(filepath.Dir(dst), 0755); e != nil {
		return e
	}
	out, e := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0755)
	if e != nil {
		return e
	}
	if _, e = io.Copy(out, in); e != nil {
		out.Close()
		return e
	}
	return out.Close()
}

// RegisterUninstaller keeps a copy of the installer (self) in the installation directory and
// creates the OS entry points to remove the installation: a launcher in the applications
// menu and, on Windows, the «Apps & features» entry of the current user.
func RegisterUninstaller(s Spec, self string) error {
	r, e := Installed(s)
	if e != nil {
		return e
	}
	dir, e := root(s)
	if e != nil {
		return e
	}
	r.Uninstaller = filepath.Join(dir, uninstallerName())
	if runtime.GOOS == "darwin" {
		r.Uninstaller = filepath.Join(dir, "Contents", "Resources", uninstallerName())
	}
	if !samePath(self, r.Uninstaller) {
		if e = copyFile(self, r.Uninstaller); e != nil {
			return e
		}
	}
	if r.UninstallLauncher, e = uninstallLauncher(s); e != nil {
		return e
	}
	label := Text("Uninstall") + " " + title(s)
	switch runtime.GOOS {
	case "linux":
		program, args := uninstallEntry(r)
		icon := ""
		if r.Icon != "" {
			icon = "Icon=" + r.Icon + "\n"
		}
		e = write(r.UninstallLauncher, []byte("[Desktop Entry]\nType=Application\nName="+strings.NewReplacer("\n", " ", "\r", " ").Replace(label)+"\nExec="+desktopExec(program, args)+"\n"+icon+"Terminal=false\nCategories=Utility;\n"), 0644)
	case "darwin":
		program, args := uninstallEntry(r)
		script := "#!/bin/sh\nexec " + shQuote(program)
		for _, a := range args {
			script += " " + shQuote(a)
		}
		e = write(r.UninstallLauncher, []byte(script+"\n"), 0755)
	case "windows":
		if e = os.MkdirAll(filepath.Dir(r.UninstallLauncher), 0755); e != nil {
			return e
		}
		program, args := uninstallEntry(r)
		quiet, quietArgs := uninstallEntry(r, "--uninstall")
		e = powershell("$s=(New-Object -ComObject WScript.Shell).CreateShortcut(" + ps(r.UninstallLauncher) + ");$s.TargetPath=" + ps(program) + ";$s.Arguments=" + ps(winArgs(args)) + ";$s.WorkingDirectory=" + ps(dir) + ";$s.IconLocation=" + ps(r.Uninstaller+",0") + ";$s.Description=" + ps(label) + ";$s.Save()")
		if e == nil {
			key := uninstallKey(s)
			values := [][2]string{{"DisplayName", title(s)}, {"DisplayVersion", s.Version}, {"Publisher", s.Project}, {"DisplayIcon", r.Binary}, {"InstallLocation", dir}, {"UninstallString", strings.TrimSpace(winquote(program) + " " + winArgs(args))}, {"QuietUninstallString", winquote(quiet) + " " + winArgs(quietArgs)}}
			for _, v := range values {
				if e = run("reg.exe", "add", key, "/v", v[0], "/t", "REG_SZ", "/d", v[1], "/f"); e != nil {
					break
				}
			}
			if e == nil {
				for _, v := range []string{"NoModify", "NoRepair"} {
					if e = run("reg.exe", "add", key, "/v", v, "/t", "REG_DWORD", "/d", "1", "/f"); e != nil {
						break
					}
				}
			}
			if e == nil {
				r.UninstallKey = key
			}
		}
	}
	if e != nil {
		return e
	}
	registerTray(&r)
	return save(r, dir)
}

// unregisterUninstaller removes what RegisterUninstaller created (paths were validated by Uninstall).
func unregisterUninstaller(r Record) error {
	unregisterTray(r)
	if r.UninstallKey != "" && runtime.GOOS == "windows" {
		if e := run("reg.exe", "delete", r.UninstallKey, "/f"); e != nil {
			return e
		}
	}
	if r.UninstallLauncher != "" {
		if e := os.Remove(r.UninstallLauncher); e != nil && !os.IsNotExist(e) {
			return e
		}
	}
	return nil
}

func save(r Record, dir string) error {
	b, e := jsonIndent(r)
	if e != nil {
		return e
	}
	return write(filepath.Join(dir, "kxf-install.json"), b, 0644)
}

func samePath(a, b string) bool {
	x, e1 := filepath.Abs(a)
	y, e2 := filepath.Abs(b)
	return e1 == nil && e2 == nil && strings.EqualFold(filepath.Clean(x), filepath.Clean(y))
}

// RunningFromInstallation reports whether self is the uninstaller kept inside the installation,
// which Windows cannot delete while it runs.
func RunningFromInstallation(s Spec, self string) bool {
	r, e := Installed(s)
	return e == nil && r.Uninstaller != "" && samePath(self, r.Uninstaller)
}
