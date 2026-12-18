package promote

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

// buildContext returns services.<name>.build.context ("" when absent) resolved against DEPLOY_HOME.
func (c *Ctx) buildContext(cfg *ComposeConfig, service string) string {
	raw := cfg.Services[service].Build
	var b struct{ Context string }
	if len(raw) == 0 || json.Unmarshal(raw, &b) != nil || b.Context == "" {
		return ""
	}
	ctx := b.Context
	if !strings.HasPrefix(ctx, "/") && !(len(ctx) > 1 && ctx[1] == ':') {
		ctx = c.lookup("DEPLOY_HOME") + "/" + ctx
	}
	return ctx
}

// tagNameOf extracts <tag> from registry/repo:tag.
func tagNameOf(image string) string {
	if i := strings.LastIndex(image, "/"); i >= 0 {
		image = image[i+1:]
	}
	if i := strings.LastIndex(image, ":"); i >= 0 {
		image = image[i+1:]
	}
	return image
}

func (c *Ctx) createGitTagsForService(cfg *ComposeConfig, service, img string) {
	ctx := c.buildContext(cfg, service)
	if ctx == "" {
		return
	}
	if st, err := os.Stat(c.Path(ctx)); err == nil && st.IsDir() {
		if tag := tagNameOf(img); tag != "" {
			c.CreateGitTagsWithLatest(tag, ctx)
		}
	}
}

func (c *Ctx) imageLocal(image string) bool {
	return c.Succeeds("docker", "image", "inspect", image)
}

// CmdPublish implements `promote publish|main` and `publish next`.
func (c *Ctx) CmdPublish(args []string) int {
	if len(args) > 0 && (args[0] == "--help" || args[0] == "-h") {
		c.ShowHelp("publish")
		return 0
	}
	if len(args) > 0 && args[0] == "next" {
		return c.CmdPublishNext(args[1:])
	}
	c.EnsureDockerContext()
	doBuild := false
	var targets []string
	for i := 0; i < len(args); {
		switch args[i] {
		case "--build":
			doBuild, i = true, i+1
		case "--dockerhub":
			if !c.SetDockerHubOverride(argAt(args, i+1)) {
				c.Exit(1)
			}
			i += 2
		case "--service":
			targets, i = append(targets, argAt(args, i+1)), i+2
		default:
			c.Error("Unknown option: %s", args[i])
			c.Exit(1)
		}
	}
	if doBuild {
		c.Step("Building", "images before publishing...")
		var buildArgs []string
		if len(targets) > 0 {
			buildArgs = append([]string{"--service"}, targets...)
		}
		if c.buildMain(buildArgs) != 0 {
			c.Error("Build failed. Aborting publish.")
			c.Exit(1)
		}
	}
	c.Step("Publishing", "main images to remote...")
	cfg := c.ComposeJSON(c.VersionOr("v1.0.0"), "main")
	if cfg == nil {
		c.Error("Could not get compose config for main stage")
		c.Exit(1)
	}
	services := cfg.BuildServices()
	if len(services) == 0 {
		c.Info("No services with build configuration found")
		c.Exit(0)
	}
	for _, s := range services {
		if len(targets) > 0 && !slices.Contains(targets, s) {
			c.Info("Skipping %s (not in target services list)", s)
			continue
		}
		img := cfg.ServiceImage(s)
		if img == "null" || img == "" {
			c.Error("%s: No image defined", s)
			continue
		}
		if !c.imageLocal(img) {
			c.Error("%s: Image not found locally - %s", s, img)
			continue
		}
		if c.ImageExistsRemote(img) {
			c.Info("%s: Already exists remotely - skipping (use 'republish' to overwrite)", s)
			continue
		}
		c.Info("Publishing %s with latest tag...", s)
		if c.TagAndPushWithLatest(img) {
			c.Success("%s: Published successfully (versioned + latest)", s)
			c.createGitTagsForService(cfg, s, img)
		} else {
			c.Error("%s: Publish failed", s)
		}
	}
	c.PushGitTags()
	c.Success("Publish completed")
	return 0
}

func argAt(args []string, i int) string {
	if i < len(args) {
		return args[i]
	}
	return ""
}

