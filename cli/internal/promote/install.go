package promote

import (
	"golang.org/x/term"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const installHelp = `Usage: bin/promote install <service> [service2 ...]

Install common infrastructure services into the project.
Services are added to docker-compose.base.yml with proper
configuration (image, environment, volumes, healthcheck, networks).

Service templates are located in: bin/src/repo/<servicename>.yml

Options:
  --list    List all available services

Examples:
  bin/promote install postgres redis           # Install multiple
  bin/promote install --list                   # List all available
  bin/promote install postgres                 # Install single

To add a new service, create a YAML template in bin/src/repo/<name>.yml
with the following structure:

  name: <service-name>
  category: <category>
  description: <short description>
  service:
    image: <image:tag>
    environment:
      KEY: ${VAR:-default}
    volumes:
      - volname:/path
    healthcheck:
      test: ["CMD", "cmd"]
      interval: 5s
      timeout: 5s
      retries: 10
    networks:
      domains:
        aliases:
          - <name>.dom
      wnet:
        aliases:
          - "${STAGE}.<name>.app.wnet"
  ports:
    - "${<NAME>_PORT:-port}:port"
  env:
    <NAME>_PORT=port
    <NAME>_VAR=default
`

func (c *Ctx) repoDir() string { return filepath.Join(c.Path(c.Home), "src", "repo") }

func isTopLevelKey(l string) bool {
	return l != "" && ((l[0] >= 'a' && l[0] <= 'z') || (l[0] >= 'A' && l[0] <= 'Z'))
}

// yamlGetValue reads a top-level `key: value` (single line).
func yamlGetValue(text, key string) string {
	for _, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(l, key+":") {
			v := strings.TrimSpace(strings.TrimPrefix(l, key+":"))
			return strings.Trim(v, `"'`)
		}
	}
	return ""
}

// yamlGetBlock returns the indented lines under a top-level key, without the leading blank lines.
func yamlGetBlock(text, key string) []string {
	var out []string
	in, first := false, true
	for _, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(l, key+":") {
			in = true
			continue
		}
		if !in {
			continue
		}
		if isTopLevelKey(l) {
			break
		}
		if l == "" && first {
			continue
		}
		first = false
		out = append(out, l)
	}
	return out
}

// yamlGetList returns the "  - x" lines under a (possibly nested) key until the next top-level key.
func yamlGetList(text, key string) []string {
	var out []string
	in := false
	re := regexp.MustCompile(`^\s*` + regexp.QuoteMeta(key) + `:`)
	for _, l := range strings.Split(text, "\n") {
		if re.MatchString(l) {
			in = true
			continue
		}
		if !in {
			continue
		}
		if isTopLevelKey(l) {
			break
		}
		if regexp.MustCompile(`^\s+-`).MatchString(l) {
			out = append(out, l)
		}
	}
	return out
}

func yamlDefaultVersion(text string) string {
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		if strings.HasPrefix(l, "versions:") && i+1 < len(lines) && strings.Contains(lines[i+1], "default:") {
			v := lines[i+1]
			return strings.TrimSpace(v[strings.Index(v, "default:")+len("default:"):])
		}
	}
	return ""
}

func (c *Ctx) isTerminal() bool {
	f, ok := c.In.(*os.File)
	if !ok {
		return false
	}
	// A real tty check (isatty): /dev/null is a character device too but is not interactive.
	return term.IsTerminal(int(f.Fd()))
}

func (c *Ctx) prompt(msg string) string {
	c.Printf("%s", msg)
	return c.readLine()
}

func trimTwo(s string) string { return strings.TrimPrefix(s, "  ") }

// CmdInstall implements `promote install <service>... | --list`.
func (c *Ctx) CmdInstall(args []string) int {
	if wantsHelpFirst(args) {
		c.Printf("%s", installHelp)
		return 0
	}
	var names []string
	for _, a := range args {
		if a == "--list" {
			c.showAvailableServices()
			c.Exit(0)
		}
		names = append(names, a)
	}
	if len(names) == 0 {
		c.Error("No service specified. Use --list to see available services.")
		c.Exit(1)
	}
	for _, n := range names {
		if !fileExists(filepath.Join(c.repoDir(), n+".yml")) {
			c.Error("Unknown service: %s", n)
			c.Info("Use 'bin/promote install --list' to see available services")
			c.Exit(1)
		}
	}
	if !c.Exists("docker-compose.base.yml") {
		c.Error("docker-compose.base.yml not found. Run 'bin/promote init' first.")
		c.Exit(1)
	}
	for _, n := range names {
		c.installInfraService(n)
	}
	return 0
}

var volumeLine = regexp.MustCompile(`^\s+-\s+([a-zA-Z_][a-zA-Z0-9_]*):`)

