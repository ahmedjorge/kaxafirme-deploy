//go:build !windows

package binary

import (
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func scriptProject(t *testing.T, targets string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "kaxf.yml"), []byte("project: demo\nbin:\n  targets:\n"+targets), 0644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestScriptTargetRunsTheActionCommands(t *testing.T) {
	dir := scriptProject(t, `    lib:
      scripts:
        build:
          - [sh, -c, 'echo "$KXF_ACTION $KXF_TARGET $KXF_PLATFORMS" > log']
          - [sh, -c, 'echo second >> log']
        install: [[sh, -c, 'echo install > log']]
        reinstall: [[sh, -c, 'echo reinstall > log']]
    app: {}
`)
	run := func(args ...string) error {
		o, err := parse(args)
		if err != nil {
			t.Fatal(err)
		}
		return execute(dir, o, func(string) string { return "" }, strings.NewReader(""), io.Discard, io.Discard)
	}
	log := func() string {
		b, _ := os.ReadFile(filepath.Join(dir, "log"))
		return strings.TrimSpace(string(b))
	}
	if err := run("build", "lib", "-p", "linux/amd64,win"); err != nil || !strings.HasPrefix(log(), "build lib linux-amd64,windows-") || !strings.HasSuffix(log(), "second") {
		t.Fatal(err, log())
	}
	if err := run("install", "lib"); err != nil || log() != "install" {
		t.Fatal(err, log())
	}
	if err := run("install", "lib", "--reinstall"); err != nil || log() != "reinstall" {
		t.Fatal(err, log())
	}
	if err := run("release", "lib"); err == nil || !strings.Contains(err.Error(), "lib") {
		t.Fatal("missing script accepted", err)
	}
	c, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if names, err := targets(c, nil); err != nil || !slices.Equal(names, []string{"app"}) {
		t.Fatal("script targets must be selected by name", names, err)
	}
}

func TestScriptTargetValidation(t *testing.T) {
	for _, targets := range []string{
		"    x:\n      scripts:\n        deploy: [[true]]\n",
		"    x:\n      scripts:\n        build: []\n",
		"    x:\n      command: [a]\n      scripts:\n        build: [[a]]\n",
	} {
		if _, err := load(scriptProject(t, targets)); err == nil {
			t.Error("accepted:", targets)
		}
	}
}

func TestPrepareIsToldThePlatforms(t *testing.T) {
	dir := scriptProject(t, `    one:
      main: .
      prepare: [[sh, -c, 'echo "$KXF_PLATFORMS" >> prepared']]
`)
	for name, body := range map[string]string{"go.mod": "module demo\n\ngo 1.22\n", "main.go": "package main\n\nfunc main() {}\n", "VERSION": "1\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	env, _ := signingServer(t)
	o := options{action: "build", jobs: 2, platforms: []string{"linux-amd64", "linux-arm64"}}
	if err := execute(dir, o, env, strings.NewReader(""), io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "prepared")); strings.TrimSpace(string(b)) != "linux-amd64,linux-arm64" {
		t.Fatalf("prepare got %q", b)
	}
}
