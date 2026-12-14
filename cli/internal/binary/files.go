package binary

import (
	"fmt"
	"os"
	"path/filepath"
)

// Generated artifacts must remain inside the project's dist tree, including when it
// already exists. Refuse symlinked output directories before creating or deleting files.
func outputDir(path string) error {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return os.MkdirAll(path, 0755)
	}
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf(tr("output directory must be a real directory: %s"), path)
	}
	return nil
}
func installOutput(dir, version string) error {
	if e := outputDir(filepath.Join(dir, "dist")); e != nil {
		return e
	}
	return outputDir(filepath.Join(dir, "dist", version))
}
