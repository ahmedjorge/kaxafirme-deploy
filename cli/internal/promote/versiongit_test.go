package promote

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitRun(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=a@b", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=a@b")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func versionGitFixture(t *testing.T) (work, remote string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	root := t.TempDir()
	remote, work = filepath.Join(root, "remote.git"), filepath.Join(root, "work")
	gitRun(t, root, "init", "-q", "--bare", remote)
	os.MkdirAll(work, 0o755)
	gitRun(t, work, "init", "-q", "-b", "main")
	os.WriteFile(filepath.Join(work, "VERSION"), []byte("v1.0.0\n"), 0o644)
	gitRun(t, work, "add", "-A")
	gitRun(t, work, "commit", "-qm", "init")
	gitRun(t, work, "remote", "add", "origin", remote)
	gitRun(t, work, "push", "-q", "-u", "origin", "main")
	return work, remote
}

func versionGitCtx(dir string, out *bytes.Buffer) *Ctx {
	env := func(k string) string {
		switch k {
		case "GIT_AUTHOR_NAME", "GIT_COMMITTER_NAME":
			return "t"
		case "GIT_AUTHOR_EMAIL", "GIT_COMMITTER_EMAIL":
			return "a@b"
		}
		return ""
	}
	return NewCtx(dir, filepath.Join(dir, "bin"), env, nil, out, out)
}

func TestVersionGitCommitsOnlyVersionAndPushes(t *testing.T) {
	work, remote := versionGitFixture(t)
	os.WriteFile(filepath.Join(work, "wip.txt"), []byte("wip"), 0o644)
	gitRun(t, work, "add", "wip.txt")
	var out bytes.Buffer
	c := versionGitCtx(work, &out)
	vg, ok := c.VersionGitPreflight()
	if !ok || vg.mode != "push" {
		t.Fatalf("preflight: %v %+v\n%s", ok, vg, out.String())
	}
	os.WriteFile(filepath.Join(work, "VERSION"), []byte("v1.0.1\n"), 0o644)
	if !c.VersionGitCommitPush(vg, "v1.0.1") {
		t.Fatalf("commit/push failed\n%s", out.String())
	}
	if got := gitRun(t, remote, "log", "-1", "--format=%s", "main"); got != "chore(release): bump version to v1.0.1" {
		t.Fatalf("remote head %q", got)
	}
	if files := gitRun(t, work, "show", "--name-only", "--format=", "HEAD"); files != "VERSION" {
		t.Fatalf("commit touched %q", files)
	}
	if st := gitRun(t, work, "status", "--short"); !strings.Contains(st, "A  wip.txt") {
		t.Fatalf("staged work lost: %q", st)
	}
}

func TestVersionGitPreflightStopsWhenBehindOrDetached(t *testing.T) {
	work, remote := versionGitFixture(t)
	other := filepath.Join(t.TempDir(), "other")
	gitRun(t, filepath.Dir(other), "clone", "-q", "-b", "main", remote, other)
	os.WriteFile(filepath.Join(other, "x"), []byte("x"), 0o644)
	gitRun(t, other, "add", "x")
	gitRun(t, other, "commit", "-qm", "other")
	gitRun(t, other, "push", "-q", "origin", "main")
	var out bytes.Buffer
	if _, ok := versionGitCtx(work, &out).VersionGitPreflight(); ok || !strings.Contains(out.String(), "Conflict") {
		t.Fatalf("behind branch must stop: %v\n%s", ok, out.String())
	}
	gitRun(t, work, "pull", "-q")
	gitRun(t, work, "checkout", "-q", "--detach")
	out.Reset()
	if _, ok := versionGitCtx(work, &out).VersionGitPreflight(); ok || !strings.Contains(out.String(), "detached") {
		t.Fatalf("detached HEAD must stop: %v\n%s", ok, out.String())
	}
}
