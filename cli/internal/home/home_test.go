package home

import (
	"os"
	"path/filepath"
	"testing"
)

func fakeHome(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"bin/promote", "promote.yml"} {
		if err := os.WriteFile(filepath.Join(dir, f), nil, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestFindWalksUpFromASubdirectory(t *testing.T) {
	dir := fakeHome(t)
	sub := filepath.Join(dir, "services", "app")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := Find(func(string) string { return "" }, sub)
	if err != nil || got != dir {
		t.Fatalf("got %q, %v; want %q", got, err, dir)
	}
}

func TestEnvironmentWinsAndMustBeValid(t *testing.T) {
	dir := fakeHome(t)
	if got, err := Find(func(string) string { return dir }, "/"); err != nil || got != dir {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := Find(func(string) string { return t.TempDir() }, "/"); err == nil {
		t.Fatal("an invalid KXF_HOME must fail")
	}
}

func TestRememberedCheckoutIsUsedOutsideIt(t *testing.T) {
	dir := fakeHome(t)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := Remember(dir); err != nil {
		t.Fatal(err)
	}
	got, err := Find(func(string) string { return "" }, t.TempDir())
	if err != nil || got != dir {
		t.Fatalf("got %q, %v", got, err)
	}
}

// A new project has bin/promote but no promote.yml yet: `promote init` must be able to run there.
func TestProjectWithoutPromoteYmlIsFound(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "bin", "promote"), nil, 0o755); err != nil {
		t.Fatal(err)
	}
	if got, err := Find(func(string) string { return "" }, dir); err != nil || got != dir {
		t.Fatalf("got %q, %v", got, err)
	}
}

// A project without the bin/ submodule is identified by its promote.yml and must win over the remembered checkout.
func TestProjectWithoutBinIsFoundAndBeatsRememberedCheckout(t *testing.T) {
	remembered := t.TempDir()
	if err := os.MkdirAll(filepath.Join(remembered, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(remembered, "bin", "promote"), nil, 0o755); err != nil {
		t.Fatal(err)
	}
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	if err := Remember(remembered); err != nil {
		t.Fatal(err)
	}
	project := t.TempDir()
	if err := os.WriteFile(filepath.Join(project, "promote.yml"), []byte("stages: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(project, "services", "app")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if got, err := Find(func(string) string { return "" }, sub); err != nil || got != project {
		t.Fatalf("got %q, %v; want %q", got, err, project)
	}
}

func TestFindCheckoutSkipsOtherProjects(t *testing.T) {
	root := t.TempDir()
	repo, project := filepath.Join(root, "kxf"), filepath.Join(root, "other")
	_ = os.MkdirAll(filepath.Join(repo, "cli", "cmd", "kxf"), 0o755)
	_ = os.WriteFile(filepath.Join(repo, "cli", "cmd", "kxf", "main.go"), nil, 0o644)
	_ = os.MkdirAll(project, 0o755)
	_ = os.WriteFile(filepath.Join(project, "kaxf.yml"), nil, 0o644)
	env := map[string]string{}
	getenv := func(k string) string { return env[k] }
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if _, err := FindCheckout(getenv, project); err == nil {
		t.Fatal("another project accepted as the kxf checkout")
	}
	env["KXF_HOME"] = repo
	if dir, err := FindCheckout(getenv, project); err != nil || dir != repo {
		t.Fatalf("%q %v", dir, err)
	}
	delete(env, "KXF_HOME")
	if dir, err := FindCheckout(getenv, filepath.Join(repo, "cli")); err != nil || dir != repo {
		t.Fatalf("%q %v", dir, err)
	}
}
