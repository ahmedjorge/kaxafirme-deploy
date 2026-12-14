// Package project locates the unified project manifest, retaining legacy promote support.
package project

import (
	"fmt"
	"os"
	"path/filepath"
)

var Names = []string{"kaxf.yml", "kaxf.yaml", "kxf.yml", "kxf.yaml"}

func File(dir string) (string, error) {
	var found string
	for _, name := range Names {
		p := filepath.Join(dir, name)
		if _, err := os.Stat(p); err == nil {
			if found != "" {
				return "", fmt.Errorf("Existem vários manifestos / multiple project manifests; mantenha apenas um / keep only one: %s, %s", found, p)
			}
			found = p
		} else if !os.IsNotExist(err) {
			return "", err
		}
	}
	if found != "" {
		return found, nil
	}
	legacy := filepath.Join(dir, "promote.yml")
	if _, err := os.Stat(legacy); err == nil {
		return legacy, nil
	} else if !os.IsNotExist(err) {
		return "", err
	}
	return filepath.Join(dir, "kaxf.yml"), nil
}
