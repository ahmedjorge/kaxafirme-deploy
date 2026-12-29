package updaterkit

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// The KXF Launcher is this program started as `kxf-launcher`: the single entry point of every
// KXF installation. Menu and desktop shortcuts, services, login (tray) entries and uninstall
// entries start it, never the application binary, so it decides when and how each binary
// starts: it applies the update downloaded for the next start (--update-on-restart) or approved
// by the user before starting it, and runs the uninstaller. Shortcuts keep the application's
// own icon: they only point at the launcher.
//
//	kxf-launcher launch [--role app|service|tray] RECEIPT BINARY [ARGS...]
//	                                               apply a pending update, then run BINARY
//	kxf-launcher uninstall RECEIPT [ARGS...]       start the installation's uninstaller
//
// The launcher gives the binary its KXF control socket (KXF_CONTROL, kxf-control/1) for the
// installation and role. Opening the application (role app, no arguments) while it already
// runs asks the running instance to come to the front (focus) instead of starting another.
//
// BINARY is given explicitly so the program still starts when the receipt cannot be read
// (a Windows service account cannot read the user's profile).

// Command returns the program and arguments that start the installation: the KXF Launcher
// when the installation has one, otherwise the binary itself (older installations).
func (r Receipt) Command(args ...string) (string, []string) {
	if r.Entry == "" || r.File == "" {
		return r.Binary, args
	}
	return r.Entry, append([]string{"launch", r.File, r.Binary}, args...)
}

func launcherMain(args []string) int {
	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: kxf-launcher launch RECEIPT BINARY [ARGS...] | uninstall RECEIPT [ARGS...]")
		return 2
	}
	switch args[0] {
	case "launch":
		role := "app"
		if len(args) > 2 && args[1] == "--role" {
			role, args = args[2], append([]string{args[0]}, args[3:]...)
		}
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: kxf-launcher launch RECEIPT BINARY [ARGS...]")
			return 2
		}
		binary := args[2]
		id := strings.TrimSuffix(filepath.Base(binary), filepath.Ext(binary))
		r, ok := receiptAt(args[1])
		if ok && samePath(r.Binary, binary) {
			id = r.ID()
		}
		sock := ControlPath(id, role)
		if role == "app" && len(args) == 3 && focusRunning(sock) {
			return 0 // the running instance came to the front
		}
		if ok && samePath(r.Binary, binary) {
			newUpdater(logFile(stateDir()), true).Prelaunch(r)
		}
		_ = os.Setenv("KXF_CONTROL", sock)
		dataDir := prepareData(binary)
		return execute(binary, dataDir, args[3:])
	case "uninstall":
		r, ok := receiptAt(args[1])
		if !ok || r.Uninstaller == "" {
			fmt.Fprintln(os.Stderr, "kxf-launcher: installation not found:", args[1])
			return 1
		}
		if err := startDetached(r.Uninstaller, args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "kxf-launcher:", err)
			return 1
		}
		return 0
	}
	fmt.Fprintln(os.Stderr, "kxf-launcher: unknown command:", args[0])
	return 2
}

func receiptAt(path string) (Receipt, bool) {
	if filepath.Base(path) != "kxf-install.json" {
		return Receipt{}, false
	}
	rs := readReceipts(path)
	if len(rs) != 1 {
		return Receipt{}, false
	}
	return rs[0], true
}

func samePath(a, b string) bool {
	x, e1 := filepath.Abs(a)
	y, e2 := filepath.Abs(b)
	return e1 == nil && e2 == nil && strings.EqualFold(filepath.Clean(x), filepath.Clean(y))
}

// Prelaunch applies, before the binary starts, an update that waits for the next start: one
// published with --update-on-restart (auto-later), or one the user approved. Errors only go to
// the log: the installed version starts anyway.
func (u *Updater) Prelaunch(r Receipt) {
	id := r.ID()
	st := u.LoadState(id)
	if st.Staged == "" || !Newer(st.Version, r.Spec.Version) {
		return
	}
	if st.Policy != "auto-later" && st.Policy != "auto" && st.Status != "approved" && !u.approved(id, st.Version) {
		return // on demand: the user decides in the KXF Updater window
	}
	if _, err := os.Stat(st.Staged); err != nil {
		return
	}
	if u.Sys.Running(r.Binary) {
		return // another instance runs: the update waits for the next start
	}
	if err := replace(r.Binary, st.Staged); err != nil {
		u.logf("%s: launcher: %v", id, err)
		return
	}
	if err := setVersion(r.File, st.Version); err != nil {
		u.logf("%s: launcher: %v", id, err)
	}
	st.Status = "applied"
	u.saveState(id, st)
	_ = os.RemoveAll(filepath.Join(u.StateDir, id, st.Version))
	u.logf("%s: updated to %s before starting", id, st.Version)
}

// ControlPath is the KXF control socket of an installation in a role (app, service, tray).
func ControlPath(id, role string) string {
	return filepath.Join(os.TempDir(), fmt.Sprintf("kxf-%s-%s-%d.ctl", id, role, os.Getuid()))
}

// Control sends one kxf-control/1 command and returns the program's answer.
func Control(sock, cmd string, timeout time.Duration) (json.RawMessage, error) {
	conn, err := net.DialTimeout("unix", sock, 2*time.Second)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))
	if err = json.NewEncoder(conn).Encode(map[string]string{"cmd": cmd}); err != nil {
		return nil, err
	}
	line, err := bufio.NewReader(conn).ReadBytes('\n')
	if err != nil {
		return nil, err
	}
	var reply struct {
		OK    bool            `json:"ok"`
		Data  json.RawMessage `json:"data"`
		Error string          `json:"error"`
	}
	if err = json.Unmarshal(line, &reply); err != nil {
		return nil, err
	}
	if !reply.OK {
		return nil, errors.New(reply.Error)
	}
	return reply.Data, nil
}

// focusRunning asks a running instance to come to the front; false when none answers or
// the program does not support it.
func focusRunning(sock string) bool {
	if _, err := Control(sock, "hello", 2*time.Second); err != nil {
		return false
	}
	_, err := Control(sock, "focus", 5*time.Second)
	return err == nil
}

// dataRoot is where the installation of binary keeps data and configuration, never its
// binaries' folder. It is computed from the binary alone: a Windows service account cannot
// read the receipt. It must match native.DataRoots.
func dataRoot(binary string) string {
	id := strings.TrimSuffix(filepath.Base(binary), filepath.Ext(binary))
	h, err := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		if pf := os.Getenv("ProgramFiles"); pf != "" && strings.HasPrefix(strings.ToLower(binary), strings.ToLower(pf)+string(filepath.Separator)) {
			if b := os.Getenv("ProgramData"); b != "" {
				return filepath.Join(b, "KXF", id)
			}
			return ""
		}
		if b := os.Getenv("LOCALAPPDATA"); b != "" {
			return filepath.Join(b, "KXF", "data", id)
		}
		return ""
	case "darwin":
		if err != nil {
			return ""
		}
		return filepath.Join(h, "Library", "Application Support", "KXF", id)
	}
	if err != nil {
		return ""
	}
	return filepath.Join(h, ".local", "share", "kxf-data", id)
}

// prepareData creates the data and configuration folders, tells the program where they are
// and returns the folder it starts in: the data folder, so that relative files never land
// beside the binary. Without them the program starts beside the binary, as before.
func prepareData(binary string) string {
	root := dataRoot(binary)
	if root == "" {
		return filepath.Dir(binary)
	}
	data, config := filepath.Join(root, "data"), filepath.Join(root, "config")
	for _, dir := range []string{data, config} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			fmt.Fprintln(os.Stderr, "kxf-launcher:", err)
			return filepath.Dir(binary)
		}
	}
	_ = os.Setenv("KXF_DATA_DIR", data)
	_ = os.Setenv("KXF_CONFIG_DIR", config)
	return data
}
