// Package home finds the KaxaFirme (KXF) checkout that the local installation runs from.
package home

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Marker that identifies a KXF project: the promote tooling checked out at bin/. promote.yml is not required,
// because `promote init` is what creates it in a new project.
var marker = filepath.Join("bin", "promote")

// IsHome reports whether dir is a KXF project (a directory that holds bin/promote).
func IsHome(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, marker))
	return err == nil
}

// ConfigFile is where `kxf home set` (and the installer) remember the checkout.
func ConfigFile() string {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		if h, err := os.UserHomeDir(); err == nil {
			base = filepath.Join(h, ".config")
		}
	}
	return filepath.Join(base, "kxf", "home")
}

// Find resolves the checkout: KXF_HOME, then the working directory and its parents, then the remembered one.
func Find(getenv func(string) string, cwd string) (string, error) {
	if dir := strings.TrimSpace(getenv("KXF_HOME")); dir != "" {
		if !IsHome(dir) {
			return "", errors.New("KXF_HOME=" + dir + " is not a KaxaFirme checkout (bin/promote expected)")
		}
		return dir, nil
	}
	for dir := cwd; ; dir = filepath.Dir(dir) {
		if IsHome(dir) {
			return dir, nil
		}
		if filepath.Dir(dir) == dir {
			break
		}
	}
	if data, err := os.ReadFile(ConfigFile()); err == nil {
		if dir := strings.TrimSpace(string(data)); IsHome(dir) {
			return dir, nil
		}
	}
	return "", errors.New("no KaxaFirme checkout found: run inside it, set KXF_HOME, or use `kxf home set <dir>`")
}

// Remember stores dir as the default checkout.
func Remember(dir string) error {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if !IsHome(abs) {
		return errors.New(abs + " is not a KaxaFirme checkout (bin/promote expected)")
	}
	file := ConfigFile()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, []byte(abs+"\n"), 0o644)
}
