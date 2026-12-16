//go:build !windows

package binary

import (
	"os"
	"syscall"
)

func processAlive(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || err == syscall.EPERM
}

func terminate(p *os.Process) error { return p.Signal(syscall.SIGTERM) }
