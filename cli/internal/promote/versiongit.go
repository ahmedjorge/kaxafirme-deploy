package promote

import (
	"strconv"
	"strings"
)

// versionGit keeps the VERSION file in step with the Git remote (promote-version-git.sh): `publish next`
// commits VERSION alone and pushes it to the upstream of the current branch.
type versionGit struct {
	mode           string // "", "skip" (not a Git repository) or "push"
	remote, branch string
}

func (c *Ctx) git(args ...string) (string, bool) {
	cmd := c.Cmd("git", args...)
	cmd.Dir = c.Dir
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err == nil
}

func (c *Ctx) gitOK(args ...string) bool {
	cmd := c.Cmd("git", args...)
	cmd.Dir = c.Dir
	cmd.Stderr = c.Err // git reports a rejected push or a failed commit itself, as the Bash did
	return cmd.Run() == nil
}

// VersionGitPreflight checks, before VERSION is touched, that the bump can be pushed afterwards.
func (c *Ctx) VersionGitPreflight() (*versionGit, bool) {
	v := &versionGit{}
	if _, ok := c.git("rev-parse", "--is-inside-work-tree"); !ok {
		c.Warn("Not a Git repository: VERSION will not be committed")
		v.mode = "skip"
		return v, true
	}
	branch, ok := c.git("symbolic-ref", "--quiet", "--short", "HEAD")
	if !ok {
		c.Error("Git HEAD is detached: VERSION cannot be committed and pushed")
		c.Info("Check out a branch, or pass --no-git to publish without recording VERSION in Git")
		return v, false
	}
	remote, _ := c.git("config", "--get", "branch."+branch+".remote")
	mergeRef, _ := c.git("config", "--get", "branch."+branch+".merge")
	if remote == "" || remote == "." || mergeRef == "" {
		c.Error("Branch '%s' has no upstream: VERSION cannot be pushed", branch)
		c.Info("Set one with: git push -u <remote> %s (or pass --no-git)", branch)
		return v, false
	}
	if out, _ := c.git("ls-files", "--unmerged"); out != "" {
		c.Error("The repository has unresolved merge conflicts")
		return v, false
	}
	short := strings.TrimPrefix(mergeRef, "refs/heads/")
	c.Info("Checking %s/%s before changing VERSION...", remote, short)
	if !c.gitOK("fetch", "--quiet", remote, mergeRef) {
		c.Error("Could not fetch '%s': VERSION cannot be pushed", remote)
		return v, false
	}
	behindStr, ok := c.git("rev-list", "--count", "HEAD..FETCH_HEAD")
	behind, err := strconv.Atoi(behindStr)
	if !ok || err != nil || behind > 0 {
		shown := "unknown"
		if err == nil {
			shown = behindStr
		}
		c.Error("Conflict: %s/%s has %s commit(s) that are not in '%s'", remote, short, shown, branch)
		c.Info("Update the branch first (git pull), then run the command again")
		return v, false
	}
	v.mode, v.remote, v.branch = "push", remote, short
	return v, true
}

// CommitPush commits VERSION alone and pushes it. On failure the commit is undone and false is returned;
// the caller restores the previous content of the VERSION file.
func (c *Ctx) VersionGitCommitPush(v *versionGit, newVersion string) bool {
	if v == nil || v.mode != "push" {
		return true
	}
	previous, _ := c.git("rev-parse", "HEAD")
	if !c.gitOK("add", "--", "VERSION") {
		c.Error("Could not stage VERSION")
		return false
	}
	if c.gitOK("diff", "--cached", "--quiet", "HEAD", "--", "VERSION") {
		c.Info("VERSION already matches the last commit: nothing to commit")
	} else if !c.gitOK("commit", "--quiet", "--only", "-m", "chore(release): bump version to "+newVersion, "--", "VERSION") {
		c.Error("Could not commit VERSION")
		c.gitOK("reset", "--quiet", previous, "--", "VERSION")
		return false
	} else {
		c.Success("VERSION committed: %s", newVersion)
	}
	c.Info("Pushing VERSION to %s/%s...", v.remote, v.branch)
	if c.gitOK("push", "--quiet", v.remote, "HEAD:refs/heads/"+v.branch) {
		c.Success("VERSION pushed to %s/%s", v.remote, v.branch)
		return true
	}
	c.Error("Conflict: the push of VERSION was rejected by %s/%s", v.remote, v.branch)
	if now, _ := c.git("rev-parse", "HEAD"); now != previous {
		c.gitOK("reset", "--quiet", "--soft", previous)
	}
	c.gitOK("reset", "--quiet", previous, "--", "VERSION")
	return false
}
