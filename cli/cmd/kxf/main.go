// kxf is the main KaxaFirme (KXF) command line: it runs on the computer that hosts a local
// KaxaFirme installation and brings together promote, sign and the native desk service.
// It is also installed as `kaxf`.
package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"kaxafirme/kxf/internal/binary"
	"kaxafirme/kxf/internal/binary/updaterkit"
	"kaxafirme/kxf/internal/completion"
	"kaxafirme/kxf/internal/desk"
	"kaxafirme/kxf/internal/domains"
	"kaxafirme/kxf/internal/envui"
	"kaxafirme/kxf/internal/guard"
	"kaxafirme/kxf/internal/home"
	"kaxafirme/kxf/internal/promote"
	"kaxafirme/kxf/internal/sign"
)

// version is set at build time with -ldflags "-X main.version=..."; stamp with "-X main.stamp=..."
// (scripts/bin-tool.sh) identifies the build, which installers compare before replacing KXF programs.
var (
	version = "dev"
	stamp   = ""
)

const usage = `kxf %s — KaxaFirme command line (alias: kaxf)

  kxf bin <action>          build|release|publish|clean|install|uninstall|installer|unlock|control
  kxf service <command>      list|status|start|stop|restart|update|check|logs|open|control|uninstall of installed KXF apps
  kxf self pull|redeploy|update [<stage>]
  kxf promote <args...>      build, run and promote stacks (native Go port of bin/promote)
  kxf auth create|copy|setup|list
  kxf init|run|stop|dev|watch|check|env|context [args...]
  kxf env resolve [<stage>]  resolve the project's .env.template into .env.<stage> in a window with KaxaFirme's form
  kxf domains <command>      list|publish|retry|remove the domains of a local stack, through the local KaxaFirme
  kxf sign <args...>         sign Windows executables with the KaxaFirme certificate (formerly kxf-sign)
  kxf desk <action>          start|stop|restart|status|logs of the installed native desk service
  kxf reinstall '*'|cli|desk  rebuild and reinstall from the KaxaFirme checkout (scripts/bin-tool.sh build and reinstall)
  kxf home [set <dir>]       show or remember the KaxaFirme checkout used by promote
  kxf completion bash        print the bash completion
  kxf version                print the version
`

func main() {
	binary.SetBuild(version, stamp)
	// Here and not in run, so that tests never touch the real home folder.
	// guard only checks a git push; self works on the selected KXF checkout.
	if cwd, err := os.Getwd(); err == nil && !(len(os.Args) > 1 && (os.Args[1] == "guard" || os.Args[1] == "self")) {
		promote.MigrateCredentials(os.Getenv, cwd, os.Stderr)
		guard.Install(cwd, os.Getenv, os.Stderr)
	}
	os.Exit(run(os.Args[1:], os.Getenv, os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, getenv func(string) string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) > 1 && args[0] == "guard" && args[1] == "pre-push" { // no footer in the output of git push
		return guard.PrePush(args[2:], getenv, stdin, stderr)
	}
	started := time.Now()
	defer func() { printCompletion(stderr, getenv, started, time.Now()) }()
	return dispatch(args, getenv, stdin, stdout, stderr)
}

// Keep the footer on stderr so command output remains usable by scripts and completion.
func printCompletion(out io.Writer, getenv func(string) string, started, finished time.Time) {
	durationLabel, finishedLabel := "Execution time", "Finished at"
	language := cliLanguage(getenv)
	if language == "" || strings.HasPrefix(strings.ToLower(language), "pt") {
		durationLabel, finishedLabel = "Tempo de execução", "Terminado em"
	}
	fmt.Fprintf(out, "\n%s: %s | %s: %s\n", durationLabel,
		finished.Sub(started).Round(time.Millisecond), finishedLabel,
		finished.Format("2006-01-02 15:04:05 -07:00"))
}

func cliLanguage(getenv func(string) string) string {
	for _, key := range []string{"KXF_LANG", "LC_ALL", "LANG"} {
		if lang := getenv(key); lang != "" {
			return lang
		}
	}
	return ""
}

func dispatch(args []string, getenv func(string) string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintf(stderr, usage, version)
		return 2
	}
	rest := args[1:]
	switch args[0] {
	case "bin":
		return binary.Run(rest, getenv, stdin, stdout, stderr)
	case "service":
		return updaterkit.ServiceCLI(rest, stdout, stderr)
	case "self":
		return selfCommand(rest, getenv, stdin, stdout, stderr)
	case "promote":
		return promote.Run(rest, getenv, stdin, stdout, stderr)
	case "env":
		if len(rest) > 0 && rest[0] == "resolve" {
			return envui.Run(rest[1:], getenv, stdout, stderr)
		}
		return promote.RunRoot(args[0], rest, getenv, stdin, stdout, stderr)
	case "auth", "init", "run", "stop", "dev", "watch", "check", "context":
		return promote.RunRoot(args[0], rest, getenv, stdin, stdout, stderr)
	case "domains":
		return domains.Run(rest, getenv, stdin, stdout, stderr)
	case "sign":
		return sign.Main(rest, getenv, stdout, stderr)
	case "desk":
		return desk.Run(rest, stdout, stderr)
	case "home":
		return homeCommand(rest, getenv, stdout, stderr)
	case "reinstall":
		return reinstallCommand(rest, getenv, stdout, stderr)
	case "cli": // compatibility: kxf cli reinstall
		if len(rest) == 1 && rest[0] == "reinstall" {
			return reinstallCommand([]string{"cli"}, getenv, stdout, stderr)
		}
		fmt.Fprintln(stderr, "usage: kxf reinstall '*'|cli|desk")
		return 2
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

// reinstallTargets are the groups of scripts/bin-tool.sh in the KaxaFirme checkout; "*" (or all) is every group.
var reinstallTargets = []string{"cli", "desk"}

// reinstallCommand rebuilds and reinstalls kxf and/or KaxaFirme Desk from the checkout
// (see home.FindCheckout), whichever project the command runs in.
func reinstallCommand(args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	usage := "usage: kxf reinstall '*'|cli|desk [cli|desk...]"
	if len(args) == 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	var groups []string
	for _, a := range args {
		switch a {
		case "*", "all":
			groups = []string{"all"}
		case "cli", "desk":
			if len(groups) == 1 && groups[0] == "all" {
				continue
			}
			groups = append(groups, a)
		default:
			fmt.Fprintf(stderr, "kxf reinstall: unknown target %q (%s); quote '*' to prevent shell expansion\n", a, strings.Join(reinstallTargets, ", "))
			return 2
		}
	}
	cwd, _ := os.Getwd()
	dir, err := home.FindCheckout(getenv, cwd)
	if err != nil {
		fmt.Fprintln(stderr, "kxf reinstall:", err)
		return 1
	}
	for _, group := range groups {
		for _, mode := range []string{"build", "reinstall"} {
			fmt.Fprintf(stdout, "==> scripts/bin-tool.sh %s %s (%s)\n", mode, group, dir)
			cmd := exec.Command("./scripts/bin-tool.sh", mode, group)
			cmd.Dir = dir
			cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, stdout, stderr
			if err := cmd.Run(); err != nil {
				fmt.Fprintf(stderr, "kxf reinstall: bin-tool.sh %s %s: %v\n", mode, group, err)
				return 1
			}
		}
	}
	return 0
}