// CmdRepublish implements `promote republish [stage]`.
func (c *Ctx) CmdRepublish(args []string) int {
	if len(args) > 0 && (args[0] == "--help" || args[0] == "-h") {
		c.ShowHelp("republish")
		return 0
	}
	c.EnsureDockerContext()
	doBuild := true
	var targets []string
	version, stage := "", ""
	if len(args) > 0 && args[0] != "" && !strings.HasPrefix(args[0], "-") {
		stage, args = args[0], args[1:]
	}
	for i := 0; i < len(args); {
		switch args[i] {
		case "--build":
			doBuild, i = true, i+1
		case "--no-build":
			doBuild, i = false, i+1
		case "--dockerhub":
			if !c.SetDockerHubOverride(argAt(args, i+1)) {
				c.Exit(1)
			}
			i += 2
		case "--service":
			targets, i = append(targets, argAt(args, i+1)), i+2
		case "--version":
			version, i = argAt(args, i+1), i+2
		default:
			c.Error("Unknown option: %s", args[i])
			c.Exit(1)
		}
	}
	if version != "" {
		c.Setenv("VERSION", version)
	}
	c.WarnRateLimits()
	c.Info("Using API throttling (2s min interval) to avoid Docker Hub abuse rate limits")
	if doBuild {
		c.Step("Building", "images before republishing...")
		var buildArgs []string
		if len(targets) > 0 {
			buildArgs = append([]string{"--service"}, targets...)
		}
		if c.buildMain(buildArgs) != 0 {
			c.Error("Build failed. Aborting republish.")
			c.Exit(1)
		}
	}
	c.Step("Republishing", "main images to remote (overwriting if exists)...")
	cfg := c.ComposeJSON(c.VersionOr("v1.0.0"), "main")
	if cfg == nil {
		c.Error("Could not get compose config for main stage")
		c.Exit(1)
	}
	services := cfg.BuildServices()
	if len(services) == 0 {
		c.Info("No services with build configuration found")
		c.Exit(0)
	}
	for n, s := range services {
		if n > 0 {
			c.sleep(3 * time.Second)
		}
		if len(targets) > 0 && !slices.Contains(targets, s) {
			c.Info("Skipping %s (not in target services list)", s)
			continue
		}
		img := cfg.ServiceImage(s)
		if img == "null" || img == "" {
			c.Error("%s: No image defined", s)
			continue
		}
		if !c.imageLocal(img) {
			c.Error("%s: Image not found locally - %s", s, img)
			continue
		}
		if c.ImageExistsRemote(img) {
			c.Warn("%s: Already exists remotely - will be overwritten", s)
		}
		c.Info("Republishing %s with latest tag...", s)
		if c.TagAndPushWithLatest(img) {
			c.Success("%s: Republished successfully (versioned + latest)", s)
			c.createGitTagsForService(cfg, s, img)
		} else {
			c.Error("%s: Republish failed", s)
		}
	}
	c.PushGitTags()
	c.Success("Republish completed")
	if stage != "" {
		if c.CheckDockerAuth() == "unauthenticated" {
			c.Info("Waiting 90s for Docker Hub rate limit reset (unauthenticated)...")
			c.sleep(90 * time.Second)
		} else {
			c.Info("Waiting 45s for Docker Hub to propagate images...")
			c.sleep(45 * time.Second)
		}
		if stage == "main" {
			c.Error("Cannot republish to 'main' - it's the source stage")
			c.Info("'republish <stage>' is for republishing and promoting from main to other stages")
			c.Exit(1)
		}
		c.ValidateStage(stage)
		c.Step("Promoting", "from main to "+stage)
		stageArgs := []string{"--from", "main", "--to", stage}
		for _, t := range targets {
			stageArgs = append(stageArgs, "--service", t)
		}
		if c.CmdStage(stageArgs) != 0 {
			c.Error("Promotion failed")
			c.Exit(1)
		}
		c.Success("Republish and promotion completed: main -> %s", stage)
	}
	return 0
}

