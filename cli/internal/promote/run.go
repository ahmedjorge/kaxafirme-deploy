package promote

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// currentStage reads current_stage from promote.yml ("" when absent).
func (c *Ctx) currentStage() string { return c.topLevelScalar("current_stage") }

// projectName: $PROJECT, then promote.yml project:, then "project".
func (c *Ctx) projectName() string {
	if p := c.Project(); p != "" {
		return p
	}
	if p := c.topLevelScalar("project"); p != "" {
		return p
	}
	return "project"
}

// envFileFor picks .env.<stage> or the first existing fallback.
func (c *Ctx) envFileFor(stage string, fallbacks []string, warn bool) string {
	file := ".env." + stage
	if c.Exists(file) {
		return file
	}
	if warn {
		c.Warn("Environment file not found: %s", file)
	}
	for _, f := range fallbacks {
		if c.Exists(f) {
			if warn {
				c.Info("Using fallback env file: %s", f)
			}
			return f
		}
	}
	return file
}

var restartLine = regexp.MustCompile(`(?m)^(\s*)restart:\s*.*$`)

// disableRestart sets restart: "no" on every service of a merged compose config. It parses the YAML
// (the Bash used yq, or sed when yq was missing) and falls back to the sed-style rewrite on failure.
func disableRestart(merged string) string {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(merged), &doc); err == nil && doc.Kind == yaml.DocumentNode && len(doc.Content) > 0 && doc.Content[0].Kind == yaml.MappingNode {
		root := doc.Content[0]
		for i := 0; i+1 < len(root.Content); i += 2 {
			if root.Content[i].Value != "services" || root.Content[i+1].Kind != yaml.MappingNode {
				continue
			}
			services := root.Content[i+1]
			for j := 1; j < len(services.Content); j += 2 {
				svc := services.Content[j]
				if svc.Kind != yaml.MappingNode {
					continue
				}
				found := false
				for k := 0; k+1 < len(svc.Content); k += 2 {
					if svc.Content[k].Value == "restart" {
						svc.Content[k+1] = &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "no", Style: yaml.DoubleQuotedStyle}
						found = true
					}
				}
				if !found {
					svc.Content = append(svc.Content,
						&yaml.Node{Kind: yaml.ScalarNode, Value: "restart"},
						&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "no", Style: yaml.DoubleQuotedStyle})
				}
			}
		}
		var buf bytes.Buffer
		enc := yaml.NewEncoder(&buf)
		enc.SetIndent(2)
		if enc.Encode(&doc) == nil && enc.Close() == nil {
			return buf.String()
		}
	}
	return restartLine.ReplaceAllString(merged, `${1}restart: "no"`)
}

// createTempComposeNoRestart merges the compose files and writes them without restart policies.
func (c *Ctx) createTempComposeNoRestart(envFile string, composeArgs []string) string {
	temp := filepath.Join(os.TempDir(), fmt.Sprintf("docker-compose.run.%d.%d.yml", os.Getpid(), rand.Intn(32768)))
	args := []string{"--config", c.Dir, "compose"}
	if envFile != "" && c.Exists(envFile) {
		args = append(args, "--env-file", envFile)
	}
	args = append(append(args, composeArgs...), "config")
	merged, code := c.Output("docker", args...)
	if code != 0 {
		c.Error("Failed to generate merged compose config")
		c.Exit(1)
	}
	if err := os.WriteFile(temp, []byte(disableRestart(merged)), 0o644); err != nil {
		c.Error("Failed to create temporary compose file")
		c.Exit(1)
	}
	c.withOut(c.Err, func() {
		c.Step("Preparing", "temporary compose file (restart disabled)")
		c.Info("Created temporary compose: %s", temp)
		c.Info("Set restart policy to no for all services")
	})
	return temp
}

var digits = regexp.MustCompile(`^[0-9]+$`)

func (c *Ctx) countdown() {
	for i := 10; i >= 1; i-- {
		fmt.Fprintf(c.Out, "%d... ", i)
		c.sleep(time.Second)
	}
	c.Println("")
}

