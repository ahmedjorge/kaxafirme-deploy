package envui

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"kaxafirme/kxf/internal/project"
)

const (
	templateFile = ".env.template"
	maxFile      = 1 << 20
	maxFiles     = 4 << 20
)

var (
	stagePattern  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,62}$`)
	fileDirective = regexp.MustCompile(`^\s*(?:export\s+)?[A-Za-z_][A-Za-z0-9_]*\s*=!?@file:(.+)$`)
	inlineNote    = regexp.MustCompile(`\s+#.*$`)
	errMissing    = errors.New("missing")
)

// validStage refuses the names whose file is not an environment: .env.template is the source itself.
func validStage(stage string) bool {
	return stagePattern.MatchString(stage) && !slices.Contains([]string{"template", "example", "sample"}, strings.ToLower(stage))
}

// findProject is the given folder, or the current one or its first parent with a .env.template.
func findProject(dir string, t text) (string, error) {
	missing := func(where string) error {
		return errors.New(t("não há .env.template em ", "there is no .env.template in ") + where)
	}
	start, err := filepath.Abs(dir) // "" is the current folder
	if err != nil {
		return "", err
	}
	for current := start; ; current = filepath.Dir(current) {
		if info, err := os.Stat(filepath.Join(current, templateFile)); err == nil && info.Mode().IsRegular() {
			return current, nil
		}
		if dir != "" || filepath.Dir(current) == current {
			return "", missing(start)
		}
	}
}

// readProjectFile reads a bounded regular file inside the project, refusing symbolic links (the rule of the server's
// project-template.ts). errMissing means that it does not exist.
func readProjectFile(root, path string, t text) (string, error) {
	invalid := errors.New(t("Caminho de ficheiro inválido no template: ", "Invalid file path in the template: ") + path)
	if path == "" || strings.ContainsAny(path, "\\\x00") || !filepath.IsLocal(filepath.FromSlash(path)) || strings.HasPrefix(path, "/") {
		return "", invalid
	}
	parts := strings.Split(path, "/")
	if slices.Contains(parts, "") || slices.Contains(parts, "..") {
		return "", invalid
	}
	current := root
	for _, part := range parts {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if errors.Is(err, fs.ErrNotExist) {
			return "", errMissing
		}
		if err != nil {
			return "", err
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			return "", errors.New(t("O template não pode ler ligações simbólicas: ", "The template cannot read symbolic links: ") + path)
		}
	}
	info, err := os.Stat(current)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Size() > maxFile {
		return "", errors.New(t("O ficheiro é inválido ou demasiado grande: ", "The file is invalid or too large: ") + path)
	}
	data, err := os.ReadFile(current)
	return string(data), err
}

// templateFiles reads the first line of every file named by a `@file:` directive.
func templateFiles(root, template string, t text) (map[string]string, error) {
	files, total := map[string]string{}, 0
	for _, line := range strings.Split(template, "\n") {
		match := fileDirective.FindStringSubmatch(strings.TrimRight(line, "\r"))
		if match == nil {
			continue
		}
		path := strings.TrimPrefix(strings.TrimSpace(inlineNote.ReplaceAllString(match[1], "")), "./")
		if _, done := files[path]; done {
			continue
		}
		content, err := readProjectFile(root, path, t)
		if errors.Is(err, errMissing) {
			continue // the form asks for the value
		}
		if err != nil {
			return nil, err
		}
		if total += len(content); total > maxFiles || len(files) >= 100 {
			return nil, errors.New(t("O template referencia demasiados ficheiros.", "The template refers to too many files."))
		}
		first, _, _ := strings.Cut(content, "\n")
		files[path] = strings.TrimRight(first, "\r")
	}
	return files, nil
}

type manifest struct {
	Project string    `yaml:"project"`
	Current string    `yaml:"current_stage"`
	Stages  yaml.Node `yaml:"stages"`
}

// readManifest never fails: a project without a (readable) manifest has the default stages and its folder's name.
func readManifest(dir string) (name, current string, stages []string) {
	var m manifest
	if path, err := project.File(dir); err == nil {
		if data, err := os.ReadFile(path); err == nil {
			_ = yaml.Unmarshal(data, &m)
		}
	}
	for _, item := range m.Stages.Content {
		if m.Stages.Kind == yaml.SequenceNode && validStage(item.Value) && !slices.Contains(stages, item.Value) {
			stages = append(stages, item.Value)
		}
	}
	if len(stages) == 0 {
		stages = []string{"main", "dev", "test", "prod"}
	}
	if name = m.Project; !stagePattern.MatchString(name) {
		// The name Compose gives to a project without one.
		name = strings.TrimLeft(regexp.MustCompile(`[^a-z0-9_-]`).ReplaceAllString(strings.ToLower(filepath.Base(dir)), ""), "_-")
	}
	return name, m.Current, stages
}

type target struct {
	File    string `json:"file"`
	Exists  bool   `json:"exists"`
	Content string `json:"content"`
	// Revision identifies the content, so a file changed by someone else is not overwritten.
	Revision string `json:"revision"`
	// Ignored is false when the file is in a Git repository that would commit it.
	Ignored bool `json:"ignored"`
}

func readTarget(dir, stage string, t text) (target, error) {
	out := target{File: ".env." + stage, Revision: "new", Ignored: gitIgnores(dir, ".env."+stage)}
	path := filepath.Join(dir, out.File)
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxFiles {
		return out, errors.New(out.File + t(" não é um ficheiro normal ou é demasiado grande.", " is not a regular file or is too large."))
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return out, err
	}
	sum := sha256.Sum256(data)
	out.Exists, out.Content, out.Revision = true, string(bytes.TrimPrefix(data, []byte("\ufeff"))), hex.EncodeToString(sum[:])
	return out, nil
}

var errChanged = errors.New("changed")

// writeTarget replaces .env.<stage> in one step. A new file is readable only by its owner; an existing one keeps its mode.
func writeTarget(dir, stage, content, revision string, t text) (target, error) {
	current, err := readTarget(dir, stage, t)
	if err != nil {
		return current, err
	}
	if current.Revision != revision {
		return current, errChanged
	}
	path, mode := filepath.Join(dir, current.File), fs.FileMode(0o600)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	// The temporary name starts like the final one, so the same .gitignore rule covers it.
	temp, err := os.CreateTemp(dir, current.File+".kxf-*")
	if err != nil {
		return current, err
	}
	defer os.Remove(temp.Name())
	_, err = temp.WriteString(content)
	if err == nil {
		err = temp.Chmod(mode)
	}
	if closeErr := temp.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(temp.Name(), path)
	}
	if err != nil {
		return current, err
	}
	return readTarget(dir, stage, t)
}

func gitIgnores(dir, file string) bool {
	err := exec.Command("git", "-C", dir, "check-ignore", "-q", "--", file).Run()
	var exit *exec.ExitError
	return !(errors.As(err, &exit) && exit.ExitCode() == 1) // 128: not a repository
}
