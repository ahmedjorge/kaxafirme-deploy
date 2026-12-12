package promote

import (
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/fsnotify/fsnotify"
)

const unitSep = "\x1f"

// watchEntry is one action of dev.watch.<name>.actions in promote.yml.
type watchEntry struct {
	Path, Target, Action, Service string
	Execs                         []string
}

var (
	reDevHeader = regexp.MustCompile(`^dev:\s*$`)
	reWatchLine = regexp.MustCompile(`^  watch:\s*$`)
	reWatchName = regexp.MustCompile(`^    ([a-zA-Z_][a-zA-Z0-9_-]*):\s*$`)
	reIndent2   = regexp.MustCompile(`^  [a-zA-Z_]`)
	reIndent4   = regexp.MustCompile(`^    [a-zA-Z_]`)
	reIndent6   = regexp.MustCompile(`^      [a-zA-Z_]`)
	reTop       = regexp.MustCompile(`^[a-zA-Z_]`)
	reActions   = regexp.MustCompile(`^      actions:\s*$`)
	reExecItem  = regexp.MustCompile(`^            - (.+)$`)
	reNewEntry  = regexp.MustCompile(`^        - path: (.+)$`)
	reFieldPath = regexp.MustCompile(`^          path: (.+)$`)
	reFieldAct  = regexp.MustCompile(`^          action: (.+)$`)
	reFieldTgt  = regexp.MustCompile(`^          target: (.+)$`)
	reFieldSvc  = regexp.MustCompile(`^          service: (.+)$`)
	reFieldExec = regexp.MustCompile(`^          exec:\s*$`)
)

// WatchNames lists the watcher groups under dev.watch (_promote_yml_dev_watch_names).
func WatchNames(yml string) []string {
	var names []string
	state := 0
	for _, l := range strings.Split(yml, "\n") {
		l = strings.TrimRight(l, "\r")
		switch state {
		case 0:
			if reDevHeader.MatchString(l) {
				state = 1
			}
		case 1:
			if reTop.MatchString(l) {
				state = 0
			}
			if reWatchLine.MatchString(l) {
				state = 2
			}
		case 2:
			if reIndent2.MatchString(l) && !strings.HasPrefix(l, "  watch:") {
				state = 1
				continue
			}
			if m := reWatchName.FindStringSubmatch(l); m != nil {
				names = append(names, m[1])
			}
		}
	}
	return names
}

// WatchEntries reads the actions of one watcher group (_promote_yml_dev_watch_entries).
func WatchEntries(yml, svc string) []watchEntry {
	var out []watchEntry
	cur := watchEntry{Action: "sync"}
	inExec, have := false, false
	flush := func() {
		if have && cur.Path != "" {
			out = append(out, cur)
		}
		cur, inExec, have = watchEntry{Action: "sync"}, false, false
	}
	state := 0
	for _, l := range strings.Split(yml, "\n") {
		l = strings.TrimRight(l, "\r")
		switch state {
		case 0:
			if reDevHeader.MatchString(l) {
				state = 1
			}
		case 1:
			if reTop.MatchString(l) {
				flush()
				state = 0
				continue
			}
			if reWatchLine.MatchString(l) {
				state = 2
			}
		case 2:
			if reIndent2.MatchString(l) && !strings.HasPrefix(l, "  watch:") {
				flush()
				state = 1
				continue
			}
			if l == "    "+svc+":" {
				state = 3
			}
		case 3:
			if reIndent4.MatchString(l) && l != "    "+svc+":" {
				flush()
				state = 2
				continue
			}
			if reIndent2.MatchString(l) {
				flush()
				state = 1
				continue
			}
			if reTop.MatchString(l) {
				flush()
				state = 0
				continue
			}
			if reActions.MatchString(l) {
				state = 4
			}
		case 4:
			if inExec {
				if m := reExecItem.FindStringSubmatch(l); m != nil {
					cur.Execs = append(cur.Execs, m[1])
					continue
				}
			}
			inExec = false
			switch {
			case reIndent6.MatchString(l):
				flush()
				state = 3
				continue
			case reIndent4.MatchString(l):
				flush()
				state = 2
				continue
			case reIndent2.MatchString(l):
				flush()
				state = 1
				continue
			case reTop.MatchString(l):
				flush()
				state = 0
				continue
			}
			if m := reNewEntry.FindStringSubmatch(l); m != nil {
				flush()
				cur, have = watchEntry{Path: m[1], Action: "sync"}, true
				continue
			}
			if !have {
				continue
			}
			switch {
			case reFieldPath.MatchString(l):
				cur.Path = reFieldPath.FindStringSubmatch(l)[1]
			case reFieldAct.MatchString(l):
				cur.Action = reFieldAct.FindStringSubmatch(l)[1]
			case reFieldTgt.MatchString(l):
				cur.Target = reFieldTgt.FindStringSubmatch(l)[1]
			case reFieldSvc.MatchString(l):
				cur.Service = reFieldSvc.FindStringSubmatch(l)[1]
			case reFieldExec.MatchString(l):
				inExec = true
			}
		}
	}
	if state == 4 {
		flush()
	}
	return out
}