// CmdRun implements `promote run`.
func (c *Ctx) CmdRun(args []string) int {
	if wantsHelpFirst(args) {
		c.Printf("%s", runHelp)
		return 0
	}
	composeType, explicit := "main", false
	detach, follow := true, true
	build, dockerfile, dev := false, "", false
	maxAttempts := "1"
	forceRecreate, noDeps, removeVolumes := false, false, false
	var extra, extraCompose []string
	for i := 0; i < len(args); {
		a := args[i]
		switch {
		case strings.HasPrefix(a, "+"):
			extraCompose = append(extraCompose, "docker-compose."+a[1:]+".yml")
			i++
		case a == "deploy" || a == "infra" || a == "service" || a == "main" || a == "*" || a == "all":
			composeType, explicit, i = a, true, i+1
		case a == "-d" || a == "--detach":
			detach, i = true, i+1
		case a == "--no-logs":
			follow, i = false, i+1
		case a == "--build":
			build, i = true, i+1
		case a == "--dev":
			dev, dockerfile, build, i = true, "dev.dockerfile", true, i+1
		case a == "--retry":
			maxAttempts = "20"
			if n := argAt(args, i+1); digits.MatchString(n) {
				maxAttempts = n
				i += 2
			} else {
				i++
			}
		case strings.HasPrefix(a, "--retry="):
			maxAttempts, i = strings.TrimPrefix(a, "--retry="), i+1
		case a == "--force-recreate":
			forceRecreate, i = true, i+1
		case a == "--no-deps":
			noDeps, i = true, i+1
		case a == "--rm", a == "-h", a == "--help":
			i++
		case a == "-v" || a == "--volume":
			removeVolumes, i = true, i+1
		default:
			extra, i = append(extra, a), i+1
		}
	}
	if dev && !explicit {
		composeType = "all"
	}
	c.EnsureDockerContext()
	stage := c.currentStage()
	if stage == "" {
		stage = "main"
	}
	envFile := c.envFileFor(stage, []string{".env.local", ".env", "stack.env", ".env.example"}, true)
	c.Header("Running Docker Compose")
	c.Info("Stage: %s", stage)
	if envFile != "" && c.Exists(envFile) {
		c.Info("Env file: %s", envFile)
	} else {
		c.Info("Env file: none")
	}
	c.Info("Compose type: %s", composeType)
	if dev {
		c.Info("Dev mode: enabled")
	}
	attempts, err := strconv.Atoi(maxAttempts)
	if !digits.MatchString(maxAttempts) || err != nil || attempts < 1 {
		c.Error("--retry must be a positive integer")
		c.Exit(1)
	}
	if dockerfile != "" {
		c.Setenv("DOCKERFILE", dockerfile)
		c.Info("Using DOCKERFILE: %s", dockerfile)
	}
	if attempts > 1 {
		c.Info("Retry attempts: %d", attempts)
	}
	var files []string
	addFile := func(f string) { files = append(files, "-f", f) }
	switch composeType {
	case "main":
		addFile("docker-compose.yml")
		c.Step("Starting", "main compose configuration")
	case "deploy":
		if !c.Exists("docker-compose.deploy.yml") {
			c.Error("docker-compose.deploy.yml not found")
			c.Exit(1)
		}
		addFile("docker-compose.deploy.yml")
		c.Step("Starting", "deploy configuration (assets + services + infra)")
	case "infra":
		if !c.Exists("docker-compose.infra.yml") {
			c.Error("docker-compose.infra.yml not found")
			c.Exit(1)
		}
		addFile("docker-compose.infra.yml")
		c.Step("Starting", "infrastructure only (postgres, mongo, minio)")
	case "service":
		if !c.Exists("docker-compose.services.yml") {
			c.Error("docker-compose.services.yml not found")
			c.Exit(1)
		}
		addFile("docker-compose.services.yml")
		c.Step("Starting", "services with infrastructure dependencies")
	default: // "*" and "all"
		switch {
		case c.Exists("docker-compose.yml"):
			addFile("docker-compose.yml")
			c.Step("Starting", "all configurations via main compose")
		case c.Exists("docker-compose.deploy.yml"):
			addFile("docker-compose.deploy.yml")
			c.Step("Starting", "all configurations via deploy")
		default:
			for _, f := range []string{"docker-compose.yml", "docker-compose.infra.yml", "docker-compose.services.yml"} {
				if c.Exists(f) {
					addFile(f)
				}
			}
			c.Step("Starting", "all available compose files")
		}
	}
	if len(extraCompose) > 0 {
		c.Info("Extra compose files:")
		for _, f := range extraCompose {
			if c.Exists(f) {
				addFile(f)
				c.Info("  + %s", f)
			} else {
				c.Warn("  + %s (not found, skipping)", f)
			}
		}
	}
	temp := c.createTempComposeNoRestart(envFile, files)
	defer os.Remove(temp)

	cmdArgs := []string{"-f", temp, "up"}
	if detach {
		cmdArgs = append(cmdArgs, "--detach")
	}
	if build {
		cmdArgs = append(cmdArgs, "--build")
	}
	if forceRecreate {
		cmdArgs = append(cmdArgs, "--force-recreate")
	}
	if noDeps {
		cmdArgs = append(cmdArgs, "--no-deps")
	}
	if removeVolumes {
		cmdArgs = append(cmdArgs, "--volumes")
	}
	cmdArgs = append(cmdArgs, extra...)
	c.Info("Executing: docker compose %s", strings.Join(cmdArgs, " "))
	c.Info("Note: Using temporary compose file with restart policy disabled")
	c.Println("")
	for attempt := 1; attempt <= attempts; attempt++ {
		if attempts > 1 {
			c.Info("Attempt %d of %d...", attempt, attempts)
		}
		if c.Run("docker", append([]string{"--config", c.Dir, "compose"}, cmdArgs...)...) == 0 {
			break
		}
		if attempt >= attempts {
			c.Error("Failed to start docker compose after %d attempt(s)", attempts)
			c.Exit(1)
		}
		c.Warn("Docker compose failed on attempt %d. Retrying in 10 seconds...", attempt)
		c.countdown()
	}
	c.Success("Docker compose started successfully")
	if follow && detach {
		c.Info("Following logs (Ctrl+C to stop)...")
		c.Println("")
		c.Run("docker", "--config", c.Dir, "compose", "-f", temp, "logs", "-f")
	}
	return 0
}

