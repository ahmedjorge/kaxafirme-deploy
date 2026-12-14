package binary

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// A repository shared by several projects: one release per target and an update channel moved after the upload.
func TestReleaseToASharedRepositoryUsesTargetTagsAndChannels(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX fake gh")
	}
	dir, tools := t.TempDir(), t.TempDir()
	log := filepath.Join(tools, "gh.log")
	// "release view" fails, so every release is created; each call is logged on one line.
	script := "#!/bin/sh\necho \"$*\" >> \"$KXF_TEST_GH_LOG\"\n[ \"$1 $2\" = \"release view\" ] && exit 1\nexit 0\n"
	if e := os.WriteFile(filepath.Join(tools, "gh"), []byte(script), 0755); e != nil {
		t.Fatal(e)
	}
	t.Setenv("PATH", tools+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("KXF_TEST_GH_LOG", log)
	put(t, dir, "VERSION", "v2.0.0\n")
	put(t, dir, "go.mod", "module demo\n\ngo 1.22\n")
	put(t, dir, "main.go", "package main\nfunc main(){}\n")
	put(t, dir, "kaxf.yml", "project: demo\nbin:\n  product: product\n  platforms: [linux-amd64]\n  release:\n"+
		"    repository: owner/releases\n    tag: \"{target}-v{version}\"\n  targets:\n    app: {main: .}\n    tool: {main: .}\n")
	env, _ := signingServer(t)
	if e := execute(dir, options{action: "release", jobs: 1}, env, strings.NewReader(""), io.Discard, io.Discard); e != nil {
		t.Fatal(e)
	}
	b, _ := os.ReadFile(log)
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	index := func(prefix string) int {
		for i, line := range lines {
			if strings.HasPrefix(line, prefix) {
				return i
			}
		}
		t.Fatalf("missing %q in:\n%s", prefix, b)
		return -1
	}
	for _, target := range []string{"app", "tool"} {
		created := lines[index("release create "+target+"-v2.0.0 ")]
		if !strings.Contains(created, "--latest=false") || !strings.Contains(created, "--repo owner/releases") || strings.Contains(created, "--target") {
			t.Fatalf("versioned release: %s", created)
		}
		upload := index("release upload " + target + "-v2.0.0 ")
		if !strings.Contains(lines[upload], "demo-"+target+"-v2.0.0-linux-amd64") {
			t.Fatalf("assets of %s: %s", target, lines[upload])
		}
		channel := index("release upload " + target + "-latest ")
		if channel < upload || !strings.Contains(lines[channel], "kxf-update.json.sig") || strings.Contains(lines[channel], "linux-amd64") {
			t.Fatalf("channel of %s must move last and hold only the manifest: %s", target, lines[channel])
		}
	}
}
