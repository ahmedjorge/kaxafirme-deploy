package native

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// The KXF Launcher (kxf-launcher) is the single entry point of the installations: shortcuts,
// services, login entries and uninstall entries start it with the receipt and the binary,
// and it applies a pending update before starting the binary (see updaterkit/launcher.go).
// It is a copy of the KXF Updater program, shared by the user's installations.

func launcherPath() (string, error) {
	if runtime.GOOS == "windows" {
		local := os.Getenv("LOCALAPPDATA")
		if local == "" {
			return "", os.ErrNotExist
		}
		return filepath.Join(local, "Programs", "KXF", "kxf-launcher.exe"), nil
	}
	p, e := updaterPath()
	if e != nil {
		return "", e
	}
	return filepath.Join(filepath.Dir(p), "kxf-launcher"), nil
}

// placeProgram writes program at path unless it is already there. A running copy (Windows
// refuses to overwrite it) is renamed aside first.
func placeProgram(path string, program []byte) error {
	if b, e := os.ReadFile(path); e == nil && bytes.Equal(b, program) {
		return nil
	}
	old := path + ".old"
	_ = os.Remove(old)
	_ = os.Rename(path, old)
	if e := write(path, program, 0755); e != nil {
		_ = os.Rename(old, path)
		return e
	}
	_ = os.Remove(old)
	return nil
}

// installLauncher installs the shared KXF Launcher and records it as the entry point.
// Without a launcher program (older installers) the entries start the binary directly.
func installLauncher(r *Record) error {
	if len(r.Spec.LauncherProgram) == 0 {
		return nil
	}
	p, e := launcherPath()
	if e != nil {
		return e
	}
	// Shared by the installations: a newer one is never replaced by an older installer.
	if !replaces(r.Spec.LauncherProgram, p) {
		keep(p, r.Spec.LauncherProgram)
	} else if e = placeProgram(p, r.Spec.LauncherProgram); e != nil {
		return e
	}
	r.Entry = p
	return nil
}

func receiptFile(s Spec) string {
	dir, e := root(s)
	if e != nil {
		return ""
	}
	return filepath.Join(dir, "kxf-install.json")
}

// entry returns the program and arguments that start the installation (with args): the KXF
// Launcher when installed, otherwise the binary.
func entry(r Record, args ...string) (string, []string) { return roleEntry(r, "app", args...) }

// roleEntry is entry for a role (app, service, tray): each role has its own control socket.
func roleEntry(r Record, role string, args ...string) (string, []string) {
	f := receiptFile(r.Spec)
	if r.Entry == "" || f == "" {
		return r.Binary, args
	}
	return r.Entry, append([]string{"launch", "--role", role, f, r.Binary}, args...)
}

// uninstallEntry returns the program and arguments that remove the installation.
func uninstallEntry(r Record, args ...string) (string, []string) {
	f := receiptFile(r.Spec)
	if r.Entry == "" || f == "" {
		return r.Uninstaller, args
	}
	return r.Entry, append([]string{"uninstall", f}, args...)
}

// desktopExec is the Exec= value of a freedesktop entry.
func desktopExec(program string, args []string) string {
	parts := []string{desktopQuote(program)}
	for _, a := range args {
		parts = append(parts, desktopQuote(a))
	}
	return strings.ReplaceAll(strings.Join(parts, " "), "%", "%%")
}

func winArgs(args []string) string {
	q := make([]string, len(args))
	for i, a := range args {
		q[i] = winquote(a)
	}
	return strings.Join(q, " ")
}

func shQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
