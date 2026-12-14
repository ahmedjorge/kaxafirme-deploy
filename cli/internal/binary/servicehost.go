package binary

import (
	_ "embed"
	"io"
	"os"
	"path/filepath"

	"kaxafirme/kxf/internal/sign"
)

//go:embed templates/service.go.txt
var serviceSource string

// serviceHost builds the Windows service host of a target, with the target's logo and names.
func serviceHost(p Platform, c Config, b branding, env func(string) string, out, stderr io.Writer) ([]byte, error) {
	if p.OS != "windows" {
		return nil, nil
	}
	dir, e := os.MkdirTemp("", "kxf-service-")
	if e != nil {
		return nil, e
	}
	defer os.RemoveAll(dir)
	files := map[string]string{"go.mod": "module kxf-service\n\ngo 1.26.2\n\nrequire golang.org/x/sys v0.51.0\n", "main.go": serviceSource}
	for n, s := range files {
		if e = os.WriteFile(filepath.Join(dir, n), []byte(s), 0600); e != nil {
			return nil, e
		}
	}
	path := filepath.Join(dir, "kxf-service.exe")
	b.Title += " Service"
	if e = withResources(dir, b, p, io.Discard, func() error {
		return command(dir, []string{"GOOS=windows", "GOARCH=" + p.Arch, "CGO_ENABLED=0", "GOWORK=off"}, out, stderr, "go", "build", "-mod=mod", "-trimpath", "-o", path, ".")
	}); e != nil {
		return nil, e
	}
	if e = sign.Artifact(path, c.Bin.Product, "windows", env, out, stderr); e != nil {
		return nil, e
	}
	return os.ReadFile(path)
}
