// Package promote is the Go port of bin/promote: every command runs natively, on Linux, macOS and Windows,
// without Bash. It works on the consumer project (the directory that holds bin/ and promote.yml) and still
// uses the helper assets in the project's bin directory (infrastructure templates and the
// context-export tools).
package promote

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"kaxafirme/kxf/internal/home"
	"kaxafirme/kxf/internal/project"
)

// Commands lists every promote command, in the order of the main help.
var Commands = []string{"init", "plan", "stage", "promote", "publish", "main", "republish", "build", "pull", "downgrade",
	"status", "stages", "normalize", "auth", "install", "env", "declare", "run", "stop", "dev", "watch", "check", "context"}

// Run executes `promote <args>` for the project that contains the working directory.
func Run(args []string, getenv func(string) string, stdin io.Reader, stdout, stderr io.Writer) int {
	cwd, _ := os.Getwd()
	dir, err := home.Find(getenv, cwd)
	if err == nil {
		_, err = project.File(dir)
	}
	if err != nil {
		fmt.Fprintln(stderr, "kxf promote:", err)
		return 1
	}
	c := NewCtx(dir, filepath.Join(dir, "bin"), getenv, stdin, stdout, stderr)
	return Guard(func() int { return c.dispatch(args) })
}

func (c *Ctx) dispatch(args []string) int {
	first := ""
	if len(args) > 0 {
		first = args[0]
	}
	c.LoadEnv(first)
	c.LoadComposeFiles()
	// Build policy: promote only builds images; tests never run in the build, overriding caller, environment and .env files.
	c.Setenv("BUILD_WITH_TEST", "false")

	if c.lookup("PROMOTE_DOCKERHUB_FANOUT") != "1" {
		if code, handled := c.runDockerHubFanout(args); handled {
			return code
		}
	}

	help := false
	for _, a := range args {
		if a == "--help" || a == "-h" {
			help = true
		}
	}
	if !help {
		switch first {
		case "context", "-h", "--help", "help", "", "normalize", "env", "declare", "stages", "auth":
		case "run", "stop", "dev", "watch", "check":
			c.CheckPrerequisites()
		default:
			c.CheckPrerequisites()
		}
	}
	rest := []string{}
	if len(args) > 0 {
		rest = args[1:]
	}
	switch first {
	case "init":
		return c.CmdInit(rest)
	case "plan":
		return c.CmdPlan(rest)
	case "stage", "promote":
		return c.CmdStage(rest)
	case "publish", "main":
		return c.CmdPublish(rest)
	case "republish":
		return c.CmdRepublish(rest)
	case "build":
		return c.CmdBuild(rest)
	case "pull":
		return c.CmdPull(rest)
	case "downgrade":
		return c.CmdDowngrade(rest)
	case "status":
		return c.CmdStatus(rest)
	case "stages":
		return c.CmdStages(rest)
	case "normalize":
		return c.CmdNormalize(rest)
	case "auth":
		return c.CmdAuth(rest)
	case "install":
		return c.CmdInstall(rest)
	case "env":
		return c.CmdEnv(rest)
	case "declare":
		return c.CmdDeclare(rest)
	case "run":
		return c.CmdRun(rest)
	case "stop":
		return c.CmdStop(rest)
	case "dev":
		return c.CmdDev(rest)
	case "watch":
		return c.CmdWatch(rest)
	case "check":
		return c.CmdCheck(rest)
	case "context":
		return c.CmdContext(rest)
	case "-h", "--help", "help", "":
		c.ShowHelp("usage")
		return 0
	}
	c.Error("Unknown command: %s", first)
	c.ShowHelp("usage")
	return 1
}

// CmdStages implements `promote stages list|create|remove`.
func (c *Ctx) CmdStages(args []string) int {
	sub := ""
	if len(args) > 0 {
		sub, args = args[0], args[1:]
	}
	switch sub {
	case "list", "ls":
		stages := c.Stages()
		c.Header("Stage Hierarchy")
		current := c.lookup("STAGE")
		for i, s := range stages {
			marker := ""
			if s == current {
				marker = " ← current"
			}
			c.Printf("  [%d] %s%s\n", i, s, marker)
		}
		return 0
	case "create", "add":
		name := argAt(args, 0)
		var before, after string
		if len(args) > 0 {
			args = args[1:]
		}
		for i := 0; i < len(args); {
			switch args[i] {
			case "--before":
				before, i = argAt(args, i+1), i+2
			case "--after":
				after, i = argAt(args, i+1), i+2
			default:
				c.Error("Unknown option: %s", args[i])
				c.Exit(1)
			}
		}
		c.Stages() // ensure_stages_file
		cfg, err := loadConfig(c.Dir)
		if err == nil {
			err = CreateStage(logger{out: c.Out}, cfg, name, before, after)
		}
		if err != nil {
			c.Error("%s", err)
			c.Exit(1)
		}
		return 0
	case "remove", "delete", "rm":
		c.Stages()
		cfg, err := loadConfig(c.Dir)
		if err == nil {
			err = RemoveStage(logger{out: c.Out}, cfg, argAt(args, 0))
		}
		if err != nil {
			c.Error("%s", err)
			c.Exit(1)
		}
		return 0
	}
	c.Error("Unknown stages command: %s", sub)
	c.ShowHelp("usage")
	return 1
}

