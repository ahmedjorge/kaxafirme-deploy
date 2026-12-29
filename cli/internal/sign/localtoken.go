package sign

import (
	"bufio"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// tokenFile keeps the signing token of one product in the project's .env.<stage>, so that
// every command reuses it instead of issuing (and leaving behind) a new one.
type tokenFile struct{ path, key string }

var issueLock sync.Mutex // parallel builds must not issue one token each

var stageName = regexp.MustCompile(`(?m)^current_stage:[ \t]*["']?([A-Za-z0-9_-]+)`)

// projectTokenFile returns nil when there is no project or its env file could be committed:
// the caller then keeps using temporary tokens.
func projectTokenFile(dir, product string) *tokenFile {
	for {
		if exists(filepath.Join(dir, "promote.yml")) || exists(filepath.Join(dir, "kaxf.yml")) {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil
		}
		dir = parent
	}
	stage := "main"
	if data, err := os.ReadFile(filepath.Join(dir, "promote.yml")); err == nil {
		if match := stageName.FindSubmatch(data); match != nil {
			stage = string(match[1])
		}
	}
	name := ".env." + stage
	if !keptOutOfGit(dir, name) {
		return nil
	}
	path := filepath.Join(dir, name)
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	return &tokenFile{path, "KXF_LOCAL_SIGN_TOKEN_" + strings.ToUpper(strings.ReplaceAll(product, "-", "_"))}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// keptOutOfGit makes sure git ignores the file, adding it to the clone's own exclude list
// (never committed) when the project forgot. A tracked file stays refused.
func keptOutOfGit(dir, name string) bool {
	ignored := func() bool {
		err := exec.Command("git", "-C", dir, "check-ignore", "-q", "--", name).Run()
		var exit *exec.ExitError
		return !(errors.As(err, &exit) && exit.ExitCode() == 1) // 128: not a repository
	}
	if ignored() {
		return true
	}
	out, err := exec.Command("git", "-C", dir, "rev-parse", "--git-path", "info/exclude").Output()
	if err != nil {
		return false
	}
	exclude := strings.TrimSpace(string(out))
	if !filepath.IsAbs(exclude) {
		exclude = filepath.Join(dir, exclude)
	}
	if os.MkdirAll(filepath.Dir(exclude), 0o755) != nil {
		return false
	}
	file, err := os.OpenFile(exclude, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return false
	}
	_, err = file.WriteString("\n" + name + "\n")
	return errors.Join(err, file.Close()) == nil && ignored()
}

func (f *tokenFile) load() string {
	values, err := readEnvFile(f.path)
	if err != nil {
		return ""
	}
	return values[f.key]
}

// save replaces the line in one step, keeping everything else; the file becomes owner-only.
func (f *tokenFile) save(token string) error {
	var content strings.Builder
	old, err := os.Open(f.path)
	switch {
	case err == nil:
		defer old.Close()
		scanner := bufio.NewScanner(old)
		scanner.Buffer(nil, 1<<20)
		for scanner.Scan() {
			if key, _, _ := strings.Cut(scanner.Text(), "="); strings.TrimSpace(key) != f.key {
				content.WriteString(scanner.Text() + "\n")
			}
		}
		if err := scanner.Err(); err != nil {
			return err
		}
	case !errors.Is(err, os.ErrNotExist):
		return err
	}
	content.WriteString(f.key + "=" + token + "\n")
	temporary, err := os.CreateTemp(filepath.Dir(f.path), ".env.kxf-*") // 0600
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name())
	_, err = temporary.WriteString(content.String())
	if err = errors.Join(err, temporary.Close()); err != nil {
		return err
	}
	return os.Rename(temporary.Name(), f.path)
}
