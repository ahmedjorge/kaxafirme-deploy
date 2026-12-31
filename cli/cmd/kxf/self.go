package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"

	"kaxafirme/kxf/internal/home"
	"kaxafirme/kxf/internal/project"
)

const selfUsage = `kxf self pull
kxf self redeploy [<stage>]
kxf self update [<stage>]
`

var selfStagePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,62}$`)

func selfCommand(args []string, getenv func(string) string, stdin io.Reader, stdout, stderr io.Writer) int {
	lang := cliLanguage(getenv)
	t := func(pt, en string) string {
		if lang == "" || strings.HasPrefix(strings.ToLower(lang), "pt") {
			return pt
		}
		return en
	}
	fail := func(pt, en string) int {
		fmt.Fprintln(stderr, "kxf self:", t(pt, en))
		return 1
	}
	if len(args) == 0 {
		fmt.Fprint(stdout, selfUsage)
		return 0
	}
	action := args[0]
	switch action {
	case "help", "--help", "-h":
		if len(args) == 1 {
			fmt.Fprint(stdout, selfUsage)
			return 0
		}
		fmt.Fprint(stderr, selfUsage)
		return 2
	case "pull", "redeploy", "update":
		if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
			fmt.Fprint(stdout, selfUsage)
			return 0
		}
	default:
		fmt.Fprint(stderr, selfUsage)
		return 2
	}
	maxArgs := 2
	if action == "pull" {
		maxArgs = 1
	}
	if len(args) > maxArgs {
		fmt.Fprint(stderr, selfUsage)
		return 2
	}

	cwd, err := os.Getwd()
	if err != nil {
		return fail("Não foi possível determinar a pasta atual.", "Could not determine the current directory.")
	}
	dir, err := home.FindCheckout(getenv, cwd)
	if err != nil {
		return fail("Checkout do KaxaFirme não encontrado. Use KXF_HOME ou kxf home set.", "KaxaFirme checkout not found. Use KXF_HOME or kxf home set.")
	}
	stage := getenv("STAGE")
	if len(args) == 2 {
		stage = args[1]
	}
	if action != "pull" && (stage != "" || len(args) == 2) && !validSelfStage(stage) {
		return fail("Stage inválido.", "Invalid stage.")
	}

	if action != "redeploy" {
		if code := selfPull(dir, stdin, stdout, stderr, t); code != 0 {
			return code
		}
		if action == "pull" {
			return 0
		}
	}

	if stage == "" {
		stage, err = selfCurrentStage(dir)
		if err != nil {
			return fail("Não foi possível ler o stage do manifesto.", "Could not read the stage from the manifest.")
		}
	}
	if !validSelfStage(stage) {
		return fail("Stage inválido.", "Invalid stage.")
	}
	envFile := ".env." + stage
	if info, err := os.Stat(filepath.Join(dir, envFile)); err != nil || !info.Mode().IsRegular() {
		return fail("Falta o ficheiro .env.<stage> para o stage escolhido.", "The .env.<stage> file for the selected stage is missing.")
	}
	fmt.Fprintln(stdout, t("A reconstruir e iniciar os serviços do KaxaFirme…", "Rebuilding and starting KaxaFirme services…"))
	cmd := exec.Command("docker", "compose", "--env-file", envFile, "up", "--build", "-d")
	cmd.Dir, cmd.Stdin = dir, stdin
	if err := cmd.Run(); err != nil {
		return fail("O Docker Compose falhou ao reconstruir ou iniciar os serviços.", "Docker Compose failed to rebuild or start the services.")
	}
	fmt.Fprintln(stdout, t("Docker Compose concluído.", "Docker Compose completed."))
	return 0
}

func validSelfStage(stage string) bool {
	switch strings.ToLower(stage) {
	case "template", "sample", "example":
		return false
	}
	return selfStagePattern.MatchString(stage)
}

func selfCurrentStage(dir string) (string, error) {
	path, err := project.File(dir)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "main", nil
	}
	if err != nil {
		return "", err
	}
	var manifest struct {
		CurrentStage string `yaml:"current_stage"`
	}
	if err := yaml.Unmarshal(data, &manifest); err != nil {
		return "", err
	}
	if manifest.CurrentStage == "" {
		return "main", nil
	}
	return manifest.CurrentStage, nil
}

// Check each initialized worktree before fetching. Allow a different submodule
// checkout when HEAD is kept by a ref (including a previous upstream commit after
// an interrupted update). Refuse to detach an unreferenced local commit.
const checkSubmodule = `
changes=$(git status --porcelain --ignore-submodules=all) || exit 1
test -z "$changes" || exit 1
git diff --cached --quiet --ignore-submodules=none || exit 1
head=$(git rev-parse HEAD) || exit 1
if test "$head" != "$sha1"; then
    refs=$(git for-each-ref --contains "$head" --count=1 --format='%(refname)') || exit 1
    test -n "$refs" || exit 1
