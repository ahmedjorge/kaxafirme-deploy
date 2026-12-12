package promote

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const initHelp = `Usage: bin/promote init [--force] [--config-only]

Initialize a new promote project structure:
  - Prompts for Docker Hub username and creates DOCKERHUB file
  - Creates promote.yml with default stages
  - Creates .env.example with environment variables (includes DOCKERHUB)
  - Creates docker-compose.yml and docker-compose.base.yml
  - Auto-discovers services with Dockerfile in subdirectories

Options:
  --force         Overwrite existing files
  --config-only   Only create/update promote.yml (skip other files)
`

// readLine reads one line of the user's answer (read -r).
func (c *Ctx) readLine() string {
	if c.reader == nil {
		c.reader = bufio.NewReader(c.In)
	}
	line, _ := c.reader.ReadString('\n')
	return strings.TrimRight(line, "\r\n")
}

func (c *Ctx) write(path, content string) {
	if err := os.WriteFile(c.Path(path), []byte(content), 0o644); err != nil {
		c.Error("%v", err)
		c.Exit(1)
	}
}

func (c *Ctx) appendFile(path, content string) {
	f, err := os.OpenFile(c.Path(path), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		c.Error("%v", err)
		c.Exit(1)
	}
	defer f.Close()
	fmt.Fprint(f, content)
}

var (
	listItem = regexp.MustCompile(`^\s*-\s*`)
	stripWS  = strings.NewReplacer(" ", "")
)

// yamlList joins the "- item" lines after `key:` (up to 10 lines, like grep -A 10) with commas.
func yamlList(text, key string) string {
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		if strings.HasPrefix(l, key+":") {
			var items []string
			for j := i + 1; j < len(lines) && j <= i+10; j++ {
				if m := listItem.FindString(lines[j]); m != "" {
					items = append(items, strings.TrimPrefix(lines[j], m))
				}
			}
			return strings.Join(items, ",")
		}
	}
	return ""
}

func yamlItems(csv string) string {
	var b strings.Builder
	for _, s := range strings.Split(csv, ",") {
		b.WriteString("  - " + stripWS.Replace(s) + "\n")
	}
	return b.String()
}

