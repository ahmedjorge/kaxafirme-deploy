package promote

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"kaxafirme/kxf/internal/project"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// exitRequest unwinds a command the way `exit N` ends the Bash script.
type exitRequest struct{ code int }

// Ctx is the state the Bash scripts keep in global variables: the project directory, the environment
// they export, the loaded .env, the compose files, the stage hierarchy and the output streams.
type Ctx struct {
	Dir    string // working directory (the consumer project)
	Home   string // the project's bin directory (DOCKER_CLI_HOME): templates and helper tools
	Out    io.Writer
	Err    io.Writer
	In     io.Reader
	getenv func(string) string

	env map[string]string // exported variables set by promote itself (overlay over the process environment)

	UsingEnv     string
	ComposeFiles []string // -f files, in order
	DockerConfig string
	lastAPICall  time.Time
	authState    string // CheckDockerAuth, asked once per run
	sleep        func(time.Duration)
	logger       logger
	reader       *bufio.Reader
	watchStop    chan struct{}

	phases              *phaseTimes                    // timing of the phases of a long command (nil: not collected)
	builtHook           func(sub *Ctx, service string) // runs right after a service was built (publish next pushes it)
	latestFollowsSource bool                           // the latest tag of the source stage is the version being promoted
}

// NewCtx prepares a context rooted at dir. home is the bin directory ("" when unknown).
func NewCtx(dir, home string, getenv func(string) string, stdin io.Reader, stdout, stderr io.Writer) *Ctx {
	c := &Ctx{Dir: dir, Home: home, Out: stdout, Err: stderr, In: stdin, getenv: getenv,
		env: map[string]string{}, sleep: time.Sleep}
	c.logger = logger{out: stdout}
	if getenv("KXF_NO_SLEEP") == "1" { // test aid: skip the waits of retries and throttling
		c.sleep = func(time.Duration) {}
	}
	c.DockerConfig = c.Getenv("PROMOTE_DOCKER_CONFIG")
	if c.DockerConfig == "" {
		c.DockerConfig = dir
		// Preserve legacy project config.json and explicit overrides. A single
		// copied profile is unambiguous; never pick an arbitrary account.
		if !fileExists(filepath.Join(dir, "config.json")) {
			if profiles := c.ProjectDockerHubProfiles(); len(profiles) == 1 {
				c.DockerConfig = filepath.Join(credentialsPath(dir), profiles[0])
			}
		}
		c.Setenv("PROMOTE_DOCKER_CONFIG", c.DockerConfig)
	}
	return c
}

// Getenv reads a variable: promote's own overlay first, then the process environment.
func (c *Ctx) Getenv(key string) string {
	if v, ok := c.env[key]; ok {
		return v
	}
	return c.getenv(key)
}

// Setenv exports a variable (visible to this process logic and to every child process).
func (c *Ctx) Setenv(key, value string) { c.env[key] = value }

// Unsetenv removes a variable from the children's environment.
func (c *Ctx) Unsetenv(key string) { c.env[key] = "\x00unset" }

func (c *Ctx) lookup(key string) string {
	if v := c.Getenv(key); v != "\x00unset" {
		return v
	}
	return ""
}

// Environ builds the environment of a child process.
func (c *Ctx) Environ(extra ...string) []string {
	m := map[string]string{}
	for _, kv := range os.Environ() {
		if i := strings.IndexByte(kv, '='); i > 0 {
			m[kv[:i]] = kv[i+1:]
		}
	}
	for k, v := range c.env {
		if v == "\x00unset" {
			delete(m, k)
		} else {
			m[k] = v
		}
	}
	for _, kv := range extra {
		if i := strings.IndexByte(kv, '='); i > 0 {
			m[kv[:i]] = kv[i+1:]
		}
	}
	out := make([]string, 0, len(m))
	for k, v := range m {
		out = append(out, k+"="+v)
	}
	return out
}

// Exit ends the current command with a code (the Bash `exit N`).
func (c *Ctx) Exit(code int) { panic(exitRequest{code}) }

// Guard runs fn and converts an Exit into the returned exit code.
func Guard(fn func() int) (code int) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(exitRequest); ok {
				code = e.code
				return
			}
			panic(r)
		}
	}()
	return fn()
}

// ---- logging (same output as promote-utils.sh)

