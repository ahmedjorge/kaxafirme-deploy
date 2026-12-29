package binary

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"kaxafirme/kxf/internal/binary/native"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const help = `kxf bin build|release|publish|clean|install|uninstall|installer|unlock|control ['*'|target...]
  -p, --platform OS[-ARCH][,OS-ARCH...] (repeatable; windows, linux, mac)
  --jobs N       maximum simultaneous builds (default: min(4, CPU count))
  --build        rebuild before installation
  --reinstall    replace an existing installation
  --debug        android targets: build the debug APK
  --purge        uninstall: also remove the data and configuration (kept by default)
  --start [-- ARGS]  build: run the host platform's binary when the build ends;
                 install: open the installed application
  --force        stop a bin command of this project still holding the lock
unlock stops a running bin command of this project and removes its lock (~/kaxf-apps/releases/<project>/.kxf-lock).
control TARGET hello|status|stop|reload|focus|logs talks to the --start instance (kxf-control/1).
  --mode application|service|both (when installer.flexible is true)
  --kind native|web|cli  installer flavours (repeatable; default: native)
  --installer    the native installer (default; --no-installer turns it off)
  --installer-web, --installer-cli
                 also build (and, in release/publish, upload) those installers (combinable)
  --update-immediately|--update-on-restart|--update-on-demand [TARGET...]
                 release/publish: update policy of this release, for the targets
                 named (or, without targets, for every other target)
installer creates -installer (native windows), -installer-web (browser wizard) and -installer-cli.
PT: Compilar, assinar, publicar, limpar, instalar e desinstalar binários.
EN: Build, sign, release, clean, install and uninstall binaries.
Targets with scripts (libraries, packages) run their own commands and are only selected by name.
Configuration: kaxf.yml, kaxf.yaml, kxf.yml or kxf.yaml in the current directory.
`

type options struct {
	action           string
	names, platforms []string
	jobs             int
	build, reinstall bool
	purge            bool
	debug            bool // android targets: the debug variant
	mode             string
	kinds            []string
	// native is the native installer (on by default; --no-installer turns it off); extra
	// are the variants asked with --installer-web and --installer-cli.
	native bool
	extra  []string
	// start runs the built binary of the host platform after the build (build --start), or opens
	// the installed application (install --start), with the arguments given after "--".
	// force stops a bin command of the project still holding the lock.
	force     bool
	start     bool
	startArgs []string
	// policies override the update policy of the release (--update-*): per target, and under
	// "" for the targets not named (a flag given without targets).
	policies map[string]string
}

func parse(args []string) (options, error) {
	o := options{jobs: min(4, runtime.NumCPU()), native: true}
	if len(args) == 0 {
		return o, errors.New(tr("action required"))
	}
	o.action = args[0]
	for i := 1; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "--platform=") {
			name, v, _ := strings.Cut(a, "=")
			args = append(append(append([]string{}, args[:i]...), name, v), args[i+1:]...)
			a = args[i]
		}
		if a == "--" {
			o.startArgs = append(o.startArgs, args[i+1:]...)
			break
		}
		switch a {
		case "--platform", "--plataform", "-p", "--jobs", "--mode", "--kind":
			if i+1 >= len(args) {
				return o, fmt.Errorf(tr("%s requires a value"), a)
			}
			i++
			v := args[i]
			switch a {
			case "--jobs":
				n, e := strconv.Atoi(v)
				if e != nil || n < 1 {
					return o, fmt.Errorf(tr("invalid jobs: %s"), v)
				}
				o.jobs = n
			case "--mode":
				o.mode = v
			case "--kind":
				for _, k := range strings.Split(v, ",") {
					if !slices.Contains(installerKinds, k) {
						return o, fmt.Errorf(tr("invalid installer kind: %s; use native, web or cli"), k)
					}
					if !slices.Contains(o.kinds, k) {
						o.kinds = append(o.kinds, k)
					}
				}
			default:
				o.platforms = append(o.platforms, strings.Split(v, ",")...)
			}
		case "--build":
			o.build = true
		case "--start":
			o.start = true
		case "--force":
			o.force = true
		case "--debug":
			o.debug = true
		case "--purge":
			o.purge = true
		case "--reinstall":
			o.reinstall = true
		case "--installer", "--installers", "--installer-native":
			o.native = true
		case "--no-installer", "--no-installers":
			o.native = false
		case "--installer-web", "--installer-cli":
			if k := strings.TrimPrefix(a, "--installer-"); !slices.Contains(o.extra, k) {
				o.extra = append(o.extra, k)
			}
		case "--update-immediately", "--update-on-restart", "--update-on-demand":
			// The targets that follow (until the next option) take this policy; without
			// targets it applies to every target released.
			p := updateFlags[a]
			if o.policies == nil {
				o.policies = map[string]string{}
			}
			var named []string
			for i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				i++
				named = append(named, args[i])
			}
			if len(named) == 0 {
				named = []string{""}
			}
			for _, n := range named {
				if q, ok := o.policies[n]; ok && q != p {
					if n == "" {
						return o, errors.New(tr("only one --update-* option may be given without targets"))
					}
					return o, fmt.Errorf(tr("target %s has two update policies"), n)
				}
				o.policies[n] = p
			}
		default:
			if strings.HasPrefix(a, "-") {
				return o, fmt.Errorf(tr("unknown option: %s"), a)
			}
			o.names = append(o.names, a)
		}
	}
	switch o.action {
	case "build", "release", "publish", "clean", "install", "uninstall", "installer", "unlock", "control":
	default:
		return o, fmt.Errorf(tr("unknown bin action: %s"), o.action)
	}
	if o.mode != "" && o.mode != "application" && o.mode != "service" && o.mode != "both" {
		return o, fmt.Errorf(tr("invalid installation mode: %s"), o.mode)
	}
	if (o.start || len(o.startArgs) > 0) && o.action != "build" && o.action != "install" {
		return o, errors.New(tr("--start applies to build and install"))
	}
	if len(o.startArgs) > 0 && !o.start {
		return o, errors.New(tr("arguments after -- need --start"))
	}
	if len(o.policies) > 0 && o.action != "release" && o.action != "publish" {
		return o, errors.New(tr("--update-* options apply to release and publish"))
	}
	if o.purge && o.action != "uninstall" {
		return o, errors.New(tr("--purge is only used by uninstall"))
	}
	if (o.action == "install" || o.action == "uninstall") && len(o.platforms) > 0 {
		return o, errors.New(tr("install/uninstall use the host platform"))
	}
	return o, nil
}

