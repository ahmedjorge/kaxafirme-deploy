//go:build windows

package updaterkit

import (
	"io"
	"os"

	"golang.org/x/sys/windows"
)

// cliDelegate: services and system folders are updated by the KXF Updater service.
func cliDelegate(r Receipt) bool { return !userWritable(r) }

// journal: Windows services write their log file (LogPath).
func journal(Receipt, string, bool, io.Writer) (bool, error) { return false, nil }

// consoleOutput attaches the GUI program to the terminal that started it, so the kxf
// runtime prints there (the program is built without its own console window).
func consoleOutput() {
	const attachParent = ^uintptr(0) // ATTACH_PARENT_PROCESS
	if r, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("AttachConsole").Call(attachParent); r == 0 {
		return
	}
	if f, e := os.OpenFile("CONOUT$", os.O_WRONLY, 0); e == nil {
		os.Stdout, os.Stderr = f, f
	}
	if f, e := os.OpenFile("CONIN$", os.O_RDONLY, 0); e == nil {
		os.Stdin = f
	}
}