func (c *Ctx) Info(format string, a ...any)    { c.logger.info(fmt.Sprintf(format, a...)) }
func (c *Ctx) Success(format string, a ...any) { c.logger.success(fmt.Sprintf(format, a...)) }
func (c *Ctx) Warn(format string, a ...any) {
	fmt.Fprintf(c.Out, "⚠️  %s\n", fmt.Sprintf(format, a...))
}
func (c *Ctx) Error(format string, a ...any) { c.logger.error(fmt.Sprintf(format, a...)) }
func (c *Ctx) Header(msg string)             { c.logger.header(msg) }
func (c *Ctx) Step(step, msg string) {
	fmt.Fprintf(c.Out, "%s\n📦 %s: %s\n%s\n", rule, step, msg, rule)
}
func (c *Ctx) Println(a ...any)               { fmt.Fprintln(c.Out, a...) }
func (c *Ctx) Printf(format string, a ...any) { fmt.Fprintf(c.Out, format, a...) }

// ---- paths

func (c *Ctx) Path(parts ...string) string {
	p := filepath.Join(parts...)
	if p == "promote.yml" {
		file, err := project.File(c.Dir)
		if err != nil {
			c.Error("%s", err)
			c.Exit(1)
		}
		return file
	}
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(c.Dir, p)
}

func (c *Ctx) Exists(path string) bool { _, err := os.Stat(c.Path(path)); return err == nil }

func (c *Ctx) ReadFile(path string) (string, error) {
	b, err := os.ReadFile(c.Path(path))
	return string(b), err
}

// ---- process execution

// Cmd builds a command in the project directory with promote's environment.
func (c *Ctx) Cmd(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	cmd.Dir = c.Dir
	cmd.Env = c.Environ()
	return cmd
}

// Run executes a command streaming to the user and returns its exit code (127 if not found).
func (c *Ctx) Run(name string, args ...string) int {
	cmd := c.Cmd(name, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = c.In, c.Out, c.Err
	return exitCodeOf(cmd.Run())
}

// RunEnv is Run with extra KEY=VALUE variables for the child only.
func (c *Ctx) RunEnv(extra []string, name string, args ...string) int {
	cmd := c.Cmd(name, args...)
	cmd.Env = c.Environ(extra...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = c.In, c.Out, c.Err
	return exitCodeOf(cmd.Run())
}

// RunNoStdin is RunEnv without the terminal as stdin: a build must never wait for, or fight over, keyboard input.
func (c *Ctx) RunNoStdin(extra []string, name string, args ...string) int {
	cmd := c.Cmd(name, args...)
	cmd.Env = c.Environ(extra...)
	cmd.Stdout, cmd.Stderr = c.Out, c.Err
	return exitCodeOf(cmd.Run())
}

// Output runs a command and returns its stdout (stderr discarded) and exit code.
func (c *Ctx) Output(name string, args ...string) (string, int) {
	return c.OutputEnv(nil, name, args...)
}

// OutputEnv is Output with extra KEY=VALUE variables.
func (c *Ctx) OutputEnv(extra []string, name string, args ...string) (string, int) {
	cmd := c.Cmd(name, args...)
	cmd.Env = c.Environ(extra...)
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	return out.String(), exitCodeOf(err)
}

// Combined runs a command and returns stdout+stderr and the exit code.
func (c *Ctx) Combined(extra []string, name string, args ...string) (string, int) {
	cmd := c.Cmd(name, args...)
	cmd.Env = c.Environ(extra...)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	return out.String(), exitCodeOf(err)
}

// Succeeds reports whether a command exits 0, discarding its output.
func (c *Ctx) Succeeds(name string, args ...string) bool {
	cmd := c.Cmd(name, args...)
	return cmd.Run() == nil
}

func exitCodeOf(err error) int {
	if err == nil {
		return 0
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode()
	}
	return 127
}

// HasCommand reports whether a program is on PATH.
func (c *Ctx) HasCommand(name string) bool { _, err := exec.LookPath(name); return err == nil }

// ---- environment loading (env.sh and compose-files.sh)

var simpleKey = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// topLevelScalar reads `key: value` from promote.yml the way `grep ^key: | cut -d: -f2 | xargs` does.
func (c *Ctx) topLevelScalar(key string) string {
	data, err := os.ReadFile(c.Path("promote.yml"))
	if err != nil {
		return ""
	}
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, key+":") {
			v := strings.TrimSpace(strings.TrimPrefix(line, key+":"))
			return strings.Trim(v, `"'`)
		}
	}
	return ""
}

