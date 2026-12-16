//go:build windows

package binary

import (
	"os"
	"os/exec"
)

type program struct {
	pid  int
	path string
}

func ownGroup(*exec.Cmd) {}

// signalGroup on Windows ends the process (there is no polite signal for console programs).
func signalGroup(pid int, _ os.Signal) {
	if p, err := os.FindProcess(pid); err == nil {
		_ = p.Kill()
	}
}

// programsRunning: the PID recorded by --start identifies the instance on Windows.
func programsRunning() []program { return nil }

func stopOrphans() {}

func interrupted(error) bool { return false }

func adoptOrphans() {}
