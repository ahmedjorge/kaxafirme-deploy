package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// splash é a janela Electron mínima (desktop --splash) que mostra o progresso do arranque.
// Comunica por ficheiros (como o launcher do Wharnex): o launcher escreve o estado,
// o splash escreve o marcador "ready" quando a janela já é visível.
// Todos os métodos aceitam receptor nil (splash indisponível não bloqueia o arranque).
type splash struct {
	cmd    *exec.Cmd
	status string
	ready  string
}

func openSplash(p Paths) *splash {
	if _, err := os.Stat(p.Desktop); err != nil {
		return nil
	}
	s := &splash{status: filepath.Join(p.Run, "splash-status"), ready: filepath.Join(p.Run, "splash-status.ready")}
	os.Remove(s.ready)
	os.Remove(s.status + ".failed")
	s.update("A iniciar o KaxaFirme…")
	c := exec.Command(p.Desktop, append(desktopArgs(p), "--splash")...)
	c.Env = append(desktopEnv(p), "KAXAFIRME_SPLASH_STATUS_FILE="+s.status, "KAXAFIRME_SPLASH_READY_FILE="+s.ready)
	detachedGUI(c)
	if err := c.Start(); err != nil {
		return nil
	}
	s.cmd = c
	// Barreira: só avançamos quando a janela está visível (máx. 8s; falha do splash não é fatal).
	waitFile(s.ready, 8*time.Second)
	return s
}

func (s *splash) update(msg string) {
	if s == nil {
		return
	}
	tmp := s.status + ".next"
	if os.WriteFile(tmp, []byte(msg+"\n"), 0o644) == nil {
		os.Rename(tmp, s.status)
	}
}

// fail mantém a janela aberta com a mensagem de erro até o utilizador a fechar.
func (s *splash) fail(msg string) {
	if s == nil {
		return
	}
	s.update(msg)
	os.WriteFile(s.status+".failed", nil, 0o644)
}

func (s *splash) close() {
	if s == nil {
		return
	}
	if _, err := os.Stat(s.status + ".failed"); err == nil {
		return // o utilizador fecha a janela de erro
	}
	if s.cmd != nil && s.cmd.Process != nil {
		s.cmd.Process.Kill()
		s.cmd.Wait()
	}
	for _, f := range []string{s.status, s.status + ".next", s.ready} {
		os.Remove(f)
	}
}

func waitFile(path string, d time.Duration) bool {
	end := time.Now().Add(d)
	for time.Now().Before(end) {
		if _, err := os.Stat(path); err == nil {
			return true
		}
		time.Sleep(100 * time.Millisecond)
	}
	return false
}
