// kxf is the main KaxaFirme (KXF) command line: it runs on the computer that hosts a local
// KaxaFirme installation and brings together promote, sign and the native desk service.
// It is also installed as `kaxf`.
package main

import (
	"fmt"
	"io"
	"os"

	"kaxafirme/kxf/internal/binary"
	"kaxafirme/kxf/internal/completion"
	"kaxafirme/kxf/internal/desk"
	"kaxafirme/kxf/internal/home"
	"kaxafirme/kxf/internal/promote"
	"kaxafirme/kxf/internal/sign"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

const usage = `kxf %s — KaxaFirme command line (alias: kaxf)

  kxf bin <action>          build|release|publish|clean|install|uninstall|installer
  kxf promote <args...>      build, run and promote stacks (native Go port of bin/promote)
  kxf sign <args...>         sign Windows executables with the KaxaFirme certificate (formerly kxf-sign)
  kxf desk <action>          start|stop|restart|status|logs of the installed native desk service
  kxf home [set <dir>]       show or remember the KaxaFirme checkout used by promote
  kxf completion bash        print the bash completion
  kxf version                print the version
`

func main() { os.Exit(run(os.Args[1:], os.Getenv, os.Stdin, os.Stdout, os.Stderr)) }

func run(args []string, getenv func(string) string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintf(stderr, usage, version)
		return 2
	}
	rest := args[1:]
	switch args[0] {
	case "bin":
		return binary.Run(rest, getenv, stdin, stdout, stderr)
	case "promote":
		return promote.Run(rest, getenv, stdin, stdout, stderr)
	case "sign":
		return sign.Main(rest, getenv, stdout, stderr)
	case "desk":
		return desk.Run(rest, stdout, stderr)
	case "home":
		return homeCommand(rest, getenv, stdout, stderr)
	case "completion":
		if len(rest) == 1 && rest[0] == "bash" {
			fmt.Fprint(stdout, completion.Bash)
			return 0
		}
		fmt.Fprintln(stderr, "usage: kxf completion bash")
		return 2
	case "version", "--version", "-v":
		fmt.Fprintln(stdout, version)
		return 0
	case "help", "--help", "-h":
		fmt.Fprintf(stdout, usage, version)
		return 0
	}
	fmt.Fprintf(stderr, "kxf: unknown command %q\n\n", args[0])
	fmt.Fprintf(stderr, usage, version)
	return 2
}

func homeCommand(args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	if len(args) == 2 && args[0] == "set" {
		if err := home.Remember(args[1]); err != nil {
			fmt.Fprintln(stderr, "kxf home:", err)
			return 1
		}
		fmt.Fprintln(stdout, "remembered", args[1])
		return 0
	}
	if len(args) != 0 {
		fmt.Fprintln(stderr, "usage: kxf home [set <dir>]")
		return 2
	}
	cwd, _ := os.Getwd()
	dir, err := home.Find(getenv, cwd)
	if err != nil {
		fmt.Fprintln(stderr, "kxf home:", err)
		return 1
	}
	fmt.Fprintln(stdout, dir)
	return 0
}
