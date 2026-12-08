package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Paths agrupa todos os caminhos usados pelo launcher.
//
//	Root   – pasta de instalação (launcher, bin/, backend/, web/, config/, desktop/, deps/); só leitura para utilizadores.
//	State  – estado partilhado gravável pelo utilizador do desktop: setup.env, logs/, run/.
//	         Windows: %ProgramData%\KaxaFirme · Linux sistema: /var/lib/kaxafirme-desk · Linux utilizador: ~/.local/share/kaxafirme-desk
//	Data   – dados dos serviços (PostgreSQL, Redis, MinIO…): <State>/data; só o utilizador dos serviços acede.
//	Secrets – <State>/secrets.env, gerado no primeiro arranque dos serviços (0600 / ACL restrita).
type Paths struct {
	Root          string
	State         string
	Data          string
	Logs          string
	Run           string
	Config        string // <State>/config: ficheiros gerados em runtime (redis.conf)
	Supervisor    string
	SupervisorCfg string
	Secrets       string
	SetupEnv      string
	PidFile       string
	StopFile      string
	ServicesLog   string
	LauncherLog   string
	Desktop       string
}

const (
	isWindows = runtime.GOOS == "windows"
	// Gateway local: único ponto de entrada (frontend + /api + /connection).
	gatewayPort = "3100"
)

// launcherName é o executável de entrada instalado na raiz.
func launcherName() string {
	if isWindows {
		return "main.exe"
	}
	return "kaxafirme-desk"
}

func desktopName() string {
	if isWindows {
		return "KaxaFirme.exe"
	}
	return "kaxafirme-desktop"
}

func supervisorName() string {
	if isWindows {
		return "kaxafirme-supervisor.exe"
	}
	return "kaxafirme-supervisor"
}

// readOneLine devolve a primeira linha não vazia do ficheiro ("" se não existir).
func readOneLine(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(strings.SplitN(strings.TrimSpace(string(b)), "\n", 2)[0])
}

func defaultState(root string) string {
	if v := readOneLine(filepath.Join(root, "config", "state-dir")); v != "" {
		return v // instalação de sistema: fixada pelo instalador
	}
	if isWindows {
		if pd := os.Getenv("ProgramData"); pd != "" {
			return filepath.Join(pd, "KaxaFirme")
		}
		return filepath.Join(root, "state")
	}
	if x := os.Getenv("XDG_DATA_HOME"); x != "" {
		return filepath.Join(x, "kaxafirme-desk")
	}
	if h, err := os.UserHomeDir(); err == nil {
		return filepath.Join(h, ".local", "share", "kaxafirme-desk")
	}
	return filepath.Join(root, "state")
}

func resolvePaths() Paths {
	root := os.Getenv("KAXAFIRME_ROOT")
	if root == "" {
		if exe, err := os.Executable(); err == nil {
			if r, err := filepath.EvalSymlinks(exe); err == nil {
				exe = r
			}
			root = filepath.Dir(exe)
		} else {
			root, _ = os.Getwd()
		}
	}
	state := os.Getenv("KAXAFIRME_STATE")
	if state == "" {
		state = defaultState(root)
	}
	desktop := os.Getenv("KAXAFIRME_DESKTOP")
	if desktop == "" {
		desktop = filepath.Join(root, "desktop", desktopName())
	}
	p := Paths{
		Root:          root,
		State:         state,
		Data:          filepath.Join(state, "data"),
		Logs:          filepath.Join(state, "logs"),
		Run:           filepath.Join(state, "run"),
		Config:        filepath.Join(state, "config"),
		Supervisor:    filepath.Join(root, "bin", supervisorName()),
		SupervisorCfg: filepath.Join(root, "config", "supervisor.json"),
		Secrets:       filepath.Join(state, "secrets.env"),
		SetupEnv:      filepath.Join(state, "setup.env"),
		Desktop:       desktop,
	}
	p.PidFile = filepath.Join(p.Run, "services.pid")
	p.StopFile = filepath.Join(p.Run, "supervisor.stop")
	p.ServicesLog = filepath.Join(p.Logs, "services.log")
	p.LauncherLog = filepath.Join(p.Logs, "launcher.log")
	return p
}

// ensure cria o estado partilhado (modo 0775 para o grupo do serviço poder escrever em instalações de sistema).
func (p Paths) ensure() error {
	for _, d := range []string{p.State, p.Logs, p.Run} {
		if err := os.MkdirAll(d, 0o775); err != nil {
			return err
		}
	}
	return nil
}

// ensureService cria o que só o processo de serviços precisa (dados e configuração gerada), com acesso restrito.
func (p Paths) ensureService() error {
	for _, d := range []string{p.Data, p.Config} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return err
		}
	}
	return nil
}
