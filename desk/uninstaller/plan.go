package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Mode escolhe o que se remove.
type Mode int

const (
	ModeApp Mode = iota // aplicação e atalhos; o estado e os dados do utilizador ficam
	ModeAll             // aplicação, atalhos e TODO o estado/dados (bases de dados, segredos)
)

const (
	appName  = "kaxafirme-desk"
	unitFile = "kaxafirme-desk.service"
	iconFile = "kaxafirme-desk.svg"
	polkit   = "49-kaxafirme-desk.rules"
)

// Plan lista o que será removido, calculado sem tocar no disco.
type Plan struct {
	System   bool
	Root     string
	State    string
	Entries  []string
	RemoveFS []string
}

// Env reúne o ambiente de que o plano depende (injetável nos testes).
type Env struct {
	Home, XDGData, XDGConfig string
	Root, State              string // KAXAFIRME_ROOT / KAXAFIRME_STATE (vazios = omissão)
	Exe                      string
	System                   bool
}

func envFromOS(system bool) Env {
	exe, _ := os.Executable()
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	home, _ := os.UserHomeDir()
	return Env{
		Home: home, XDGData: os.Getenv("XDG_DATA_HOME"), XDGConfig: os.Getenv("XDG_CONFIG_HOME"),
		Root: os.Getenv("KAXAFIRME_ROOT"), State: os.Getenv("KAXAFIRME_STATE"), Exe: exe, System: system,
	}
}

func orDefault(v, base, rel string) string {
	if v != "" {
		return v
	}
	return filepath.Join(base, rel)
}

func exists(path string) bool { _, err := os.Stat(path); return err == nil }

func buildPlan(e Env, mode Mode) (Plan, error) {
	if e.Home == "" && !e.System {
		return Plan{}, errors.New("pasta pessoal desconhecida")
	}
	p := Plan{System: e.System}
	if e.System {
		p.Root, p.State = "/opt/"+appName, "/var/lib/"+appName
		p.Entries = []string{
			"/etc/systemd/system/" + unitFile, "/etc/polkit-1/rules.d/" + polkit,
			"/usr/share/applications/" + appName + ".desktop",
			"/usr/share/icons/hicolor/scalable/apps/" + iconFile, "/usr/local/bin/" + appName,
		}
	} else {
		xdgData := orDefault(e.XDGData, e.Home, ".local/share")
		xdgCfg := orDefault(e.XDGConfig, e.Home, ".config")
		p.Root = e.Root
		if p.Root == "" {
			p.Root = filepath.Dir(e.Exe)
		}
		p.State = orDefault(e.State, xdgData, appName)
		p.Entries = []string{
			filepath.Join(xdgCfg, "systemd", "user", unitFile),
			filepath.Join(xdgData, "applications", appName+".desktop"),
			filepath.Join(xdgData, "icons", "hicolor", "scalable", "apps", iconFile),
			filepath.Join(e.Home, ".local", "bin", appName),
		}
	}
	p.Root, p.State = filepath.Clean(p.Root), filepath.Clean(p.State)
	if err := guardRoot(p.Root, e.Home); err != nil {
		return Plan{}, err
	}
	p.RemoveFS = []string{p.Root}
	if mode == ModeAll {
		if err := guardState(p.State, p.Root, e.Home); err != nil {
			return Plan{}, err
		}
		p.RemoveFS = append(p.RemoveFS, p.State)
	}
	return p, nil
}

func guardRoot(root, home string) error {
	if !filepath.IsAbs(root) || root == string(filepath.Separator) || (home != "" && root == filepath.Clean(home)) {
		return errors.New("pasta da aplicação inválida: " + root)
	}
	if !exists(filepath.Join(root, appName)) && !exists(filepath.Join(root, "main.exe")) {
		return errors.New("não parece uma instalação do KaxaFirme Desk (falta o launcher em " + root + ")")
	}
	for d, i := root, 0; i < 6 && d != filepath.Dir(d); d, i = filepath.Dir(d), i+1 {
		if exists(filepath.Join(d, ".git")) {
			return errors.New("recusado: " + root + " está dentro de um repositório de código-fonte")
		}
	}
	return nil
}

func guardState(state, root, home string) error {
	if !filepath.IsAbs(state) || state == string(filepath.Separator) || (home != "" && state == filepath.Clean(home)) {
		return errors.New("pasta de estado inválida: " + state)
	}
	if strings.HasPrefix(root+string(filepath.Separator), state+string(filepath.Separator)) {
		return errors.New("recusado: a pasta de estado contém a aplicação")
	}
	if !exists(filepath.Join(state, "setup.env")) && !exists(filepath.Join(state, "secrets.env")) &&
		!exists(filepath.Join(state, "data")) && !exists(filepath.Join(state, "run")) {
		return errors.New("não parece uma pasta de estado do KaxaFirme Desk: " + state)
	}
	return nil
}