fi
`

func selfPull(dir string, stdin io.Reader, stdout, stderr io.Writer, t func(string, string) string) int {
	command := func(args ...string) *exec.Cmd {
		cmd := exec.Command("git", args...)
		cmd.Dir, cmd.Stdin = dir, stdin
		// Command output can contain remote URLs, paths or other sensitive values.
		// Report only the step that failed.
		return cmd
	}
	fail := func(pt, en string) int {
		fmt.Fprintln(stderr, "kxf self:", t(pt, en))
		return 1
	}
	prefix, err := command("rev-parse", "--show-prefix").Output()
	if err != nil || len(bytes.TrimSpace(prefix)) != 0 {
		return fail("O checkout do KaxaFirme tem de ser a raiz de um repositório Git.", "The KaxaFirme checkout must be the root of a Git repository.")
	}
	if err := command("rev-parse", "--verify", "--quiet", "@{upstream}").Run(); err != nil {
		return fail("O ramo atual precisa de um upstream Git configurado.", "The current branch needs a configured Git upstream.")
	}
	changes, err := command("status", "--porcelain", "--ignore-submodules=all").Output()
	if err != nil || len(changes) != 0 || command("diff", "--cached", "--quiet", "--ignore-submodules=none").Run() != nil ||
		command("submodule", "foreach", "--quiet", "--recursive", checkSubmodule).Run() != nil {
		return fail("Verifique as alterações locais no repositório e nos submódulos antes de atualizar.", "Check local changes in the repository and its submodules before updating.")
	}

	fmt.Fprintln(stdout, t("A atualizar o repositório…", "Updating the repository…"))
	// A pull is a fetch followed by integration. Use merge directly so ignored
	// files (in particular .env.<stage>) are protected during the fast-forward.
	if err := command("fetch", "--no-recurse-submodules").Run(); err != nil {
		return fail("Falha ao obter as atualizações do Git.", "Git failed to fetch updates.")
	}
	if err := command("-c", "submodule.recurse=false", "merge", "--ff-only", "--no-autostash", "--no-overwrite-ignore", "@{upstream}").Run(); err != nil {
		return fail("O Git não conseguiu atualizar o ramo por fast-forward. Verifique a divergência ou os conflitos locais.", "Git could not fast-forward the branch. Check for divergence or local conflicts.")
	}
	fmt.Fprintln(stdout, t("A atualizar os submódulos…", "Updating submodules…"))
	if command("submodule", "sync", "--recursive").Run() != nil ||
		command("submodule", "update", "--init", "--recursive", "--checkout").Run() != nil {
		return fail("Falha ao atualizar os submódulos. O ramo principal pode já ter avançado.", "Submodule update failed. The main branch may already have advanced.")
	}
	fmt.Fprintln(stdout, t("Repositório e submódulos atualizados.", "Repository and submodules updated."))
	return 0
}
