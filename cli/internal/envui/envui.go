// Package envui is `kxf env resolve`: a native window with KaxaFirme's own .env.template form that resolves the
// template of a project folder into .env.<stage>, without importing the project into KaxaFirme.
//
// The form (parser, resolver and components) is the one of services/app, built into ui/ by
// `make env-resolver`; this package serves it on 127.0.0.1, gives it the project's files and writes the result.
package envui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
)

const helpPT = `Resolver o .env.template do projeto para .env.<stage>, numa janela com o formulário do KaxaFirme.

Uso:
kxf env resolve [<stage>] [--dir <pasta>] [--browser | --no-open]

  <stage>        stage inicial (por omissão, current_stage do kaxf.yml; pode mudar na janela)
  --dir <pasta>  pasta do projeto (por omissão, a atual ou a primeira acima com .env.template)
  --browser      abrir no navegador em vez da janela nativa
  --no-open      mostrar só o endereço (de utilização única)

Os valores de um .env.<stage> existente são mantidos. Nada é gravado antes de rever e confirmar.
Termina com 0 se gravou e 1 se a janela foi fechada sem gravar.
`

const helpEN = `Resolve the project's .env.template into .env.<stage>, in a window with KaxaFirme's own form.

Usage:
kxf env resolve [<stage>] [--dir <folder>] [--browser | --no-open]

  <stage>         initial stage (default: current_stage of kaxf.yml; it can be changed in the window)
  --dir <folder>  project folder (default: the current one, or the first parent with .env.template)
  --browser       open in the browser instead of the native window
  --no-open       only print the address (it works once)

The values of an existing .env.<stage> are kept. Nothing is written before you review and confirm.
Exits with 0 when a file was saved and 1 when the window was closed without saving.
`

// text picks the Portuguese or the English version of a message.
type text func(pt, en string) string

func language(value string) text {
	english := value != "" && !strings.HasPrefix(strings.ToLower(value), "pt")
	return func(pt, en string) string {
		if english {
			return en
		}
		return pt
	}
}

func environmentLanguage(getenv func(string) string) string {
	for _, key := range []string{"KXF_LANG", "LC_ALL", "LANG"} {
		if value := getenv(key); value != "" {
			return value
		}
	}
	return ""
}

type options struct {
	stage, dir      string
	browser, noOpen bool
}

func parseArgs(args []string, t text) (options, error) {
	var o options
	for i := 0; i < len(args); i++ {
		name, value, inline := strings.Cut(args[i], "=")
		switch {
		case name == "--dir" || name == "--stage":
			if !inline {
				i++
				if i == len(args) {
					return o, errors.New(t("falta o valor de ", "missing value for ") + name)
				}
				value = args[i]
			}
			if name == "--dir" {
				o.dir = value
			} else {
				o.stage = value
			}
		case args[i] == "--browser":
			o.browser = true
		case args[i] == "--no-open":
			o.noOpen = true
		case strings.HasPrefix(args[i], "-") || o.stage != "":
			return o, errors.New(t("argumento desconhecido: ", "unknown argument: ") + args[i])
		default:
			o.stage = args[i]
		}
	}
	if o.stage != "" && !validStage(o.stage) {
		return o, errors.New(t("stage inválido: ", "invalid stage: ") + o.stage)
	}
	return o, nil
}

// Run implements `kxf env resolve`.
func Run(args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	lang := environmentLanguage(getenv)
	t := language(lang)
	for _, arg := range args {
		if arg == "--help" || arg == "-h" {
			fmt.Fprint(stdout, t(helpPT, helpEN))
			return 0
		}
	}
	if len(args) == 1 && args[0] == "__stages" { // for the shell completion
		if dir, err := findProject("", t); err == nil {
			_, _, stages := readManifest(dir)
			fmt.Fprintln(stdout, strings.Join(stages, " "))
		}
		return 0
	}
	fail := func(err error, code int) int {
		fmt.Fprintln(stderr, "kxf env resolve:", err)
		return code
	}
	o, err := parseArgs(args, t)
	if err != nil {
		return fail(err, 2)
	}
	dir, err := findProject(o.dir, t)
	if err != nil {
		return fail(err, 1)
	}
	s, err := newServer(dir, o.stage, lang)
	if err != nil {
		return fail(err, 1)
	}
	defer s.stop()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	fmt.Fprintf(stdout, "%s %s\n", t("Projeto:", "Project:"), dir)
	if o.noOpen {
		fmt.Fprintln(stdout, s.launchURL())
		s.waitPage(ctx)
	} else if err := s.open(ctx, o.browser, stdout, t); err != nil {
		return fail(err, 1)
	}
	saved := s.savedFiles()
	if len(saved) == 0 {
		fmt.Fprintln(stdout, t("Nada foi gravado.", "Nothing was saved."))
		return 1
	}
	for _, file := range saved {
		fmt.Fprintln(stdout, t("Gravado:", "Saved:"), filepath.Join(dir, file))
	}
	return 0
}
