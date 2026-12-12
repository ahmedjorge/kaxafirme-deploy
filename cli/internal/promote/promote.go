// Package promote is the Go port of bin/promote. Commands already ported run natively, on every operating
// system, without Bash; the others still run the checkout's bin/promote (Linux and macOS only) until they
// are ported. See docs/kxf-cli.md for the porting status.
package promote

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"kaxafirme/kxf/internal/home"
)

// native lists the commands implemented in Go.
var native = map[string]func(args []string, getenv func(string) string, stdout, stderr io.Writer) int{
	"stages": runStages,
}

// Native reports whether a promote command is implemented in Go.
func Native(command string) bool { _, ok := native[command]; return ok }

// NativeCommands lists the ported commands (for docs and tests).
func NativeCommands() []string {
	var out []string
	for name := range native {
		out = append(out, name)
	}
	return out
}

// Run executes a promote command and returns its exit code.
func Run(args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		if fn, ok := native[args[0]]; ok && !wantsHelp(args[1:]) {
			return fn(args[1:], getenv, stdout, stderr)
		}
	}
	return runBash(args, getenv, stdout, stderr)
}

func wantsHelp(args []string) bool {
	for _, a := range args {
		if a == "-h" || a == "--help" {
			return true
		}
	}
	return false
}

// runBash delegates a not-yet-ported command to the checkout's bin/promote.
func runBash(args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	if runtime.GOOS == "windows" {
		cmd := "(none)"
		if len(args) > 0 {
			cmd = args[0]
		}
		fmt.Fprintf(stderr, "kxf promote: %q is not ported to Go yet and needs Bash, which this system does not provide.\n", cmd)
		return 1
	}
	cwd, _ := os.Getwd()
	dir, err := home.Find(getenv, cwd)
	if err != nil {
		fmt.Fprintln(stderr, "kxf promote:", err)
		return 1
	}
	cmd := exec.Command(filepath.Join(dir, "bin", "promote"), args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, stdout, stderr
	cmd.Env = append(os.Environ(), "KXF_HOME="+dir)
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return exit.ExitCode()
		}
		fmt.Fprintln(stderr, "kxf promote:", err)
		return 1
	}
	return 0
}

// runStages implements `promote stages list|create|remove`.
func runStages(args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	l := logger{out: stdout}
	fail := func(err error) int { fmt.Fprintf(stdout, "❌ %s\n", err); return 1 }
	sub := ""
	if len(args) > 0 {
		sub, args = args[0], args[1:]
	}
	if sub != "list" && sub != "ls" && sub != "create" && sub != "add" && sub != "remove" && sub != "delete" && sub != "rm" {
		l.error("Unknown stages command: " + sub)
		fmt.Fprintln(stdout, "Usage: promote stages list | create <name> [--before <stage>|--after <stage>] | remove <name>")
		return 1
	}
	cwd, _ := os.Getwd()
	c, err := loadConfig(cwd)
	if err != nil {
		return fail(err)
	}
	switch sub {
	case "list", "ls":
		ListStages(l, c, getenv)
	case "create", "add":
		name := ""
		if len(args) > 0 {
			name, args = args[0], args[1:]
		}
		var before, after string
		for len(args) > 0 {
			switch {
			case (args[0] == "--before" || args[0] == "--after") && len(args) >= 2:
				if args[0] == "--before" {
					before = args[1]
				} else {
					after = args[1]
				}
				args = args[2:]
			default:
				return fail(fmt.Errorf("Unknown option: %s", args[0]))
			}
		}
		if err := CreateStage(l, c, name, before, after); err != nil {
			return fail(err)
		}
	default:
		name := ""
		if len(args) > 0 {
			name = args[0]
		}
		if err := RemoveStage(l, c, name); err != nil {
			return fail(err)
		}
	}
	return 0
}
