package binary

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"kaxafirme/kxf/internal/sign"
)

//go:embed native/*.go
var nativeSources embed.FS

//go:embed installer/*.txt installer/wizard.html
var installerSources embed.FS

// installerSource returns the files of the installer program: the native runtime (as
// package main) and the setup wizard.
func installerSource() (map[string][]byte, error) {
	files := map[string][]byte{"go.mod": []byte("module kxf-installer\n\ngo 1.22\n")}
	native, e := fs.Glob(nativeSources, "native/*.go")
	if e != nil {
		return nil, e
	}
	for _, n := range native {
		if strings.HasSuffix(n, "_test.go") {
			continue
		}
		b, e := nativeSources.ReadFile(n)
		if e != nil {
			return nil, e
		}
		files["native_"+path.Base(n)] = []byte(strings.Replace(string(b), "package native", "package main", 1))
	}
	own, e := fs.Glob(installerSources, "installer/*")
	if e != nil {
		return nil, e
	}
	for _, n := range own {
		b, e := installerSources.ReadFile(n)
		if e != nil {
			return nil, e
		}
		files[strings.TrimSuffix(path.Base(n), ".txt")] = b
	}
	return files, nil
}

func installer(dir string, c Config, v string, j job, env func(string) string, out, stderr io.Writer) error {
	dist := filepath.Join(dir, "dist", v)
	tmp, e := os.MkdirTemp("", "kxf-installer-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(tmp)
	payload, e := os.ReadFile(filepath.Join(dist, artifact(c, j.Name, v, j.Platform)))
	if e != nil {
		return e
	}
	s := specification(c, v, j.Name)
	var host []byte
	if s.Mode != "application" || s.Flexible {
		host, e = serviceHost(j.Platform, c, env, out, stderr)
		if e != nil {
			return e
		}
	}
	brand, e := targetBranding(dir, c, j.Name, v)
	if e != nil {
		return e
	}
	brand.Title += " — Setup"
	iconPNG, iconICNS := []byte{}, []byte{}
	if brand.Icon != nil {
		if iconPNG, e = launcherIcon(brand); e != nil {
			return e
		}
		if iconICNS, e = icns(brand.Icon); e != nil {
			return e
		}
	}
	spec, e := json.Marshal(s)
	if e != nil {
		return e
	}
	files, e := installerSource()
	if e != nil {
		return e
	}
	if host == nil {
		host = []byte{}
	}
	for n, b := range map[string][]byte{"payload": payload, "service-host": host, "spec.json": spec, "icon.png": iconPNG, "icon.icns": iconICNS} {
		files[n] = b
	}
	for n, b := range files {
		if e = os.WriteFile(filepath.Join(tmp, n), b, 0600); e != nil {
			return e
		}
	}
	name := installerName(c, j.Name, v, j.Platform)
	path := filepath.Join(tmp, name)
	// The installer is a GUI program on Windows (no console window); it attaches to the
	// parent console only when started from a terminal.
	flags := "-s -w"
	if j.Platform.OS == "windows" {
		flags += " -H=windowsgui"
	}
	if e = withResources(tmp, brand, j.Platform, io.Discard, func() error {
		return command(tmp, []string{"GOOS=" + j.Platform.OS, "GOARCH=" + j.Platform.Arch, "CGO_ENABLED=0", "GOWORK=off", "GOFLAGS=-mod=mod"}, out, stderr, "go", "build", "-trimpath", "-ldflags", flags, "-o", path, ".")
	}); e != nil {
		return e
	}
	if e = sign.Artifact(path, c.Bin.Product, j.Platform.OS, env, out, stderr); e != nil {
		return e
	}
	for _, suffix := range []string{"", ".sig"} {
		data, e := os.ReadFile(path + suffix)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return e
		}
		if e = os.WriteFile(filepath.Join(dist, name)+suffix, data, 0755); e != nil {
			return e
		}
	}
	sum, e := digest(filepath.Join(dist, name))
	if e != nil {
		return e
	}
	data, e := json.MarshalIndent(receipt{c.Project, j.Name, v, j.Platform.String(), sum}, "", "  ")
	if e != nil {
		return e
	}
	if e = os.WriteFile(filepath.Join(dist, name)+".kxf.json", data, 0644); e != nil {
		return e
	}
	fmt.Fprintln(out, filepath.Join(dist, name))
	return nil
}

func installerName(c Config, n, v string, p Platform) string {
	name := c.Project + "-" + n + "-" + v + "-" + p.String() + "-installer"
	if p.OS == "windows" {
		name += ".exe"
	}
	return name
}
