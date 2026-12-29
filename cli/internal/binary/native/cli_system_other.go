//go:build !windows

package native

import (
	"os"
	"path/filepath"
	"syscall"
)

func privileged() bool { return os.Geteuid() == 0 }

// adminOnly reports whether only root can change path: every folder up to / (and the file, when it
// exists) belongs to root and is not writable by the group or by others.
func adminOnly(path string) bool {
	dir := filepath.Dir(path)
	for { // the part that already exists, with its links resolved
		if real, e := filepath.EvalSymlinks(dir); e == nil {
			dir = real
			break
		}
		if filepath.Dir(dir) == dir {
			return false
		}
		dir = filepath.Dir(dir)
	}
	safe := func(p string) bool {
		info, e := os.Lstat(p)
		if e != nil {
			return os.IsNotExist(e)
		}
		st, ok := info.Sys().(*syscall.Stat_t)
		return ok && st.Uid == 0 && (info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm()&0o022 == 0)
	}
	if !safe(path) {
		return false
	}
	for {
		if !safe(dir) {
			return false
		}
		if filepath.Dir(dir) == dir {
			return true
		}
		dir = filepath.Dir(dir)
	}
}

func addToPath(string, bool) error { return nil }