// sectionRemoved drops a top-level `key:` block like the awk '/^key:/ {skip=1; next} skip && /^[^ ]/ {skip=0} !skip' filter.
func sectionRemoved(text, key string) string {
	var out []string
	skip := false
	for _, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(l, key+":") {
			skip = true
			continue
		}
		if skip && l != "" && l[0] != ' ' {
			skip = false
		}
		if !skip {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

func setTopLevel(text, key, value string) string {
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		if strings.HasPrefix(l, key+":") {
			lines[i] = key + ": " + value
			return strings.Join(lines, "\n")
		}
	}
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return text + key + ": " + value + "\n"
}

const secretsHint = "# Secrets should be declared using: bin/promote declare secret <name> [--type <type>] [--length <length>]\nsecrets:\n"

// CreatePromoteYml creates or updates promote.yml (create_promote_yml).
func (c *Ctx) CreatePromoteYml(force, interactive bool) {
	if interactive {
		c.createPromoteYmlInteractive(force)
		return
	}
	if !c.Exists("promote.yml") || force {
		c.Step("Creating", "promote.yml")
		c.write("promote.yml", "stages:\n  - main\n  - dev\n  - test\n  - prod\n\n# Current active stage\ncurrent_stage: main\n\n# Default profile for builds\nprofile: build\n\n# Project name (used for image naming)\nproject: flowcore-deploy\n\n"+secretsHint)
		c.Success("promote.yml created")
		return
	}
	c.Step("Updating", "promote.yml (adding missing fields)")
	updated := false
	text, _ := c.ReadFile("promote.yml")
	has := func(key string) bool {
		for _, l := range strings.Split(text, "\n") {
			if strings.HasPrefix(l, key+":") {
				return true
			}
		}
		return false
	}
	add := func(key, block string) {
		if !has(key) {
			c.Info("  Adding missing field: %s", key)
			c.appendFile("promote.yml", block)
			updated = true
		}
	}
	add("stages", "\nstages:\n  - main\n  - dev\n  - test\n  - prod\n")
	add("current_stage", "\n# Current active stage\ncurrent_stage: main\n")
	add("profile", "\n# Default profile for builds\nprofile: build\n")
	add("project", "\n# Project name (used for image naming)\nproject: flowcore-deploy\n")
	add("secrets", "\n"+secretsHint)
	if updated {
		c.Success("promote.yml updated with missing fields")
	} else {
		c.Info("promote.yml already has all required fields")
	}
}

func (c *Ctx) createPromoteYmlInteractive(force bool) {
	c.Step("Configuring", "promote.yml interactively")
	var exStages, exCurrent, exProfile, exProject, exCompose string
	if c.Exists("promote.yml") {
		text, _ := c.ReadFile("promote.yml")
		exStages = yamlList(text, "stages")
		exCurrent, exProfile, exProject = c.topLevelScalar("current_stage"), c.topLevelScalar("profile"), c.topLevelScalar("project")
		exCompose = yamlList(text, "compose_files")
	}
	def := func(v, d string) string {
		if v != "" {
			return v
		}
		return d
	}
	stages, current := def(exStages, "main,dev,test,prod"), def(exCurrent, "main")
	profile, project := def(exProfile, "build"), def(exProject, "flowcore-deploy")
	compose := def(exCompose, "docker-compose.yml")
	ask := func(prompt, cur string) string {
		c.Info("%s", prompt)
		if in := c.readLine(); in != "" {
			return in
		}
		return cur
	}
	stages = ask("Enter stages (comma-separated, current: "+stages+"):", stages)
	current = ask("Enter current stage (current: "+current+"):", current)
	profile = ask("Enter profile (current: "+profile+"):", profile)
	project = ask("Enter project name (current: "+project+"):", project)
	if exCompose != "" {
		compose = ask("Enter compose files (comma-separated, current: "+compose+"):", compose)
	}
	if force || !c.Exists("promote.yml") {
		c.Step("Creating", "promote.yml")
		c.write("promote.yml", "stages:\n"+yamlItems(stages)+"\n# Current active stage\ncurrent_stage: "+current+"\n\n# Default profile for builds\nprofile: "+profile+
			"\n\n# Project name (used for image naming)\nproject: "+project+"\n\n# Docker Compose files to use (excludes 'run' command)\n# Define which compose files the promote commands should use (build, publish, etc.)\ncompose_files:\n"+
			yamlItems(compose)+"\n"+secretsHint)
		c.Success("promote.yml created")
		return
	}
	c.Step("Updating", "promote.yml")
	text, _ := c.ReadFile("promote.yml")
	rest := sectionRemoved(text, "stages")
	text = "stages:\n" + yamlItems(stages) + rest
	text = setTopLevel(text, "current_stage", current)
	text = setTopLevel(text, "profile", profile)
	text = setTopLevel(text, "project", project)
	block := "\n# Docker Compose files to use (excludes 'run' command)\ncompose_files:\n" + yamlItems(compose)
	if strings.Contains("\n"+text, "\ncompose_files:") {
		text = sectionRemoved(text, "compose_files")
		if !strings.HasSuffix(text, "\n") {
			text += "\n"
		}
	} else if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	c.write("promote.yml", text+block)
	c.Success("promote.yml updated")
	c.Println("")
	c.Header("Summary of changes:")
	c.Info("  stages: %s", stages)
	c.Info("  current_stage: %s", current)
	c.Info("  profile: %s", profile)
	c.Info("  project: %s", project)
	c.Info("  compose_files: %s", compose)
}

type discovered struct{ name, dir, kind string }

// discoverServices finds services in the direct subdirectories and in service/* (promote init).
func (c *Ctx) discoverServices() []discovered {
	var dirs []string
	list := func(base string) {
		entries, _ := os.ReadDir(c.Path(base))
		var names []string
		for _, e := range entries {
			if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
				names = append(names, e.Name())
			} else if e.Type()&os.ModeSymlink != 0 && isDir(filepath.Join(c.Path(base), e.Name())) && !strings.HasPrefix(e.Name(), ".") {
				names = append(names, e.Name())
			}
		}
		sort.Strings(names)
		for _, n := range names {
			if base == "" {
				dirs = append(dirs, n+"/")
			} else {
				dirs = append(dirs, base+"/"+n+"/")
			}
		}
	}
	list("")
	if isDir(c.Path("service")) {
		list("service")
	}
	var out []discovered
	seen := map[string]bool{}
	contains := func(file, needle string) bool {
		b, err := os.ReadFile(c.Path(file))
		return err == nil && strings.Contains(string(b), needle)
	}
	for _, dir := range dirs {
		name := filepath.Base(strings.TrimSuffix(dir, "/"))
		if seen[name] {
			continue
		}
		switch {
		case fileExists(c.Path(dir, "Dockerfile")):
			seen[name] = true
			out = append(out, discovered{name, dir, "existing"})
			c.Info("Found service with Dockerfile: %s", name)
		case fileExists(c.Path(dir, "package.json")):
			pj := dir + "package.json"
			kind := "nodejs"
			switch {
			case contains(pj, `"@nestjs/core"`) || contains(pj, `"nest"`) || fileExists(c.Path(dir, "nest-cli.json")):
				kind = "nestjs"
			case contains(pj, `"vite"`) || fileExists(c.Path(dir, "vite.config.ts")) || fileExists(c.Path(dir, "vite.config.js")):
				kind = "vite"
			case contains(pj, `"next"`):
				kind = "nextjs"
			}
			seen[name] = true
			out = append(out, discovered{name, dir, kind})
			c.Info("Detected %s service: %s", kind, name)
		}
	}
	return out
}

