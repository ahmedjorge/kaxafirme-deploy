package promote

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const checkHelp = `Usage: bin/promote check [docker|env|all]

Validate Docker installation, environment setup, and prerequisites.

Subcommands:
  docker (default)  Check Docker installation and configuration
  env               Check environment files and configuration
  all               Run all checks

Description:
  Validates that all prerequisites are in place for using the promote tool.
  Checks include:
    - Docker CLI installed and running
    - Docker version compatibility
    - Docker Compose plugin available
    - Docker context properly configured
    - Docker Hub authentication status
    - Environment files (promote.yml, .env.<stage>)

Examples:
  bin/promote check           # Check Docker installation
  bin/promote check env       # Check environment setup
  bin/promote check all       # Run all checks
`

var nonVersion = regexp.MustCompile(`[^0-9.]`)

// versionGTE reports whether a >= b comparing up to three numeric parts (_version_gte).
func versionGTE(a, b string) bool {
	parse := func(s string) [3]int {
		var out [3]int
		for i, p := range strings.SplitN(nonVersion.ReplaceAllString(s, ""), ".", 4) {
			if i >= 3 {
				break
			}
			out[i], _ = strconv.Atoi(p)
		}
		return out
	}
	x, y := parse(a), parse(b)
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return true
}

func (c *Ctx) dockerVersion() string {
	out, code := c.Output("docker", "--config", c.Dir, "version", "--format", "{{.Client.Version}}")
	if code != 0 {
		return "unknown"
	}
	return strings.TrimSpace(out)
}

func (c *Ctx) composeVersion() string {
	if out, code := c.Output("docker", "--config", c.Dir, "compose", "version", "--short"); code == 0 {
		return strings.TrimSpace(out)
	}
	if out, code := c.Output("docker-compose", "version", "--short"); code == 0 {
		return strings.TrimSpace(out)
	}
	return "unknown"
}

func (c *Ctx) dockerRegistry() string {
	if b, err := os.ReadFile(c.Path("DOCKERHUB")); err == nil {
		return strings.TrimRight(string(b), "\r\n")
	}
	return "docker.io"
}

// CheckDockerRequirements validates Docker, Compose, context and authentication (check_docker_requirements).
func (c *Ctx) CheckDockerRequirements() bool {
	const minDocker, minCompose = "20.10.0", "2.0.0"
	failed := false
	c.Header("Checking Docker Requirements")
	if !c.HasCommand("docker") {
		c.Error("Docker is not installed")
		c.Info("Please install Docker: https://docs.docker.com/get-docker/")
		return false
	}
	c.Success("Docker CLI found")
	if !c.Succeeds("docker", "info") {
		c.Error("Docker daemon is not running")
		c.Info("Please start Docker Desktop or the Docker service")
		return false
	}
	c.Success("Docker daemon is running")
	switch v := c.dockerVersion(); {
	case v == "unknown":
		c.Warn("Could not determine Docker version")
	case !versionGTE(v, minDocker):
		c.Error("Docker version %s is too old", v)
		c.Info("Minimum required: %s", minDocker)
		c.Info("Please upgrade Docker: https://docs.docker.com/engine/install/")
		failed = true
	default:
		c.Success("Docker version: %s", v)
	}
	if !c.Succeeds("docker", "--config", c.Dir, "compose", "version") {
		c.Error("Docker Compose is not available")
		c.Info("Please install Docker Compose plugin")
		failed = true
	} else if v := c.composeVersion(); v != "unknown" && !versionGTE(v, minCompose) {
		c.Warn("Docker Compose version %s may be outdated", v)
		c.Info("Minimum recommended: %s", minCompose)
	} else {
		c.Success("Docker Compose: %s", v)
	}
	c.EnsureDockerContext()
	if entries, err := os.ReadDir(filepath.Join(c.Dir, "contexts", "meta")); err != nil || len(entries) == 0 {
		c.Error("Could not create Docker context in project")
		c.Info("Please ensure ~/.docker/contexts/meta exists and has content")
		failed = true
	}
	registry := c.dockerRegistry()
	if c.CheckDockerAuth() == "unauthenticated" {
		c.Warn("Not authenticated with %s", registry)
		c.Info("Some operations may fail due to rate limits")
		c.Info("Run 'bin/promote auth' to authenticate")
	} else {
		c.Success("Authenticated with %s", registry)
	}
	if !failed {
		c.Success("All Docker requirements satisfied")
		return true
	}
	c.Error("Docker requirements check failed")
	return false
}

// CheckEnvironment validates the project files (check_environment).
func (c *Ctx) CheckEnvironment() bool {
	failed := false
	c.Header("Checking Environment")
	if !c.Exists("promote.yml") {
		c.Error("promote.yml not found")
		c.Info("Run 'bin/promote init' to create initial configuration")
		failed = true
	} else {
		c.Success("promote.yml found")
	}
	if !c.Exists("VERSION") {
		c.Warn("VERSION file not found")
		c.Info("Run 'bin/promote init' to create version file")
	} else {
		v, _ := c.ReadFile("VERSION")
		c.Success("VERSION file: %s", strings.TrimRight(v, "\r\n"))
	}
	if !c.Exists("DOCKERHUB") {
		c.Warn("DOCKERHUB file not found")
		c.Info("Run 'bin/promote init' to set Docker Hub user")
	} else {
		v, _ := c.ReadFile("DOCKERHUB")
		c.Success("Docker Hub user: %s", strings.TrimRight(v, "\r\n"))
	}
	if !c.Exists(".env.example") {
		c.Warn(".env.example not found")
		c.Info("Run 'bin/promote init' to create environment template")
	} else {
		c.Success(".env.example found")
	}
	if c.Exists("promote.yml") {
		stage := c.topLevelScalar("current_stage")
		if stage == "" {
			stage = "main"
		}
		if c.Exists(".env." + stage) {
			c.Success("Environment file for stage '%s': .env.%s", stage, stage)
		} else {
			c.Warn("Environment file for stage '%s' not found: .env.%s", stage, stage)
			c.Info("Run 'bin/promote env generate %s' to create it", stage)
		}
	}
	if !c.Exists("docker-compose.yml") {
		c.Error("docker-compose.yml not found")
		failed = true
	} else {
		c.Success("docker-compose.yml found")
	}
	if !failed {
		c.Success("Environment check completed")
		return true
	}
	c.Error("Environment check failed")
	return false
}

// CmdCheck implements `promote check [docker|env|all]`.
func (c *Ctx) CmdCheck(args []string) int {
	if wantsHelpFirst(args) {
		c.Printf("%s", checkHelp)
		return 0
	}
	kind := argAt(args, 0)
	if kind == "" {
		kind = "docker"
	}
	var ok bool
	switch kind {
	case "docker":
		ok = c.CheckDockerRequirements()
	case "env":
		ok = c.CheckEnvironment()
	case "all":
		ok = c.CheckDockerRequirements() && c.CheckEnvironment()
	default:
		c.Error("Unknown check type: %s", kind)
		c.Info("Valid types: docker, env, all")
		c.Exit(1)
	}
	if ok {
		return 0
	}
	return 1
}
