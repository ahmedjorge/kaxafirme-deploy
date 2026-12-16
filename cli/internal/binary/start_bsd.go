//go:build !linux && !windows

package binary

// adoptOrphans: no child subreaper on this system.
func adoptOrphans() {}