// updateFlags map the release options to the update policies of kxf-update.json.
var updateFlags = map[string]string{"--update-immediately": "auto", "--update-on-restart": "auto-later", "--update-on-demand": "user-decide"}

// installerSet is the installer flavours to build: --kind when given, otherwise the native
// installer (unless --no-installer) plus the variants asked with --installer-web/-cli.
func (o options) installerSet() []string {
	if len(o.kinds) > 0 {
		return o.kinds
	}
	var kinds []string
	if o.native {
		kinds = append(kinds, "native")
	}
	return append(kinds, o.extra...)
}

// complete prints completion candidates for the shell script (`kxf bin __complete KIND`).
// Errors are silent: a directory without a manifest simply has no targets.
func complete(kind string, out io.Writer) int {
	switch kind {
	case "actions":
		fmt.Fprintln(out, "build release publish clean install uninstall installer unlock control")
	case "platforms":
		fmt.Fprintln(out, "linux-amd64 linux-arm64 windows-amd64 windows-arm64 darwin-amd64 darwin-arm64 linux windows mac")
	case "modes":
		fmt.Fprintln(out, "application service both")
	case "kinds":
		fmt.Fprintln(out, "native web cli")
	case "targets":
		dir, err := os.Getwd()
		if err != nil {
			return 0
		}
		c, err := load(dir)
		if err != nil {
			return 0
		}
		names := make([]string, 0, len(c.Bin.Targets))
		for n := range c.Bin.Targets {
			names = append(names, n)
		}
		sort.Strings(names)
		fmt.Fprintln(out, strings.Join(names, " "))
	}
	return 0
}

