package binary

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"kaxafirme/kxf/internal/binary/native"
)

func specification(c Config, v, n string) native.Spec {
	t := c.Bin.Targets[n]
	return native.Spec{Project: c.Project, Target: n, Version: v, Mode: t.Installer.Mode, Flexible: t.Installer.Flexible, ServiceArgs: t.Installer.ServiceArgs, TrayArgs: t.Installer.TrayArgs, Title: t.Title}
}
func install(dir string, c Config, v string, j job, o options, env func(string) string, out, stderr io.Writer) error {
	s := specification(c, v, j.Name)
	path := filepath.Join(releases(c), v, artifact(c, j.Name, v, j.Platform))
	var e error
	mode := s.Mode
	if o.mode != "" {
		mode = o.mode
	}
	brand, e := targetBranding(dir, c, j.Name, v)
	if e != nil {
		return e
	}
	if mode != "application" {
		s.ServiceHost, e = serviceHost(j.Platform, c, brand, env, out, stderr)
		if e != nil {
			return e
		}
	}
	if brand.Icon != nil {
		if s.Icon, e = launcherIcon(brand); e != nil {
			return e
		}
		if s.ICNS, e = icns(brand.Icon); e != nil {
			return e
		}
	}
	payload, e := os.ReadFile(path)
	if e != nil {
		return e
	}
	if e = native.Install(s, payload, o.reinstall, o.mode); e != nil {
		return e
	}
	if e = native.RunSetup(s, payload); e != nil {
		return e
	}
	fmt.Fprintf(out, tr("installed: %s/%s %s\n"), c.Project, j.Name, v)
	return nil
}

// startInstalled opens the application just installed and does not wait for it. A service was
// already started by its installation.
func startInstalled(s native.Spec, args []string, out io.Writer) error {
	r, e := native.Installed(s)
	if e != nil {
		return e
	}
	if r.Spec.Mode == "service" {
		fmt.Fprintf(out, tr("%s runs as a service, already started")+"\n", s.Target)
		return nil
	}
	fmt.Fprintf(out, tr("starting %s")+"\n", r.Binary)
	return native.Launch(r, args...)
}
func uninstall(c Config, n string, purge bool, out io.Writer) error {
	s := specification(c, "", n)
	if e := native.Remove(s, purge); e != nil {
		return e
	}
	fmt.Fprintf(out, tr("uninstalled: %s/%s\n"), c.Project, n)
	if purge {
		fmt.Fprintln(out, tr("data and configuration removed"))
	} else {
		fmt.Fprintln(out, tr("data and configuration kept (--purge removes them)"))
	}
	return nil
}