// pathWithin reports whether changed is host itself or lives under it, ignoring "./" and trailing-slash
// spelling differences (inotify reported the path as written; fsnotify reports it cleaned).
func pathWithin(changed, host string) bool {
	ch, h := filepath.Clean(changed), filepath.Clean(host)
	return ch == h || strings.HasPrefix(ch, strings.TrimSuffix(h, string(filepath.Separator))+string(filepath.Separator))
}

// parseWatchSpec splits "host:container:action" ("-" means no container path; action defaults to sync).
func parseWatchSpec(spec string) (host, ctr, action string) {
	host, rest, _ := strings.Cut(spec, ":")
	if strings.Contains(rest, ":") {
		ctr, action, _ = strings.Cut(rest, ":")
	} else {
		ctr, action = rest, "sync"
	}
	if ctr == "-" {
		ctr = ""
	}
	return
}

type pathSpec struct {
	spec    string
	execs   []string
	service string
}

// CmdWatch implements `promote watch [<name>] [options]`.
func (c *Ctx) CmdWatch(args []string) int {
	if wantsHelpFirst(args) {
		c.Printf("%s", watchHelp)
		return 0
	}
	name := ""
	if first := argAt(args, 0); first != "" && !strings.HasPrefix(first, "-") {
		name, args = first, args[1:]
	}
	service, customCompose := "", ""
	interval := 2
	var specs []pathSpec
	var execCmds []string
	for i := 0; i < len(args); {
		switch args[i] {
		case "--service":
			service, i = argAt(args, i+1), i+2
		case "--path":
			specs, i = append(specs, pathSpec{spec: argAt(args, i+1)}), i+2
		case "--exec":
			execCmds, i = append(execCmds, argAt(args, i+1)), i+2
		case "--interval":
			if n, err := strconv.Atoi(argAt(args, i+1)); err == nil && n > 0 {
				interval = n
			}
			i += 2
		case "--compose-files":
			customCompose, i = argAt(args, i+1), i+2
		default:
			i++
		}
	}
	yml, _ := c.ReadFile("promote.yml")
	if name != "" && len(specs) == 0 {
		if service == "" {
			service = name
		}
		for _, e := range WatchEntries(yml, name) {
			if e.Path == "" {
				continue
			}
			specs = append(specs, pathSpec{spec: e.Path + ":" + e.Target + ":" + e.Action, execs: e.Execs, service: e.Service})
		}
	}
	if service == "" && len(specs) == 0 {
		names := WatchNames(yml)
		if len(names) == 0 {
			c.Error("No watchers under 'dev.watch:' in promote.yml.")
			c.Exit(1)
		}
		c.Header("Watch Mode — all watchers")
		stop := make(chan struct{})
		var wg sync.WaitGroup
		for _, n := range names {
			c.Info("Starting watcher: %s", n)
			wg.Add(1)
			go func(n string) {
				defer wg.Done()
				sub := *c
				sub.watchStop = stop
				Guard(func() int { return sub.CmdWatch([]string{n}) })
			}(n)
		}
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
		go func() { <-sig; close(stop) }()
		wg.Wait()
		signal.Stop(sig)
		return 0
	}
	if service == "" {
		c.Error("--service is required (or define a named watcher in promote.yml under dev.watch:)")
		c.Exit(1)
	}
	if len(specs) == 0 {
		c.Error("No path entries found (check promote.yml dev.watch:%s:actions:)", service)
		c.Exit(1)
	}
	c.EnsureDockerContext()
	stage := c.currentStage()
	if stage == "" {
		stage = "main"
	}
	envFile := ""
	for _, f := range []string{".env." + stage, ".env.local", ".env", "stack.env"} {
		if c.Exists(f) {
			envFile = f
			break
		}
	}
	var composeArgs []string
	for _, f := range c.ComposeFiles {
		composeArgs = append(composeArgs, "-f", f)
	}
	if customCompose != "" {
		composeArgs = nil
		for _, f := range strings.Split(customCompose, ",") {
			if f = strings.TrimSpace(f); f != "" && c.Exists(f) {
				composeArgs = append(composeArgs, "-f", f)
			}
		}
	}
	project := c.projectName()
	dc := func(a ...string) (string, int) {
		base := []string{"--config", c.Dir, "compose", "-p", project}
		if envFile != "" {
			base = append(base, "--env-file", envFile)
		}
		return c.Output("docker", append(append(base, composeArgs...), a...)...)
	}
	dcRun := func(a ...string) int {
		base := []string{"--config", c.Dir, "compose", "-p", project}
		if envFile != "" {
			base = append(base, "--env-file", envFile)
		}
		return c.Run("docker", append(append(base, composeArgs...), a...)...)
	}
	containerID := func(svc string) string {
		out, _ := dc("ps", "-q", svc)
		return strings.TrimSpace(strings.SplitN(out, "\n", 2)[0])
	}
	cid := containerID(service)
	if cid == "" {
		c.Error("Service '%s' is not running. Start it first with 'bin/promote dev'.", service)
		c.Exit(1)
	}
	c.Header("Watch Mode — " + service)
	c.Info("Container: %s", cid)
	for _, s := range specs {
		lbl := s.service
		if lbl == "" {
			lbl = service
		}
		c.Info("  path   : %s  [service: %s]", s.spec, lbl)
		for _, e := range s.execs {
			c.Info("    exec : %s", e)
		}
	}
	if len(execCmds) > 0 {
		c.Info("  exec (global): %s", strings.Join(execCmds, " "))
	}

	runExecs := func(svc string, per []string) {
		cmds := per
		if len(cmds) == 0 {
			cmds = execCmds
		}
		for _, cmd := range cmds {
			c.Step("Exec", fmt.Sprintf("[%s] %s", svc, cmd))
			if code := dcRun("exec", "-T", svc, "sh", "-c", cmd); code != 0 {
				c.Warn("exec failed (exit %d): %s", code, cmd)
			}
		}
	}
	restart := func(svc string) {
		c.Step("Restart", svc)
		if dcRun("restart", svc) != 0 {
			c.Warn("restart failed for %s", svc)
		}
		if svc == service {
			cid = containerID(service)
		}
	}
	recreate := func(svc string) {
		c.Step("Recreate", svc)
		if dcRun("up", "-d", "--force-recreate", "--no-deps", svc) != 0 {
			c.Warn("recreate failed for %s", svc)
		}
		if svc == service {
			cid = containerID(service)
		}
	}
	rebuild := func(svc string) {
		c.Step("Rebuild", svc)
		if dcRun("build", svc) != 0 || dcRun("up", "-d", "--no-deps", svc) != 0 {
			c.Warn("rebuild failed for %s", svc)
		}
		if svc == service {
			cid = containerID(service)
		}
	}
	cp := func(host, ctr, svc string) {
		if id := containerID(svc); id != "" {
			if !c.Succeeds("docker", "cp", host, id+":"+ctr) {
				c.Warn("docker cp failed: %s", host)
			}
		} else {
			c.Warn("docker cp failed: %s", host)
		}
	}

	onChange := func(changed string) {
		label := changed
		if label == "" {
			label = "(unknown path)"
		}
		c.Step("Change detected", label)
		var rebuilt []string
		for _, s := range specs {
			host, ctr, action := parseWatchSpec(s.spec)
			eff := s.service
			if eff == "" {
				eff = service
			}
			if changed != "" && !pathWithin(changed, host) {
				continue
			}
			switch action {
			case "sync":
				if ctr == "" {
					continue
				}
				if id := containerID(eff); id != "" {
					c.Info("sync → %s:%s", eff, ctr)
					if !c.Succeeds("docker", "cp", host, id+":"+ctr) {
						c.Warn("docker cp failed: %s", host)
					}
				}
			case "sync+restart":
				if ctr != "" {
					cp(host, ctr, eff)
				}
				restart(eff)
			case "sync+exec":
				if ctr != "" {
					cp(host, ctr, eff)
				}
				runExecs(eff, s.execs)
			case "restart":
				restart(eff)
			case "exec":
				runExecs(eff, s.execs)
			case "exec+restart":
				runExecs(eff, s.execs)
				restart(eff)
			case "rebuild":
				if !slices.Contains(rebuilt, eff) {
					rebuild(eff)
					rebuilt = append(rebuilt, eff)
				}
			case "recreate":
				recreate(eff)
			case "touch":
				if ctr == "" {
					continue
				}
				id := containerID(eff)
				if id == "" {
					continue
				}
				target := ctr
				if changed != "" && filepath.Clean(changed) != filepath.Clean(host) {
					rel := strings.TrimPrefix(filepath.ToSlash(filepath.Clean(changed)), filepath.ToSlash(filepath.Clean(host)))
					if !strings.HasPrefix(rel, "/") {
						rel = "/" + rel
					}
					target = strings.TrimSuffix(ctr, "/") + rel
				}
				c.Step("Touch", fmt.Sprintf("[%s] %s", eff, target))
				if !c.Succeeds("docker", "exec", id, "touch", target) {
					c.Warn("touch failed: %s", target)
				}
			default:
				c.Warn("Unknown action '%s'", action)
			}
		}
	}

	var hostPaths []string
	for _, s := range specs {
		host, _, _ := parseWatchSpec(s.spec)
		hostPaths = append(hostPaths, host)
	}
	c.Info("Watching %d path(s)...", len(hostPaths))
	c.watchLoop(hostPaths, time.Duration(interval)*time.Second, onChange)
	return 0
}

