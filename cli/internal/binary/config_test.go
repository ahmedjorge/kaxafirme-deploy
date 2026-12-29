package binary

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestSelectionAndPlatformParsing(t *testing.T) {
	o, e := parse([]string{"build", "one", "two", "-p", "windows-amd64,linux-arm64", "--platform=mac-arm64", "--jobs", "2"})
	if e != nil {
		t.Fatal(e)
	}
	c := Config{}
	c.Bin.Targets = map[string]Target{"one": {}, "two": {}}
	jobs, e := matrix(c, o.names, o.platforms, false)
	if e != nil || len(jobs) != 6 {
		t.Fatalf("matrix: %v %v", jobs, e)
	}
	if jobs[2].Platform.OS != "darwin" {
		t.Fatal(jobs)
	}
	if _, e = targets(c, []string{"missing"}); e == nil {
		t.Fatal("accepted unknown target")
	}
	names, e := targets(c, []string{"*", "one"})
	if e != nil || !slices.Equal(names, []string{"one", "two"}) {
		t.Fatal(names, e)
	}
	jobs, e = matrix(c, []string{"one"}, nil, true)
	if e != nil || jobs[0].Platform.OS != runtime.GOOS || jobs[0].Platform.Arch != runtime.GOARCH {
		t.Fatal(jobs, e)
	}
	for _, s := range []string{"linux/../../tmp", "android", "windows-386", "linux-amd64-extra"} {
		if _, e = platform(s); e == nil {
			t.Fatalf("accepted %s", s)
		}
	}
	for _, a := range [][]string{{"build", "--jobs", "0"}, {"install", "-p", "linux"}, {"build", "--platform"}} {
		if _, e = parse(a); e == nil {
			t.Fatal(a)
		}
	}
}
func TestManifestAliasesAndVersionSafety(t *testing.T) {
	for _, name := range []string{"kaxf.yml", "kaxf.yaml", "kxf.yml", "kxf.yaml"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			put(t, dir, name, "project: demo\nbin:\n  targets:\n    app: {dir: ., main: .}\n")
			c, e := load(dir)
			if e != nil || c.Project != "demo" {
				t.Fatal(c, e)
			}
			put(t, dir, "VERSION", "../../escape")
			if _, e = version(dir); e == nil {
				t.Fatal("accepted traversal")
			}
			put(t, dir, "kxf.yaml", "project: duplicate")
			if name != "kxf.yaml" {
				if _, e = load(dir); e == nil {
					t.Fatal("accepted ambiguous manifests")
				}
			}
		})
	}
	c := Config{Project: "locked"}
	unlock, e := lock(c, false)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = lock(c, false); e == nil {
		t.Fatal("concurrent lock succeeded")
	}
	unlock()
	if _, e = os.Stat(filepath.Join(releases(c), ".kxf-lock")); !os.IsNotExist(e) {
		t.Fatal(e)
	}
	// A lock left by a process that no longer runs (killed, Ctrl+C) is taken over.
	stale := filepath.Join(releases(c), ".kxf-lock")
	if e = os.MkdirAll(stale, 0o700); e != nil {
		t.Fatal(e)
	}
	_ = os.WriteFile(filepath.Join(stale, "pid"), []byte("999999999"), 0o600)
	unlock, e = lock(c, false)
	if e != nil {
		t.Fatal("stale lock not taken over:", e)
	}
	unlock()
	_ = os.MkdirAll(stale, 0o700)
	_ = os.WriteFile(filepath.Join(stale, "pid"), []byte("999999999"), 0o600)
	var out strings.Builder
	if e = unlockCommand(c, &out); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(stale); !os.IsNotExist(e) {
		t.Fatal("unlock left the lock")
	}
}

func TestRefusesSymlinkedOutput(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks require extra permissions")
	}
	c, outside := Config{Project: "linked"}, t.TempDir()
	if e := os.Symlink(outside, releases(c)); e != nil {
		t.Fatal(e)
	}
	if _, e := lock(c, false); e == nil {
		t.Fatal("wrote through a symlinked releases folder")
	}
	entries, e := os.ReadDir(outside)
	if e != nil || len(entries) != 0 {
		t.Fatal(entries, e)
	}
}
