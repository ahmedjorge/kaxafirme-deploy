package promote

import (
	"crypto/rand"
	"encoding/hex"
	"math/big"
	"os"
	"regexp"
	"strconv"
	"strings"
)

const envHelp = `Usage: bin/promote env generate <env-name>

Generate a .env.<env-name> file from .env.example, replacing
secret values with cryptographically secure generated values.

Secrets are defined in promote.yml under the 'secrets' section.

Options:
  --force    Overwrite existing env file

Examples:
  bin/promote env generate dev          # Creates .env.dev
  bin/promote env generate prod         # Creates .env.prod
  bin/promote env generate local        # Creates .env.local
  bin/promote env generate --force dev  # Overwrites .env.dev
`

// GenerateSecret mirrors generate_secret: password (with symbols), secret|key|token (hex) or alphanumeric.
func GenerateSecret(kind string, length int) string {
	switch kind {
	case "password":
		return randomString(length, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!@#%*")
	case "secret", "key", "token":
		return randomHex(length)
	}
	return randomString(length, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789")
}

func randomString(length int, charset string) string {
	var b strings.Builder
	max := big.NewInt(int64(len(charset)))
	for b.Len() < length {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			panic(err)
		}
		b.WriteByte(charset[n.Int64()])
	}
	return b.String()
}

func randomHex(length int) string {
	buf := make([]byte, length/2+1)
	if _, err := rand.Read(buf); err != nil {
		panic(err)
	}
	return hex.EncodeToString(buf)[:length]
}

type secretSpec struct {
	Key, Type string
	Length    int
}

var (
	secretKeyLine = regexp.MustCompile(`^\s+([A-Z_]+):\s*$`)
	secretType    = regexp.MustCompile(`type:\s*([a-zA-Z]+)`)
	secretLength  = regexp.MustCompile(`length:\s*([0-9]+)`)
)

// ParseSecrets reads the secrets block of promote.yml (parse_secrets): a secret is complete when its length line is seen.
func ParseSecrets(text string) []secretSpec {
	var out []secretSpec
	in := false
	key, kind := "", ""
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "secrets:") {
			in = true
			continue
		}
		if in && line != "" && regexp.MustCompile(`^[a-zA-Z]`).MatchString(line) {
			break
		}
		if !in {
			continue
		}
		if m := secretKeyLine.FindStringSubmatch(line); m != nil {
			key, kind = m[1], ""
		}
		if m := secretType.FindStringSubmatch(line); m != nil && key != "" {
			kind = m[1]
		}
		if m := secretLength.FindStringSubmatch(line); m != nil && key != "" {
			n, _ := strconv.Atoi(m[1])
			if kind == "" {
				kind = "password"
			}
			out = append(out, secretSpec{key, kind, n})
			key = ""
		}
	}
	return out
}

// CmdEnv implements `promote env generate <name>`.
func (c *Ctx) CmdEnv(args []string) int {
	if len(args) > 0 && (args[0] == "--help" || args[0] == "-h") {
		c.Printf("%s", envHelp)
		return 0
	}
	sub := ""
	if len(args) > 0 {
		sub, args = args[0], args[1:]
	}
	if sub != "generate" {
		c.Error("Unknown env subcommand: %s", sub)
		c.Info("Usage: bin/promote env generate <env-name>")
		c.Exit(1)
	}
	force, name := false, ""
	for _, a := range args {
		if a == "--force" {
			force = true
		} else {
			name = a
		}
	}
	if name == "" {
		c.Error("Environment name required")
		c.Info("Usage: bin/promote env generate <env-name>")
		c.Exit(1)
	}
	file := ".env." + name
	if !c.Exists(".env.example") {
		c.Error(".env.example not found. Run 'bin/promote init' first.")
		c.Exit(1)
	}
	if c.Exists(file) && !force {
		c.Error("%s already exists. Use --force to overwrite.", file)
		c.Exit(1)
	}
	var secrets []secretSpec
	if yml, err := c.ReadFile("promote.yml"); err != nil {
		c.Error("promote.yml not found")
	} else {
		secrets = ParseSecrets(yml)
	}
	if len(secrets) == 0 {
		c.Warn("No secrets defined in promote.yml")
	}
	c.Step("Generating", file)
	generated := map[string]string{}
	for _, s := range secrets {
		generated[s.Key] = GenerateSecret(s.Type, s.Length)
		c.Info("Generated secret: %s (%s, %d chars)", s.Key, s.Type, s.Length)
	}
	example, _ := c.ReadFile(".env.example")
	var out strings.Builder
	total, replaced := 0, 0
	lines := strings.Split(strings.TrimSuffix(example, "\n"), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "#") || line == "" {
			out.WriteString(line + "\n")
			continue
		}
		key := strings.TrimSpace(strings.SplitN(line, "=", 2)[0])
		if v, ok := generated[key]; ok && v != "" {
			out.WriteString(key + "=" + v + "\n")
			replaced++
		} else {
			out.WriteString(line + "\n")
		}
		total++
	}
	if err := os.WriteFile(c.Path(file), []byte(out.String()), 0o644); err != nil {
		c.Error("%v", err)
		c.Exit(1)
	}
	c.Success("%s generated", file)
	c.Info("  Secrets generated: %d", replaced)
	c.Info("  Total variables: %d", total)
	c.Info("  Review and customize non-secret values as needed")
	return 0
}