// watchLoop reports changed files under hostPaths until interrupted. File events come from fsnotify
// (inotify, FSEvents or ReadDirectoryChangesW); when it is unavailable it polls content hashes.
func (c *Ctx) watchLoop(paths []string, interval time.Duration, onChange func(string)) {
	stop := c.watchStop
	if stop == nil {
		ch := make(chan struct{})
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
		go func() { <-sig; close(ch) }()
		defer signal.Stop(sig)
		stop = ch
	}
	if w, err := fsnotify.NewWatcher(); err == nil {
		defer w.Close()
		ok := true
		for _, p := range paths {
			if err := addRecursive(w, p); err != nil {
				ok = false
			}
		}
		if ok {
			c.Info("Backend: fsnotify (event mode) — Ctrl+C to stop")
			c.Println("")
			c.eventLoop(w, stop, onChange)
			return
		}
	}
	c.Warn("File events unavailable — using polling")
	c.Info("Backend: polling every %ds — Ctrl+C to stop", int(interval.Seconds()))
	c.Println("")
	c.pollLoop(paths, interval, stop, onChange)
}

func addRecursive(w *fsnotify.Watcher, p string) error {
	st, err := os.Stat(p)
	if err != nil {
		return err
	}
	if !st.IsDir() {
		return w.Add(filepath.Dir(p))
	}
	return filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			return w.Add(path)
		}
		return nil
	})
}