const envExampleTail = `
# ============================================
# JWT Secrets (CHANGE THESE IN PRODUCTION!)
# ============================================
JWT_INTERNAL_SECRET=change_me_internal_jwt_secret_min_32_chars
JWT_PUBLIC_SECRET=change_me_public_jwt_secret_min_32_chars
JWT_INTERNAL_EXPIRES_IN=1h
JWT_PUBLIC_EXPIRES_IN=1h
JWT_INTERNAL_REFRESH_EXPIRES_IN=30d
JWT_PUBLIC_REFRESH_EXPIRES_IN=30d

# ============================================
# Email Configuration
# ============================================
SMTP_HOST=smtp.example.com
SMTP_PORT=587
SMTP_SECURE=false
SMTP_USER=your_email@example.com
SMTP_PASS=your_email_password
SMTP_FROM="App <noreply@example.com>"

# ============================================
# Application Configuration
# ============================================
APPLICATION_DOMAIN=app.local
APPLICATION_NAME=Application
APPLICATION_SUPPORT_MAIL=support@app.com
APPLICATION_LOGO=/assets/logo.png
APPLICATION_PAGE_ACTIVATION=/activate
APPLICATION_PAGE_RECOVER=/recover

# ============================================
# Admin Configuration
# ============================================

# ============================================
# GraphQL Configuration
# ============================================
ACTIVE_INTROSPECTION=true
`

