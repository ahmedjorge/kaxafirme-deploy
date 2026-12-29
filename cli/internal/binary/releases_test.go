package binary

import (
	"os"
	"path/filepath"
	"testing"
)

// Tests never build in the developer's ~/kaxf-apps.
func TestMain(m *testing.M) {
	base, err := os.MkdirTemp("", "kxf-releases-")
	if err != nil {
		panic(err)
	}
	_ = os.Setenv("KXF_RELEASES", base)
	code := m.Run()
	_ = os.RemoveAll(base)
	os.Exit(code)
}

func TestReleasesFolderIsOutsideTheProject(t *testing.T) {
	c := Config{Project: "demo"}
	t.Setenv("KXF_RELEASES", "")
	t.Setenv("HOME", t.TempDir())
	want := filepath.Join(os.Getenv("HOME"), "kaxf-apps", "releases", "demo")
	if got := releases(c); got != want {
		t.Fatalf("releases = %s, want %s", got, want)
	}
	if checkout("/a") == checkout("/b") {
		t.Fatal("two checkouts must differ")
	}
}
