package guard

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	marker     = "# kxf push guard"
	previous   = "pre-push.local" // a hook that was there before; it still runs, after the guard
	hookScript = `#!/bin/sh
` + marker + `: refuses a push with Docker credentials. Written by kxf; put your own hook in ` + previous + `.
input=$(cat)
kxf=$(command -v kxf || echo "$HOME/.local/bin/kxf")
if [ -x "$kxf" ]; then
  printf '%s\n' "$input" | "$kxf" guard pre-push "$@"
  [ $? -ne 3 ] || exit 1
else
  echo "kxf não encontrado: envio não verificado / kxf not found: push not checked" >&2
fi
next=$(dirname "$0")/` + previous + `
[ -x "$next" ] || exit 0
printf '%s\n' "$input" | "$next" "$@"
`
)

// Install writes the pre-push hook of the repository that holds dir. It runs before every kxf command, so it is
// silent when the hook is already there or dir is not in a repository.
func Install(dir string, getenv func(string) string, stderr io.Writer) {
	out, err := gitIn(dir, "rev-parse", "--path-format=absolute", "--git-common-dir", "--git-path", "hooks", "--git-path", "info/exclude", "--show-toplevel")
	paths := strings.Split(strings.TrimSpace(out), "\n")
	if err != nil || len(paths) != 4 { // no repository, or one without files
		return
	}
	common, hooks, exclude, top := filepath.Clean(paths[0]), filepath.Clean(paths[1]), paths[2], filepath.Clean(paths[3])
	hook := filepath.Join(hooks, "pre-push")
	data, err := os.ReadFile(hook)
	if err == nil && string(data) == hookScript {
		return
	}
	foreign := err == nil && !strings.Contains(string(data), marker)
	warn := func(pt, en string) { fmt.Fprintf(stderr, "⚠️  kaxf: %s: %s\n", choose(getenv, pt, en), hook) }

	// core.hooksPath may point to a folder of the project, or to one shared by every repository of the user.
	shared := !inside(hooks, common)
	if shared && !inside(hooks, top) || shared && foreign {
		warn("bloqueio de envio de credenciais não instalado, porque este hook é gerido fora do kaxf",
			"credentials push guard not installed, because this hook is managed outside kaxf")
		return
	}
	if err := install(hook, foreign); err != nil {
		warn("não foi possível instalar o bloqueio de envio de credenciais ("+err.Error()+")",
			"the credentials push guard could not be installed ("+err.Error()+")")
		return
	}
	if shared {
		// Each computer has its own: keep it out of the project's git status.
		if rel, err := filepath.Rel(top, hook); err == nil {
			_ = appendLine(exclude, "/"+filepath.ToSlash(rel))
		}
	}
	fmt.Fprintf(stderr, "✅ kaxf: %s: %s\n", choose(getenv, "bloqueio de envio de credenciais instalado", "credentials push guard installed"), top)
}

func install(hook string, foreign bool) error {
	if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
		return err
	}
	if foreign {
		kept := filepath.Join(filepath.Dir(hook), previous)
		if _, err := os.Lstat(kept); err == nil {
			return fmt.Errorf("%s: %w", kept, os.ErrExist)
		}
		if err := os.Rename(hook, kept); err != nil {
			return err
		}
	}
	// Renamed into place, so a push never runs half a script.
	tmp := fmt.Sprintf("%s.kxf-%d", hook, os.Getpid())
	if err := os.WriteFile(tmp, []byte(hookScript), 0o755); err != nil {
		return err
	}
	return os.Rename(tmp, hook)
}

func inside(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func appendLine(file, line string) error {
	data, _ := os.ReadFile(file)
	for _, l := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(l) == line {
			return nil
		}
	}
	if len(data) > 0 && data[len(data)-1] != '\n' {
		line = "\n" + line
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = io.WriteString(f, line+"\n")
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return err
}

// gitIn runs git for the repository of dir, also when kxf was started by a hook of another one.
func gitIn(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_DIR=") && !strings.HasPrefix(kv, "GIT_WORK_TREE=") && !strings.HasPrefix(kv, "GIT_INDEX_FILE=") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	out, err := cmd.Output()
	return string(out), err
}
