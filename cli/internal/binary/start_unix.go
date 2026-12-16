//go:build !windows

package binary

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type program struct {
	pid  int
	path string
}

// ownGroup keeps the binary in the terminal's process group: it reads the terminal and
// receives Ctrl+C like any foreground program.
func ownGroup(*exec.Cmd) {}

// signalGroup signals the process and its descendants (children first found, then the
// process), so stopping an instance stops what it started.
func signalGroup(pid int, sig os.Signal) {
	s, ok := sig.(syscall.Signal)
	if !ok {
		s = syscall.SIGKILL
	}
	for _, c := range descendants(pid) {
		_ = syscall.Kill(c, s)
	}
	_ = syscall.Kill(pid, s)
}

// descendants lists the processes started by pid, at any depth (Linux /proc).
func descendants(pid int) []int {
	if runtime.GOOS != "linux" {
		return nil
	}
	children := map[int][]int{}
	entries, _ := os.ReadDir("/proc")
	for _, e := range entries {
		id, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		b, err := os.ReadFile(filepath.Join("/proc", e.Name(), "stat"))
		if err != nil {
			continue
		}
		// Fields after the command name (which may hold spaces): state ppid ...
		i := strings.LastIndexByte(string(b), ')')
		f := strings.Fields(string(b)[i+1:])
		if len(f) > 1 {
			if pp, err := strconv.Atoi(f[1]); err == nil {
				children[pp] = append(children[pp], id)
			}
		}
	}
	var out []int
	queue := []int{pid}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, c := range children[p] {
			out = append(out, c)
			queue = append(queue, c)
		}
	}
	return out
}

// programsRunning lists the user's processes with their program path (Linux /proc).
func programsRunning() []program {
	if runtime.GOOS != "linux" {
		return nil
	}
	entries, _ := os.ReadDir("/proc")
	var out []program
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		if p, err := os.Readlink(filepath.Join("/proc", e.Name(), "exe")); err == nil {
			out = append(out, program{pid: pid, path: p})
		}
	}
	return out
}

// stopOrphans ends what the binary left running (adopted by kxf) and reaps it.
func stopOrphans() {
	left := descendants(os.Getpid())
	for _, p := range left {
		_ = syscall.Kill(p, syscall.SIGTERM)
	}
	for i := 0; i < 30 && len(left) > 0; i++ {
		var ws syscall.WaitStatus
		for {
			if pid, _ := syscall.Wait4(-1, &ws, syscall.WNOHANG, nil); pid <= 0 {
				break
			}
		}
		left = descendants(os.Getpid())
		if len(left) > 0 {
			time.Sleep(100 * time.Millisecond)
		}
	}
	for _, p := range left {
		_ = syscall.Kill(p, syscall.SIGKILL)
	}
}

// interrupted reports an exit caused by Interrupt or termination (a requested stop).
func interrupted(err error) bool {
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if ws, ok := exit.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
			return ws.Signal() == syscall.SIGINT || ws.Signal() == syscall.SIGTERM
		}
	}
	return false
}
