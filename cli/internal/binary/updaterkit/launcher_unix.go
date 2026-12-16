//go:build !windows

package updaterkit

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// execute replaces the launcher with the binary: the service manager (systemd, launchd)
// and the desktop keep following the same process.
func execute(binary string, args []string) int {
	_ = os.Chdir(filepath.Dir(binary))
	err := syscall.Exec(binary, append([]string{binary}, args...), os.Environ())
	fmt.Fprintln(os.Stderr, "kxf-launcher:", err)
	return 127
}

func startDetached(program string, args []string) error {
	cmd := exec.Command(program, args...)
	cmd.Dir = filepath.Dir(program)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