// CmdStop implements `promote stop`.
func (c *Ctx) CmdStop(args []string) int {
	if wantsHelpFirst(args) {
		c.Printf("%s", stopHelp)
		return 0
	}
	composeType := "main"
	var extra []string
	timeout, removeVolumes := "", false
	if first := argAt(args, 0); first != "" && !strings.HasPrefix(first, "-") {
		composeType, args = first, args[1:]
	} else if first != "" {
		extra, args = append(extra, first), args[1:]
	}
	for i := 0; i < len(args); {
		switch args[i] {
		case "-v", "--volumes":
			removeVolumes, i = true, i+1
		case "-t", "--timeout":
			timeout, i = argAt(args, i+1), i+2
		default:
			extra, i = append(extra, args[i]), i+1
		}
	}
	c.EnsureDockerContext()
	stage := c.currentStage()
	if stage == "" {
		stage = "main"
	}
	envFile := c.envFileFor(stage, []string{".env.local", ".env", "stack.env", ".env.example"}, false)
	c.Header("Stopping Docker Compose")
	c.Info("Stage: %s", stage)
	if envFile != "" && c.Exists(envFile) {
		c.Info("Env file: %s", envFile)
	} else {
		c.Info("Env file: none")
	}
	c.Info("Compose type: %s", composeType)
	var files []string
	switch composeType {
	case "main":
		files = []string{"-f", "docker-compose.yml"}
	case "deploy":
		files = []string{"-f", "docker-compose.deploy.yml"}
	case "infra":
		files = []string{"-f", "docker-compose.infra.yml"}
	case "service":
		files = []string{"-f", "docker-compose.services.yml"}
	default:
		if c.Exists("docker-compose.deploy.yml") {
			files = []string{"-f", "docker-compose.deploy.yml"}
		} else {
			for _, f := range []string{"docker-compose.yml", "docker-compose.infra.yml", "docker-compose.services.yml"} {
				if c.Exists(f) {
					files = append(files, "-f", f)
				}
			}
		}
	}
	var cmdArgs []string
	if envFile != "" && c.Exists(envFile) {
		cmdArgs = append(cmdArgs, "--env-file", envFile)
	}
	cmdArgs = append(append(cmdArgs, files...), "down")
	if removeVolumes {
		cmdArgs = append(cmdArgs, "--volumes")
	}
	if timeout != "" {
		cmdArgs = append(cmdArgs, "--timeout", timeout)
	}
	cmdArgs = append(cmdArgs, extra...)
	c.Info("Executing: docker compose %s", strings.Join(cmdArgs, " "))
	c.Println("")
	if c.Run("docker", append([]string{"--config", c.Dir, "compose"}, cmdArgs...)...) != 0 {
		c.Error("Failed to stop docker compose")
		c.Exit(1)
	}
	c.Success("Docker compose stopped successfully")
	return 0
}

// ymlScalar reads `section.field` (nested one level) from promote.yml, or def.
func (c *Ctx) ymlScalar(key, def string) string {
	section, field, _ := strings.Cut(key, ".")
	text, err := c.ReadFile("promote.yml")
	if err != nil {
		return def
	}
	in := false
	re := regexp.MustCompile(`^\s+` + regexp.QuoteMeta(field) + `:\s*(.+)$`)
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimRight(l, "\r")
		if strings.HasPrefix(l, section+":") {
			in = true
			continue
		}
		if in && isTopLevelKey(l) {
			break
		}
		if in {
			if m := re.FindStringSubmatch(l); m != nil {
				if v := strings.Trim(strings.TrimSpace(m[1]), `"'`); v != "" {
					return v
				}
				break
			}
		}
	}
	return def
}