func (c *Ctx) eventLoop(w *fsnotify.Watcher, stop <-chan struct{}, onChange func(string)) {
	const debounce = 200 * time.Millisecond
	for {
		select {
		case <-stop:
			return
		case ev, ok := <-w.Events:
			if !ok {
				return
			}
			burst := map[string]bool{}
			var order []string
			add := func(e fsnotify.Event) {
				if e.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Remove|fsnotify.Rename) == 0 {
					return
				}
				if e.Op&fsnotify.Create != 0 {
					if st, err := os.Stat(e.Name); err == nil && st.IsDir() {
						_ = addRecursive(w, e.Name)
					}
				}
				if !burst[e.Name] {
					burst[e.Name] = true
					order = append(order, e.Name)
				}
			}
			add(ev)
			timer := time.NewTimer(debounce)
		collect:
			for {
				select {
				case e := <-w.Events:
					add(e)
					if !timer.Stop() {
						<-timer.C
					}
					timer.Reset(debounce)
				case <-timer.C:
					break collect
				case <-stop:
					timer.Stop()
					return
				}
			}
			for _, p := range order {
				onChange(p)
			}
		case err := <-w.Errors:
			if err != nil {
				c.Warn("watch error: %v", err)
			}
		}
	}
}

func fileHash(p string) string {
	f, err := os.Open(p)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	io.Copy(h, f)
	return fmt.Sprintf("%x", h.Sum(nil))
}

func (c *Ctx) pollLoop(paths []string, interval time.Duration, stop <-chan struct{}, onChange func(string)) {
	sums := map[string]string{}
	marks := map[string]time.Time{}
	for _, p := range paths {
		st, err := os.Stat(p)
		if err != nil {
			continue
		}
		if st.IsDir() {
			marks[p] = time.Now().Add(-time.Second)
		} else {
			sums[p] = fileHash(p)
		}
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
		}
		for _, p := range paths {
			st, err := os.Stat(p)
			if err != nil {
				continue
			}
			if !st.IsDir() {
				if cur := fileHash(p); cur != sums[p] {
					sums[p] = cur
					onChange(p)
				}
				continue
			}
			since := marks[p]
			var changed []string
			_ = filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
				if err == nil && !d.IsDir() {
					if info, e := d.Info(); e == nil && info.ModTime().After(since) {
						changed = append(changed, path)
					}
				}
				return nil
			})
			if len(changed) > 0 {
				marks[p] = time.Now()
				for _, f := range changed {
					onChange(f)
				}
			}
		}
	}
}
