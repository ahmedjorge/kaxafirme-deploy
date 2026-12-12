package promote

import (
	"os"
	"regexp"
	"strings"
)

const declareHelp = `Usage: bin/promote declare <type> [options]

Declare configuration fields in promote.yml.

Types:
  secret    Declare a secret in the secrets section

Examples:
  bin/promote declare secret POSTGRES_PASSWORD
  bin/promote declare secret JWT_INTERNAL_SECRET --type secret --length 64

For more help on a specific type:
  bin/promote declare secret --help
`

const declareSecretHelp = `Usage: bin/promote declare secret <name> [--type <type>] [--length <length>] [--force]

Declare a secret in promote.yml.

Arguments:
  name              Name of the secret (e.g., POSTGRES_PASSWORD)

Options:
  --type <type>     Type of secret: password (default), secret
  --length <length> Length of generated secret (default: 32 for password, 64 for secret)
  --force           Overwrite if secret already exists

Examples:
  bin/promote declare secret POSTGRES_PASSWORD
  bin/promote declare secret JWT_INTERNAL_SECRET --type secret --length 64
  bin/promote declare secret MINIO_SECRET_KEY --type password --length 32
  bin/promote declare secret POSTGRES_PASSWORD --force
`

// CmdDeclare implements `promote declare secret <name> ...`.
func (c *Ctx) CmdDeclare(args []string) int {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" || args[0] == "" {
		c.Printf("%s", declareHelp)
		return 0
	}
	if args[0] != "secret" {
		c.Error("Unknown declare type: %s", args[0])
		c.Info("Supported types: secret")
		c.Printf("%s", declareHelp)
		c.Exit(1)
	}
	return c.declareSecret(args[1:])
}

func (c *Ctx) declareSecret(args []string) int {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" || args[0] == "" {
		c.Printf("%s", declareSecretHelp)
		return 0
	}
	name, kind, length, force := args[0], "password", "32", false
	args = args[1:]
	for i := 0; i < len(args); {
		switch args[i] {
		case "--type":
			kind, i = argAt(args, i+1), i+2
		case "--length":
			length, i = argAt(args, i+1), i+2
		case "--force":
			force, i = true, i+1
		default:
			c.Error("Unknown option: %s", args[i])
			c.Exit(1)
		}
	}
	if kind != "password" && kind != "secret" {
		c.Error("Invalid secret type: %s (must be 'password' or 'secret')", kind)
		c.Exit(1)
	}
	if !c.Exists("promote.yml") {
		c.Error("promote.yml not found. Run 'bin/promote init --config-only' first.")
		c.Exit(1)
	}
	text, _ := c.ReadFile("promote.yml")
	lines := strings.Split(text, "\n")
	nameLine := "  " + name + ":"
	has := false
	for _, l := range lines {
		if strings.HasPrefix(l, nameLine) {
			has = true
		}
	}
	if has {
		if !force {
			c.Warn("Secret '%s' already exists in promote.yml", name)
			c.Info("Use --force to overwrite")
			c.Exit(1)
		}
		c.Info("Overwriting existing secret: %s", name)
		lines = removeSecret(lines, nameLine)
	}
	c.Step("Declaring", "secret: "+name)
	if !containsPrefix(lines, "secrets:") {
		c.Info("Creating secrets section in promote.yml")
		if n := len(lines); n > 0 && lines[n-1] == "" {
			lines = lines[:n-1]
		}
		lines = append(lines, "", "# Secrets should be declared using: bin/promote declare secret <name> [--type <type>] [--length <length>]", "secrets:", "")
	}
	var out []string
	inserted := false
	for _, l := range lines {
		out = append(out, l)
		if !inserted && strings.HasPrefix(l, "secrets:") {
			out = append(out, "  # "+kind, "  "+name+":", "    type: "+kind, "    length: "+length)
			inserted = true
		}
	}
	if err := os.WriteFile(c.Path("promote.yml"), []byte(strings.Join(out, "\n")), 0o644); err != nil {
		c.Error("%v", err)
		c.Exit(1)
	}
	c.Success("Secret '%s' declared in promote.yml", name)
	return 0
}

func containsPrefix(lines []string, prefix string) bool {
	for _, l := range lines {
		if strings.HasPrefix(l, prefix) {
			return true
		}
	}
	return false
}

var secretRangeEnd = regexp.MustCompile(`^  [^ ]`)

// removeSecret reproduces the sed range /^  NAME:/,/^  [^ ]/ deleting the name, type, length and "  # " lines.
func removeSecret(lines []string, nameLine string) []string {
	var out []string
	inRange := false
	for _, l := range lines {
		if !inRange && strings.HasPrefix(l, nameLine) {
			inRange = true
			continue // the start line is deleted
		}
		if inRange {
			ends := secretRangeEnd.MatchString(l)
			del := strings.HasPrefix(l, nameLine) || strings.HasPrefix(l, "    type:") || strings.HasPrefix(l, "    length:") || strings.HasPrefix(l, "  # ")
			if ends {
				inRange = false
			}
			if del {
				continue
			}
		}
		out = append(out, l)
	}
	return out
}
