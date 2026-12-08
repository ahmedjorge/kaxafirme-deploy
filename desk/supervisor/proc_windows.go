//go:build windows

package main

import (
	"os"
	"os/exec"
	"syscall"
)

// prepare: sem janela de consola.
func prepare(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000 /* CREATE_NO_WINDOW */, HideWindow: true}
}

// terminate: o Windows não tem SIGTERM para processos sem consola; os serviços com paragem própria usam "stop".
func terminate(p *os.Process) { p.Kill() }
