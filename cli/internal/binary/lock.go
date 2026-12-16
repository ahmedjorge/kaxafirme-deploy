package binary

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// A project lock prevents another invocation from cleaning artifacts while builds run.
// Builds within the invocation still run concurrently, up to --jobs. The lock records the
// PID of its owner: a lock whose process no longer exists (killed, Ctrl+C) is removed
// automatically, and `kxf bin unlock` (or --force) stops a live owner and removes it.
func lock(dir string, force bool) (func(), error) {
	dist := filepath.Join(dir, "dist")
	if e := outputDir(dist); e != nil {
		return nil, e
	}
	path := filepath.Join(dist, ".kxf-lock")
	e := os.Mkdir(path, 0700)
	if e != nil && os.IsExist(e) {
		pid, alive := owner(path)
		if alive && force {
			if err := stopOwner(pid); err != nil {
				return nil, err
			}
			alive = false
		}
		if !alive {
			_ = os.RemoveAll(path)
			e = os.Mkdir(path, 0700)
		} else {
			return nil, fmt.Errorf(tr("another bin command is running (pid %d); wait for it, or run `kxf bin unlock` (or add --force) to stop it"), pid)
		}
	}
	if e != nil {
		return nil, fmt.Errorf(tr("another bin command may be running; inspect %s before removing a stale lock: %w"), path, e)
	}
	_ = os.WriteFile(filepath.Join(path, "pid"), []byte(strconv.Itoa(os.Getpid())), 0600)
	release := func() { _ = os.RemoveAll(path) }
	// Ctrl+C or a termination signal releases the lock before the process ends.
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	done := make(chan struct{})
	go func() {
		select {
		case <-signals:
			release()
			os.Exit(130)
		case <-done:
		}
	}()
	once := false
	return func() {
		if once {
			return
		}
		once = true
		signal.Stop(signals)
		close(done)
		release()
	}, nil
}

// owner returns the PID recorded in the lock and whether that process still runs. A lock
// without a readable PID counts as alive only while it is fresh (its owner is writing it).
func owner(path string) (int, bool) {
	b, err := os.ReadFile(filepath.Join(path, "pid"))
	pid, perr := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil || perr != nil || pid <= 0 {
		info, e := os.Stat(path)
		return 0, e == nil && time.Since(info.ModTime()) < 10*time.Second
	}
	return pid, pid == os.Getpid() || processAlive(pid)
}

// stopOwner ends the process holding the lock: politely first, then by force.
func stopOwner(pid int) error {
	if pid == 0 {
		return nil
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return nil
	}
	_ = terminate(p)
	for i := 0; i < 50 && processAlive(pid); i++ {
		time.Sleep(100 * time.Millisecond)
	}
	if processAlive(pid) {
		_ = p.Kill()
		time.Sleep(300 * time.Millisecond)
	}
	if processAlive(pid) {
		return errors.New(fmt.Sprintf(tr("cannot stop the bin command holding the lock (pid %d)"), pid))
	}
	return nil
}

// unlockCommand is `kxf bin unlock`: stops a running bin command of this project, if any,
// and removes its lock.
func unlockCommand(dir string, out interface{ Write([]byte) (int, error) }) error {
	path := filepath.Join(dir, "dist", ".kxf-lock")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		fmt.Fprintln(out, tr("no lock to remove"))
		return nil
	}
	pid, alive := owner(path)
	if alive {
		if err := stopOwner(pid); err != nil {
			return err
		}
		fmt.Fprintf(out, tr("stopped the bin command (pid %d)")+"\n", pid)
	}
	if err := os.RemoveAll(path); err != nil {
		return err
	}
	fmt.Fprintln(out, tr("lock removed"))
	return nil
}
