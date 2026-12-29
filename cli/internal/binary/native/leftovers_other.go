//go:build !windows

package native

// deleteAtRestart: elsewhere a running program can be deleted, nothing is left for later.
func deleteAtRestart(string) {}