// CmdPublishNext implements `promote publish next [stage]`.
func (c *Ctx) CmdPublishNext(args []string) int {
	if len(args) > 0 && (args[0] == "--help" || args[0] == "-h") {
		c.ShowHelp("next")
		return 0
	}
	c.EnsureDockerContext()
	stage := ""
	var f VersionFlags
	if len(args) > 0 && args[0] != "" && !strings.HasPrefix(args[0], "-") {
		stage, args = args[0], args[1:]
		if stage == "main" {
			c.Error("Cannot promote to 'main' - it's the source stage")
			c.Info("'publish next <stage>' is for promoting from main to other stages (dev, staging, etc.)")
			c.Info("Use 'bin/promote publish next' without stage to just publish to main without promotion")
			c.Exit(1)
		}
	}
	var targets []string
	// The images always go to Docker Hub and VERSION is always committed and pushed. --with-git only decides
	// whether the release is also published in Git: the version and latest tags of every service.
	recordInGit, gitRelease := true, false
	for i := 0; i < len(args); {
		switch a := args[i]; a {
		case "--with-git":
			gitRelease, i = true, i+1
		case "--no-git": // kept for old scripts: no Git release, which is the default
			gitRelease, i = false, i+1
		case "--major", "--minor", "--patch", "--bump", "--full":
			g := ParseVersionFlags([]string{a})
			f.Major, f.Minor, f.Patch = f.Major || g.Major, f.Minor || g.Minor, f.Patch || g.Patch
			i++
		case "--dockerhub":
			if !c.SetDockerHubOverride(argAt(args, i+1)) {
				c.Exit(1)
			}
			i += 2
		case "--service":
			targets, i = append(targets, argAt(args, i+1)), i+2
		default:
			c.Error("Unknown option: %s", a)
			c.Exit(1)
		}
	}
	if stage != "" {
		c.ValidateStage(stage)
	}
	// With several Docker Hub accounts only the first run changes VERSION, so only that run records it in Git.
	if c.lookup("PROMOTE_FANOUT_SKIP_VERSION_INCREMENT") == "1" {
		recordInGit = false
	}
	// A repository that cannot take the VERSION commit is a conflict: stop before anything changes.
	var vg *versionGit
	if recordInGit {
		var ok bool
		if vg, ok = c.VersionGitPreflight(); !ok {
			c.Error("Aborting: VERSION was not changed.")
			c.Exit(1)
		}
	}
	current := CurrentVersion(c.Dir)
	c.Info("Current version: %s", current)
	var next string
	if c.lookup("PROMOTE_FANOUT_SKIP_VERSION_INCREMENT") == "1" {
		next = current
		c.Info("Reusing version %s for this Docker Hub account", next)
	} else {
		next = IncrementVersion(current, f)
		c.Info("New version: %s", next)
		_ = SetVersion(c.Dir, next)
		c.Success("VERSION file updated to %s", next)
	}
	c.Setenv("VERSION", next)
	revert := func() {
		_ = SetVersion(c.Dir, current)
		c.Warn("VERSION reverted to %s", current)
	}

	// Everything that can fail without a build is checked first: a missing login or compose configuration must not
	// surface only after the slowest build.
	if c.CheckDockerAuth() == "unauthenticated" {
		c.Error("Not authenticated with Docker Hub")
		c.Info("Please run: docker login")
		revert()
		c.Exit(1)
	}
	cfg := c.ComposeJSON(next, "main")
	if cfg == nil {
		c.Error("Could not get compose config for main stage")
		revert()
		c.Exit(1)
	}
	services := cfg.BuildServices()
	c.phases = newPhaseTimes()
	defer c.printTimings()

	// Each image is pushed as soon as its build ends, while the others are still building (the slowest build no
	// longer holds back the push of the rest). PROMOTE_PUBLISH_PIPELINE=0 returns to build everything, then push.
	pipeline := len(services) > 0 && c.lookup("PROMOTE_PUBLISH_PIPELINE") != "0"
	jobs := c.registryJobs()
	var pushWG sync.WaitGroup
	var pushMu sync.Mutex
	pushed, pushFailed := map[string]bool{}, false
	if pipeline {
		if c.paced() {
			c.Info("Using API throttling (2s min interval) to avoid Docker Hub abuse rate limits")
		} else {
			c.Info("Pushing each image as soon as it is built, up to %d at a time (PROMOTE_PUSH_JOBS)", jobs)
		}
		slots := make(chan struct{}, jobs)
		c.builtHook = func(built *Ctx, s string) {
			sub := new(Ctx)
			*sub = *built // an own copy: in a serial build the next build keeps using the original
			pushWG.Add(1)
			go func() {
				defer pushWG.Done()
				slots <- struct{}{}
				defer func() { <-slots }()
				if pw, ok := sub.Out.(*prefixWriter); ok {
					defer pw.Flush()
				}
				ok := sub.publishService(cfg, s, gitRelease)
				pushMu.Lock()
				pushed[s] = true
				if !ok {
					pushFailed = true
				}
				pushMu.Unlock()
			}()
		}
	}

	c.Step("Step 1", "Building images with version "+next)
	buildOK := c.buildMain(targets) == 0
	c.builtHook = nil
	endWait := c.timed("waiting for pushes")
	pushWG.Wait()
	endWait()
	if !buildOK {
		pushMu.Lock()
		n := len(pushed)
		pushMu.Unlock()
		c.Error("Build failed. Aborting promotion.")
		if n > 0 {
			c.Warn("%d image(s) were already pushed with version %s; they are overwritten when the release is retried.", n, next)
		}
		revert()
		c.Exit(1)
	}
	c.Step("Step 2", "Publishing main images to remote")
	if !pipeline {
		if len(services) == 0 {
			c.Info("No services with build configuration found")
		} else {
			if c.paced() {
				c.Info("Using API throttling (2s min interval) to avoid Docker Hub abuse rate limits")
			} else {
				c.Info("Publishing up to %d services at a time (PROMOTE_PUSH_JOBS)", jobs)
			}
			var selected []string
			for _, s := range services {
				if len(targets) > 0 && !slices.Contains(targets, s) {
					c.Info("Skipping %s (not in target services list)", s)
					continue
				}
				selected = append(selected, s)
			}
			end := c.timed("push (all services)")
			pushFailed = slices.Contains(c.eachService(jobs, selected, func(sub *Ctx, i int) bool {
				return sub.publishService(cfg, selected[i], gitRelease)
			}), false)
			end()
		}
	}
	if len(services) > 0 {
		if gitRelease {
			c.PushGitTags()
		}
		if pushFailed {
			c.Error("Some services failed to publish")
			revert()
			c.Exit(1)
		}
		c.Success("Publish completed")
	}
	// Record the published version in the repository. A rejected push means the remote moved meanwhile.
	if recordInGit {
		c.Step("Git", "Committing and pushing VERSION "+next)
		endGit := c.timed("git: commit and push VERSION")
		committed := c.VersionGitCommitPush(vg, next)
		endGit()
		if !committed {
			_ = SetVersion(c.Dir, current)
			c.Warn("VERSION reverted to %s", current)
			c.Exit(1)
		}
	}
	if stage != "" {
		c.Step("Step 3", "Promoting from main to "+stage)
		stageArgs := []string{"--from", "main", "--to", stage, "--from-version", next, "--to-version", next}
		for _, t := range targets {
			stageArgs = append(stageArgs, "--service", t)
		}
		// The latest tag of main was just aliased to this very version, so it can be promoted with the versioned tag.
		c.latestFollowsSource = true
		endPromote := c.timed("promotion main -> " + stage)
		promoted := c.CmdStage(stageArgs) == 0
		endPromote()
		if !promoted {
			c.Error("Promotion failed. VERSION remains at %s.", next)
			c.Exit(1)
		}
		c.Header("Next promotion completed successfully!")
		c.Info("Version: %s -> %s", current, next)
		c.Info("Target stage: %s", stage)
	} else {
		c.Header("Publish next completed successfully!")
		c.Info("Version: %s -> %s", current, next)
		c.Info("Published to main only (no promotion stage specified)")
	}
	return 0
}

