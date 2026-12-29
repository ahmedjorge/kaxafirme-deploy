package binary

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// A script target (bin.targets.<name>.scripts) runs a project's own commands for each bin
// action, for what is not a single executable: libraries, payloads, desktop packages. It
// produces no kxf artifact: nothing is signed, receipted or uploaded by kxf.

// scriptActions are the keys accepted under scripts. reinstall replaces install with --reinstall.
var scriptActions = []string{"build", "release", "publish", "clean", "install", "reinstall", "uninstall", "installer"}

func validateScripts(name string, t Target) error {
	if len(t.Scripts) == 0 {
		return nil
	}
	if len(t.Command) > 0 || len(t.Prepare) > 0 || len(t.PrepareOS) > 0 {
		return fmt.Errorf(tr("script target %s cannot declare command or prepare"), name)
	}
	for action, commands := range t.Scripts {
		if !slices.Contains(scriptActions, action) {
			return fmt.Errorf(tr("invalid script action %q in target %s"), action, name)
		}
		if len(commands) == 0 {
			return fmt.Errorf(tr("empty script command: %s"), name)
		}
		for _, argv := range commands {
			if len(argv) == 0 {
				return fmt.Errorf(tr("empty script command: %s"), name)
			}
		}
	}
	return nil
}

// splitScripts separates the script targets from those that build an executable.
func splitScripts(c Config, names []string) (scripted, native []string) {
	for _, n := range names {
		if len(c.Bin.Targets[n].Scripts) > 0 {
			scripted = append(scripted, n)
		} else {
			native = append(native, n)
		}
	}
	return scripted, native
}

// runScripts runs the commands of the action for each script target, in order, with the
// terminal attached. It takes no project lock: a script may call kxf bin itself.
func runScripts(dir string, c Config, names []string, o options, in io.Reader, out, stderr io.Writer) error {
	if o.start {
		return errors.New(tr("--start does not apply to script targets"))
	}
	if len(o.policies) > 0 {
		return errors.New(tr("--update-* options do not apply to script targets"))
	}
	var platforms []string
	for _, s := range o.platforms {
		p, e := platform(s)
		if e != nil {
			return e
		}
		platforms = append(platforms, p.String())
	}
	// Every requested script must exist before the first one runs.
	commands := map[string][][]string{}
	for _, n := range names {
		scripts := c.Bin.Targets[n].Scripts
		list := scripts[o.action]
		if o.action == "install" && o.reinstall && len(scripts["reinstall"]) > 0 {
			list = scripts["reinstall"]
		}
		if len(list) == 0 {
			var declared []string
			for k := range scripts {
				declared = append(declared, k)
			}
			sort.Strings(declared)
			return fmt.Errorf(tr("target %s has no %s script (declared: %s)"), n, o.action, strings.Join(declared, ", "))
		}
		commands[n] = list
	}
	v, _ := version(dir) // optional: the script reads what it needs
	for _, n := range names {
		env := []string{"KXF_ACTION=" + o.action, "KXF_TARGET=" + n, "KXF_PROJECT=" + c.Project, "KXF_VERSION=" + v, "KXF_PLATFORMS=" + strings.Join(platforms, ","), "KXF_DIST=" + releases(c)}
		if o.reinstall {
			env = append(env, "KXF_REINSTALL=1")
		}
		for _, argv := range commands[n] {
			cmd := exec.Command(argv[0], argv[1:]...)
			cmd.Dir = filepath.Join(dir, c.Bin.Targets[n].Dir)
			cmd.Env = append(os.Environ(), env...)
			cmd.Stdin, cmd.Stdout, cmd.Stderr = in, out, stderr
			if e := cmd.Run(); e != nil {
				return fmt.Errorf("%s/%s: %s: %w", n, o.action, argv[0], e)
			}
		}
	}
	return nil
}
