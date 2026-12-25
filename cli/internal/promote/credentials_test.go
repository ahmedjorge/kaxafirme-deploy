package promote

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMigrateCredentials(t *testing.T) {
	root := t.TempDir()
	userHome, project := filepath.Join(root, "home"), filepath.Join(root, "home", "work", "project")
	cwd := filepath.Join(project, "services", "app")
	t.Setenv("HOME", userHome)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	t.Setenv("KXF_HOME", "")
	t.Setenv("PROMOTE_DOCKER_CONFIG", "")
	write := func(path, body string, age time.Duration) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, time.Now(), time.Now().Add(-age)); err != nil {
			t.Fatal(err)
		}
	}
	read := func(parts ...string) string {
		data, _ := os.ReadFile(filepath.Join(parts...))
		return string(data)
	}
	git := func(args ...string) error {
		return exec.Command("git", append([]string{"-C", project}, args...)...).Run()
	}
	migrate := func() string {
		var out bytes.Buffer
		MigrateCredentials(os.Getenv, cwd, &out)
		return out.String()
	}

	if err := os.MkdirAll(cwd, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := exec.Command("git", "init", "-q", project).Run(); err != nil {
		t.Fatal(err)
	}
	if out := migrate(); out != "" {
		t.Fatalf("nothing to move, but it wrote: %s", out)
	}

	// The whole folder moves, from a subfolder of the project, and git never sees it.
	write(filepath.Join(userHome, ".promote", "acme", "config.json"), "home", 0)
	write(filepath.Join(project, ".promote", "acme", "config.json"), "project", 0)
	write(filepath.Join(project, ".promote", "acme", "buildx", "current"), "state", 0)
	write(filepath.Join(project, ".gitignore"), "/.promote/\n", 0)
	migrate()
	if read(userHome, ".kaxf", "acme", "config.json") != "home" || read(project, ".kaxf", "acme", "config.json") != "project" ||
		read(project, ".kaxf", "acme", "buildx", "current") != "state" {
		t.Fatal("profiles were not moved")
	}
	if isDir(filepath.Join(userHome, ".promote")) || isDir(filepath.Join(project, ".promote")) {
		t.Fatal(".promote still exists")
	}
	if git("check-ignore", "-q", ".kaxf/acme/config.json") != nil {
		t.Fatal("git does not ignore .kaxf")
	}
	if !strings.Contains(read(project, ".gitignore"), "/.promote/") {
		t.Fatal("the old rule still protects people on an older kxf")
	}
	if out := migrate(); out != "" {
		t.Fatalf("second run must be silent: %s", out)
	}

	// An older kxf created .promote again: the newest credentials win and nothing is lost.
	write(filepath.Join(project, ".kaxf", "acme", "config.json"), "older", 2*time.Hour)
	write(filepath.Join(project, ".promote", "acme", "config.json"), "newer", time.Hour)
	write(filepath.Join(project, ".promote", "other", "config.json"), "other", 0)
	migrate()
	if read(project, ".kaxf", "acme", "config.json") != "newer" || read(project, ".kaxf", "other", "config.json") != "other" ||
		read(project, ".kaxf", ".old", "acme", "config.json") != "older" || isDir(filepath.Join(project, ".promote")) {
		t.Fatal("folders were not merged")
	}
	write(filepath.Join(project, ".promote", "acme", "config.json"), "stale", 3*time.Hour)
	migrate()
	if read(project, ".kaxf", "acme", "config.json") != "newer" || read(project, ".kaxf", ".old", "acme-1", "config.json") != "stale" {
		t.Fatal("a stale profile replaced the current one")
	}
	c := NewCtx(project, "", os.Getenv, nil, &bytes.Buffer{}, &bytes.Buffer{})
	if got := strings.Join(c.ProjectDockerHubProfiles(), ","); got != "acme,other" {
		t.Fatalf("profiles = %s", got)
	}

	// Without a guaranteed ignore rule nothing moves, and the old folder is still read.
	if err := os.RemoveAll(filepath.Join(project, ".kaxf")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(project, ".gitignore")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(project, ".gitignore"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(project, ".promote", "acme", "config.json"), "kept", 0)
	if out := migrate(); !strings.Contains(out, "kept in") {
		t.Fatalf("no warning: %s", out)
	}
	if isDir(filepath.Join(project, ".kaxf")) || read(credentialsPath(project), "acme", "config.json") != "kept" {
		t.Fatal("credentials moved to a folder git does not ignore")
	}

	// Tracked credentials move too, with a warning about the history.
	if err := os.Remove(filepath.Join(project, ".gitignore")); err != nil {
		t.Fatal(err)
	}
	if err := git("add", "-f", ".promote"); err != nil {
		t.Fatal(err)
	}
	if out := migrate(); !strings.Contains(out, "tracked by git") || isDir(filepath.Join(project, ".promote")) {
		t.Fatalf("tracked profiles: %s", out)
	}
}