// publishService pushes one freshly built service to the registry as its versioned tag and as latest and,
// for a Git release (--with-git), tags its sources. The latest tag is a registry alias of the versioned image just pushed: no second upload
// negotiation of every layer. It returns false when the versioned image could not be published.
func (c *Ctx) publishService(cfg *ComposeConfig, s string, gitRelease bool) bool {
	defer c.timed("push " + s)()
	img := cfg.ServiceImage(s)
	if img == "null" || img == "" {
		c.Error("%s: No image defined", s)
		return false
	}
	c.Info("Publishing %s with latest tag...", s)
	latest := LatestImageName(img)
	if c.Succeeds("docker", c.dockerArgs("tag", img, latest)...) {
		c.Success("Tagged as latest: %s", latest)
	} else {
		c.Warn("Failed to tag as latest (non-critical)")
	}
	c.Info("Pushing versioned image: %s", img)
	if c.RunNoStdin(nil, "docker", c.dockerArgs("push", "--quiet", img)...) != 0 {
		c.Error("Failed to push versioned: %s", img)
		return false
	}
	c.Success("Pushed versioned: %s", img)
	if latest == img { // the tag carries no version to replace: there is no separate latest tag to publish
		c.Warn("%s: the image tag has no version suffix, so there is no latest tag to publish", s)
		if gitRelease {
			c.createGitTagsForService(cfg, s, img)
		}
		return true
	}
	c.Info("Pushing latest image: %s", latest)
	if c.CreateRemoteAlias(img, latest, 3, 2*time.Second) || c.RunNoStdin(nil, "docker", c.dockerArgs("push", "--quiet", latest)...) == 0 {
		c.Success("Pushed latest: %s", latest)
	} else {
		c.Warn("Failed to push latest (non-critical)")
	}
	c.Success("%s: Published successfully (versioned + latest)", s)
	if gitRelease {
		c.createGitTagsForService(cfg, s, img)
	}
	c.authDelay(2*time.Second, 2*time.Second)
	return true
}

