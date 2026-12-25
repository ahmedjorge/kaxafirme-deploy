package promote

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const authCreateHelp = `Create Docker authentication for a user

Usage: bin/promote auth create <username>

Description:
  Creates a Docker authentication configuration in ~/.kaxf/<username>
  This allows managing multiple Docker Hub accounts for different projects.

Arguments:
  username           Docker Hub username to authenticate

Examples:
  bin/promote auth create brainsoftstp
  bin/promote auth create mycompany
`

const authCopyHelp = `Copy Docker authentication from users to local project

Usage: bin/promote auth copy <username> [username...]

Description:
  Copies Docker authentication from ~/.kaxf/<username> to the local project.
  This allows using pre-configured Docker Hub accounts in the current project.

Arguments:
  username           One or more usernames to copy authentication from

Examples:
  bin/promote auth copy brainsoftstp
  bin/promote auth copy user1 user2 user3
`

const authListHelp = `List available Docker authentications

Usage: bin/promote auth list

Description:
  Lists all Docker Hub authentications stored in ~/.kaxf/

Examples:
  bin/promote auth list
`

const authSetupHelp = `Setup authentication for all Docker users in images with build

Usage: bin/promote auth setup [--force]

Description:
  Analyzes all Docker images with build configuration and extracts
  the Docker Hub usernames from the image names. For each unique user:

  1. Checks if authentication exists locally (./config.json)
  2. If not, tries to copy from ~/.kaxf/<username>
  3. If not in ~/.kaxf, prompts to create authentication
  4. Copies the authentication to the local project

  This ensures all required Docker Hub accounts are authenticated
  before publishing images.

Options:
  --force    Re-authenticate even if local config exists

Examples:
  bin/promote auth setup           # Setup auth for all users
  bin/promote auth setup --force   # Force re-authentication
`

func wantsHelpFirst(args []string) bool {
	return len(args) > 0 && (args[0] == "--help" || args[0] == "-h")
}

func (c *Ctx) userHome() string {
	h := c.lookup("HOME")
	if h == "" {
		h, _ = os.UserHomeDir()
	}
	return h
}

// CmdAuth implements `promote auth create|copy|setup|list`.
func (c *Ctx) CmdAuth(args []string) int {
	if wantsHelpFirst(args) {
		c.ShowHelp("auth")
		return 0
	}
	sub := ""
	if len(args) > 0 {
		sub, args = args[0], args[1:]
	}
	switch sub {
	case "create":
		return c.authCreate(args)
	case "copy":
		return c.authCopy(args)
	case "setup":
		return c.authSetup(args)
	case "list", "ls":
		return c.authList(args)
	}
	c.Error("Unknown auth subcommand: %s", sub)
	c.Info("Usage: kxf auth <create|copy|setup|list>")
	c.Exit(1)
	return 1
}

func (c *Ctx) authCreate(args []string) int {
	if wantsHelpFirst(args) {
		c.Printf("%s", authCreateHelp)
		return 0
	}
	user := argAt(args, 0)
	if user == "" {
		c.Error("Username is required")
		c.Info("Usage: kxf auth create <username>")
		c.Exit(1)
	}
	configDir := credentialsPath(c.userHome())
	userConfig := filepath.Join(configDir, user)
	_ = os.MkdirAll(configDir, 0o700)
	if isDir(userConfig) {
		c.Warn("Authentication for '%s' already exists at %s", user, userConfig)
		c.Info("To re-authenticate, remove the directory first: rm -rf %s", userConfig)
		c.Exit(1)
	}
	_ = os.MkdirAll(userConfig, 0o700)
	c.Info("Creating Docker authentication for '%s'...", user)
	c.Info("Config directory: %s", userConfig)
	c.Info("Please enter your Docker Hub password/access token:")
	if c.Run("docker", "--config", userConfig, "login", "-u", user) == 0 {
		c.Success("Authentication created successfully for '%s'", user)
		c.Info("Config stored at: %s", userConfig)
		c.Info("Use 'kxf auth copy %s' to use this authentication in a project", user)
		return 0
	}
	c.Error("Failed to authenticate '%s'", user)
	_ = os.RemoveAll(userConfig)
	c.Exit(1)
	return 1
}

const (
	credentialsIgnoreNote = "# Docker credentials of kxf (kaxf). Never commit."
	legacyIgnoreNote      = "# Docker credentials in the project root (old location). Never commit."
)

// appendIgnoreRule adds rule at the end of the .gitignore in root, where it wins over any earlier exception.
func (c *Ctx) appendIgnoreRule(root, note, rule string) error {
	ignore := filepath.Join(root, ".gitignore")
	f, err := os.OpenFile(ignore, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = io.WriteString(f, "\n"+note+"\n"+rule+"\n")
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		c.Success("Added %s to %s", rule, ignore)
	}
	return err
}

