package binary

import (
	"fmt"
	"os"
	"path/filepath"
)

// A project lock prevents another invocation from cleaning artifacts while builds run.
// Builds within the invocation still run concurrently, up to --jobs.
func lock(dir string) (func(), error) {
	dist := filepath.Join(dir, "dist")
	if e := outputDir(dist); e != nil {
		return nil, e
	}
	path := filepath.Join(dist, ".kxf-lock")
	if e := os.Mkdir(path, 0700); e != nil {
		return nil, fmt.Errorf(tr("another bin command may be running; inspect %s before removing a stale lock: %w"), path, e)
	}
	_ = os.WriteFile(filepath.Join(path, "pid"), []byte(fmt.Sprint(os.Getpid())), 0600)
	return func() { _ = os.RemoveAll(path) }, nil
}
