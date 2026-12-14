//go:build !windows

package updaterkit

import (
	"os"
	"os/exec"
	"syscall"
)

func detachProcess(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }

func trayLanguage() string { return os.Getenv("LANG") }
