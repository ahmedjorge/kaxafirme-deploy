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
