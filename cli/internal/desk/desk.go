// Package desk drives the installed KaxaFirme Desk (native, Docker-free) service.
package desk

import (
	"fmt"
	"io"
	"os"
	"os/exec"
)

const unit = "kaxafirme-desk"

var actions = map[string][]string{
	"start":   {"start", unit},
	"stop":    {"stop", unit},
	"restart": {"restart", unit},
	"status":  {"status", "--no-pager", unit},
	"logs":    nil, // handled below
}

// Run executes `kxf desk <action>`. A user service is tried first, then the system one.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: kxf desk start|stop|restart|status|logs")
		return 2
	}
	action, ok := actions[args[0]]
	if !ok {
		fmt.Fprintf(stderr, "kxf desk: unknown action %q\n", args[0])
		return 2
	}
	if _, err := exec.LookPath("systemctl"); err != nil {
		fmt.Fprintln(stderr, "kxf desk: systemctl not found (the desk service is managed by systemd on Linux)")
		return 1
	}
	if args[0] == "logs" {
		return run(stdout, stderr, "journalctl", "--user", "-u", unit, "-n", "200", "--no-pager")
	}
	if code := run(stdout, io.Discard, "systemctl", append([]string{"--user"}, action...)...); code == 0 {
		return 0
	}
	return run(stdout, stderr, "systemctl", action...)
}

func run(stdout, stderr io.Writer, name string, args ...string) int {
	cmd := exec.Command(name, args...)
	cmd.Stdout, cmd.Stderr, cmd.Stdin = stdout, stderr, os.Stdin
	if err := cmd.Run(); err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			return exit.ExitCode()
		}
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
