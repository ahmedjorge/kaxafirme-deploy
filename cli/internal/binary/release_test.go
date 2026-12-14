package binary

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestReleaseRepositoryDefaultAndOverride(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX fake gh")
	}
	dir := t.TempDir()
	tools := t.TempDir()
	log := filepath.Join(tools, "gh.log")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" >> \"$KXF_TEST_GH_LOG\"\n"
	if e := os.WriteFile(filepath.Join(tools, "gh"), []byte(script), 0755); e != nil {
		t.Fatal(e)
	}
	t.Setenv("PATH", tools+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("KXF_TEST_GH_LOG", log)
	put(t, dir, "VERSION", "1\n")
	put(t, dir, "go.mod", "module demo\n\ngo 1.22\n")
	put(t, dir, "main.go", "package main\nfunc main(){}\n")
	env, count := signingServer(t)
	for _, repo := range []string{"", "project", "owner/distribution"} {
		manifest := "project: demo\nbin:\n  product: product\n  platforms: [linux-amd64]\n  release:\n    repository: " + repo + "\n  targets:\n    app: {main: .}\n"
		put(t, dir, "kaxf.yml", manifest)
		_ = os.Remove(log)
		if e := execute(dir, options{action: "release", jobs: 1}, env, strings.NewReader(""), io.Discard, io.Discard); e != nil {
			t.Fatal(e)
		}
		b, e := os.ReadFile(log)
		if e != nil {
			t.Fatal(e)
		}
		text := string(b)
		if repo == "owner/distribution" {
			if strings.Count(text, "--repo\nowner/distribution") != 2 {
				t.Fatal(text)
			}
		} else if strings.Contains(text, "--repo") {
			t.Fatal("default repository overridden", text)
		}
		if !strings.Contains(text, "demo-app-1-linux-amd64.sig") {
			t.Fatal("signature missing in release", text)
		}
		if !strings.Contains(text, "kxf-update.json\n") || !strings.Contains(text, "kxf-update.json.sig") {
			t.Fatal("update manifest missing in release", text)
		}
	}
	// One build signature plus one kxf-update.json signature per release.
	if count.Load() != 4 {
		t.Fatalf("release rebuilt %d times", count.Load())
	}
	if e := execute(dir, options{action: "publish", jobs: 1}, env, strings.NewReader(""), io.Discard, io.Discard); e != nil {
		t.Fatal(e)
	}
	if count.Load() != 6 {
		t.Fatal("publish did not force a new build")
	}
}
