// kaxafirme-uninstall: desinstala o KaxaFirme Desk.
//
//	kaxafirme-uninstall --app    remove a aplicação e os atalhos; MANTÉM o estado (bases de dados, segredos, setup.env)
//	kaxafirme-uninstall --all    remove tudo, incluindo o estado e os dados (irreversível)
//	sem opção                    pergunta interativamente
//
// Opções: --user (omissão) | --system (instalação em /opt, requer root), --yes, --dry-run.
// No Windows use o desinstalador do instalador.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func main() { os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }

func run(args []string, in, out, errOut *os.File) int {
	fs := flag.NewFlagSet("kaxafirme-uninstall", flag.ContinueOnError)
	fs.SetOutput(errOut)
	app := fs.Bool("app", false, "remove só a aplicação (mantém o estado e os dados)")
	all := fs.Bool("all", false, "remove a aplicação e todo o estado/dados")
	system := fs.Bool("system", false, "instalação de sistema (/opt; requer root)")
	user := fs.Bool("user", false, "instalação por utilizador (omissão)")
	yes := fs.Bool("yes", false, "não pede confirmação")
	dry := fs.Bool("dry-run", false, "mostra o que seria removido")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if runtime.GOOS == "windows" {
		fmt.Fprintln(errOut, "No Windows desinstale pelo painel «Aplicações» (desinstalador do instalador).")
		return 2
	}
	if (*app && *all) || (*system && *user) {
		fmt.Fprintln(errOut, "Opções exclusivas: --app/--all e --user/--system.")
		return 2
	}
	sys := *system || (!*user && os.Geteuid() == 0)
	if sys && os.Geteuid() != 0 && !*dry {
		fmt.Fprintln(errOut, "A instalação de sistema exige root (sudo).")
		return 1
	}
	if !sys && os.Geteuid() == 0 {
		fmt.Fprintln(errOut, "Como root use --system; a instalação por utilizador não se desinstala como root.")
		return 1
	}
	r := bufio.NewReader(in)
	mode := ModeApp
	switch {
	case *all:
		mode = ModeAll
	case *app:
	default:
		fmt.Fprintln(out, "Desinstalar o KaxaFirme Desk:\n  1) Só a aplicação (mantém o estado e as bases de dados)\n  2) Tudo, incluindo o estado e os dados\n  3) Cancelar")
		fmt.Fprint(out, "Escolha [1-3]: ")
		switch ask(r) {
		case "1":
		case "2":
			mode = ModeAll
		default:
			fmt.Fprintln(out, "Cancelado.")
			return 0
		}
	}
	p, err := buildPlan(envFromOS(sys), mode)
	if err != nil {
		fmt.Fprintln(errOut, "Erro:", err)
		return 1
	}
	fmt.Fprintln(out, "Será removido:")
	for _, f := range p.Entries {
		fmt.Fprintln(out, "  ", f)
	}
	for _, d := range p.RemoveFS {
		fmt.Fprintln(out, "  ", d)
	}
	if mode == ModeApp {
		fmt.Fprintf(out, "Fica o estado em %s (volte a instalar para o reutilizar).\n", p.State)
	} else {
		fmt.Fprintln(out, "ATENÇÃO: o estado e os dados (bases de dados, segredos) são apagados e não podem ser recuperados.")
	}
	if *dry {
		return 0
	}
	if !*yes {
		if mode == ModeAll {
			fmt.Fprint(out, "Escreva APAGAR para confirmar: ")
			if ask(r) != "APAGAR" {
				fmt.Fprintln(out, "Cancelado.")
				return 0
			}
		} else {
			fmt.Fprint(out, "Continuar? [s/N]: ")
			if a := strings.ToLower(ask(r)); a != "s" && a != "sim" {
				fmt.Fprintln(out, "Cancelado.")
				return 0
			}
		}
	}
	return execute(p, out, errOut)
}

func ask(r *bufio.Reader) string {
	s, _ := r.ReadString('\n')
	return strings.TrimSpace(s)
}

func systemctl(p Plan, args ...string) *exec.Cmd {
	if p.System {
		return exec.Command("systemctl", args...)
	}
	return exec.Command("systemctl", append([]string{"--user"}, args...)...)
}

func execute(p Plan, out, errOut *os.File) int {
	fmt.Fprintln(out, "A parar os serviços…")
	_ = systemctl(p, "disable", "--now", unitFile).Run()
	if l := filepath.Join(p.Root, appName); exists(l) {
		c := exec.Command(l, "--stop")
		c.Env = append(os.Environ(), "KAXAFIRME_ROOT="+p.Root, "KAXAFIRME_STATE="+p.State)
		_ = c.Run()
	}
	rc := 0
	for _, f := range p.Entries {
		if err := os.Remove(f); err != nil && !os.IsNotExist(err) {
			fmt.Fprintln(errOut, "Aviso:", err)
			rc = 1
		}
	}
	_ = systemctl(p, "daemon-reload").Run()
	_ = exec.Command("update-desktop-database", filepath.Dir(p.Entries[len(p.Entries)-3])).Run()
	for _, d := range p.RemoveFS {
		if err := os.RemoveAll(d); err != nil {
			fmt.Fprintln(errOut, "Erro ao remover", d+":", err)
			rc = 1
		}
	}
	if rc == 0 {
		fmt.Fprintln(out, "KaxaFirme Desk desinstalado.")
	}
	return rc
}