var contextLine = regexp.MustCompile(`(?m)^\s+context:\s*(.*)$`)

// PrepareBuildContexts detects every build context and prepares its images (prepare_build_contexts). The image
// preparation is native: it replaces the former TypeScript dockerize helper, so no Node.js or tsc is needed.
func (c *Ctx) PrepareBuildContexts() {
	c.Step("Preparation", "Detecting build contexts")
	c.Info("Detecting build directories from docker-compose...")
	var composeArgs []string
	for _, f := range c.ComposeFiles {
		composeArgs = append(composeArgs, "-f", f)
	}
	c.Info("Compose files: %s", strings.Join(composeArgs, " "))
	args := append(c.ComposeArgs(), "config")
	out, _ := c.OutputEnv([]string{"VERSION=" + c.VersionOr("v1.0.0")}, "docker", args...)
	seen := map[string]bool{}
	var contexts []string
	for _, m := range contextLine.FindAllStringSubmatch(out, -1) {
		if v := strings.TrimSpace(m[1]); v != "" && !seen[v] {
			seen[v] = true
			contexts = append(contexts, v)
		}
	}
	slices.Sort(contexts)
	c.Info("Found build contexts: %s", strings.Join(contexts, "\n"))
	if len(contexts) == 0 {
		c.Warn("No build contexts detected in compose, using fallback...")
		deploy := c.lookup("DEPLOY_HOME")
		if isDir(deploy + "/images") {
			contexts = []string{"./images"}
		} else if isDir(deploy + "/services") {
			contexts = []string{"./services"}
		}
	}
	for _, ctx := range contexts {
		path := strings.TrimPrefix(ctx, "./")
		if !isDir(c.Path(path)) {
			path = c.lookup("DEPLOY_HOME") + "/" + path
		}
		if isDir(c.Path(path)) {
			c.Info("Preparing images in: %s", path)
			for _, v := range prepareImages(c.Path(path)) {
				c.Info("  %s", v)
			}
		}
	}
}

// prepareImages is the native port of the dockerize helper. Like dockerize (which opened every image in
// read-only mode), it reads each image directory's version metadata and writes nothing: a missing VERSION
// defaults to v1.0.0 and the result is reported per image.
func prepareImages(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var versions []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		versions = append(versions, e.Name()+"="+imageVersion(filepath.Join(dir, e.Name())))
	}
	return versions
}

// imageVersion returns the first non-empty line of <dir>/VERSION, prefixed with "v"; v1.0.0 when absent.
func imageVersion(dir string) string {
	v := "v1.0.0"
	if b, err := os.ReadFile(filepath.Join(dir, "VERSION")); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			if l = strings.TrimSpace(l); l != "" {
				v = l
				break
			}
		}
	}
	if !strings.HasPrefix(v, "v") {
		v = "v" + v
	}
	return v
}

