package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSelfHelp(t *testing.T) {
	if code, out, _ := call("self", "--help"); code != 0 || !strings.Contains(out, "kxf self update [<stage>]") {
		t.Fatalf("self help: %d %q", code, out)
	}
	if code, _, _ := call("self", "pull", "main"); code != 2 {
		t.Fatalf("pull accepted a stage: %d", code)
	}
}

func TestSelfUpdate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Docker Compose fixture uses a shell script")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is required for the update fixture")
	}
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_ALLOW_PROTOCOL", "file")
	t.Setenv("GIT_AUTHOR_NAME", "KXF test")
	t.Setenv("GIT_AUTHOR_EMAIL", "test@example.invalid")
	t.Setenv("GIT_COMMITTER_NAME", "KXF test")
	t.Setenv("GIT_COMMITTER_EMAIL", "test@example.invalid")
	dir := t.TempDir()
	source, sub, nested, checkout := filepath.Join(dir, "upstream"), filepath.Join(dir, "service"), filepath.Join(dir, "nested"), filepath.Join(dir, "checkout")
	git := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, output)
		}
		return strings.TrimSpace(string(output))
	}
	write := func(path, contents string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, repo := range []string{source, sub, nested} {
		git(dir, "init", "-b", "main", repo)
		write(filepath.Join(repo, "fixture"), "one\n")
		git(repo, "add", "fixture")
		git(repo, "commit", "-m", "initial")
	}
	git(sub, "submodule", "add", nested, "nested")
	git(sub, "commit", "-m", "add nested submodule")
	git(source, "submodule", "add", sub, "service")
	if err := os.MkdirAll(filepath.Join(source, "cli", "cmd", "kxf"), 0o700); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(source, "cli", "cmd", "kxf", "main.go"), "package main\n")
	write(filepath.Join(source, "kaxf.yml"), "current_stage: dev\n")
	write(filepath.Join(source, ".gitignore"), ".env.*\n")
	git(source, "add", ".")
	git(source, "commit", "-m", "add checkout")
	git(dir, "clone", source, checkout)
	write(filepath.Join(checkout, ".env.test"), "EXAMPLE=value\n")
	write(filepath.Join(checkout, ".env.dev"), "EXAMPLE=value\n")

	write(filepath.Join(nested, "fixture"), "two\n")
	git(nested, "commit", "-am", "update nested")
	wantNested := git(nested, "rev-parse", "HEAD")
	git(filepath.Join(sub, "nested"), "pull", "--ff-only", "origin", "main")
	git(sub, "commit", "-am", "bump nested")
	wantSub := git(sub, "rev-parse", "HEAD")
	git(filepath.Join(source, "service"), "pull", "--ff-only", "origin", "main")
	write(filepath.Join(source, "kaxf.yml"), "current_stage: test\n")
	git(source, "commit", "-am", "update stage and service")
	wantRoot := git(source, "rev-parse", "HEAD")

	docker := filepath.Join(dir, "docker")
	deployed := filepath.Join(dir, "deployed")
	if err := os.WriteFile(docker, []byte("#!/bin/sh\nprintf '%s\\n' \"$PWD\" \"$@\" > \"$KXF_TEST_DEPLOYED\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("KXF_TEST_DEPLOYED", deployed)
	t.Setenv("KXF_HOME", checkout)
	t.Setenv("STAGE", "")
	t.Setenv("KXF_LANG", "en-US")

	runSelf := func(args ...string) (int, string) {
		t.Helper()
		var stdout, stderr bytes.Buffer
		return selfCommand(args, os.Getenv, strings.NewReader(""), &stdout, &stderr), stderr.String()
	}
	if code, errOut := runSelf("update"); code != 0 {
		t.Fatalf("update failed: %s", errOut)
	}
	for path, want := range map[string]string{
		checkout: wantRoot, filepath.Join(checkout, "service"): wantSub,
		filepath.Join(checkout, "service", "nested"): wantNested,
	} {
		if got := git(path, "rev-parse", "HEAD"); got != want {
			t.Fatalf("wrong checkout: got %s, want %s", got, want)
		}
	}
	args, err := os.ReadFile(deployed)
	wantArgs := checkout + "\ncompose\n--env-file\n.env.test\nup\n--build\n-d\n"
	if err != nil || string(args) != wantArgs {
		t.Fatalf("unexpected Compose invocation: %q (%v)", args, err)
	}
	if err := os.Remove(deployed); err != nil {
		t.Fatal(err)
	}

	nestedFile := filepath.Join(checkout, "service", "nested", "fixture")
	write(nestedFile, "local edit\n")
	if code, errOut := runSelf("update"); code == 0 || !strings.Contains(errOut, "local changes") {
		t.Fatalf("dirty submodule update: %d %q", code, errOut)
	}
	if _, err := os.Stat(deployed); !os.IsNotExist(err) {
		t.Fatal("Docker Compose ran with a dirty nested submodule")
	}
	write(nestedFile, "two\n")

	// A new tracked file from upstream must not overwrite the ignored local environment.
	write(filepath.Join(source, ".env.test"), "EXAMPLE=upstream\n")
	git(source, "add", "-f", ".env.test")
	git(source, "commit", "-m", "attempt to track environment fixture")
	if code, errOut := runSelf("pull"); code == 0 || !strings.Contains(errOut, "fast-forward") {
		t.Fatalf("pull over ignored file: %d %q", code, errOut)
	}
	data, err := os.ReadFile(filepath.Join(checkout, ".env.test"))
	if err != nil || string(data) != "EXAMPLE=value\n" {
		t.Fatalf("pull changed the ignored file: %v", err)
	}
	git(source, "rm", ".env.test")
	git(source, "commit", "-m", "remove environment fixture")
	if code, errOut := runSelf("pull"); code != 0 {
		t.Fatalf("pull after upstream correction: %s", errOut)
	}

	write(filepath.Join(checkout, "fixture"), "local\n")
	git(checkout, "commit", "-am", "local change")
	localHead := git(checkout, "rev-parse", "HEAD")
	write(filepath.Join(source, "fixture"), "upstream\n")
	git(source, "commit", "-am", "upstream change")
	if code, errOut := runSelf("update"); code == 0 || !strings.Contains(errOut, "fast-forward") {
		t.Fatalf("divergent update: %d %q", code, errOut)
	}
	if got := git(checkout, "rev-parse", "HEAD"); got != localHead {
		t.Fatalf("failed pull moved HEAD: %s", got)
	}
	if got := git(checkout, "status", "--porcelain"); got != "" {
		t.Fatalf("failed pull left worktree changes: %q", got)
	}
	if _, err := os.Stat(deployed); !os.IsNotExist(err) {
		t.Fatal("Docker Compose ran after pull failed")
	}

	if code, errOut := runSelf("redeploy", "dev"); code != 0 {
		t.Fatalf("redeploy: %s", errOut)
	}
	args, err = os.ReadFile(deployed)
	if err != nil || !strings.Contains(string(args), "\n.env.dev\n") {
		t.Fatalf("redeploy ignored explicit stage: %q (%v)", args, err)
	}
}
