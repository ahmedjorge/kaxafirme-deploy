//go:build !windows

package native

import (
	"os/exec"
	"syscall"
)

func hide(*exec.Cmd) {}

func detach(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }
