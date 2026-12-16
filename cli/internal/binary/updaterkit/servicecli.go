package updaterkit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"text/tabwriter"
	"time"
)

// ServiceUsage is the help of `kxf service`.
const ServiceUsage = `kxf service COMMAND [INSTALLATION...]
  list                       KXF applications and services installed on this computer
  status [ID...]             state, version and available update (all without ID)
  start|stop|restart ID...   the service (or the application, when it has no service)
  update [ID...|--all]       install the available update now (all with --all or no ID)
  check                      ask the KXF Updater to look for updates now
  logs ID [-f] [-n LINES]    the service log in the terminal (-f follows it)
  open ID                    open the application (through the KXF Launcher)
  control ID CMD             kxf-control/1: hello, status, stop, reload, focus, logs
  uninstall ID               start the uninstaller
ID: kxf-<project>-<target>, the target or the title (case-insensitive).
PT: Gerir as aplicações e serviços KaxaFirme (KXF) instalados neste computador.
`

// ServiceCLI is `kxf service`: the installed KXF applications and services in the terminal.
// It is in the full kxf CLI and in the kxf that the installers put in the PATH.
func ServiceCLI(args []string, out, errw io.Writer) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprint(out, ServiceUsage)
		if len(args) == 0 {
			return 2
		}
		return 0
	}
	u := newUpdater(logFile(stateDir()), true)
	if args[0] == "__ids" { // shell completion
		for _, r := range u.Sys.Receipts() {
			fmt.Fprintln(out, r.ID(), r.Spec.Target)
		}
		return 0
	}
	if err := serviceCommand(u, args[0], args[1:], out); err != nil {
		fmt.Fprintln(errw, "kxf service:", err)
		return 1
	}
	return 0
}

func serviceCommand(u *Updater, cmd string, args []string, out io.Writer) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	switch cmd {
	case "list", "ls":
		return listApps(u.Inventory(ctx, false), out, false)
	case "status":
		apps := u.Inventory(ctx, true)
		if len(args) > 0 {
			var picked []App
			for _, a := range args {
				r, err := find(u, a)
				if err != nil {
					return err
				}
				for _, x := range apps {
					if x.ID == r.ID() {
						picked = append(picked, x)
					}
				}
			}
			apps = picked
		}
		return listApps(apps, out, true)
	case "start", "stop", "restart":
		if len(args) == 0 {
			return fmt.Errorf("usage: kxf service %s ID...", cmd)
		}
		for _, a := range args {
			r, err := find(u, a)
			if err != nil {
				return err
			}
			action := cmd + "-service"
			if r.Service == "" {
				action = map[string]string{"start": "open", "stop": "stop-app", "restart": "restart-app"}[cmd]
			} else if cmd == "stop" {
				// Gracefully first (kxf-control/1), then by the service manager.
				_, _ = Control(ControlPath(r.ID(), "service"), "stop", 5*time.Second)
			}
			if err = u.Control(r.ID(), action); err != nil {
				return fmt.Errorf("%s: %w", r.ID(), err)
			}
			fmt.Fprintf(out, "%s: %s\n", r.ID(), map[string]string{"start": "started", "stop": "stopped", "restart": "restarted"}[cmd])
		}
		return nil
	case "update":
		var ids []string
		if len(args) == 0 || (len(args) == 1 && args[0] == "--all") {
			for _, a := range u.Inventory(ctx, true) {
				if a.Available {
					ids = append(ids, a.ID)
				}
			}
			if len(ids) == 0 {
				fmt.Fprintln(out, "everything is up to date")
				return nil
			}
		}
		for _, a := range args {
			if a == "--all" {
				continue
			}
			r, err := find(u, a)
			if err != nil {
				return err
			}
			ids = append(ids, r.ID())
		}
		for _, id := range ids {
			before := versionOf(u, id)
			err := u.UpdateNow(ctx, id, cliDelegate)
			if errors.Is(err, errDelegated) {
				fmt.Fprintf(out, "%s: sent to the KXF Updater service; waiting…\n", id)
				err = waitVersion(ctx, u, id, before)
			}
			if err != nil {
				return fmt.Errorf("%s: %w", id, err)
			}
			if v := versionOf(u, id); v != before {
				fmt.Fprintf(out, "%s: %s -> %s\n", id, before, v)
			} else {
				fmt.Fprintf(out, "%s: up to date (%s)\n", id, v)
			}
		}
		return nil
	case "check":
		if err := u.Trigger(); err != nil {
			return err
		}
		fmt.Fprintln(out, "the KXF Updater checks for updates now")
		return nil
	case "logs":
		return showLogs(u, args, out)
	case "open":
		if len(args) != 1 {
			return errors.New("usage: kxf service open ID")
		}
		r, err := find(u, args[0])
		if err != nil {
			return err
		}
		return u.Control(r.ID(), "open")
	case "control":
		if len(args) != 2 {
			return errors.New("usage: kxf service control ID hello|status|stop|reload|focus|logs")
		}
		r, err := find(u, args[0])
		if err != nil {
			return err
		}
		var last error
		for _, role := range []string{"app", "service", "tray"} {
			data, err := Control(ControlPath(r.ID(), role), args[1], 30*time.Second)
			if err == nil {
				var v any
				_ = json.Unmarshal(data, &v)
				b, _ := json.MarshalIndent(map[string]any{"role": role, "data": v}, "", "  ")
				fmt.Fprintln(out, string(b))
				return nil
			}
			last = err
		}
		return fmt.Errorf("%s does not answer on its control socket: %v", r.ID(), last)
	case "uninstall":
		if len(args) != 1 {
			return errors.New("usage: kxf service uninstall ID")
		}
		r, err := find(u, args[0])
		if err != nil {
			return err
		}
		return u.Control(r.ID(), "uninstall")
	}
	return fmt.Errorf("unknown command: %s (kxf service help)", cmd)
}

// find resolves an installation from its ID, target or title.
func find(u *Updater, key string) (Receipt, error) {
	var hits []Receipt
	for _, r := range u.Sys.Receipts() {
		if strings.EqualFold(r.ID(), key) || strings.EqualFold(r.Spec.Target, key) || strings.EqualFold(r.title(), key) {
			hits = append(hits, r)
		}
	}
	switch len(hits) {
	case 1:
		return hits[0], nil
	case 0:
		return Receipt{}, fmt.Errorf("installation not found: %s (kxf service list)", key)
	}
	return Receipt{}, fmt.Errorf("%s matches several installations; use the ID (kxf service list)", key)
}

func versionOf(u *Updater, id string) string {
	for _, r := range u.Sys.Receipts() {
		if r.ID() == id {
			return r.Spec.Version
		}
	}
	return ""
}

func waitVersion(ctx context.Context, u *Updater, id, before string) error {
	for versionOf(u, id) == before {
		select {
		case <-ctx.Done():
			return errors.New(text("service-timeout"))
		case <-time.After(3 * time.Second):
		}
	}
	return nil
}

func listApps(apps []App, out io.Writer, online bool) error {
	if len(apps) == 0 {
		fmt.Fprintln(out, "no KXF applications installed")
		return nil
	}
	sort.Slice(apps, func(i, j int) bool { return apps[i].ID < apps[j].ID })
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	header := "ID\tTITLE\tVERSION\tMODE\tAPP\tSERVICE"
	if online {
		header += "\tUPDATE\tPOLICY"
	}
	fmt.Fprintln(w, header)
	state := func(on bool) string {
		if on {
			return "running"
		}
		return "stopped"
	}
	for _, a := range apps {
		app, svc := "-", "-"
		if a.Mode != "service" {
			app = state(a.Running)
		}
		if a.HasService {
			svc = state(a.ServiceRunning)
		}
		line := fmt.Sprintf("%s\t%s\t%s\t%s\t%s\t%s", a.ID, a.Title, a.Version, a.Mode, app, svc)
		if online {
			upd := "up to date"
			switch {
			case !a.Updates:
				upd = "no updates"
			case a.Available:
				upd = "available " + a.Latest
			case a.Error != "":
				upd = "offline"
			}
			line += "\t" + upd + "\t" + a.Policy
		}
		fmt.Fprintln(w, line)
	}
	return w.Flush()
}

// showLogs prints the service log: journalctl (Linux), the service log file (Windows,
// macOS) or the path the program reports (kxf-control/1 logs).
func showLogs(u *Updater, args []string, out io.Writer) error {
	var key string
	follow, lines := false, "200"
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-f", "--follow":
			follow = true
		case "-n", "--lines":
			if i+1 < len(args) {
				i++
				lines = args[i]
			}
		default:
			key = args[i]
		}
	}
	if key == "" {
		return errors.New("usage: kxf service logs ID [-f] [-n LINES]")
	}
	r, err := find(u, key)
	if err != nil {
		return err
	}
	if done, err := journal(r, lines, follow, out); done {
		return err
	}
	path := ""
	if c, ok := u.Sys.(controller); ok {
		path = c.LogPath(r)
	}
	if path == "" {
		for _, role := range []string{"service", "app"} {
			if data, err := Control(ControlPath(r.ID(), role), "logs", 5*time.Second); err == nil {
				var p string
				if json.Unmarshal(data, &p) == nil && p != "" {
					path = p
					break
				}
			}
		}
	}
	if path == "" {
		return fmt.Errorf("%s has no log known to KXF", r.ID())
	}
	fmt.Fprintln(out, "==>", path)
	return tail(path, lines, follow, out)
}

func tail(path, lines string, follow bool, out io.Writer) error {
	n := 200
	fmt.Sscan(lines, &n)
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	all := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(all) > n {
		all = all[len(all)-n:]
	}
	fmt.Fprintln(out, strings.Join(all, "\n"))
	if !follow {
		return nil
	}
	offset := int64(len(b))
	for {
		time.Sleep(time.Second)
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		info, _ := f.Stat()
		if info != nil && info.Size() < offset {
			offset = 0 // rotated
		}
		_, _ = f.Seek(offset, io.SeekStart)
		n, _ := io.Copy(out, f)
		offset += n
		f.Close()
	}
}
