// Package home finds the KaxaFirme (KXF) checkout that the local installation runs from.
package home

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Markers that identify a promote project: its promote.yml, or the legacy promote tooling checked out at bin/
// (`promote init` creates promote.yml in a new project, so a bin/promote alone is still accepted). A project that
// dropped the bin/ submodule is recognised by its promote.yml, so it never falls back to another checkout.
var markers = []string{"kaxf.yml", "kaxf.yaml", "kxf.yml", "kxf.yaml", "promote.yml", filepath.Join("bin", "promote")}

// IsHome reports whether dir is a promote project (a directory that holds promote.yml or bin/promote).
func IsHome(dir string) bool {
	for _, m := range markers {
		if _, err := os.Stat(filepath.Join(dir, m)); err == nil {
			return true
		}
	}
	return false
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
			return "", errors.New("KXF_HOME=" + dir + " is not a promote project (promote.yml or bin/promote expected)")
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
		return errors.New(abs + " is not a promote project (promote.yml or bin/promote expected)")
	}
	file := ConfigFile()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, []byte(abs+"\n"), 0o644)
}

// isCheckout reports whether dir is the KaxaFirme repository itself (it holds the kxf sources).
func isCheckout(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, "cli", "cmd", "kxf", "main.go"))
	return err == nil
}

// FindCheckout resolves the KaxaFirme repository that builds kxf, even when run inside another
// project: KXF_HOME, the working directory and its parents, then the remembered checkout.
func FindCheckout(getenv func(string) string, cwd string) (string, error) {
	var candidates []string
	if dir := strings.TrimSpace(getenv("KXF_HOME")); dir != "" {
		candidates = append(candidates, dir)
	}
	for dir := cwd; ; dir = filepath.Dir(dir) {
		candidates = append(candidates, dir)
		if filepath.Dir(dir) == dir {
			break
		}
	}
	if data, err := os.ReadFile(ConfigFile()); err == nil {
		candidates = append(candidates, strings.TrimSpace(string(data)))
	}
	for _, dir := range candidates {
		if dir != "" && isCheckout(dir) {
			return dir, nil
		}
	}
	return "", errors.New("KaxaFirme checkout (with cli/cmd/kxf) not found: run inside it, set KXF_HOME, or use `kxf home set <dir>`")
}