func hasIgnoreRule(root string, rules ...string) bool {
	data, _ := os.ReadFile(filepath.Join(root, ".gitignore"))
	for _, l := range strings.Split(string(data), "\n") {
		for _, r := range rules {
			if strings.TrimSpace(l) == r {
				return true
			}
		}
	}
	return false
}

func (c *Ctx) inGitWorkTree(root string) bool {
	out, code := c.Output("git", "-C", root, "rev-parse", "--is-inside-work-tree")
	return code == 0 && strings.TrimSpace(out) == "true"
}

func (c *Ctx) gitTracks(root, path string) bool {
	out, code := c.Output("git", "-C", root, "ls-files", "--", path)
	return code == 0 && strings.TrimSpace(out) != ""
}

func (c *Ctx) gitIgnores(root, path string) bool {
	_, code := c.Output("git", "-C", root, "check-ignore", "-q", "--no-index", "--", path)
	return code == 0
}

// EnsureProjectCredentialsIgnored guarantees that git ignores /.kaxf/ in the project. It returns false, and the
// credentials must not be written, when that cannot be guaranteed: .gitignore is not writable, or the profiles
// are already tracked, a case .gitignore does not cover.
func (c *Ctx) EnsureProjectCredentialsIgnored(root string) bool {
	_ = os.MkdirAll(root, 0o755)
	if !hasIgnoreRule(root, "/.kaxf/", ".kaxf/") {
		if err := c.appendIgnoreRule(root, credentialsIgnoreNote, "/.kaxf/"); err != nil {
			c.Error("Could not protect the credentials in .gitignore: %v", err)
			return false
		}
	}
	if !c.inGitWorkTree(root) {
		return true
	}
	if c.gitTracks(root, credentialsDir) {
		c.Error("Credentials in %s are already tracked by git; .gitignore does not protect them", filepath.Join(root, credentialsDir))
		c.Info("Stop tracking them with: git rm -r --cached .kaxf")
		c.Info("If they were ever committed, change the password or token: it stays in the git history")
		return false
	}
	const probe = ".kaxf/account/config.json"
	if !c.gitIgnores(root, probe) {
		// The rule exists, but a later exception such as !/.kaxf/ cancels it.
		if err := c.appendIgnoreRule(root, credentialsIgnoreNote, "/.kaxf/"); err != nil || !c.gitIgnores(root, probe) {
			c.Error("git still does not ignore %s; check the project's .gitignore", filepath.Join(root, credentialsDir))
			return false
		}
	}
	return true
}

// protectLegacyDockerConfig covers the config.json older versions left in the project root. Only a file with
// Docker credentials is touched: other projects have an unrelated config.json there.
func (c *Ctx) protectLegacyDockerConfig(root string) {
	data, err := os.ReadFile(filepath.Join(root, "config.json"))
	if err != nil {
		return
	}
	var docker struct {
		Auths map[string]json.RawMessage `json:"auths"`
	}
	if json.Unmarshal(data, &docker) != nil || len(docker.Auths) == 0 {
		return
	}
	inGit := c.inGitWorkTree(root)
	ignored := hasIgnoreRule(root, "/config.json", "config.json")
	if inGit {
		ignored = c.gitIgnores(root, "config.json")
	}
	if !ignored {
		if err := c.appendIgnoreRule(root, legacyIgnoreNote, "/config.json"); err != nil {
			c.Warn("Could not add /config.json to .gitignore: %v", err)
		}
	}
	if inGit && c.gitTracks(root, "config.json") {
		c.Warn("%s has Docker credentials and is tracked by git", filepath.Join(root, "config.json"))
		c.Info("Stop tracking it with: git rm --cached config.json")
		c.Info("If it was ever committed, change the password or token: it stays in the git history")
	}
}

// CopyAuthToProjectProfile copies ~/.kaxf/<user>/config.json into the project's isolated profile.
func (c *Ctx) CopyAuthToProjectProfile(user, root string) bool {
	src := filepath.Join(credentialsPath(c.userHome()), user, "config.json")
	profile := filepath.Join(root, credentialsDir, user)
	data, err := os.ReadFile(src)
	if err != nil {
		c.Warn("No stored config.json found for '%s'", user)
		c.Info("Create it first with: kxf auth create %s", user)
		return false
	}
	c.protectLegacyDockerConfig(root)
	if !c.EnsureProjectCredentialsIgnored(root) {
		return false
	}
	_ = os.MkdirAll(profile, 0o700)
	target := filepath.Join(profile, "config.json")
	if err := os.WriteFile(target, data, 0o600); err != nil {
		c.Error("%v", err)
		return false
	}
	_ = os.Chmod(target, 0o600)
	c.Success("Copied authentication for '%s' to %s", user, profile)
	return true
}