func Run(args []string, env func(string) string, in io.Reader, out, stderr io.Writer) int {
	if len(args) == 2 && args[0] == "__complete" {
		return complete(args[1], out)
	}
	for _, a := range args {
		if a == "--help" || a == "-h" {
			fmt.Fprint(out, tr(help))
			return 0
		}
	}
	o, err := parse(args)
	if err == nil && o.action == "unlock" {
		var dir string
		var c Config
		if dir, err = os.Getwd(); err == nil {
			if c, err = load(dir); err == nil {
				err = unlockCommand(c, out)
			}
		}
	} else if err == nil {
		var dir string
		dir, err = os.Getwd()
		if err == nil {
			err = execute(dir, o, env, in, out, stderr)
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, "kxf bin:", err)
		return 1
	}
	return 0
}
func execute(dir string, o options, env func(string) string, in io.Reader, out, stderr io.Writer) error {
	c, err := load(dir)
	if err != nil {
		return err
	}
	if o.action == "control" {
		return controlCommand(dir, c, o.names, out)
	}
	names, err := targets(c, o.names)
	if err != nil {
		return err
	}
	scripted, names := splitScripts(c, names)
	if len(scripted) > 0 {
		if err := runScripts(dir, c, scripted, o, in, out, stderr); err != nil || len(names) == 0 {
			return err
		}
	}
	android, names, err := splitAndroid(c, names, o, out)
	if err != nil {
		return err
	}
	if len(android) > 0 {
		if o.start {
			return errors.New(tr("--start does not apply to android targets"))
		}
		unlockAndroid, err := lock(c, o.force)
		if err != nil {
			return err
		}
		err = runAndroid(dir, c, android, o, env, in, out, stderr)
		unlockAndroid()
		if err != nil || len(names) == 0 {
			return err
		}
	} else if len(names) == 0 {
		return nil
	}
	if o.action == "uninstall" {
		for _, n := range names {
			if err := uninstall(c, n, o.purge, out); err != nil {
				return err
			}
		}
		return nil
	}
	unlock, err := lock(c, o.force)
	if err != nil {
		return err
	}
	defer unlock()
	if o.action == "clean" {
		return clean(dir, c, names, o.platforms)
	}
	v, err := version(dir)
	if err != nil {
		return err
	}
	if err = installOutput(c, v); err != nil {
		return err
	}
	jobs, err := matrix(c, names, o.platforms, o.action == "install")
	if err != nil {
		return err
	}
	if o.action == "install" {
		for _, j := range jobs {
			spec := specification(c, v, j.Name)
			if native.Exists(spec) && !o.reinstall {
				return errors.New(tr("already installed; use --reinstall"))
			}
			if o.mode != "" && !spec.Flexible && o.mode != spec.Mode {
				return fmt.Errorf(tr("installer mode is fixed: %s"), spec.Mode)
			}
		}
	}
	if o.action == "build" || o.action == "publish" || o.build {
		if err = buildAll(dir, c, v, jobs, o.jobs, env, out, stderr, true); err != nil {
			return err
		}
	}
	if o.action == "release" || o.action == "publish" || o.action == "installer" || o.action == "install" {
		if err = buildAll(dir, c, v, jobs, o.jobs, env, out, stderr, false); err != nil {
			return err
		}
	}
	// release and publish carry the installers: the native one by default (--no-installer
	// turns it off), web and cli on request.
	if o.action == "release" || o.action == "publish" {
		for _, j := range jobs {
			if kinds := o.installerSet(); len(kinds) > 0 {
				if err = installer(dir, c, v, j, kinds, env, out, stderr); err != nil {
					return err
				}
			}
		}
	}
	if o.start && o.action == "build" {
		// The binary may run for a long time: the next bin command must not wait for it.
		return startBuilt(dir, c, v, jobs, o.startArgs, unlock, in, out, stderr)
	}
	switch o.action {
	case "release", "publish":
		for n := range o.policies {
			if n != "" && !slices.Contains(names, n) {
				return fmt.Errorf(tr("--update-* names %s, which is not being released"), n)
			}
		}
		return release(dir, c, v, jobs, o.policies, env, out, stderr)
	case "installer":
		kinds := o.installerSet()
		if len(kinds) == 0 {
			return errors.New(tr("no installer selected; drop --no-installer or add --installer-web/--installer-cli"))
		}
		for _, j := range jobs {
			if err = installer(dir, c, v, j, kinds, env, out, stderr); err != nil {
				return err
			}
		}
	case "install":
		for _, j := range jobs {
			if err = install(dir, c, v, j, o, env, out, stderr); err != nil {
				return err
			}
			if o.start {
				if err = startInstalled(specification(c, v, j.Name), o.startArgs, out); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// startBuilt runs the binary just built for this computer (build --start) in the foreground,
// with the terminal attached, and returns its failure. Only one instance per target runs: the
// kxf that started the previous one listens on a control socket, and the new build tells it
// to end its binary (with its children) before starting; instances without a socket (older
// kxf, killed kxf) are found by PID and stopped. The project lock is held until the new
// instance owns the socket, so two builds cannot start together.
func startBuilt(dir string, c Config, v string, jobs []job, args []string, unlock func(), in io.Reader, out, stderr io.Writer) error {
	host := Platform{OS: runtime.GOOS, Arch: runtime.GOARCH}
	var found []job
	for _, j := range jobs {
		if j.Platform == host {
			found = append(found, j)
		}
	}
	if len(found) != 1 {
		return fmt.Errorf(tr("--start needs exactly one target built for this computer (%s); found %d"), host.String(), len(found))
	}
	name := found[0].Name
	path := filepath.Join(releases(c), v, artifact(c, name, v, host))
	pidFile := filepath.Join(releases(c), ".kxf-start", name+"-"+host.String()+".pid")
	sock := startSocket(dir, name, host)
	if askToStop(sock) {
		fmt.Fprintln(out, tr("the instance started before was stopped"))
	}
	for _, pid := range previousInstances(releases(c), artifact(c, name, "*", host), pidFile) {
		fmt.Fprintf(out, tr("stopping the instance started before (pid %d)")+"\n", pid)
		if gracefulStop(controlSocket(dir, name, host), pid, 15*time.Second) {
			continue
		}
		if err := stopInstance(pid); err != nil {
			return err
		}
	}
	_ = os.Remove(sock)
	listener, err := net.Listen("unix", sock)
	if err != nil {
		return fmt.Errorf(tr("cannot open the --start control socket %s: %w"), sock, err)
	}
	defer listener.Close()
	fmt.Fprintf(out, tr("starting %s")+"\n", path)
	ctl := controlSocket(dir, name, host)
	_ = os.Remove(ctl)
	cmd := exec.Command(path, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "KXF_CONTROL="+ctl) // kxf-control/1
	cmd.Stdin, cmd.Stdout, cmd.Stderr = in, out, stderr
	ownGroup(cmd)
	adoptOrphans()
	if err = cmd.Start(); err != nil {
		return err
	}
	pid := cmd.Process.Pid
	defer stopOrphans()
	_ = os.MkdirAll(filepath.Dir(pidFile), 0o700)
	_ = os.WriteFile(pidFile, []byte(strconv.Itoa(pid)), 0o600)
	defer os.Remove(pidFile)
	unlock() // the binary may run for a long time: the next bin command must not wait for it
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	// A newer build asks, through the socket, for this instance to end.
	replaced := make(chan net.Conn, 1)
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			line, _ := bufio.NewReader(io.LimitReader(conn, 64)).ReadString('\n')
			if strings.TrimSpace(line) == "stop" {
				replaced <- conn
				return
			}
			conn.Close()
		}
	}()
	// Ctrl+C reaches the binary from the terminal; a termination of kxf ends it too.
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)
	for {
		select {
		case err := <-exited:
			if interrupted(err) {
				return nil // stopped on request (Ctrl+C, control stop)
			}
			return err
		case sig := <-signals:
			if sig == syscall.SIGTERM {
				signalGroup(pid, sig)
			}
		case conn := <-replaced:
			fmt.Fprintln(out, tr("a newer build asked this instance to stop"))
			// Gracefully through the control contract first; by signals when it does not answer.
			if !gracefulStop(ctl, pid, 15*time.Second) {
				_ = stopInstance(pid)
			}
			_ = os.Remove(ctl)
			<-exited
			listener.Close() // unlinks the socket before the new build creates its own
			fmt.Fprintln(conn, "stopped")
			conn.Close()
			return nil
		}
	}
}

// startSocket is the control socket of a target's --start instance. It lives in the
// temporary folder (socket paths are short) under a name derived from the project folder.
func startSocket(dir, target string, p Platform) string {
	abs, _ := filepath.Abs(dir)
	sum := sha256.Sum256([]byte(abs + "\x00" + target + "\x00" + p.String()))
	return filepath.Join(os.TempDir(), "kxf-start-"+hex.EncodeToString(sum[:8])+".sock")
}

// askToStop tells the kxf running the previous instance to end it, and waits until it did.
func askToStop(sock string) bool {
	conn, err := net.DialTimeout("unix", sock, 2*time.Second)
	if err != nil {
		return false
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))
	if _, err = fmt.Fprintln(conn, "stop"); err != nil {
		return false
	}
	line, _ := bufio.NewReader(conn).ReadString('\n')
	return strings.TrimSpace(line) == "stopped"
}

