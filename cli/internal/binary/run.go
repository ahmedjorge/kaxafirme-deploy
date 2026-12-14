package binary

import (
	"errors"
	"fmt"
	"io"
	"kaxafirme/kxf/internal/binary/native"
	"os"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
)

const help = `kxf bin build|release|publish|clean|install|uninstall|installer ['*'|target...]
  -p, --platform OS[-ARCH][,OS-ARCH...] (repeatable; windows, linux, mac)
  --jobs N       maximum simultaneous builds (default: min(4, CPU count))
  --build        rebuild before installation
  --reinstall    replace an existing installation
  --mode application|service|both (when installer.flexible is true)
  --kind native|web|cli  installer flavours (repeatable; default: all three)
  --installer, --installer-web, --installer-cli
                 release/publish: also build and upload those installers (combinable)
installer creates -installer (native windows), -installer-web (browser wizard) and -installer-cli.
PT: Compilar, assinar, publicar, limpar, instalar e desinstalar binários.
EN: Build, sign, release, clean, install and uninstall binaries.
Configuration: kaxf.yml, kaxf.yaml, kxf.yml or kxf.yaml in the current directory.
`

type options struct {
	action           string
	names, platforms []string
	jobs             int
	build, reinstall bool
	mode             string
	kinds            []string
	installer        bool
}

func parse(args []string) (options, error) {
	o := options{jobs: min(4, runtime.NumCPU())}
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
		case "--reinstall":
			o.reinstall = true
		case "--installer", "--installers", "--installer-native", "--installer-web", "--installer-cli":
			// --installer is the native installer; -web and -cli add those variants.
			o.installer = true
			k := map[string]string{"--installer-web": "web", "--installer-cli": "cli"}[a]
			if k == "" {
				k = "native"
			}
			if !slices.Contains(o.kinds, k) {
				o.kinds = append(o.kinds, k)
			}
		default:
			if strings.HasPrefix(a, "-") {
				return o, fmt.Errorf(tr("unknown option: %s"), a)
			}
			o.names = append(o.names, a)
		}
	}
	switch o.action {
	case "build", "release", "publish", "clean", "install", "uninstall", "installer":
	default:
		return o, fmt.Errorf(tr("unknown bin action: %s"), o.action)
	}
	if o.mode != "" && o.mode != "application" && o.mode != "service" && o.mode != "both" {
		return o, fmt.Errorf(tr("invalid installation mode: %s"), o.mode)
	}
	if (o.action == "install" || o.action == "uninstall") && len(o.platforms) > 0 {
		return o, errors.New(tr("install/uninstall use the host platform"))
	}
	return o, nil
}

// complete prints completion candidates for the shell script (`kxf bin __complete KIND`).
// Errors are silent: a directory without a manifest simply has no targets.
func complete(kind string, out io.Writer) int {
	switch kind {
	case "actions":
		fmt.Fprintln(out, "build release publish clean install uninstall installer")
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
	if err == nil {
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
	names, err := targets(c, o.names)
	if err != nil {
		return err
	}
	if o.action == "uninstall" {
		for _, n := range names {
			if err := uninstall(c, n, out); err != nil {
				return err
			}
		}
		return nil
	}
	unlock, err := lock(dir)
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
	if err = installOutput(dir, v); err != nil {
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
	// --installer (release, publish) builds the installers too, so the release carries them.
	// Without --kind only the native installer is built (web and cli on request).
	if (o.action == "release" || o.action == "publish") && (o.installer || len(o.kinds) > 0) {
		for _, j := range jobs {
			kinds := o.kinds
			if len(kinds) == 0 {
				kinds = []string{"native"}
			}
			if err = installer(dir, c, v, j, kinds, env, out, stderr); err != nil {
				return err
			}
		}
	}
	switch o.action {
	case "release", "publish":
		return release(dir, c, v, jobs, env, out, stderr)
	case "installer":
		for _, j := range jobs {
			kinds := o.kinds
			if len(kinds) == 0 {
				kinds = installerKinds
			}
			if err = installer(dir, c, v, j, kinds, env, out, stderr); err != nil {
				return err
			}
		}
	case "install":
		for _, j := range jobs {
			if err = install(dir, c, v, j, o, env, out, stderr); err != nil {
				return err
			}
		}
	}
	return nil
}
