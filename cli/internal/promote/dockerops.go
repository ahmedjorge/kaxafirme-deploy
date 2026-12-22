package promote

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

const apiMinInterval = 2 * time.Second

// Throttle spaces Docker API calls (promote-utils.sh throttle_docker_api), remembering the last call in a file.
func (c *Ctx) Throttle() {
	if c.getenv("KXF_NO_SLEEP") == "1" || !c.paced() {
		return
	}
	file := filepath.Join(os.TempDir(), "docker_api_last_call")
	now := time.Now()
	if b, err := os.ReadFile(file); err == nil {
		if last, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64); err == nil {
			if elapsed := now.Sub(time.Unix(last, 0)); elapsed < apiMinInterval {
				c.sleep(apiMinInterval - elapsed)
			}
		}
	}
	_ = os.WriteFile(file, []byte(strconv.FormatInt(time.Now().Unix(), 10)+"\n"), 0o644)
}

// dockerArgs prefixes docker arguments with the credentials directory.
func (c *Ctx) dockerArgs(args ...string) []string {
	return append([]string{"--config", c.DockerConfig}, args...)
}

// DockerInfoOK reports whether the daemon answers with the project's credentials.
func (c *Ctx) DockerInfoOK() bool { return c.Succeeds("docker", c.dockerArgs("info")...) }

var dockerHubAccount = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

// SetDockerHubOverride implements --dockerhub <account> (set_dockerhub_override).
func (c *Ctx) SetDockerHubOverride(account string) bool {
	if account == "" || strings.HasPrefix(account, "--") {
		c.Error("--dockerhub requires a Docker Hub account/namespace")
		return false
	}
	if !dockerHubAccount.MatchString(account) {
		c.Error("Conta Docker Hub inválida: '%s'", account)
		c.Info("Para usar todos os perfis locais, passe: --dockerhub '*'")
		c.Info("As aspas impedem o shell de expandir * em nomes de ficheiros.")
		return false
	}
	project := filepath.Join(c.Dir, ".promote", account, "config.json")
	home, _ := os.UserHomeDir()
	stored := filepath.Join(home, ".promote", account, "config.json")
	switch {
	case fileExists(project):
		c.DockerConfig = filepath.Dir(project)
	case fileExists(stored):
		c.DockerConfig = filepath.Dir(stored)
	default:
		c.Error("No authentication profile found for '%s'", account)
		c.Info("Run: bin/promote auth copy %s", account)
		return false
	}
	c.Setenv("PROMOTE_DOCKER_CONFIG", c.DockerConfig)
	c.Setenv("DOCKERHUB", account)
	c.Info("Using Docker Hub account: %s", account)
	return true
}

func fileExists(p string) bool { st, err := os.Stat(p); return err == nil && !st.IsDir() }