// previousInstances lists the running instances of a target started from the releases folder: the PID
// recorded by the last --start and, where the system tells (Linux), every process whose
// program is a build of the target (pattern) in that folder.
func previousInstances(dist, pattern, pidFile string) []int {
	seen := map[int]bool{}
	var out []int
	add := func(pid int) {
		if pid > 0 && pid != os.Getpid() && !seen[pid] && processAlive(pid) {
			seen[pid] = true
			out = append(out, pid)
		}
	}
	if b, err := os.ReadFile(pidFile); err == nil {
		if pid, err := strconv.Atoi(strings.TrimSpace(string(b))); err == nil {
			add(pid)
		}
	}
	for _, p := range programsRunning() {
		if strings.HasPrefix(p.path, dist+string(filepath.Separator)) {
			if ok, _ := filepath.Match(pattern, filepath.Base(p.path)); ok {
				add(p.pid)
			}
		}
	}
	return out
}

// stopInstance ends an instance and its process group: politely, then by force.
func stopInstance(pid int) error {
	signalGroup(pid, syscall.SIGTERM)
	for i := 0; i < 100 && processAlive(pid); i++ {
		time.Sleep(100 * time.Millisecond)
	}
	if processAlive(pid) {
		signalGroup(pid, os.Kill)
		time.Sleep(300 * time.Millisecond)
	}
	if processAlive(pid) {
		return fmt.Errorf(tr("cannot stop the instance started before (pid %d)"), pid)
	}
	return nil
}
