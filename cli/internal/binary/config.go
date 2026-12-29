// Package binary builds and distributes native project targets.
package binary

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
	"kaxafirme/kxf/internal/project"
)

type Config struct {
	// checkout identifies the source folder the manifest was read from (see checkout).
	checkout string
	Project  string `yaml:"project"`
	Bin      struct {
		Product string `yaml:"product"`
		// Icon is the default PNG logo (path relative to the project) for every target.
		Icon    string `yaml:"icon"`
		Release struct {
			Repository string `yaml:"repository"`
			// Tag is the release tag template: v{version} by default; {project} and {target} name
			// the artifact in a shared distribution repository ({target} gives each target its release).
			Tag string `yaml:"tag"`
		} `yaml:"release"`
		Platforms []string          `yaml:"platforms"`
		Targets   map[string]Target `yaml:"targets"`
		// Update is the default update strategy, published with each release (kxf-update.json)
		// and applied by the KXF updater service on every computer.
		Update Update `yaml:"update"`
	} `yaml:"bin"`
}

// Update policies: auto installs at once and restarts the application or service; user-decide
// asks the user; auto-later downloads and applies at the next start. A critical urgency is
// always installed at once.
type Update struct {
	Policy   string `yaml:"policy" json:"policy"`
	Urgency  string `yaml:"urgency" json:"urgency"`
	Interval string `yaml:"interval" json:"interval,omitempty"`
}

func (u Update) merge(base Update) Update {
	if u.Policy == "" {
		u.Policy = base.Policy
	}
	if u.Urgency == "" {
		u.Urgency = base.Urgency
	}
	if u.Interval == "" {
		u.Interval = base.Interval
	}
	return u
}

func (u Update) validate(where string) error {
	switch u.Policy {
	case "auto", "user-decide", "auto-later":
	default:
		return fmt.Errorf(tr("invalid update policy %q in %s; use auto, user-decide or auto-later"), u.Policy, where)
	}
	switch u.Urgency {
	case "low", "normal", "critical":
	default:
		return fmt.Errorf(tr("invalid update urgency %q in %s; use low, normal or critical"), u.Urgency, where)
	}
	if u.Interval != "" {
		if d, e := time.ParseDuration(u.Interval); e != nil || d < 5*time.Minute {
			return fmt.Errorf(tr("invalid update interval %q in %s; use a duration of at least 5m, e.g. 6h"), u.Interval, where)
		}
	}
	return nil
}

type Target struct {
	Prepare [][]string `yaml:"prepare"`
	// PrepareOS replaces Prepare on the computer running that system (linux, windows, darwin),
	// for preparation that needs a different script there.
	PrepareOS map[string][][]string `yaml:"prepare_os"`
	// Scripts maps a bin action to the commands that do it, for targets that are not one
	// executable (see scripts.go). Such targets are only selected by name.
	Scripts map[string][][]string `yaml:"scripts"`
	// Android makes the target an APK built with Gradle in dir (see android.go).
	Android *Android `yaml:"android"`
	CGO     bool     `yaml:"cgo"`
	Dir     string   `yaml:"dir"`
	Main    string   `yaml:"main"`
	Command []string `yaml:"command"`
	// Control adds the KXF control runtime (kxf-control/1) to Go main packages; false
	// leaves the binary without it.
	Control   *bool    `yaml:"control"`
	Platforms []string `yaml:"platforms"`
	LDFlags   string   `yaml:"ldflags"`
	// Title is the name shown in launchers and in the installer wizard.
	Title string `yaml:"title"`
	// Icon overrides bin.icon for this target (PNG, ideally 512x512).
	Icon string `yaml:"icon"`
	// GUI marks a desktop program: on Windows it is linked without a console window.
	GUI bool `yaml:"gui"`
	// Tags are Go build tags; OSTags adds tags per operating system (linux, windows, darwin).
	Tags   []string            `yaml:"tags"`
	OSTags map[string][]string `yaml:"os_tags"`
	// Update overrides bin.update for this target.
	Update    Update `yaml:"update"`
	Installer struct {
		Mode        string   `yaml:"mode"` // application, service, both
		Flexible    bool     `yaml:"flexible"`
		ServiceArgs []string `yaml:"service_args"`
		// TrayArgs start the program in the user's session when it runs as a service (for
		// example only its tray icon); empty means nothing is started at login.
		TrayArgs []string `yaml:"tray_args"`
	} `yaml:"installer"`
}
type Platform struct{ OS, Arch string }

func (p Platform) String() string { return p.OS + "-" + p.Arch }

