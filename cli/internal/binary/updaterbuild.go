package binary

import (
	"embed"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"kaxafirme/kxf/internal/sign"
)

//go:embed updaterkit/*.go
var updaterSources embed.FS

// updaterSource returns the kxf-updater program: the updaterkit package as package main.
func updaterSource() (map[string][]byte, error) {
	files := map[string][]byte{
		"go.mod":  []byte("module kxf-updater\n\ngo 1.26.2\n\nrequire golang.org/x/sys v0.51.0\n"),
		"main.go": []byte("package main\n\nimport \"os\"\n\nfunc main() { os.Exit(Main(os.Args[1:])) }\n"),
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
		if err = os.WriteFile(filepath.Join(dir, n), b, 0o600); err != nil {
			return nil, err
		}
	}
	name := "kxf-updater"
	flags := "-s -w"
	if p.OS == "windows" {
		name += ".exe"
		flags += " -H=windowsgui" // service and login agent: never a console window
	}
	bin := filepath.Join(dir, name)
	if err = command(dir, []string{"GOOS=" + p.OS, "GOARCH=" + p.Arch, "CGO_ENABLED=0", "GOWORK=off"}, out, stderr, "go", "build", "-mod=mod", "-trimpath", "-ldflags", flags, "-o", bin, "."); err != nil {
		return nil, err
	}
	if err = sign.Artifact(bin, c.Bin.Product, p.OS, env, out, stderr); err != nil {
		return nil, err
	}
	return os.ReadFile(bin)
}