func isDir(p string) bool { st, err := os.Stat(p); return err == nil && st.IsDir() }

// CmdBuild implements `promote build`.
// buildMain builds the images publish pushes: always the main stage. STAGE otherwise comes from the git branch
// (LoadEnv), and a branch other than main built <service>-<branch>-<version> while the push looked for
// <service>-main-<version> ("tag does not exist").
func (c *Ctx) buildMain(args []string) int {
	c.Setenv("STAGE", "main")
	return c.CmdBuild(args)
}

func (c *Ctx) CmdBuild(args []string) int {
	if len(args) > 0 && (args[0] == "--help" || args[0] == "-h") {
		c.ShowHelp("build")
		return 0
	}
	var targets []string
	var f VersionFlags
	next, dockerfile, attempts := false, "", 20
	for i := 0; i < len(args); {
		switch a := args[i]; a {
		case "--next":
			next, i = true, i+1
		case "--major", "--minor", "--patch", "--bump", "--full":
			g := ParseVersionFlags([]string{a})
			f.Major, f.Minor, f.Patch = f.Major || g.Major, f.Minor || g.Minor, f.Patch || g.Patch
			i++
		case "--dev":
			dockerfile, i = "dev.dockerfile", i+1
		case "--dockerhub":
			if !c.SetDockerHubOverride(argAt(args, i+1)) {
				c.Exit(1)
			}
			i += 2
		case "--service":
			targets, i = append(targets, argAt(args, i+1)), i+2
		case "--retry":
			fmt.Sscanf(argAt(args, i+1), "%d", &attempts)
			i += 2
		default:
			targets, i = append(targets, a), i+1
		}
	}
	if next && c.lookup("PROMOTE_FANOUT_SKIP_VERSION_INCREMENT") != "1" {
		current := CurrentVersion(c.Dir)
		c.Info("Current version: %s", current)
		nv := IncrementVersion(current, f)
		c.Info("New version: %s", nv)
		_ = SetVersion(c.Dir, nv)
		c.Success("VERSION file updated to %s", nv)
		c.Setenv("VERSION", nv)
	} else if next {
		c.Setenv("VERSION", CurrentVersion(c.Dir))
		c.Info("Reusing version %s for this Docker Hub account", c.Version())
	}
	c.EnsureDockerContext()
	c.RequireDockerDaemon()
	c.PrepareBuildContexts()
	c.Setenv("DOCKER_BUILDKIT", "1")
	c.Setenv("COMPOSE_DOCKER_CLI_BUILD", "1")
	c.Setenv("VERSION", c.VersionOr("v1.0.0"))
	if dockerfile != "" {
		c.Setenv("DOCKERFILE", dockerfile)
		c.Info("Building with DOCKERFILE: %s", dockerfile)
	}
	c.Info("Building with VERSION: %s", c.Version())
	services := targets
	if len(services) == 0 {
		if cfg := c.ComposeJSON(c.Version(), c.StageOr("main")); cfg != nil {
			services = cfg.BuildServices()
		}
	}
	jobs := 3
	if v := c.lookup("PROMOTE_BUILD_JOBS"); v != "" {
		fmt.Sscanf(v, "%d", &jobs)
	}
	if !c.BuildServicesParallel(jobs, attempts, services) {
		c.Exit(1)
	}
	c.Success("Build completed successfully")
	c.Header("Built Images")
	for _, s := range services {
		c.Info("  %s: %s/private:%s-%s-%s-%s", s, c.lookup("DOCKERHUB"), c.Project(), s, c.Stage(), c.Version())
	}
	return 0
}

// CmdPull implements `promote pull [service...]`.
func (c *Ctx) CmdPull(args []string) int {
	if len(args) > 0 && (args[0] == "--help" || args[0] == "-h") {
		c.ShowHelp("pull")
		return 0
	}
	c.EnsureDockerContext()
	c.RequireDockerDaemon()
	c.Step("Pulling", "images from remote...")
	env := []string{"VERSION=" + c.VersionOr("v1.0.0")}
	if len(args) == 0 {
		c.RunEnv(env, "docker", append(c.ComposeArgs(), "pull")...)
	} else {
		for _, s := range args {
			c.Info("Pulling service: %s", s)
			c.RunEnv(env, "docker", append(c.ComposeArgs(), "pull", s)...)
		}
	}
	c.Success("Pull completed")
	return 0
}

