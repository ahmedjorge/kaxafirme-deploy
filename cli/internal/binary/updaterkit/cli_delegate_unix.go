//go:build !windows

package updaterkit

import (
	"io"
	"os/exec"
	"runtime"
)

// cliDelegate: on Linux and macOS the user's own process applies every update.
func cliDelegate(Receipt) bool { return false }

// journal shows a Linux service's log from the user's systemd journal.
func journal(r Receipt, lines string, follow bool, out io.Writer) (bool, error) {
	if runtime.GOOS != "linux" || r.Service == "" {
		return false, nil
	}
	argv := []string{"--user", "-u", serviceUnit(r.Service) + ".service", "-n", lines, "--no-pager"}
	if follow {
		argv = append(argv, "-f")
	}
	cmd := exec.Command("journalctl", argv...)
	cmd.Stdout, cmd.Stderr = out, out
	return true, cmd.Run()
}

func consoleOutput() {}