// LoadEnv reproduces bin/src/env.sh: DOCKERHUB file, STAGE from the git branch, the .env file to use
// (the first argument if it is a file, else by current_stage and the usual names), VERSION and PROJECT.
func (c *Ctx) LoadEnv(first string) {
	if b, err := os.ReadFile(c.Path("DOCKERHUB")); err == nil {
		c.Setenv("DOCKERHUB", strings.TrimRight(string(b), "\r\n"))
	}
	if c.Succeeds("git", "rev-parse", "--is-inside-work-tree") {
		out, _ := c.Output("git", "rev-parse", "--abbrev-ref", "HEAD")
		stage := strings.TrimSpace(out)
		c.Setenv("STAGE", stage)
		c.Println("STAGE: " + stage)
	} else {
		c.Println("Aviso: Diretório não é um repositório Git. STAGE não definido.")
	}

	c.Println("Selecionando o env adequado para ambiente")
	using := ""
	if first != "" && c.Exists(first) {
		using = first
		c.Println("Carregando " + first)
	} else {
		var candidates []string
		if cs := c.topLevelScalar("current_stage"); cs != "" {
			candidates = append(candidates, ".env."+cs)
		}
		candidates = append(candidates, ".env.prod", ".env.test", ".env.dev", ".env.local", "stack.env", ".env", ".env.example")
		for _, f := range candidates {
			if c.Exists(f) {
				using = f
				c.Println("Carregando " + f)
				break
			}
		}
	}
	c.UsingEnv = using
	c.Setenv("USING_ENV", using)

	if using != "" {
		data, err := os.ReadFile(c.Path(using))
		if err == nil {
			for _, kv := range parseDotenv(string(data), c.lookup) {
				c.Setenv(kv[0], kv[1])
			}
		}
	} else {
		c.Println("Nenhum arquivo de ambiente encontrado!")
	}

	if b, err := os.ReadFile(c.Path("VERSION")); err == nil {
		c.Setenv("VERSION", strings.TrimRight(string(b), "\r\n"))
	}
	if p := c.topLevelScalar("project"); p != "" {
		c.Setenv("PROJECT", p)
	}
	c.Println("COMPOSE PROJECT VERSION: " + c.Getenv("VERSION"))
}

// Stage, Version, Project, Profile read the variables the scripts rely on.
func (c *Ctx) Stage() string   { return c.lookup("STAGE") }
func (c *Ctx) Version() string { return c.lookup("VERSION") }
func (c *Ctx) Project() string { return c.lookup("PROJECT") }
func (c *Ctx) Profile() string { return c.lookup("PROFILE") }

// StageOr returns STAGE or a default ("main").
func (c *Ctx) StageOr(def string) string {
	if s := c.Stage(); s != "" {
		return s
	}
	return def
}

// VersionOr returns VERSION or a default ("v1.0.0").
func (c *Ctx) VersionOr(def string) string {
	if v := c.Version(); v != "" {
		return v
	}
	return def
}

// LoadComposeFiles reproduces compose-files.sh: the `docker-compose` list file, else promote.yml
// compose_files, else docker-compose.yml/.build.yml, then docker-compose.local.yml when present.
func (c *Ctx) LoadComposeFiles() {
	var found []string
	add := func(f string) {
		if st, err := os.Stat(c.Path(f)); err == nil && st.Size() > 0 {
			found = append(found, f)
		}
	}
	if st, err := os.Stat(c.Path("docker-compose")); err == nil && !st.IsDir() {
		data, _ := os.ReadFile(c.Path("docker-compose"))
		for _, line := range strings.Split(string(data), "\n") {
			f := strings.TrimSpace(line)
			if f == "" || strings.HasPrefix(f, "#") {
				continue
			}
			if c.Exists(f) {
				add(f)
			} else {
				c.Println(fmt.Sprintf("Aviso: arquivo '%s' não encontrado, ignorando.", f))
			}
		}
	} else if files := c.composeFilesFromPromoteYml(); len(files) > 0 {
		for _, f := range files {
			if c.Exists(f) {
				add(f)
			} else {
				c.Println(fmt.Sprintf("Aviso: compose file '%s' from promote.yml não encontrado, ignorando.", f))
			}
		}
	} else {
		for _, f := range []string{"docker-compose.yml", "docker-compose.build.yml"} {
			add(f)
		}
	}
	add("docker-compose.local.yml")
	c.ComposeFiles = found
	c.Println("Arquivos Docker Compose encontrados:")
	if len(found) == 0 {
		c.Println("") // printf '%s\n' with an empty array still prints one empty line
	}
	for _, f := range found {
		c.Println(f)
	}
}