// iec formats a byte count like `numfmt --to=iec-i --suffix=B` (rounding up).
func iec(n int64) string {
	units := []string{"", "Ki", "Mi", "Gi", "Ti", "Pi", "Ei"}
	v, i := float64(n), 0
	for v >= 1024 && i < len(units)-1 {
		v /= 1024
		i++
	}
	if i == 0 {
		return fmt.Sprintf("%dB", n)
	}
	ceil := func(x float64, scale float64) float64 {
		y := x * scale
		if y != float64(int64(y)) {
			y = float64(int64(y)) + 1
		}
		return y / scale
	}
	if v < 10 {
		return fmt.Sprintf("%.1f%sB", ceil(v, 10), units[i])
	}
	return fmt.Sprintf("%d%sB", int64(ceil(v, 1)), units[i])
}

func short(d string) string {
	if len(d) > 16 {
		return d[:16]
	}
	return d
}

// CmdStatus implements `promote status [--stage <stage>]`.
func (c *Ctx) CmdStatus(args []string) int {
	target := ""
	for i := 0; i < len(args); {
		if args[i] == "--stage" {
			target, i = argAt(args, i+1), i+2
			continue
		}
		c.Error("Unknown option: %s", args[i])
		c.Exit(1)
	}
	stages := c.Stages()
	c.EnsureDockerContext()
	if target != "" {
		c.ValidateStage(target)
		stages = []string{target}
	}
	c.Header("Docker Image Tags Status")
	for _, stage := range stages {
		c.Println("🔶 Stage: " + stage)
		c.Println(rule)
		cfg := c.ComposeJSON(c.VersionOr("v1.0.0"), stage)
		if cfg == nil {
			c.Warn("Could not get compose config for stage '%s'", stage)
			c.Println("")
			continue
		}
		services := cfg.BuildServices()
		if len(services) == 0 {
			c.Info("No services with build configuration found")
			c.Println("")
			continue
		}
		for _, s := range services {
			img := cfg.ServiceImage(s)
			if img == "null" || img == "" {
				c.Println("   📦 " + s + ": ❌ No image defined")
				continue
			}
			var created, sizeHuman, localDigest string
			localExists := c.imageLocal(img)
			if localExists {
				created, _ = c.Output("docker", "image", "inspect", img, "--format", "{{.Created}}")
				created = strings.TrimSpace(created)
				size, _ := c.Output("docker", "image", "inspect", img, "--format", "{{.Size}}")
				size = strings.TrimSpace(size)
				var n int64
				if _, err := fmt.Sscanf(size, "%d", &n); err == nil {
					sizeHuman = iec(n)
				} else {
					sizeHuman = size + " bytes"
				}
				localDigest = c.LocalImageDigest(img)
			}
			remote := c.RemoteImageDigest(img)
			switch {
			case localExists && remote != "":
				if localDigest == remote {
					c.Println("   📦 " + s + ": ✅ SYNCED (local = remote)")
				} else {
					c.Println("   📦 " + s + ": ⚠️  DIFFERENT (local ≠ remote)")
				}
				c.Println("      Image: " + img)
				c.Println("      Created: " + created)
				c.Println("      Size: " + sizeHuman)
				c.Println("      Local digest:  sha256:" + short(localDigest) + "...")
				c.Println("      Remote digest: sha256:" + short(remote) + "...")
			case localExists:
				c.Println("   📦 " + s + ": 📍 LOCAL ONLY (not published)")
				c.Println("      Image: " + img)
				c.Println("      Created: " + created)
				c.Println("      Size: " + sizeHuman)
				c.Println("      Local digest: sha256:" + short(localDigest) + "...")
			case remote != "":
				c.Println("   📦 " + s + ": ☁️  REMOTE ONLY (pull to get locally)")
				c.Println("      Image: " + img)
				c.Println("      Remote digest: sha256:" + short(remote) + "...")
			default:
				c.Println("   📦 " + s + ": ❌ NOT FOUND")
				c.Println("      Image: " + img)
			}
			c.Println("")
		}
	}
	c.Println(rule)
	return 0
}