// CmdContext implements `promote context export|serve`, which run the project's Python helpers.
func (c *Ctx) CmdContext(args []string) int {
	sub := argAt(args, 0)
	switch sub {
	case "export", "serve":
		script := "context_export_cli.py"
		if sub == "serve" {
			script = "context_export_server.py"
		}
		python := "python3"
		if !c.HasCommand(python) {
			python = "python"
		}
		return c.Run(python, append([]string{filepath.Join(c.Home, script), "--project-root", c.Dir}, args[1:]...)...)
	case "-h", "--help", "help", "":
		c.Printf("%s", contextHelp)
		return 0
	}
	c.Error("Unknown context command: %s", sub)
	c.CmdContext([]string{"--help"})
	return 1
}

// runDockerHubFanout runs the command once per Docker Hub account when --dockerhub is repeated or is '*'.
// handled is false when there is no multi-account request.
func (c *Ctx) runDockerHubFanout(args []string) (int, bool) {
	command := argAt(args, 0)
	if !slices.Contains([]string{"plan", "stage", "promote", "publish", "main", "republish", "build", "downgrade"}, command) {
		return 0, false
	}
	var forwarded, requested []string
	rest := args[1:]
	for i := 0; i < len(rest); {
		if rest[i] != "--dockerhub" {
			forwarded, i = append(forwarded, rest[i]), i+1
			continue
		}
		next := argAt(rest, i+1)
		if i+1 >= len(rest) || next == "" || strings.HasPrefix(next, "--") {
			c.Error("--dockerhub requires a Docker Hub account/namespace")
			c.Exit(1)
		}
		if next != "*" && !dockerHubAccount.MatchString(next) {
			// An unquoted * is expanded by the shell before kxf starts: recognise that exact expansion.
			expanded := c.shellGlobStar()
			if len(expanded) > 0 && len(rest)-(i+1) >= len(expanded) && sameNames(rest[i+1:i+1+len(expanded)], expanded) {
				c.Warn("Interpretando a expansão de ficheiros após --dockerhub como o curinga '*'.")
				requested = append(requested, "*")
				i += 1 + len(expanded)
				continue
			}
			c.Error("Conta Docker Hub inválida: '%s'", next)
			c.Info("Para usar todos os perfis locais, passe: --dockerhub '*'")
			c.Info("As aspas impedem o shell de expandir * em nomes de ficheiros.")
			c.Exit(1)
		}
		requested, i = append(requested, next), i+2
	}
	fan := len(requested) > 1 || slices.Contains(requested, "*")
	if !fan {
		return 0, false
	}
	var accounts []string
	for _, a := range requested {
		if a == "*" {
			accounts = append(accounts, c.ProjectDockerHubProfiles()...)
		} else {
			accounts = append(accounts, a)
		}
	}
	var unique []string
	for _, a := range accounts {
		if !slices.Contains(unique, a) {
			unique = append(unique, a)
		}
	}
	if len(unique) == 0 {
		c.Error("--dockerhub '*' found no copied profiles in %s/.promote", c.Dir)
		c.Info("Copy one first with: bin/promote auth copy <username>")
		return 1, true
	}
	c.Info("Running '%s' for %d Docker Hub account(s): %s", command, len(unique), strings.Join(unique, " "))
	self := c.lookup("PROMOTE_FANOUT_EXECUTABLE")
	var selfArgs []string
	if self == "" {
		self, _ = os.Executable()
		selfArgs = []string{"promote"}
	}
	status, skip := 0, false
	for _, account := range unique {
		c.Header("Docker Hub account: " + account)
		env := []string{"PROMOTE_DOCKERHUB_FANOUT=1"}
		if skip {
			env = append(env, "PROMOTE_FANOUT_SKIP_VERSION_INCREMENT=1")
		}
		argv := append(append(append([]string{}, selfArgs...), command), forwarded...)
		argv = append(argv, "--dockerhub", account)
		if c.RunEnv(env, self, argv...) != 0 {
			status = 1
		}
		// `build --next` and `publish next` mutate VERSION once; the other accounts reuse the resolved version.
		skip = true
	}
	return status, true
}

// shellGlobStar lists what an unquoted * would expand to in the project directory.
func (c *Ctx) shellGlobStar() []string {
	entries, _ := os.ReadDir(c.Dir)
	var names []string
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), ".") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names
}

// sameNames compares two name lists ignoring order: the shell that expanded the * and this process may
// collate names differently (locale), so only the set of names is meaningful.
func sameNames(a, b []string) bool {
	x, y := slices.Clone(a), slices.Clone(b)
	sort.Strings(x)
	sort.Strings(y)
	return slices.Equal(x, y)
}
