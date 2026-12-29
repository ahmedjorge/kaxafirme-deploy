//go:build windows

package updaterkit

import (
	"syscall"
	"unsafe"
)

// deleteAtRestart asks Windows to delete path at the next restart. It needs administrator
// rights; without them the file, already out of the installation, stays.
func deleteAtRestart(path string) {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return
	}
	const delayUntilReboot = 0x4
	_, _, _ = syscall.NewLazyDLL("kernel32.dll").NewProc("MoveFileExW").Call(uintptr(unsafe.Pointer(p)), 0, delayUntilReboot)
}
