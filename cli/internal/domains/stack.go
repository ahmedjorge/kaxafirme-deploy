package domains

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// service is a container of a Compose project of this computer.
type service struct{ project, dir, name, container string }

const serviceFormat = `{{.Label "com.docker.compose.project"}}` + "\t" + `{{.Label "com.docker.compose.project.working_dir"}}` + "\t" + `{{.Label "com.docker.compose.service"}}` + "\t" + `{{.Names}}`

func parseServices(lines []string) (out []service) {
	for _, line := range lines {
		if f := strings.Split(line, "\t"); len(f) == 4 && f[0] != "" {
			out = append(out, service{f[0], f[1], f[2], f[3]})
		}
	}
	return out
}

func realPath(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return filepath.Clean(path)
}

// projectServices returns the containers of the stack started from dir (or from the closest parent that started one).
func projectServices(all []service, dir, chosen string, t text) ([]service, error) {
	pick := func(match func(service) bool) (found []service, projects []string) {
		for _, s := range all {
			if match(s) {
				found = append(found, s)
				if !slices.Contains(projects, s.project) {
					projects = append(projects, s.project)
				}
			}
		}
		return found, projects
	}
	if chosen != "" {
		if found, _ := pick(func(s service) bool { return s.project == chosen }); len(found) > 0 {
			return found, nil
		}
		return nil, errors.New(t("não há containers da stack ", "there are no containers of the stack ") + chosen)
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return nil, errors.New(t("a pasta não existe: ", "the folder does not exist: ") + dir)
	}
	for current := realPath(dir); ; current = filepath.Dir(current) {
		found, projects := pick(func(s service) bool { return s.dir != "" && realPath(s.dir) == current })
		if len(projects) == 1 {
			return found, nil
		}
		if len(projects) > 1 {
			slices.Sort(projects)
			return nil, errors.New(t("esta pasta tem várias stacks; escolha uma com --stack: ", "this folder has several stacks; choose one with --stack: ") + strings.Join(projects, ", "))
		}
		if filepath.Dir(current) == current {
			return nil, errors.New(t("nenhuma stack foi levantada a partir desta pasta; levante-a primeiro (kxf run) ou indique --stack", "no stack was started from this folder; start it first (kxf run) or give --stack"))
		}
	}
}

var notProject = regexp.MustCompile(`[^a-z0-9_-]+`)

// runtimeProject is the Compose project KaxaFirme derives from a stack name.
func runtimeProject(name string) string {
	return strings.Trim(notProject.ReplaceAllString(strings.ToLower(strings.TrimSpace(name)), "-"), "-")
}
