package guard

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const dockerConfig = `{"auths":{"https://index.docker.io/v1/":{"auth":"dGVzdDp0ZXN0"}}}`

type repo struct {
	t   *testing.T
	dir string
}

func (r repo) try(args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-c", "protocol.file.allow=always"}, args...)...)
	cmd.Dir = r.dir
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func (r repo) git(args ...string) string {
	r.t.Helper()
	out, err := r.try(args...)
	if err != nil {
		r.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return out
}

func (r repo) commit(file, body string) string {
	r.t.Helper()
	p := filepath.Join(r.dir, file)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		r.t.Fatal(err)
	}
	r.git("add", "-f", file)
	r.git("commit", "-q", "-m", file)
	return r.git("rev-parse", "HEAD")
}

func (r repo) refused(args ...string) {
	r.t.Helper()
	if out, err := r.try(append([]string{"push"}, args...)...); err == nil || !strings.Contains(out, "push refused") {
		r.t.Fatalf("push %v was not refused by the guard: %v\n%s", args, err, out)
	}
}

// setup gives a server and a clone of it with the hook installed, both isolated from the user's git settings.
func setup(t *testing.T) (server, clone repo) {
	t.Helper()
	root := t.TempDir()
	t.Setenv("HOME", root)
	t.Setenv("XDG_CONFIG_HOME", root)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("KXF_LANG", "en-US")
	for _, k := range []string{"GIT_AUTHOR_NAME", "GIT_AUTHOR_EMAIL", "GIT_COMMITTER_NAME", "GIT_COMMITTER_EMAIL"} {
		t.Setenv(k, "test")
	}
	server, clone = repo{t, filepath.Join(root, "server.git")}, repo{t, filepath.Join(root, "clone")}
	here := repo{t, root}
	here.git("init", "-q", "--bare", "-b", "main", server.dir)
	here.git("clone", "-q", server.dir, clone.dir)
	clone.git("checkout", "-q", "-B", "main")
	return server, clone
}

func buildKxf(t *testing.T) string {
	t.Helper()
	bin := t.TempDir()
	if out, err := exec.Command("go", "build", "-o", filepath.Join(bin, "kxf"), "../../cmd/kxf").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	return bin
}

func TestPushGuard(t *testing.T) {
	bin := buildKxf(t) // before HOME changes: it uses the Go cache
	server, clone := setup(t)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	var out bytes.Buffer
	Install(clone.dir, os.Getenv, &out)
	if !strings.Contains(out.String(), "installed") {
		t.Fatal(out.String())
	}

	// Ordinary work, with config.json files that are not Docker credentials.
	base := clone.commit("services/centrifugo/config.json", `{"auths":{},"port":8000}`)
	clone.git("push", "-q", "-u", "origin", "main")
	clone.commit("config.json", "not json")
	clone.git("push", "-q")

	// Credentials deleted in a later commit, on a side branch that was merged, or in a new branch or tag.
	clone.git("checkout", "-q", "-b", "side", base)
	leak := clone.commit("deep/config.json", dockerConfig)
	clone.git("rm", "-q", "deep/config.json")
	clone.git("commit", "-q", "-m", "remove")
	clone.git("checkout", "-q", "main")
	clone.git("merge", "-q", "--no-edit", "side")
	clone.git("tag", "-a", "v1", "-m", "v1", "side")
	clone.refused()
	clone.refused("origin", "side")
	clone.refused("origin", "v1")
	clone.git("reset", "-q", "--hard", "origin/main")
	clone.commit(".kaxf/acme/buildx/current", "state")
	clone.refused()
	clone.git("reset", "-q", "--hard", "origin/main")
	clone.git("push", "-q")
	clone.git("branch", "clean")
	clone.git("push", "-q", "origin", "clean")

	// Already on the server: refusing it would only stop the work.
	clone.git("push", "-q", "--no-verify", "origin", "side")
	clone.git("checkout", "-q", "-b", "after", "side")
	clone.commit("more.txt", "more")
	clone.git("push", "-q", "origin", "after")
	clone.git("push", "-q", "origin", "v1")
	clone.git("push", "-q", "origin", "--delete", "after", "side", "v1")

	// The server dropped it, but this copy still believes origin/side is there.
	clone.git("update-ref", "refs/remotes/origin/side", leak)
	clone.git("checkout", "-q", "-b", "again", leak)
	clone.refused("origin", "again")
	if refs := server.git("for-each-ref", "--format=%(refname:short)"); refs != "clean\nmain" {
		t.Fatalf("unexpected refs on the server: %s", refs)
	}
}

func TestReplacedHistory(t *testing.T) {
	_, clone := setup(t)
	first := clone.commit("a.txt", "a")
	bad := clone.commit("password.txt", "secret")
	last := clone.commit("b.txt", "b")
	sum := sha256.Sum256([]byte(bad))
	key := hex.EncodeToString(sum[:])
	replacedCommits[key] = true
	defer delete(replacedCommits, key)

	t.Chdir(clone.dir)
	zero := strings.Repeat("0", 40)
	push := func(local, remote string) (int, string) {
		var out bytes.Buffer
		in := strings.NewReader("refs/heads/main " + local + " refs/heads/main " + remote + "\n")
		return PrePush([]string{"origin", clone.git("remote", "get-url", "origin")}, os.Getenv, in, &out), out.String()
	}
	if code, out := push(last, zero); code != Blocked || !strings.Contains(out, "old history") {
		t.Fatalf("new branch: %d %s", code, out)
	}
	// The new history on the server is a commit this copy never fetched.
	if code, _ := push(last, strings.Repeat("a", 40)); code != Blocked {
		t.Fatalf("forced push: %d", code)
	}
	if code, out := push(first, zero); code != 0 {
		t.Fatalf("commit before the leak: %d %s", code, out)
	}
	if code, out := push(zero, last); code != 0 {
		t.Fatalf("deleting a branch: %d %s", code, out)
	}
}

func TestInstall(t *testing.T) {
	_, clone := setup(t)
	install := func() string {
		var out bytes.Buffer
		Install(clone.dir, os.Getenv, &out)
		return out.String()
	}
	hook := filepath.Join(clone.dir, ".git", "hooks", "pre-push")
	if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	// The hook that was there still runs, with the same input, and can still refuse.
	if err := os.WriteFile(hook, []byte("#!/bin/sh\ncat > \"$HOME/seen\"\necho \"$1\" >> \"$HOME/seen\"\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if out := install(); !strings.Contains(out, "installed") {
		t.Fatal(out)
	}
	if out := install(); out != "" {
		t.Fatalf("second run must be silent: %s", out)
	}
	fake := filepath.Join(os.Getenv("HOME"), "bin", "kxf") // an older kxf, without this command
	if err := os.MkdirAll(filepath.Dir(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fake, []byte("#!/bin/sh\nexit 2\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", filepath.Dir(fake)+string(os.PathListSeparator)+os.Getenv("PATH"))
	id := clone.commit("a.txt", "a")
	if out, err := clone.try("push", "origin", "main"); err == nil {
		t.Fatalf("the previous hook did not run: %s", out)
	}
	if seen, _ := os.ReadFile(filepath.Join(os.Getenv("HOME"), "seen")); !strings.Contains(string(seen), id) || !strings.HasSuffix(string(seen), "origin\n") {
		t.Fatalf("the previous hook got %q", seen)
	}
	if err := os.Remove(filepath.Join(filepath.Dir(hook), previous)); err != nil {
		t.Fatal(err)
	}
	clone.git("push", "-q", "origin", "main")

	// Hooks kept in the project: installed there, and invisible to git status.
	clone.git("config", "core.hooksPath", ".githooks")
	if out := install(); !strings.Contains(out, "installed") {
		t.Fatal(out)
	}
	if status := clone.git("status", "--porcelain"); status != "" || install() != "" {
		t.Fatalf("status: %s", status)
	}
	// Somebody else's hook there, or a folder shared by every repository, is left alone.
	shared := filepath.Join(clone.dir, ".githooks", "pre-push")
	if err := os.WriteFile(shared, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if out := install(); !strings.Contains(out, "not installed") {
		t.Fatal(out)
	}
	clone.git("config", "core.hooksPath", t.TempDir())
	if out := install(); !strings.Contains(out, "not installed") {
		t.Fatal(out)
	}
}
