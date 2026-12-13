package promote

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

func dockerHostSocket(host string) string {
	if strings.HasPrefix(host, "unix://") {
		return strings.TrimPrefix(host, "unix://")
	}
	return ""
}

// EnsureDockerContext reports which Docker contexts are used and detects a reachable endpoint.
func (c *Ctx) EnsureDockerContext() {
	dir := filepath.Join(c.Dir, "contexts", "meta")
	if entries, err := os.ReadDir(dir); err == nil && len(entries) > 0 {
		c.Info("Using project-specific Docker contexts from: %s", dir)
	} else {
		c.Info("No project-specific Docker contexts found, will use globally active context")
	}
	c.ConfigureDockerEndpoint()
}

var hostInMeta = regexp.MustCompile(`"Host":"([^"]*)"`)

func (c *Ctx) dockerHostCandidates() []string {
	var out []string
	add := func(h string) {
		if h == "" {
			return
		}
		for _, e := range out {
			if e == h {
				return
			}
		}
		out = append(out, h)
	}
	home, _ := os.UserHomeDir()
	if runtime.GOOS == "windows" {
		// Docker Desktop and Docker Engine listen on named pipes, not on unix sockets.
		add("npipe:////./pipe/docker_engine")
		add("npipe:////./pipe/dockerDesktopLinuxEngine")
	} else {
		add("unix:///var/run/docker.sock")
		add("unix://" + filepath.Join(home, ".docker", "desktop", "docker.sock"))
		add("unix://" + filepath.Join(home, ".docker", "run", "docker.sock"))
		if x := c.lookup("XDG_RUNTIME_DIR"); x != "" {
			add("unix://" + filepath.Join(x, "docker.sock"))
		}
		add("unix:///run/user/" + uidString() + "/docker.sock")
	}
	if c.HasCommand("docker") {
		for _, name := range []string{"desktop-linux", "default"} {
			out, _ := c.Output("docker", "context", "inspect", name, "--format", "{{.Endpoints.docker.Host}}")
			add(strings.TrimSpace(out))
		}
	}
	for _, pattern := range []string{
		filepath.Join(c.Dir, "contexts", "meta", "*", "meta.json"),
		filepath.Join(home, ".docker", "contexts", "meta", "*", "meta.json"),
	} {
		files, _ := filepath.Glob(pattern)
		for _, f := range files {
			if b, err := os.ReadFile(f); err == nil {
				if m := hostInMeta.FindSubmatch(b); m != nil {
					add(string(m[1]))
				}
			}
		}
	}
	return out
}

// ConfigureDockerEndpoint finds a working Docker endpoint (configure_docker_endpoint).
func (c *Ctx) ConfigureDockerEndpoint() bool {
	if c.lookup("PROMOTE_DOCKER_ENDPOINT_CONFIGURED") == "true" {
		return true
	}
	if c.HasCommand("docker") {
		active, _ := c.Output("docker", "context", "show")
		active = strings.TrimSpace(active)
		if active != "" && c.Succeeds("docker", "--config", c.DockerConfig, "--context", active, "info") {
			c.Setenv("DOCKER_CONTEXT", active)
			c.Unsetenv("DOCKER_HOST")
			c.Success("Using globally active Docker context: %s", active)
			c.Setenv("PROMOTE_DOCKER_ENDPOINT_CONFIGURED", "true")
			return true
		}
	}
	if h := c.lookup("DOCKER_HOST"); h != "" && c.DockerInfoOK() {
		c.Info("Docker endpoint OK via DOCKER_HOST=%s", h)
		c.Setenv("PROMOTE_DOCKER_ENDPOINT_CONFIGURED", "true")
		return true
	}
	if ctx := c.lookup("DOCKER_CONTEXT"); ctx != "" && c.DockerInfoOK() {
		c.Info("Docker endpoint OK via DOCKER_CONTEXT=%s", ctx)
		c.Setenv("PROMOTE_DOCKER_ENDPOINT_CONFIGURED", "true")
		return true
	}
	for _, cand := range c.dockerHostCandidates() {
		if sock := dockerHostSocket(cand); sock != "" {
			if st, err := os.Stat(sock); err != nil || st.Mode()&os.ModeSocket == 0 {
				continue
			}
		}
		cmd := c.Cmd("docker", c.dockerArgs("info")...)
		cmd.Env = c.Environ("DOCKER_HOST="+cand, "DOCKER_CONTEXT=")
		if cmd.Run() == nil {
			c.Setenv("DOCKER_HOST", cand)
			c.Unsetenv("DOCKER_CONTEXT")
			c.Success("Docker endpoint detected: %s", cand)
			c.Setenv("PROMOTE_DOCKER_ENDPOINT_CONFIGURED", "true")
			return true
		}
	}
	home, _ := os.UserHomeDir()
	c.Warn("Docker daemon not reachable yet.")
	c.Info("Checked Docker Engine, Docker Desktop and rootless Docker sockets.")
	c.Info("If Docker Desktop is running, expected sockets include:")
	c.Info("  %s", filepath.Join(home, ".docker", "desktop", "docker.sock"))
	c.Info("  %s", filepath.Join(home, ".docker", "run", "docker.sock"))
	c.Info("If Docker Engine is running, expected socket is:")
	c.Info("  /var/run/docker.sock")
	c.Setenv("PROMOTE_DOCKER_ENDPOINT_CONFIGURED", "false")
	return false
}

// RequireDockerDaemon exits unless a daemon is reachable (require_docker_daemon || exit 1).
func (c *Ctx) RequireDockerDaemon() {
	if c.ConfigureDockerEndpoint() && c.DockerInfoOK() {
		return
	}
	c.Error("Docker is installed but no reachable daemon was found.")
	c.Info("Start Docker Engine with: sudo systemctl start docker")
	c.Info("Or start Docker Desktop and re-run this command.")
	c.Exit(1)
}
