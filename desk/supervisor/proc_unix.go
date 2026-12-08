//go:build !windows

package main

import (
	"os"
	"os/exec"
	"syscall"
)

// prepare: cada processo no seu grupo, para o Ctrl-C do terminal não o matar antes da paragem ordenada.
func prepare(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

func terminate(p *os.Process) { p.Signal(syscall.SIGTERM) }
