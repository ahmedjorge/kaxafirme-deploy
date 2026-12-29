package binary

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"

	"kaxafirme/kxf/internal/sign"
)

type job struct {
	Name     string
	Platform Platform
}
type receipt struct{ Project, Target, Version, Platform, SHA256, Checkout string }

// preparation is what runs before building on a computer with the given system.
func (t Target) preparation(host string) [][]string {
	if own, ok := t.PrepareOS[host]; ok {
		return own
	}
	return t.Prepare
}

func matrix(c Config, names, requested []string, host bool) ([]job, error) {
	var jobs []job
	for _, n := range names {
		t := c.Bin.Targets[n]
		ps := requested
		if host {
			ps = []string{runtime.GOOS + "-" + runtime.GOARCH}
		} else if len(ps) == 0 {
			ps = t.Platforms
			if len(ps) == 0 {
				ps = c.Bin.Platforms
			}
			if len(ps) == 0 {
				ps = []string{"linux-amd64", "windows-amd64", "darwin-amd64", "darwin-arm64"}
			}
		}
		var allowed []string
		for _, s := range t.Platforms {
			p, e := platform(s)
			if e != nil {
				return nil, e
			}
			allowed = append(allowed, p.String())
		}
		for _, s := range ps {
			p, e := platform(s)
			if e != nil {
				return nil, e
			}
			if len(allowed) > 0 && !slices.Contains(allowed, p.String()) {
				return nil, fmt.Errorf(tr("target %s does not support %s"), n, p)
			}
			j := job{n, p}
			if !slices.Contains(jobs, j) {
				jobs = append(jobs, j)
			}
		}
	}
	return jobs, nil
}
func command(dir string, env []string, out, stderr io.Writer, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdout = out
	cmd.Stderr = stderr
	if name == "gh" {
		// On a terminal gh asks it for its background colour and cursor position (OSC 11, CSI 6n) and,
		// with no terminal input to read the answers, they are left for the shell to print. Through a
		// pipe gh never asks: plain output, no spinners, nothing left behind.
		cmd.Stdout, cmd.Stderr = struct{ io.Writer }{out}, struct{ io.Writer }{stderr}
		cmd.Env = append(cmd.Env, "GH_PROMPT_DISABLED=1", "GH_SPINNER_DISABLED=1")
	}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}
