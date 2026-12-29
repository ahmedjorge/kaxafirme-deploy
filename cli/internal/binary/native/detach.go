package native

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const detachedEnv = "KXF_UNINSTALLER_COPY"

// DetachUninstaller makes the uninstaller a separate program: when the running executable
// lives in the installation folder (the uninstall shortcut), it copies itself to a temporary
// folder, starts the copy with the same arguments and returns true (the caller exits). The
// installation folder then holds no running file and can be removed. The copy removes its
// temporary folder after it ends.
func DetachUninstaller(s Spec, self string, wait bool) bool {
	if os.Getenv(detachedEnv) != "" {
		scheduleRemoval(filepath.Dir(self))
		return false
	}
	dir, e := root(s)
	if e != nil || !inside(self, dir) && !inside(self, systemDirOf(s)) {
		return false
	}
	tmp, e := os.MkdirTemp("", "kxf-uninstall-")
	if e != nil {
		return false
	}
	copyPath := filepath.Join(tmp, filepath.Base(self))
	if copyFile(self, copyPath) != nil {
		_ = os.RemoveAll(tmp)
		return false
	}
	cmd := exec.Command(copyPath, os.Args[1:]...)
	cmd.Dir = tmp
	cmd.Env = append(os.Environ(), detachedEnv+"=1")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if cmd.Start() != nil {
		_ = os.RemoveAll(tmp)
		return false
	}
	if wait {
		_ = cmd.Wait() // a terminal keeps showing the copy's output
	}
	return true
}

func systemDirOf(s Spec) string {
	if runtime.GOOS != "windows" {
		return ""
	}
	d, _ := systemRoot(s)
	return d
}

func inside(path, dir string) bool {
	if dir == "" {
		return false
	}
	rel, e := filepath.Rel(filepath.Clean(dir), filepath.Clean(path))
	return e == nil && rel != "." && !strings.HasPrefix(rel, "..")
}

// scheduleRemoval removes the temporary uninstaller folder once this process has ended.
func scheduleRemoval(tmp string) {
	if !strings.HasPrefix(filepath.Base(tmp), "kxf-uninstall-") {
		return
	}
	pid := strconv.Itoa(os.Getpid())
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command",
			"Wait-Process -Id "+pid+" -ErrorAction SilentlyContinue; Start-Sleep -Seconds 1; Remove-Item -LiteralPath "+ps(tmp)+" -Recurse -Force -ErrorAction SilentlyContinue")
		hide(cmd)
	} else {
		cmd = exec.Command("sh", "-c", `while kill -0 "$1" 2>/dev/null; do sleep 1; done; rm -rf "$2"`, "kxf-uninstall", pid, tmp)
	}
	_ = cmd.Start()
}

// stopProcesses ends every program running from the installation folders (application,
// tray client, service host and its child), except this process.
func stopProcesses(dirs ...string) {
	var list []string
	for _, d := range dirs {
		if d != "" {
			list = append(list, d)
		}
	}
	if len(list) == 0 {
		return
	}
	if runtime.GOOS == "windows" {
		var conds []string
		for _, d := range list {
			conds = append(conds, "$_.Path -like "+ps(strings.TrimRight(d, `\`)+`\*`))
		}
		_ = powershell("Get-Process | Where-Object { $_.Id -ne " + strconv.Itoa(os.Getpid()) + " -and (" + strings.Join(conds, " -or ") + ") } | Stop-Process -Force -ErrorAction SilentlyContinue")
	} else {
		for _, pid := range processesIn(list) {
			if p, e := os.FindProcess(pid); e == nil {
				_ = p.Kill()
			}
		}
	}
	time.Sleep(time.Second) // let Windows release the image files
}

// processesIn lists the processes whose executable is inside one of dirs (Linux /proc, or ps).
func processesIn(dirs []string) []int {
	var out []int
	self := os.Getpid()
	match := func(exe string) bool {
		for _, d := range dirs {
			if inside(exe, d) {
				return true
			}
		}
		return false
	}
	if runtime.GOOS == "linux" {
		entries, _ := os.ReadDir("/proc")
		for _, e := range entries {
			pid, err := strconv.Atoi(e.Name())
			if err != nil || pid == self {
				continue
			}
			if exe, err := os.Readlink(filepath.Join("/proc", e.Name(), "exe")); err == nil && match(strings.TrimSuffix(exe, " (deleted)")) {
				out = append(out, pid)
			}
		}
		return out
	}
	b, _ := exec.Command("ps", "-axo", "pid=,comm=").Output()
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		pid, err := strconv.Atoi(f[0])
		if err == nil && pid != self && match(strings.Join(f[1:], " ")) {
			out = append(out, pid)
		}
	}
	return out
}

// removeAll retries while Windows still holds files of processes that just ended; what is
// still locked after that goes at the next restart (discardLeftovers).
func removeAll(dir string) error {
	var e error
	for i := 0; i < 10; i++ {
		if e = os.RemoveAll(dir); e == nil {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	if runtime.GOOS == "windows" && discardLeftovers(dir, deleteAtRestart) == nil {
		return nil
	}
	return e
}
