//go:build !windows

package main

import (
	"errors"
	"log"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

func hidden(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

// hiddenChild: o supervisor corre no seu próprio grupo para o killTree o apanhar por inteiro.
func hiddenChild(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

func detachedGUI(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }

func killTree(pid int) error {
	if err := syscall.Kill(-pid, syscall.SIGKILL); err == nil {
		return nil
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return p.Kill()
}

func processAlive(pid int) bool { return syscall.Kill(pid, 0) == nil }

// runElevated: fora do Windows pede privilégios por polkit (pkexec) quando existe.
func runElevated(exe, args string) error {
	if _, err := exec.LookPath("pkexec"); err != nil {
		return errors.New("sem permissão de escrita e sem pkexec: execute `sudo " + exe + " --update`")
	}
	return exec.Command("pkexec", exe, args).Run()
}

// systemUnit devolve o nome da unidade systemd quando a instalação é de sistema (config/install-mode = system).
func systemUnit(p Paths) string {
	if readOneLine(p.Root+"/config/install-mode") == "system" {
		return "kaxafirme-desk.service"
	}
	return ""
}

func platformStop(p Paths) {
	if u := systemUnit(p); u != "" {
		exec.Command("systemctl", "stop", u).Run()
	}
}

// platformStart arranca os serviços pelo gestor do sistema, se for o caso; ok=false → usar o arranque direto.
func platformStart(p Paths) (<-chan error, bool) {
	u := systemUnit(p)
	if u == "" {
		return nil, false
	}
	done := make(chan error, 1)
	go func() {
		out, err := exec.Command("systemctl", "start", u).CombinedOutput()
		if err != nil {
			done <- errors.New(strings.TrimSpace(string(out)))
			return
		}
		// O supervisor continua vivo: o canal só fecha quando o arranque pelo systemd falha.
	}()
	return done, true
}

// desktopArgs: sem chrome-sandbox setuid o Electron recusa arrancar; nesse caso usa --no-sandbox.
func desktopArgs(p Paths) []string {
	sb := p.Root + "/desktop/chrome-sandbox"
	if st, err := os.Stat(sb); err == nil {
		if sys, ok := st.Sys().(*syscall.Stat_t); ok && st.Mode()&os.ModeSetuid != 0 && sys.Uid == 0 {
			return nil
		}
	}
	return []string{"--no-sandbox"}
}

// restrictFile: modo 0600 já aplicado na criação; nada a fazer em Unix.
func restrictFile(string) {}

// reexecSelf substitui este processo pelo launcher (já atualizado em disco), com o marcador definido.
func reexecSelf(marker string) {
	if err := syscall.Exec(exePath(), os.Args, append(os.Environ(), marker+"=1")); err != nil {
		log.Printf("não foi possível reiniciar o launcher atualizado (a continuar com este): %v", err)
	}
}