func digest(path string) (string, error) {
	f, e := os.Open(path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	h := sha256.New()
	if _, e = io.Copy(h, f); e != nil {
		return "", e
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
func ready(path string, c Config, v string, j job) bool {
	data, e := os.ReadFile(path + ".kxf.json")
	if e != nil {
		return false
	}
	var r receipt
	if json.Unmarshal(data, &r) != nil {
		return false
	}
	sum, e := digest(path)
	if e != nil || r != (receipt{c.Project, j.Name, v, j.Platform.String(), sum, c.checkout}) {
		return false
	}
	if j.Platform.OS != "windows" {
		_, e = os.Stat(path + ".sig")
		return e == nil
	}
	return true
}
func buildAll(dir string, c Config, v string, jobs []job, limit int, env func(string) string, out, stderr io.Writer, force bool) error {
	// prepare runs once per target, told which platforms are about to be built.
	pending := map[string][]string{}
	for _, j := range jobs {
		if force || !ready(filepath.Join(releases(c), v, artifact(c, j.Name, v, j.Platform)), c, v, j) {
			pending[j.Name] = append(pending[j.Name], j.Platform.String())
		}
	}
	prepared := map[string]bool{}
	for _, j := range jobs {
		path := filepath.Join(releases(c), v, artifact(c, j.Name, v, j.Platform))
		if !force && ready(path, c, v, j) {
			continue
		}
		if prepared[j.Name] {
			continue
		}
		if len(prepared) == 0 {
			if err := sign.Check(c.Bin.Product, env); err != nil {
				return err
			}
		}
		prepared[j.Name] = true
		for _, argv := range c.Bin.Targets[j.Name].preparation(runtime.GOOS) {
			if len(argv) == 0 {
				return fmt.Errorf(tr("empty prepare command: %s"), j.Name)
			}
			if e := command(filepath.Join(dir, c.Bin.Targets[j.Name].Dir), []string{"KXF_VERSION=" + v, "KXF_PLATFORMS=" + strings.Join(pending[j.Name], ","), "KXF_DIST=" + releases(c)}, out, stderr, argv[0], argv[1:]...); e != nil {
				return e
			}
		}
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	var failures []error
	sem := make(chan struct{}, limit)
	for _, j := range jobs {
		path := filepath.Join(releases(c), v, artifact(c, j.Name, v, j.Platform))
		if !force && ready(path, c, v, j) {
			continue
		}
		wg.Add(1)
		go func(j job) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			var log bytes.Buffer
			e := buildOne(dir, c, v, j, env, &log, &log)
			mu.Lock()
			defer mu.Unlock()
			fmt.Fprintf(out, "[%s/%s]\n%s", j.Name, j.Platform, log.String())
			if e != nil {
				failures = append(failures, fmt.Errorf("%s/%s: %w", j.Name, j.Platform, e))
			}
		}(j)
	}
	wg.Wait()
	if len(failures) > 0 {
		return fmt.Errorf(tr("build failed: %v"), failures)
	}
	return nil
}
func buildOne(dir string, c Config, v string, j job, env func(string) string, out, stderr io.Writer) error {
	dist, e := releasesDir(c)
	if e != nil {
		return e
	}
	tmp, e := os.MkdirTemp(dist, ".kxf-build-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(tmp)
	name := artifact(c, j.Name, v, j.Platform)
	path := filepath.Join(tmp, name)
	t := c.Bin.Targets[j.Name]
	vars := []string{"GOOS=" + j.Platform.OS, "GOARCH=" + j.Platform.Arch, "CGO_ENABLED=0", "KXF_OUTPUT=" + path, "KXF_VERSION=" + v, "KXF_PLATFORM=" + j.Platform.String(), "KXF_TARGET=" + j.Name, "KXF_PROJECT=" + c.Project}
	if t.CGO {
		vars = append(vars, "CGO_ENABLED=1")
	}
	brand, e := targetBranding(dir, c, j.Name, v)
	if e != nil {
		return e
	}
	tags := strings.Join(buildTags(t, j.Platform), ",")
	gui := ""
	if t.GUI && j.Platform.OS == "windows" {
		gui = "-H=windowsgui"
	}
	vars = append(vars, "KXF_TAGS="+tags, "KXF_GUI_LDFLAGS="+gui)
	// The KXF control runtime joins package main without touching the project's files.
	overlay, e := controlOverlay(tmp, filepath.Join(dir, t.Dir, t.Main), c, j.Name, v)
	if e != nil {
		return e
	}
	if overlay != "" {
		flags := "-overlay=" + overlay
		if g := env("GOFLAGS"); g != "" {
			flags = g + " " + flags
		}
		vars = append(vars, "KXF_OVERLAY="+overlay, "GOFLAGS="+flags)
	}
	e = withResources(filepath.Join(dir, t.Dir, t.Main), brand, j.Platform, out, func() error {
		if len(t.Command) > 0 {
			argv := append([]string{}, t.Command...)
			for i, s := range argv {
				r := strings.NewReplacer("{output}", path, "{version}", v, "{platform}", j.Platform.String(), "{os}", j.Platform.OS, "{arch}", j.Platform.Arch, "{tags}", tags, "{gui_ldflags}", gui)
				argv[i] = strings.TrimSpace(r.Replace(s))
			}
			return command(filepath.Join(dir, t.Dir), vars, out, stderr, argv[0], argv[1:]...)
		}
		flags := strings.TrimSpace(strings.ReplaceAll(t.LDFlags, "{version}", v) + " " + gui)
		argv := []string{"build", "-trimpath", "-o", path}
		if tags != "" {
			argv = append(argv, "-tags", tags)
		}
		if flags != "" {
			argv = append(argv, "-ldflags", flags)
		}
		argv = append(argv, t.Main)
		return command(filepath.Join(dir, t.Dir), vars, out, stderr, "go", argv...)
	})
	if e != nil {
		return e
	}
	info, e := os.Stat(path)
	if e != nil {
		return e
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf(tr("build output is not a file: %s"), path)
	}
	if e = os.Chmod(path, 0755); e != nil {
		return e
	}
	if e = sign.Artifact(path, c.Bin.Product, j.Platform.OS, env, out, stderr); e != nil {
		return e
	}
	sum, e := digest(path)
	if e != nil {
		return e
	}
	data, e := json.MarshalIndent(receipt{c.Project, j.Name, v, j.Platform.String(), sum, c.checkout}, "", "  ")
	if e != nil {
		return e
	}
	if e = os.WriteFile(path+".kxf.json", data, 0644); e != nil {
		return e
	}
	if e = removeInstaller(dir, c, v, j); e != nil {
		return e
	}
	dest := filepath.Join(dist, v)
	if e = outputDir(dest); e != nil {
		return e
	}
	// New, signed output exists before any older artifact is removed.
	for _, suffix := range []string{".sig", ".kxf.json", ""} {
		src := path + suffix
		if _, e = os.Stat(src); os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return e
		}
		dst := filepath.Join(dest, name) + suffix
		if e = os.Rename(src, dst); e != nil {
			return e
		}
	}
	if e = removeReceipts(dir, c, []string{j.Name}, []string{j.Platform.String()}, v); e != nil {
		return e
	}
	fmt.Fprintln(out, filepath.Join(dest, name))
	return nil
}

// buildTags merges the target tags with the tags declared for the platform's OS.
func buildTags(t Target, p Platform) []string {
	var tags []string
	for _, tag := range append(append([]string{}, t.Tags...), t.OSTags[p.OS]...) {
		if tag != "" && !slices.Contains(tags, tag) {
			tags = append(tags, tag)
		}
	}
	return tags
}
func clean(dir string, c Config, names, platforms []string) error {
	var ps []string
	for _, s := range platforms {
		p, e := platform(s)
		if e != nil {
			return e
		}
		ps = append(ps, p.String())
	}
	return removeReceipts(dir, c, names, ps, "")
}

var cleanupMu sync.Mutex

func removeReceipts(dir string, c Config, names, platforms []string, keep string) error {
	cleanupMu.Lock()
	defer cleanupMu.Unlock()
	files, e := filepath.Glob(filepath.Join(releases(c), "*", "*.kxf.json"))
	if e != nil {
		return e
	}
	for _, file := range files {
		if strings.HasPrefix(filepath.Base(filepath.Dir(file)), ".") {
			continue
		}
		info, err := os.Lstat(filepath.Dir(file))
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			continue
		}
		b, e := os.ReadFile(file)
		if e != nil {
			return e
		}
		var r receipt
		if json.Unmarshal(b, &r) != nil {
			continue
		}
		if filepath.Base(filepath.Dir(file)) != r.Version {
			continue
		}
		if r.Project != c.Project || !slices.Contains(names, r.Target) || r.Version == keep || (len(platforms) > 0 && !slices.Contains(platforms, r.Platform)) {
			continue
		}
		p, e := platform(r.Platform)
		if e != nil || !safeName.MatchString(r.Version) {
			continue
		}
		base := strings.TrimSuffix(file, ".kxf.json")
		known := filepath.Base(base) == artifact(c, r.Target, r.Version, p)
		for _, kind := range installerKinds {
			known = known || filepath.Base(base) == installerName(c, r.Target, r.Version, p, kind)
		}
		if !known {
			continue
		}
		for _, suffix := range []string{"", ".sig", ".kxf.json"} {
			if e = os.Remove(base + suffix); e != nil && !os.IsNotExist(e) {
				return e
			}
		}
		// Remove the version directory only when empty.
		_ = os.Remove(filepath.Dir(file))
	}
	return nil
}
func release(dir string, c Config, v string, jobs []job, policies map[string]string, env func(string) string, out, stderr io.Writer) error {
	// gh resolves the repository from cwd. Never create tags or releases after an authentication failure.
	if e := command(dir, nil, out, stderr, "gh", "auth", "status"); e != nil {
		return e
	}
	repoArgs := []string{}
	if c.Bin.Release.Repository != "" && c.Bin.Release.Repository != "project" {
		repoArgs = []string{"--repo", c.Bin.Release.Repository}
	}
	repo, e := repository(dir, c)
	if e != nil {
		return e
	}
	// A template with {target} gives each target its own release (shared distribution repository).
	groups, order := map[string][]job{}, []string{}
	for _, j := range jobs {
		key := ""
		if perTarget(c) {
			key = j.Name
		}
		if _, ok := groups[key]; !ok {
			order = append(order, key)
		}
		groups[key] = append(groups[key], j)
	}
	for _, key := range order {
		if e = releaseOne(dir, c, v, key, repo, repoArgs, groups[key], policies, env, out, stderr); e != nil {
			return e
		}
	}
	return nil
}

// releaseOne publishes the jobs of one release, then (with a custom tag template) points the target's update
// channel at it. The channel moves last, so an updater never reads a manifest whose assets are not uploaded yet.
func releaseOne(dir string, c Config, v, target, repo string, repoArgs []string, jobs []job, policies map[string]string, env func(string) string, out, stderr io.Writer) error {
	tag := releaseTag(c, target, v)
	channel := channelTag(c, target)
	if e := ensureRelease(dir, tag, tag, channel != "", repoArgs, out, stderr); e != nil {
		return e
	}
	manifest, e := updateManifest(dir, c, v, tag, repo, jobs, policies, env, out, stderr)
	if e != nil {
		return e
	}
	args := append([]string{"release", "upload", tag, "--clobber"}, repoArgs...)
	args = append(args, manifest, manifest+".sig")
	for _, j := range jobs {
		p := filepath.Join(releases(c), v, artifact(c, j.Name, v, j.Platform))
		args = append(args, p, p+".kxf.json")
		if j.Platform.OS != "windows" {
			args = append(args, p+".sig")
		}
		for _, kind := range installerKinds {
			inst := filepath.Join(releases(c), v, installerName(c, j.Name, v, j.Platform, kind))
			if ready(inst, c, v, j) {
				args = append(args, inst, inst+".kxf.json")
				if j.Platform.OS != "windows" {
					args = append(args, inst+".sig")
				}
			}
		}
	}
	if e = command(dir, []string{"GH_REPO="}, out, stderr, "gh", args...); e != nil || channel == "" {
		return e
	}
	notes := fmt.Sprintf(tr("update channel %s (latest kxf-update.json of %s)"), channel, target)
	if e = ensureRelease(dir, channel, notes, true, repoArgs, out, stderr); e != nil {
		return e
	}
	pointer := append([]string{"release", "upload", channel, "--clobber"}, repoArgs...)
	return command(dir, []string{"GH_REPO="}, out, stderr, "gh", append(pointer, manifest, manifest+".sig")...)
}

// ensureRelease creates tag's release when missing. In the project repository the tag points at HEAD; a separate
// distribution repository uses its default branch. Shared-repository releases are never marked latest.
func ensureRelease(dir, tag, notes string, notLatest bool, repoArgs []string, out, stderr io.Writer) error {
	probe := exec.Command("gh", append([]string{"release", "view", tag, "--json", "tagName"}, repoArgs...)...)
	probe.Dir = dir
	probe.Env = append(os.Environ(), "GH_REPO=")
	if probe.Run() == nil {
		return nil
	}
	create := []string{"release", "create", tag, "--title", tag}
	if notes == tag {
		create = append(create, "--generate-notes")
	} else {
		create = append(create, "--notes", notes)
	}
	if notLatest {
		create = append(create, "--latest=false")
	}
	if len(repoArgs) == 0 {
		cmd := exec.Command("git", "rev-parse", "HEAD")
		cmd.Dir = dir
		head, err := cmd.Output()
		if err != nil {
			return err
		}
		create = append(create, "--target", strings.TrimSpace(string(head)))
	}
	return command(dir, []string{"GH_REPO="}, out, stderr, "gh", append(create, repoArgs...)...)
}

func removeInstaller(dir string, c Config, v string, j job) error {
	cleanupMu.Lock()
	defer cleanupMu.Unlock()
	for _, kind := range installerKinds {
		path := filepath.Join(releases(c), v, installerName(c, j.Name, v, j.Platform, kind))
		if _, e := os.Stat(path + ".kxf.json"); os.IsNotExist(e) {
			continue
		} else if e != nil {
			return e
		}
		for _, suffix := range []string{"", ".sig", ".kxf.json"} {
			if e := os.Remove(path + suffix); e != nil && !os.IsNotExist(e) {
				return e
			}
		}
	}
	return nil
}