var safeName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]*$`)

func load(dir string) (Config, error) {
	var c Config
	file, err := project.File(dir)
	if err != nil {
		return c, err
	}
	if filepath.Base(file) == "promote.yml" {
		return c, errors.New(tr("create kaxf.yml or kxf.yml with bin.targets"))
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return c, err
	}
	if err = yaml.Unmarshal(data, &c); err != nil {
		return c, err
	}
	if !safeName.MatchString(c.Project) {
		return c, fmt.Errorf(tr("invalid project name: %q"), c.Project)
	}

	if e := validateTag(c); e != nil {
		return c, e
	}
	c.Bin.Update = c.Bin.Update.merge(Update{Policy: "user-decide", Urgency: "normal", Interval: "6h"})
	if e := c.Bin.Update.validate("bin.update"); e != nil {
		return c, e
	}
	for name, t := range c.Bin.Targets {
		t.Update = t.Update.merge(c.Bin.Update)
		if e := t.Update.validate("bin.targets." + name + ".update"); e != nil {
			return c, e
		}
		if !safeName.MatchString(name) {
			return c, fmt.Errorf(tr("invalid target: %q"), name)
		}
		if t.Dir == "" {
			t.Dir = "."
		}
		if t.Main == "" {
			t.Main = "."
		}
		abs := filepath.Join(dir, t.Dir)
		rel, e := filepath.Rel(dir, abs)
		if e != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return c, fmt.Errorf(tr("target directory escapes project: %s"), name)
		}
		if t.Icon == "" {
			t.Icon = c.Bin.Icon
		}
		if t.Icon != "" {
			if e := inside(dir, t.Icon); e != nil {
				return c, fmt.Errorf(tr("icon escapes project: %s"), name)
			}
			if !strings.EqualFold(filepath.Ext(t.Icon), ".png") {
				return c, fmt.Errorf(tr("icon must be a PNG file: %s"), t.Icon)
			}
		}
		for os := range t.PrepareOS {
			if os != "linux" && os != "windows" && os != "darwin" {
				return c, fmt.Errorf(tr("invalid prepare_os system %q in %s; use linux, windows or darwin"), os, name)
			}
		}
		for os := range t.OSTags {
			if os != "linux" && os != "windows" && os != "darwin" {
				return c, fmt.Errorf(tr("invalid os_tags key %q in target %s; use linux, windows or darwin"), os, name)
			}
		}
		if t.Title == "" {
			t.Title = c.Project + " " + name
		}
		if t.Installer.Mode == "" {
			t.Installer.Mode = "application"
		}
		if t.Installer.Mode != "application" && t.Installer.Mode != "service" && t.Installer.Mode != "both" {
			return c, fmt.Errorf(tr("invalid installer mode: %s"), name)
		}
		if t.Android != nil {
			if t.Android.Module == "" {
				t.Android.Module = "app"
			}
			if t.Android.Variant == "" {
				t.Android.Variant = "release"
			}
		}
		if e := validateAndroid(name, t); e != nil {
			return c, e
		}
		if e := validateScripts(name, t); e != nil {
			return c, e
		}
		c.Bin.Targets[name] = t
	}
	if c.Bin.Product == "" {
		c.Bin.Product = c.Project
	}
	c.checkout = checkout(dir)
	return c, nil
}
func inside(dir, rel string) error {
	if filepath.IsAbs(rel) {
		return errors.New("absolute")
	}
	r, e := filepath.Rel(dir, filepath.Join(dir, rel))
	if e != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
		return errors.New("escapes")
	}
	return nil
}
func platform(s string) (Platform, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "/", "-")
	a := strings.Split(s, "-")
	p := Platform{Arch: runtime.GOARCH}
	if len(a) > 2 {
		return p, fmt.Errorf(tr("invalid platform: %s"), s)
	}
	switch a[0] {
	case "win", "win32", "windows":
		p.OS = "windows"
	case "mac", "macos", "darwin":
		p.OS = "darwin"
	case "linux":
		p.OS = "linux"
	default:
		return p, fmt.Errorf(tr("invalid platform: %s"), s)
	}
	if len(a) == 2 {
		p.Arch = a[1]
	}
	if p.Arch != "amd64" && p.Arch != "arm64" {
		return p, fmt.Errorf(tr("invalid architecture: %s"), p.Arch)
	}
	return p, nil
}
func targets(c Config, requested []string) ([]string, error) {
	if len(requested) == 0 {
		requested = []string{"*"}
	}
	set := map[string]bool{}
	for _, n := range requested {
		if n == "*" {
			// Script targets may package, publish or install outside kxf: only by name.
			for k, t := range c.Bin.Targets {
				if len(t.Scripts) == 0 {
					set[k] = true
				}
			}
		} else {
			if _, ok := c.Bin.Targets[n]; !ok {
				return nil, fmt.Errorf(tr("unknown target %q; quote '*' to prevent shell expansion"), n)
			}
			set[n] = true
		}
	}
	if len(set) == 0 {
		return nil, errors.New(tr("bin.targets is empty; configure a native build recipe for a service"))
	}
	var names []string
	for n := range set {
		names = append(names, n)
	}
	sort.Strings(names)
	return names, nil
}
func version(dir string) (string, error) {
	b, err := os.ReadFile(filepath.Join(dir, "VERSION"))
	if err != nil {
		return "", err
	}
	v := strings.TrimSpace(string(b))
	if !safeName.MatchString(v) || v == "." || v == ".." {
		return "", fmt.Errorf(tr("invalid VERSION: %q"), v)
	}
	return v, nil
}
func artifact(c Config, n, v string, p Platform) string {
	s := c.Project + "-" + n + "-" + v + "-" + p.String()
	if p.OS == "windows" {
		s += ".exe"
	}
	return s
}