func (c *Ctx) authCopy(args []string) int {
	if wantsHelpFirst(args) {
		c.Printf("%s", authCopyHelp)
		return 0
	}
	if len(args) == 0 {
		c.Error("At least one username is required")
		c.Info("Usage: kxf auth copy <username> [username...]")
		c.Exit(1)
	}
	any := false
	for _, u := range args {
		c.Info("Copying authentication from '%s' to local project...", u)
		if c.CopyAuthToProjectProfile(u, c.Dir) {
			any = true
		}
	}
	if !any {
		c.Error("No authentication was copied")
		c.Exit(1)
	}
	c.Success("Authentication setup complete")
	c.Info("Local profiles: %s/.kaxf/<username>/config.json", c.Dir)
	return 0
}

func (c *Ctx) authList(args []string) int {
	if wantsHelpFirst(args) {
		c.Printf("%s", authListHelp)
		return 0
	}
	dir := credentialsPath(c.userHome())
	if !isDir(dir) {
		c.Info("No authentications found")
		c.Info("Create one with: kxf auth create <username>")
		c.Exit(0)
	}
	c.Header("Available Docker Authentications")
	c.Println("")
	found := false
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if e.IsDir() && fileExists(filepath.Join(dir, e.Name(), "config.json")) {
			c.Println("  📦 " + e.Name())
			c.Println("     Path: " + filepath.Join(dir, e.Name()) + "/")
			found = true
		}
	}
	if !found {
		c.Info("No authentications found")
		c.Info("Create one with: kxf auth create <username>")
	}
	return 0
}

var registryPrefix = regexp.MustCompile(`.*\.io/`)

func (c *Ctx) authSetup(args []string) int {
	if wantsHelpFirst(args) {
		c.Printf("%s", authSetupHelp)
		return 0
	}
	force := false
	if len(args) > 0 && args[0] == "--force" {
		force = true
	}
	c.Header("Setting up Docker authentication for all users")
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
	var users []string
	for _, s := range services {
		img := cfg.ServiceImage(s)
		if img == "null" || img == "" {
			continue
		}
		user := img
		if i := strings.Index(user, "/"); i >= 0 {
			user = user[:i]
		}
		user = registryPrefix.ReplaceAllString(user, "")
		if user == "" || user == "null" {
			continue
		}
		seen := false
		for _, u := range users {
			seen = seen || u == user
		}
		if !seen {
			users = append(users, user)
			c.Info("Found Docker user: %s (from service: %s)", user, s)
		}
	}
	if len(users) == 0 {
		c.Warn("No Docker Hub usernames found in image names")
		c.Info("Images should follow pattern: username/imagename:tag")
		c.Exit(0)
	}
	c.Info("Found %d unique Docker Hub user(s)", len(users))
	configDir := credentialsPath(c.userHome())
	all := true
	for _, user := range users {
		c.Println("")
		c.Step("Processing", "Docker user: "+user)
		if fileExists(filepath.Join(credentialsPath(c.Dir), user, "config.json")) && !force {
			c.Success("Authentication for '%s' already exists locally", user)
			continue
		}
		userConfig := filepath.Join(configDir, user)
		if fileExists(filepath.Join(userConfig, "config.json")) {
			c.Info("Found stored authentication for '%s' in ~/.kaxf", user)
			if !c.CopyAuthToProjectProfile(user, c.Dir) {
				all = false
			}
			continue
		}
		c.Warn("No stored authentication found for '%s'", user)
		c.Info("Creating new authentication for '%s'...", user)
		_ = os.MkdirAll(userConfig, 0o700)
		c.Info("Please enter Docker Hub password/access token for '%s':", user)
		if c.Run("docker", "--config", userConfig, "login", "-u", user) == 0 {
			c.Success("Authentication created for '%s'", user)
			if !c.CopyAuthToProjectProfile(user, c.Dir) {
				all = false
			}
		} else {
			c.Error("Failed to authenticate '%s'", user)
			all = false
			_ = os.RemoveAll(userConfig)
		}
	}
	c.Println("")
	if all {
		c.Success("All Docker authentications setup complete")
		c.Info("Local profiles: %s/.kaxf/<username>/config.json", c.Dir)
		return 0
	}
	c.Warn("Some authentications failed. Please check the errors above.")
	c.Exit(1)
	return 1
}