// ProjectDockerHubProfiles lists the profiles copied into <project>/.promote (never ~/.promote), sorted.
func (c *Ctx) ProjectDockerHubProfiles() []string {
	entries, err := os.ReadDir(filepath.Join(c.Dir, ".promote"))
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() && fileExists(filepath.Join(c.Dir, ".promote", e.Name(), "config.json")) {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out
}

// CheckDockerAuth checks for Docker Hub credentials in the selected client config.
// This is a local availability check; the registry validates credentials on push.
// Daemon information does not describe the client's registry credentials.
func (c *Ctx) CheckDockerAuth() string {
	if key := c.DockerConfig + "\x00"; strings.HasPrefix(c.authState, key) {
		return strings.TrimPrefix(c.authState, key)
	}
	state := "unauthenticated"
	if c.hasDockerHubCredentials() {
		state = "authenticated"
	}
	c.authState = c.DockerConfig + "\x00" + state
	return state
}

func (c *Ctx) hasDockerHubCredentials() bool {
	var cfg struct {
		Auths map[string]struct {
			Auth, IdentityToken, RegistryToken string
		}
		CredsStore  string
		CredHelpers map[string]string
	}
	data, err := os.ReadFile(filepath.Join(c.DockerConfig, "config.json"))
	if err != nil || json.Unmarshal(data, &cfg) != nil {
		return false
	}
	for _, registry := range []string{"https://index.docker.io/v1/", "index.docker.io", "docker.io", "registry-1.docker.io"} {
		helper := cfg.CredHelpers[registry]
		if helper == "" {
			helper = cfg.CredsStore
		}
		if helper != "" {
			cmd := c.Cmd("docker-credential-"+helper, "get")
			cmd.Stdin = strings.NewReader(registry + "\n")
			out, err := cmd.Output()
			var credentials struct{ Username, Secret string }
			if err == nil && json.Unmarshal(out, &credentials) == nil && credentials.Username != "" && credentials.Secret != "" {
				return true
			}
			continue
		}
		auth := cfg.Auths[registry]
		if auth.Auth != "" || auth.IdentityToken != "" || auth.RegistryToken != "" {
			return true
		}
	}
	return false
}

// WarnRateLimits explains the Docker Hub limits when not authenticated.
func (c *Ctx) WarnRateLimits() {
	if c.CheckDockerAuth() != "unauthenticated" {
		return
	}
	c.Warn("Not authenticated with Docker Hub - rate limits apply:")
	c.Warn("  - Unauthenticated: 100 pulls per 6 hours per IP")
	c.Warn("  - Abuse limit: ~1000 requests per minute")
	c.Info("Consider authenticating with: docker login")
	c.Info("Or upgrade to Docker Hub Pro/Team/Business for unlimited pulls")
	c.Println("")
}

// CheckPrerequisites verifies docker (and jq is not needed: JSON is parsed natively), git, and a running daemon.
func (c *Ctx) CheckPrerequisites() {
	var missing []string
	if !c.HasCommand("docker") {
		missing = append(missing, "docker")
	}
	if !c.HasCommand("git") {
		missing = append(missing, "git")
	}
	if len(missing) > 0 {
		c.Error("Missing required tools: %s", strings.Join(missing, " "))
		c.Info("Please install the missing tools and try again.")
		c.Exit(1)
	}
	if !c.Succeeds("docker", "info") {
		c.Warn("Docker daemon is not running, attempting to start...")
		c.startDockerDaemon()
		c.sleep(3 * time.Second)
		if !c.Succeeds("docker", "info") {
			c.Error("Failed to start Docker daemon")
			c.Info("Please start Docker manually and try again.")
			c.Exit(1)
		}
		c.Success("Docker daemon started successfully")
	}
}

// startDockerDaemon tries the usual ways to start Docker Engine or Desktop for the current OS.
func (c *Ctx) startDockerDaemon() bool {
	started := false
	switch runtime.GOOS {
	case "linux":
		if c.HasCommand("docker-desktop") {
			c.Info("Attempting to start Docker Desktop...")
			started = c.Succeeds("docker-desktop", "start")
		}
		if !started && c.HasCommand("systemctl") {
			c.Info("Attempting to start Docker Engine via systemctl...")
			started = c.Succeeds("systemctl", "start", "docker") || c.Succeeds("sudo", "systemctl", "start", "docker")
		}
		if !started && c.HasCommand("service") {
			c.Info("Attempting to start Docker Engine via service...")
			started = c.Succeeds("sudo", "service", "docker", "start")
		}
	case "darwin":
		c.Info("Attempting to start Docker Desktop...")
		started = c.Succeeds("open", "-a", "Docker")
	case "windows":
		c.Info("Attempting to start Docker Desktop...")
		started = c.Succeeds("cmd", "/c", "start", "", "Docker Desktop")
	}
	if !started {
		c.Error("Could not automatically start Docker")
		c.Info("Manual start options:")
		c.Info("  - Docker Engine: sudo systemctl start docker")
		c.Info("  - Docker Desktop: Start from applications menu or run 'docker-desktop start'")
		return false
	}
	c.Info("Waiting for Docker daemon to be ready...")
	for i := 0; i < 30; i++ {
		if c.Succeeds("docker", "info") {
			return true
		}
		c.sleep(time.Second)
	}
	return false
}

// ---- image helpers

// ImageExistsRemote checks the registry for an image, with 3 attempts (image_exists_remote).
func (c *Ctx) ImageExistsRemote(image string) bool {
	c.Throttle()
	for attempt := 1; attempt <= 3; attempt++ {
		if c.Succeeds("docker", c.dockerArgs("manifest", "inspect", image)...) {
			return true
		}
		if attempt < 3 {
			c.sleep(2 * time.Second)
		}
	}
	return false
}

// LocalImageDigest returns the sha256 of the first repo digest of a local image ("" if none).
func (c *Ctx) LocalImageDigest(image string) string {
	out, _ := c.Output("docker", "image", "inspect", image, "--format", "{{index .RepoDigests 0}}")
	out = strings.TrimSpace(out)
	if i := strings.LastIndex(out, "@sha256:"); i >= 0 {
		return out[i+len("@sha256:"):]
	}
	return ""
}

// RemoteImageDigest returns config.digest (or the first manifest digest) without the sha256: prefix.
func (c *Ctx) RemoteImageDigest(image string) string {
	c.Throttle()
	out, _ := c.Output("docker", c.dockerArgs("manifest", "inspect", image)...)
	var m struct {
		Config    struct{ Digest string }   `json:"config"`
		Manifests []struct{ Digest string } `json:"manifests"`
	}
	if json.Unmarshal([]byte(out), &m) != nil {
		return ""
	}
	d := m.Config.Digest
	if d == "" && len(m.Manifests) > 0 {
		d = m.Manifests[0].Digest
	}
	return strings.TrimPrefix(d, "sha256:")
}

// CompareImageDigests returns 0 same, 1 different, 2 local missing, 3 remote missing.
func (c *Ctx) CompareImageDigests(image string) int {
	local := c.LocalImageDigest(image)
	if local == "" {
		return 2
	}
	remote := c.RemoteImageDigest(image)
	if remote == "" {
		return 3
	}
	if local == remote {
		return 0
	}
	return 1
}

// ComposeConfig is the part of `docker compose config --format json` that promote reads.
type ComposeConfig struct {
	Services map[string]ComposeService `json:"services"`
	order    []string
}

// ComposeService is one service of the resolved compose configuration.
type ComposeService struct {
	Image string          `json:"image"`
	Build json.RawMessage `json:"build"`
}

// HasBuild reports whether the service has a build section.
func (s ComposeService) HasBuild() bool {
	b := strings.TrimSpace(string(s.Build))
	return b != "" && b != "null"
}

// ComposeJSON resolves the compose configuration for a version and stage (nil when compose fails).
func (c *Ctx) ComposeJSON(version, stage string) *ComposeConfig {
	if version == "" {
		version = c.VersionOr("v1.0.0")
	}
	if stage == "" {
		stage = c.StageOr("main")
	}
	args := append(c.ComposeArgs(), "config", "--format", "json")
	out, code := c.OutputEnv([]string{"VERSION=" + version, "STAGE=" + stage}, "docker", args...)
	if code != 0 || strings.TrimSpace(out) == "" {
		return nil
	}
	var cfg ComposeConfig
	if json.Unmarshal([]byte(out), &cfg) != nil {
		return nil
	}
	// jq iterates object keys in the order docker prints them; keep that order.
	cfg.order = jsonKeyOrder(out, "services")
	return &cfg
}

// BuildServices lists the services that have a build section, in the compose output order.
func (cfg *ComposeConfig) BuildServices() []string {
	var out []string
	for _, name := range cfg.orderedServices() {
		if cfg.Services[name].HasBuild() {
			out = append(out, name)
		}
	}
	return out
}

func (cfg *ComposeConfig) orderedServices() []string {
	if len(cfg.order) > 0 {
		return cfg.order
	}
	names := make([]string, 0, len(cfg.Services))
	for n := range cfg.Services {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// ServiceImage returns the image of a service ("null" when none, like get_service_image).
func (cfg *ComposeConfig) ServiceImage(service string) string {
	img := strings.NewReplacer("\n", "", "\r", "").Replace(cfg.Services[service].Image)
	if img == "" {
		return "null"
	}
	return img
}

// jsonKeyOrder returns the keys of the object under top-level key `field`, in document order.
func jsonKeyOrder(doc, field string) []string {
	dec := json.NewDecoder(strings.NewReader(doc))
	tok, err := dec.Token()
	if err != nil || tok != json.Delim('{') {
		return nil
	}
	for dec.More() {
		k, err := dec.Token()
		if err != nil {
			return nil
		}
		if k == field {
			if t, _ := dec.Token(); t != json.Delim('{') {
				return nil
			}
			var keys []string
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return keys
				}
				keys = append(keys, fmt.Sprint(kt))
				var skip json.RawMessage
				if dec.Decode(&skip) != nil {
					return keys
				}
			}
			return keys
		}
		var skip json.RawMessage
		if dec.Decode(&skip) != nil {
			return nil
		}
	}
	return nil
}

// versionSuffix is a version of any number of segments: v1.0.6, but also v8.38.85.3 (projects with four).
var versionSuffix = regexp.MustCompile(`-v?[0-9]+(\.[0-9]+)+$`)

// LatestImageName turns …-v1.0.6 into …-latest (get_latest_image_name / get_latest_git_tag).
func LatestImageName(versioned string) string {
	return versionSuffix.ReplaceAllString(versioned, "-latest")
}

// TagAndPushWithLatest tags an image as latest and pushes both (tag_and_push_with_latest).
func (c *Ctx) TagAndPushWithLatest(versioned string) bool {
	latest := LatestImageName(versioned)
	c.Info("Tagging %s as latest...", versioned)
	if c.Run("docker", c.dockerArgs("tag", versioned, latest)...) != 0 {
		c.Error("Failed to tag as latest: %s", versioned)
		return false
	}
	c.Success("Tagged as latest: %s", latest)
	c.Info("Pushing versioned image: %s", versioned)
	c.Throttle()
	if c.Run("docker", c.dockerArgs("push", versioned)...) != 0 {
		c.Error("Failed to push versioned: %s", versioned)
		return false
	}
	c.Success("Pushed versioned: %s", versioned)
	c.authDelay(2*time.Second, 2*time.Second)
	c.Info("Pushing latest image: %s", latest)
	c.Throttle()
	if c.Run("docker", c.dockerArgs("push", latest)...) != 0 {
		c.Error("Failed to push latest: %s", latest)
		return false
	}
	c.Success("Pushed latest: %s", latest)
	return true
}

// ---- git helpers

func (c *Ctx) superprojectRoot(dir string) string {
	cmd := c.Cmd("git", "rev-parse", "--show-superproject-working-tree")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// CreateGitTag creates (and, in a submodule, pushes) a tag in the build context (create_git_tag).
func (c *Ctx) CreateGitTag(tag, buildContext string) bool {
	if tag == "" || buildContext == "" {
		c.Warn("Missing tag name or build context, skipping tag creation")
		return false
	}
	dir := c.Path(buildContext)
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		c.Warn("Build context directory not found: %s, skipping tag creation", buildContext)
		return false
	}
	inDir := func(args ...string) int {
		cmd := c.Cmd("git", args...)
		cmd.Dir = dir
		cmd.Stdout, cmd.Stderr = c.Out, c.Err
		return exitCodeOf(cmd.Run())
	}
	if c.superprojectRoot(dir) != "" {
		c.Info("Creating git tag in submodule: %s", tag)
		if inDir("tag", "-f", tag) == 0 {
			c.Success("Git tag created in submodule: %s", tag)
			if inDir("push", "--tags", "--force") == 0 {
				c.Success("Git tag pushed to submodule remote")
			} else {
				c.Warn("Failed to push git tag to submodule remote")
			}
		} else {
			c.Warn("Failed to create git tag in submodule: %s", tag)
		}
		return true
	}
	c.Info("Creating git tag: %s", tag)
	if c.Run("git", "tag", "-f", tag) == 0 {
		c.Success("Git tag created: %s", tag)
	} else {
		c.Warn("Failed to create git tag: %s", tag)
	}
	return true
}

// PushGitTags pushes every tag (push_git_tags).
func (c *Ctx) PushGitTags() {
	c.Info("Pushing git tags to remote...")
	if c.Run("git", "push", "--tags", "--force") == 0 {
		c.Success("Git tags pushed to remote")
	} else {
		c.Warn("Failed to push git tags to remote")
	}
}

// CreateGitTagsWithLatest creates the versioned tag and its -latest twin. In a submodule both are pushed in
// one `git push` of just those two refs: `push --tags` once per tag sent every tag of the repository twice per
// service, and that cost grows with every release.
func (c *Ctx) CreateGitTagsWithLatest(tag, buildContext string) {
	latest := LatestImageName(tag)
	dir := c.Path(buildContext)
	if tag == "" || latest == tag || c.superprojectRoot(dir) == "" {
		c.CreateGitTag(tag, buildContext)
		c.CreateGitTag(latest, buildContext)
		return
	}
	inDir := func(args ...string) (string, int) {
		cmd := c.Cmd("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		return strings.TrimSpace(string(out)), exitCodeOf(err)
	}
	c.Info("Creating git tags in submodule: %s, %s", tag, latest)
	for _, t := range []string{tag, latest} {
		if out, code := inDir("tag", "-f", t); code != 0 {
			c.Warn("Failed to create git tag in submodule: %s (%s)", t, out)
			return
		}
	}
	remote := "origin"
	if branch, code := inDir("symbolic-ref", "--quiet", "--short", "HEAD"); code == 0 && branch != "" {
		if r, code := inDir("config", "--get", "branch."+branch+".remote"); code == 0 && r != "" && r != "." {
			remote = r
		}
	}
	if out, code := inDir("push", "--force", remote, "refs/tags/"+tag, "refs/tags/"+latest); code == 0 {
		c.Success("Git tags pushed to submodule remote: %s, %s", tag, latest)
	} else {
		c.Warn("Failed to push git tags to submodule remote '%s': %s", remote, out)
	}
}
