//go:build !windows

package updaterkit

// deleteAtRestart: elsewhere a running program can be deleted, nothing is left for later.
func deleteAtRestart(string) {}
