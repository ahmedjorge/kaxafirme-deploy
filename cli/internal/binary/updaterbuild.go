package binary

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"image/png"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"kaxafirme/kxf/internal/binary/native"
	"kaxafirme/kxf/internal/sign"
)

//go:embed updaterkit/*.go updaterkit/ui/*
var updaterSources embed.FS

//go:embed assets/kxf-icon.png
var kxfIcon []byte

// updaterVersion is the version of the KXF Updater program (Windows file version, About).
const updaterVersion = "1.3.0"

// updaterSource returns the kxf-updater program: the updaterkit package as package main.
func updaterSource() (map[string][]byte, error) {
	files := map[string][]byte{
		"go.mod":  []byte("module kxf-updater\n\ngo 1.26.2\n\nrequire (\n\tgolang.org/x/sys v0.51.0\n\tgithub.com/jchv/go-webview2 v0.0.0-20260205173254-56598839c808\n\tgithub.com/jchv/go-winloader v0.0.0-20250406163304-c1995be93bd1\n\tfyne.io/systray v1.12.2\n\tgithub.com/godbus/dbus/v5 v5.2.2\n)\n"),
		"main.go": []byte("package main\n\nimport \"os\"\n\nfunc main() { os.Exit(Main(os.Args[1:])) }\n"),
	}
	assets, err := fs.Glob(updaterSources, "updaterkit/ui/*")
	if err != nil {
		return nil, err
	}
	for _, n := range assets {
		b, err := updaterSources.ReadFile(n)
		if err != nil {
			return nil, err
		}
		files["ui/"+path.Base(n)] = b
	}
	names, err := fs.Glob(updaterSources, "updaterkit/*.go")
	if err != nil {
		return nil, err
	}
	for _, n := range names {
		if strings.HasSuffix(n, "_test.go") {
			continue
		}
		b, err := updaterSources.ReadFile(n)
		if err != nil {
			return nil, err
		}
		files["kit_"+path.Base(n)] = []byte(strings.Replace(string(b), "package updaterkit", "package main", 1))
	}
	return files, nil
}

// updaterBinary builds and signs the KXF updater for a platform; installers embed it.
func updaterBinary(p Platform, c Config, env func(string) string, out, stderr io.Writer) ([]byte, error) {
	dir, err := os.MkdirTemp("", "kxf-updater-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	files, err := updaterSource()
	if err != nil {
		return nil, err
	}
	for n, b := range files {
		if err = os.MkdirAll(filepath.Dir(filepath.Join(dir, n)), 0o700); err != nil {
			return nil, err
		}
		if err = os.WriteFile(filepath.Join(dir, n), b, 0o600); err != nil {
			return nil, err
		}
	}
	name := "kxf-updater"
	// The build of the generating kxf: installers never replace a newer KXF program with it.
	if !plainVersion(self.Version) {
		return nil, errors.New(tr("invalid kxf version"))
	}
	if _, ok := native.CompareCLI(self, self); !ok {
		fmt.Fprintf(stderr, tr("this kxf has no version (%s): the installer replaces nothing already on the computer\n"), self.Version)
	}
	flags := "-s -w -X main.Version=" + updaterVersion + " -X main.Stamp=" + self.Stamp()
	if p.OS == "windows" {
		name += ".exe"
		flags += " -H=windowsgui" // service and login agent: never a console window
	}
	bin := filepath.Join(dir, name)
	logo, err := png.Decode(bytes.NewReader(kxfIcon))
	if err != nil {
		return nil, err
	}
	brand := branding{Title: "KXF Updater", Product: "KaxaFirme", Version: updaterVersion, Icon: logo, GUI: true}
	if err = withResources(dir, brand, p, io.Discard, func() error {
		return command(dir, []string{"GOOS=" + p.OS, "GOARCH=" + p.Arch, "CGO_ENABLED=0", "GOWORK=off"}, out, stderr, "go", "build", "-mod=mod", "-trimpath", "-ldflags", flags, "-o", bin, ".")
	}); err != nil {
		return nil, err
	}
	if err = sign.Artifact(bin, c.Bin.Product, p.OS, env, out, stderr); err != nil {
		return nil, err
	}
	return os.ReadFile(bin)
}