// composeFilesFromPromoteYml lists the entries of the top-level compose_files block.
func (c *Ctx) composeFilesFromPromoteYml() []string {
	data, err := os.ReadFile(c.Path("promote.yml"))
	if err != nil {
		return nil
	}
	var out []string
	in := false
	item := regexp.MustCompile(`^\s+-\s+(.+)$`)
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "compose_files:") {
			in = true
			continue
		}
		if in && line != "" && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") && regexp.MustCompile(`^[A-Za-z]`).MatchString(line) {
			break
		}
		if in {
			if m := item.FindStringSubmatch(line); m != nil {
				if f := strings.Trim(strings.TrimSpace(m[1]), `"'`); f != "" {
					out = append(out, f)
				}
			}
		}
	}
	return out
}

// ComposeArgs returns the shared `compose -p PROJECT --env-file ENV --profile PROFILE -f ...` arguments.
func (c *Ctx) ComposeArgs() []string {
	args := []string{"--config", c.DockerConfig, "compose", "-p", c.Project(), "--env-file", c.UsingEnv, "--profile", c.Profile()}
	for _, f := range c.ComposeFiles {
		args = append(args, "-f", f)
	}
	return args
}

// parseDotenv evaluates the assignments of a .env file the way `source` with allexport would:
// KEY=VALUE, optional `export`, quotes, comments and $VAR / ${VAR} / ${VAR:-default} expansion.
func parseDotenv(text string, lookup func(string) string) [][2]string {
	local := map[string]string{}
	resolve := func(k string) string {
		if v, ok := local[k]; ok {
			return v
		}
		return lookup(k)
	}
	var out [][2]string
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(strings.TrimRight(raw, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		eq := strings.IndexByte(line, '=')
		if eq <= 0 || !simpleKey.MatchString(line[:eq]) {
			continue
		}
		key, rest := line[:eq], line[eq+1:]
		val := parseDotenvValue(rest, resolve)
		local[key] = val
		out = append(out, [2]string{key, val})
	}
	return out
}

var varRef = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)(?::?-([^}]*))?\}|\$([A-Za-z_][A-Za-z0-9_]*)`)

func expandVars(s string, resolve func(string) string) string {
	return varRef.ReplaceAllStringFunc(s, func(m string) string {
		sub := varRef.FindStringSubmatch(m)
		name := sub[1]
		if name == "" {
			name = sub[3]
		}
		v := resolve(name)
		if v == "" && sub[2] != "" {
			return sub[2]
		}
		return v
	})
}

func parseDotenvValue(rest string, resolve func(string) string) string {
	var b strings.Builder
	i := 0
	for i < len(rest) {
		ch := rest[i]
		switch {
		case ch == '\'':
			j := strings.IndexByte(rest[i+1:], '\'')
			if j < 0 {
				b.WriteString(rest[i+1:])
				return b.String()
			}
			b.WriteString(rest[i+1 : i+1+j])
			i += j + 2
		case ch == '"':
			j := i + 1
			var seg strings.Builder
			for j < len(rest) && rest[j] != '"' {
				if rest[j] == '\\' && j+1 < len(rest) && strings.ContainsRune("\"\\$`", rune(rest[j+1])) {
					seg.WriteByte(rest[j+1])
					j += 2
					continue
				}
				seg.WriteByte(rest[j])
				j++
			}
			b.WriteString(expandVars(seg.String(), resolve))
			i = j + 1
		case ch == ' ' || ch == '\t':
			if strings.HasPrefix(strings.TrimLeft(rest[i:], " \t"), "#") {
				return b.String()
			}
			return b.String() // a blank ends the word in shell assignments
		case ch == '\\' && i+1 < len(rest):
			b.WriteByte(rest[i+1])
			i += 2
		default:
			j := i
			for j < len(rest) && !strings.ContainsRune(" \t'\"\\", rune(rest[j])) {
				j++
			}
			b.WriteString(expandVars(rest[i:j], resolve))
			i = j
		}
	}
	return b.String()
}