// ymlList reads the list under `section.field` of promote.yml.
func (c *Ctx) ymlList(key string) []string {
	section, field, _ := strings.Cut(key, ".")
	text, err := c.ReadFile("promote.yml")
	if err != nil {
		return nil
	}
	var items []string
	in, inList := false, false
	fieldRe := regexp.MustCompile(`^\s+` + regexp.QuoteMeta(field) + `:`)
	item := regexp.MustCompile(`^\s+-\s+(.+)$`)
	key2 := regexp.MustCompile(`^\s+[a-zA-Z]`)
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimRight(l, "\r")
		if strings.HasPrefix(l, section+":") {
			in = true
			continue
		}
		if in && isTopLevelKey(l) {
			break
		}
		if in && fieldRe.MatchString(l) {
			inList = true
			continue
		}
		if inList {
			if m := item.FindStringSubmatch(l); m != nil {
				items = append(items, strings.Trim(strings.TrimSpace(m[1]), `"'`))
				continue
			}
			if key2.MatchString(l) {
				break
			}
		}
	}
	return items
}

// GenerateDevOverlay writes the dev.services/dev.volumes overlay (_generate_dev_overlay_compose).
func (c *Ctx) GenerateDevOverlay(output string) bool {
	text, err := c.ReadFile("promote.yml")
	if err != nil {
		return false
	}
	in := false
	section := ""
	var services, volumes []string
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimRight(l, "\r")
		if strings.HasPrefix(strings.TrimLeft(l, " \t"), "#") {
			continue
		}
		if strings.TrimRight(l, " \t") == "dev:" {
			in, section = true, ""
			continue
		}
		if in && l != "" && (l[0] == '_' || isTopLevelKey(l)) {
			break
		}
		if !in {
			continue
		}
		if len(l) > 2 && l[:2] == "  " && (l[2] == '_' || isTopLevelKey(l[2:])) {
			switch strings.SplitN(l, ":", 2)[0] {
			case "  services":
				section = "services"
			case "  volumes":
				section = "volumes"
			default:
				section = ""
			}
			continue
		}
		if section == "" {
			continue
		}
		d := l
		if len(l) >= 2 {
			d = l[2:]
		} else {
			d = ""
		}
		if section == "services" {
			services = append(services, d)
		} else {
			volumes = append(volumes, d)
		}
	}
	if len(services) == 0 && len(volumes) == 0 {
		return false
	}
	var b strings.Builder
	if len(services) > 0 {
		b.WriteString("services:\n" + strings.Join(services, "\n") + "\n")
	}
	if len(volumes) > 0 {
		if len(services) > 0 {
			b.WriteString("\n")
		}
		b.WriteString("volumes:\n" + strings.Join(volumes, "\n") + "\n")
	}
	return os.WriteFile(output, []byte(b.String()), 0o644) == nil
}

// CmdDev implements `promote dev`.
func (c *Ctx) CmdDev(args []string) int {
	if wantsHelpFirst(args) {
		c.Printf("%s", devHelp)
		return 0
	}
	c.EnsureDockerContext()
	dockerfile := c.ymlScalar("dev.dockerfile", "dev.dockerfile")
	stage := c.currentStage()
	if stage == "" {
		stage = "main"
	}
	envFile := c.envFileFor(stage, []string{".env.local", ".env", "stack.env"}, false)
	c.Setenv("DOCKERFILE", dockerfile)
	c.Header("Dev Mode")
	c.Info("Dockerfile : %s", dockerfile)
	c.Info("Stage      : %s", stage)
	c.Info("Env file   : %s", envFile)
	compose := []string{}
	for _, f := range c.ComposeFiles {
		compose = append(compose, "-f", f)
	}
	overlay := filepath.Join(os.TempDir(), fmt.Sprintf("promote-dev-overlay.%d.yml", os.Getpid()))
	if c.GenerateDevOverlay(overlay) {
		compose = append(compose, "-f", overlay)
		c.Info("Dev overlay : generated from promote.yml dev.services")
		defer os.Remove(overlay)
	} else {
		c.Warn("No dev.services/volumes in promote.yml — overlay skipped")
	}
	for _, f := range c.ymlList("dev.compose_files") {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		if c.Exists(f) {
			compose = append(compose, "-f", f)
			c.Info("Extra file : %s", f)
		} else {
			c.Warn("Dev compose file not found, skipping: %s", f)
		}
	}
	c.Step("Starting", "dev stack (detached)")
	c.Println("")
	dargs := append([]string{"--config", c.Dir, "compose", "-p", c.projectName(), "--env-file", envFile}, compose...)
	c.Run("docker", append(dargs, "up", "--detach", "--build")...)
	c.Success("Dev stack started.")
	c.Info("  Logs  : docker compose logs -f")
	c.Info("  Watch : bin/promote watch   (file watcher — no docker watch dependency)")
	return 0
}
