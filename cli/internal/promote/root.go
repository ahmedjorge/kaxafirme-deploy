package promote

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"kaxafirme/kxf/internal/home"
)

// RootCommands are project operations also available outside the legacy promote namespace.
var RootCommands = []string{"auth", "init", "run", "stop", "dev", "watch", "check", "env", "context"}

// RunRoot reuses the command implementations without requiring a project for
// personal authentication, help, or initialization of a new project.
func RunRoot(command string, args []string, getenv func(string) string, stdin io.Reader, stdout, stderr io.Writer) int {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if (len(args) == 0 && command == "auth") || hasHelp(args) {
		printRootHelp(command, getenv, stdout)
		return 0
	}
	personalAuth := command == "auth" && argAt(args, 0) != "copy" && argAt(args, 0) != "setup"
	dir := cwd
	if !personalAuth && command != "init" {
		dir, err = home.Find(getenv, cwd)
		if err != nil {
			fmt.Fprintf(stderr, "kxf %s: %v\n", command, err)
			return 1
		}
	}
	c := NewCtx(dir, filepath.Join(dir, "bin"), getenv, stdin, stdout, stderr)
	return Guard(func() int {
		if command == "auth" {
			if argAt(args, 0) == "setup" {
				c.LoadEnv(command)
				c.LoadComposeFiles()
			}
			return c.CmdAuth(args)
		}
		if command == "init" {
			return c.CmdInit(args)
		}
		return c.dispatch(append([]string{command}, args...))
	})
}

func hasHelp(args []string) bool {
	for _, arg := range args {
		if arg == "--help" || arg == "-h" {
			return true
		}
	}
	return false
}

func printRootHelp(command string, getenv func(string) string, out io.Writer) {
	language := ""
	for _, key := range []string{"KXF_LANG", "LC_ALL", "LANG"} {
		if language = getenv(key); language != "" {
			break
		}
	}
	pt := language == "" || strings.HasPrefix(strings.ToLower(language), "pt")
	summaries := map[string][2]string{
		"auth":    {"Gerir os perfis de autenticação Docker Hub.", "Manage Docker Hub authentication profiles."},
		"init":    {"Inicializar um projeto na pasta atual.", "Initialize a project in the current directory."},
		"run":     {"Iniciar os serviços do projeto.", "Start project services."},
		"stop":    {"Parar os serviços do projeto.", "Stop project services."},
		"dev":     {"Executar o ambiente de desenvolvimento.", "Run the development environment."},
		"watch":   {"Vigiar alterações e executar as ações configuradas.", "Watch changes and run configured actions."},
		"check":   {"Verificar os requisitos Docker e o ambiente do projeto.", "Check Docker requirements and the project environment."},
		"env":     {"Gerir os ficheiros de ambiente do projeto.", "Manage project environment files."},
		"context": {"Exportar ou servir o contexto do projeto.", "Export or serve the project context."},
	}
	index := 1
	if pt {
		index = 0
	}
	fmt.Fprintln(out, summaries[command][index])
	syntax := map[string]string{
		"auth":    "kxf auth create <username>\nkxf auth list\nkxf auth copy <username> [username...]\nkxf auth setup [--force]",
		"init":    "kxf init [--force] [--config-only]",
		"run":     "kxf run [main|deploy|infra|service|all|'*'] [+<extra-compose>] [-d|--detach] [--no-logs] [--build] [--dev] [--retry [count]] [--force-recreate] [--no-deps] [--rm] [-v|--volume]",
		"stop":    "kxf stop [main|deploy|infra|service|all|'*'] [-v|--volumes] [-t|--timeout <seconds>]",
		"dev":     "kxf dev [--watch]",
		"watch":   "kxf watch [<name>] [--service <name>] [--path <host>:<container>:<action>] [--exec <command>] [--interval <seconds>] [--compose-files <files>]",
		"check":   "kxf check [docker|env|all]",
		"env":     "kxf env resolve [<stage>] [--dir <folder>] [--browser|--no-open]\nkxf env generate [--force] <env-name>",
		"context": "kxf context export [--bin] [--include-sensitive] [--online] [--verbose]\nkxf context serve [--host <host>] [--port <port>] [--tunnel]",
	}
	label := "Usage:"
	if pt {
		label = "Uso:"
	}
	fmt.Fprintf(out, "\n%s\n%s\n", label, syntax[command])
	if command == "auth" {
		if pt {
			fmt.Fprintln(out, "create e list usam ~/.promote/ e não exigem um projeto. copy e setup usam o projeto selecionado.")
		} else {
			fmt.Fprintln(out, "create and list use ~/.promote/ and do not require a project. copy and setup use the selected project.")
		}
	}
}