func (c *Ctx) installInfraService(svc string) {
	data, _ := os.ReadFile(filepath.Join(c.repoDir(), svc+".yml"))
	template := string(data)
	servicesFile := "docker-compose.services.yml"
	existing, _ := c.ReadFile(servicesFile)
	if containsPrefix(strings.Split(existing, "\n"), "  "+svc+":") {
		c.Warn("%s is already installed in docker-compose.base.yml", svc)
		return
	}
	c.Step("Installing", svc)
	serviceBlock := yamlGetBlock(template, "service")
	ports := yamlGetList(template, "ports")
	envBlock := yamlGetBlock(template, "env")

	version := yamlDefaultVersion(template)
	if version == "" {
		version = "latest"
	}
	selected := version
	if available := yamlGetList(template, "available"); len(available) > 0 {
		c.Info("  Available versions:")
		for _, l := range available {
			v := l
			if i := strings.Index(v, "- "); i >= 0 {
				v = v[i+2:]
			}
			c.Println("    - " + strings.TrimSpace(v))
		}
		msg := "    Select version [" + version + "]: "
		user := ""
		if c.isTerminal() {
			user = c.prompt(msg)
		} else {
			c.Info("    Using default version: %s", version)
		}
		if user != "" {
			selected = user
		}
	}
	for i, l := range serviceBlock {
		serviceBlock[i] = strings.ReplaceAll(l, "__VERSION__", selected)
	}
	var volumes []string
	for _, l := range serviceBlock {
		if m := volumeLine.FindStringSubmatch(l); m != nil {
			volumes = append(volumes, m[1])
		}
	}

	// Insert the service before the networks section.
	var out []string
	foundNetworks := false
	for _, l := range strings.Split(strings.TrimSuffix(existing, "\n"), "\n") {
		if strings.HasPrefix(l, "networks:") && !foundNetworks {
			foundNetworks = true
			out = append(out, "", "  # Infrastructure: "+svc, "  "+svc+":")
			for _, sl := range serviceBlock {
				if sl == "" {
					continue
				}
				out = append(out, "    "+trimTwo(sl))
			}
		}
		out = append(out, l)
	}
	if len(volumes) > 0 {
		var withVols []string
		added := false
		for _, l := range out {
			withVols = append(withVols, l)
			if strings.HasPrefix(l, "volumes:") && !added {
				added = true
				for _, v := range volumes {
					if !containsPrefix(withVols, "  "+v+":") {
						withVols = append(withVols, "  "+v+":")
					}
				}
			}
		}
		if !added {
			withVols = append(withVols, "", "volumes:")
			for _, v := range volumes {
				withVols = append(withVols, "  "+v+":")
			}
		}
		out = withVols
	}
	c.write(servicesFile, strings.Join(out, "\n")+"\n")

	if len(ports) > 0 {
		compose, _ := c.ReadFile("docker-compose.yml")
		if !containsPrefix(strings.Split(compose, "\n"), "  "+svc+":") {
			add := "\n  " + svc + ":\n    ports:\n"
			for _, p := range ports {
				if p != "" {
					add += "    " + trimTwo(p) + "\n"
				}
			}
			if compose == "" || strings.HasSuffix(compose, "\n") {
				c.appendFile("docker-compose.yml", add)
			} else {
				c.appendFile("docker-compose.yml", "\n"+add)
			}
		}
	}

	var resolved []string
	if len(envBlock) > 0 {
		c.Info("  Configure environment variables (Enter to use default):")
		example, _ := c.ReadFile(".env.example")
		for _, l := range envBlock {
			if l == "" {
				continue
			}
			key := strings.TrimSpace(strings.SplitN(l, "=", 2)[0])
			def := ""
			if i := strings.Index(l, "="); i >= 0 {
				def = l[i+1:]
			}
			if containsPrefix(strings.Split(example, "\n"), key+"=") {
				continue
			}
			// bin/promote reads this block through a here-string, so its `[ -t 0 ]` test is always false here
			// and the variables are never prompted for: the defaults are used (the same as in the Bash).
			c.Info("    %s=%s (default)", key, def)
			resolved = append(resolved, key+"="+def)
		}
	}
	for _, file := range []string{".env.example", ".env"} {
		if len(resolved) == 0 || !c.Exists(file) {
			continue
		}
		cur, _ := c.ReadFile(file)
		for _, r := range resolved {
			key := strings.TrimSpace(strings.SplitN(r, "=", 2)[0])
			if !containsPrefix(strings.Split(cur, "\n"), key+"=") {
				if cur != "" && !strings.HasSuffix(cur, "\n") {
					c.appendFile(file, "\n")
				}
				c.appendFile(file, r+"\n")
				cur += r + "\n"
			}
		}
	}
	c.Success("%s installed successfully", svc)
	c.Info("  Added to docker-compose.base.yml")
	if len(ports) > 0 {
		c.Info("  Ports added to docker-compose.yml")
	}
	if len(envBlock) > 0 {
		c.Info("  Env vars added to .env.example")
	}
}

func (c *Ctx) showAvailableServices() {
	c.Header("Available infrastructure services")
	c.Println("")
	files, _ := filepath.Glob(filepath.Join(c.repoDir(), "*.yml"))
	sort.Strings(files)
	cur, services := "", ""
	for _, f := range files {
		data, _ := os.ReadFile(f)
		name := strings.TrimSuffix(filepath.Base(f), ".yml")
		cat := yamlGetValue(string(data), "category")
		if cat != cur {
			if cur != "" {
				c.Println("     " + services)
				c.Println("")
				services = ""
			}
			c.Println("  📦 " + cat + ":")
			cur = cat
		}
		if services != "" {
			services += "    " + name
		} else {
			services = name
		}
	}
	if services != "" {
		c.Println("     " + services)
		c.Println("")
	}
	c.Println("Usage: bin/promote install <service> [service2 ...]")
	c.Println("Example: bin/promote install postgres redis minio")
}