// CmdInit implements `promote init [--force] [--config-only]`.
func (c *Ctx) CmdInit(args []string) int {
	if wantsHelpFirst(args) {
		c.Printf("%s", initHelp)
		return 0
	}
	force, configOnly := false, false
	for _, a := range args {
		switch a {
		case "--force":
			force = true
		case "--config-only":
			configOnly = true
		default:
			c.Error("Unknown option: %s", a)
			c.Info("Usage: bin/promote init [--force] [--config-only]")
			c.Exit(1)
		}
	}
	if configOnly {
		c.Header("Updating promote.yml configuration")
		c.CreatePromoteYml(force, true)
		c.Success("promote.yml updated successfully")
		c.Exit(0)
	}
	c.Header("Initializing promote project structure")
	var existing []string
	for _, f := range []string{"promote.yml", ".env.example", "docker-compose.yml", "docker-compose.base.yml"} {
		if c.Exists(f) && !force {
			existing = append(existing, f)
		}
	}
	if len(existing) > 0 {
		c.Error("Files already exist: %s", strings.Join(existing, " "))
		c.Info("Use --force to overwrite")
		c.Exit(1)
	}
	var user string
	if c.Exists("DOCKERHUB") && !force {
		b, _ := c.ReadFile("DOCKERHUB")
		user = strings.TrimRight(b, "\r\n")
		c.Info("Using existing DOCKERHUB file: %s", user)
	} else {
		c.Info("Enter your Docker Hub username (or press Enter to skip):")
		user = c.readLine()
		if user != "" {
			c.Step("Creating", "DOCKERHUB file")
			c.write("DOCKERHUB", user+"\n")
			c.Success("DOCKERHUB file created with username: %s", user)
		} else {
			c.Warn("No Docker Hub username provided. You can create DOCKERHUB file manually later.")
			user = "your-dockerhub-username"
		}
	}
	c.CreatePromoteYml(force, false)

	c.Step("Discovering", "services in subdirectories")
	services := c.discoverServices()
	if len(services) == 0 {
		c.Warn("No services found in subdirectories")
	}

	c.Step("Creating", ".env.example")
	port := 3200
	var env strings.Builder
	env.WriteString("# ============================================\n# Docker Image Configuration\n# ============================================\nDOCKERHUB=" + user +
		"\nPROJECT=" + filepath.Base(c.Dir) + "\nPROFILE=main\nSTAGE=main\nVERSION=v1.0.0\n\n# Node Environment (development | production)\nNODE_ENV=production\n\n# ============================================\n# Port Configuration - Services\n# ============================================\n")
	for _, s := range services {
		env.WriteString(strings.ReplaceAll(strings.ToUpper(s.name), "-", "_") + fmt.Sprintf("_PORT=%d\n", port))
		port++
	}
	env.WriteString(envExampleTail)
	c.write(".env.example", env.String())
	c.Success(".env.example created")

	c.Step("Creating", "docker-compose.base.yml")
	base := "services:\n"
	for _, s := range services {
		n := strings.ReplaceAll(s.name, "-", "_")
		base += "\n  # Service: " + s.name + "\n  " + n + ":\n    image: ${DOCKERHUB}/private:${PROJECT}-" + n + "-${STAGE}-${VERSION}\n    restart: unless-stopped\n    networks:\n      domains:\n        aliases:\n          - " + n + ".dom\n      wnet:\n        aliases:\n          - \"${STAGE}." + n + ".app.wnet\"\n      dbnet:\n        aliases:\n          - \"${STAGE}." + n + ".app.dbnet\"\n"
		c.Info("Added service to base: %s", n)
	}
	base += "\nnetworks:\n  domains:\n  wnet: { external: true }\n  dbnet: { external: true }\n"
	c.write("docker-compose.services.yml", base)
	c.Success("docker-compose.base.yml created")

	c.Step("Creating", "docker-compose.yml")
	compose := "services:\n"
	for _, s := range services {
		n := strings.ReplaceAll(s.name, "-", "_")
		if s.kind != "existing" {
			c.Step("Generating", fmt.Sprintf("Dockerfile for %s (%s)", s.name, s.kind))
			if c.GenerateDockerfile(s.dir, s.kind, n) {
				c.Success("Dockerfile created for %s", s.name)
			} else {
				c.Warn("Could not create Dockerfile for %s", s.name)
			}
		}
		compose += "\n  " + n + ":\n    build:\n      context: ./" + s.dir + "\n      dockerfile: Dockerfile\n"
		c.Info("Added service to compose: %s (%s)", n, s.kind)
	}
	c.write("docker-compose.yml", compose)
	c.Success("docker-compose.yml created")

	c.Step("Creating", "VERSION file")
	c.write("VERSION", "v1.0.0\n")
	c.Success("VERSION file created")
	if !isDir(c.Path("bin", "src")) {
		c.Step("Creating", "bin/src directory structure")
		_ = os.MkdirAll(c.Path("bin", "src"), 0o755)
		c.Success("bin/src directory created")
	}
	c.Header("Initialization complete!")
	c.Info("Next steps:")
	c.Info("  1. Copy .\\ to .env and update values")
	c.Info("  2. Review and customize docker-compose files")
	c.Info("  3. Run: bin/promote build")
	c.Info("  4. Run: bin/promote publish")
	return 0
}
