//go:build !windows && !linux

package updaterkit

// runTray: no tray icon on this system (macOS needs cgo); the work runs alone.
func runTray(_ *Updater, work func()) { work() }
