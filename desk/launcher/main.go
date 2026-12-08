// Launcher do KaxaFirme Desk (Windows: main.exe · Linux: kaxafirme-desk).
//
//	launcher             splash → serviços → Electron desktop
//	--services           corre os serviços em primeiro plano (tarefa agendada / unidade systemd)
//	--restart            reinicia os serviços (usado pelo desktop depois do setup inicial)
//	--update             aplica a atualização de binários disponível (elevado quando necessário)
//	--stop               pára os serviços
//	--no-desktop         como o launcher, mas não abre o desktop
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// version é injetada no build (-X main.version=…).
var version = "dev"

const startTimeout = 240 * time.Second

func desktopEnv(p Paths) []string {
	return append(os.Environ(), "KAXAFIRME_ROOT="+p.Root, "KAXAFIRME_STATE="+p.State, "KAXAFIRME_LAUNCHER="+exePath())
}

func logf(format string, a ...any) { log.Printf(format, a...) }

func exePath() string {
	exe, _ := os.Executable()
	return exe
}

func main() {
	services := flag.Bool("services", false, "executa os serviços em primeiro plano")
	restart := flag.Bool("restart", false, "reinicia os serviços")
	update := flag.Bool("update", false, "aplica a atualização disponível (requer permissão de escrita)")
	stop := flag.Bool("stop", false, "pára os serviços")
	noDesktop := flag.Bool("no-desktop", false, "não abre o desktop")
	showVersion := flag.Bool("version", false, "mostra a versão")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return
	}

	p := resolvePaths()
	if err := p.ensure(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if lf, err := os.OpenFile(p.LauncherLog, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o664); err == nil {
		defer lf.Close()
		log.SetOutput(lf)
	}

	switch {
	case *services:
		os.Exit(runServices(p))
	case *update:
		exitOn(runUpdate(p))
	case *stop:
		exitOn(stopServices(p))
	case *restart:
		exitOn(restartServices(p))
	}
	os.Exit(launch(p, !*noDesktop))
}

func exitOn(err error) {
	if err != nil {
		log.Print(err)
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(0)
}

func restartServices(p Paths) error {
	if err := stopServices(p); err != nil {
		return err
	}
	exited, err := startServices(p)
	if err != nil {
		return err
	}
	return waitHealthy(p, exited, startTimeout, func(string) {})
}

// launch: splash → valida instalação → serviços → desktop.
func launch(p Paths, withDesktop bool) int {
	sp := openSplash(p)
	fail := func(msg string, err error) int {
		log.Printf("%s: %v", msg, err)
		sp.fail(fmt.Sprintf("%s\n%v", msg, err))
		return 1
	}

	sp.update("A verificar a instalação…")
	for _, f := range []string{p.Supervisor, p.SupervisorCfg} {
		if _, err := os.Stat(f); err != nil {
			return fail("Instalação incompleta.", fmt.Errorf("em falta: %s", f))
		}
	}

	// Depois de atualizar, o launcher reinicia-se com os ficheiros novos: o arranque (dependências, serviços,
	// Desktop) corre com a lógica da versão instalada e não com a que estava em memória. O marcador evita ciclos.
	if updateBeforeStart(p, sp) && os.Getenv("KAXAFIRME_UPDATED") == "" {
		sp.close()
		reexecSelf("KAXAFIRME_UPDATED")
	}

	if healthy() {
		log.Print("serviços já em execução")
	} else {
		sp.update("A iniciar os serviços…")
		exited, err := startServices(p)
		if err != nil {
			return fail("Não foi possível iniciar os serviços.", err)
		}
		if err := waitHealthy(p, exited, startTimeout, sp.update); err != nil {
			return fail("Os serviços não ficaram disponíveis.", err)
		}
	}

	if !withDesktop {
		sp.close()
		return 0
	}
	sp.update("A abrir o KaxaFirme…")
	readyFile := filepath.Join(p.Run, "desktop.ready")
	os.Remove(readyFile)
	c := exec.Command(p.Desktop, desktopArgs(p)...)
	c.Env = append(desktopEnv(p), "KAXAFIRME_DESKTOP_READY_FILE="+readyFile, "KAXAFIRME_URL="+gatewayURL())
	detachedGUI(c)
	if err := c.Start(); err != nil {
		return fail("Não foi possível abrir o desktop.", err)
	}
	go c.Wait()
	// O splash fecha quando a janela do desktop já está visível (ou após 30s).
	waitFile(readyFile, 30*time.Second)
	sp.close()
	return 0
}
