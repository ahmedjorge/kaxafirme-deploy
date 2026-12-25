package promote

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"kaxafirme/kxf/internal/home"
)

const (
	credentialsDir       = ".kaxf"
	legacyCredentialsDir = ".promote" // name used before .kaxf; migrated by MigrateCredentials
	replacedDir          = ".old"     // inside .kaxf: profiles replaced by a newer one during the migration
)

// credentialsPath is where the profiles of root (a project or the user's home) are read. A folder that could
// not be migrated keeps working from its old place.
func credentialsPath(root string) string {
	dir, legacy := filepath.Join(root, credentialsDir), filepath.Join(root, legacyCredentialsDir)
	if !isDir(dir) && isDir(legacy) {
		return legacy
	}
	return dir
}

// MigrateCredentials moves .promote to .kaxf in the user's home and in the project of cwd. It runs before every
// kxf command, so it is silent when there is nothing to move, and writes only to stderr. A failure never stops
// the command: the profiles stay in .promote, where they are still read.
func MigrateCredentials(getenv func(string) string, cwd string, stderr io.Writer) {
	c := NewCtx(cwd, "", getenv, nil, stderr, stderr)
	userHome := filepath.Clean(c.userHome())
	c.migrateHomeCredentials(userHome)

	seen := map[string]bool{userHome: true}
	migrate := func(dir string) {
		if dir = filepath.Clean(dir); !seen[dir] {
			seen[dir] = true
			c.migrateProjectCredentials(dir)
		}
	}
	if project, err := home.Find(getenv, cwd); err == nil {
		migrate(project)
	}
	for dir := filepath.Clean(cwd); dir != userHome && filepath.Dir(dir) != dir; dir = filepath.Dir(dir) {
		migrate(dir)
	}
}

func (c *Ctx) migrateHomeCredentials(root string) {
	if isDir(filepath.Join(root, legacyCredentialsDir)) {
		c.moveCredentials(root)
	}
}

func (c *Ctx) migrateProjectCredentials(root string) {
	if !isDir(filepath.Join(root, legacyCredentialsDir)) {
		return
	}
	tracked := c.inGitWorkTree(root) && c.gitTracks(root, legacyCredentialsDir)
	// The new folder must be ignored before any credential is in it.
	if !c.EnsureProjectCredentialsIgnored(root) {
		c.Warn("Credentials kept in %s", filepath.Join(root, legacyCredentialsDir))
		return
	}
	if c.moveCredentials(root) && tracked {
		c.Warn("%s was tracked by git: commit its removal and change those passwords or tokens, they stay in the git history", legacyCredentialsDir)
	}
}

func (c *Ctx) moveCredentials(root string) bool {
	from, to := filepath.Join(root, legacyCredentialsDir), filepath.Join(root, credentialsDir)
	if err := moveProfiles(from, to); err != nil {
		c.Warn("Could not move all of %s to %s: %v", from, to, err)
		return false
	}
	_ = os.Chmod(to, 0o700)
	c.Success("Moved Docker credentials from %s to %s", from, to)
	return true
}

// moveProfiles renames from to to. When both exist it merges them; of a profile in both, the most recent one
// stays and the other is kept in to/.old, so nothing is lost.
func moveProfiles(from, to string) error {
	err := os.Rename(from, to)
	if err == nil || errors.Is(err, fs.ErrNotExist) { // not there anymore: another kxf moved it
		return nil
	}
	if !isDir(to) {
		return err
	}
	entries, err := os.ReadDir(from)
	if err != nil {
		return err
	}
	for _, e := range entries {
		src, dst := filepath.Join(from, e.Name()), filepath.Join(to, e.Name())
		if _, err := os.Lstat(dst); err == nil {
			loser := src
			if profileTime(src).After(profileTime(dst)) {
				loser = dst
			}
			if err := keepReplaced(loser, to); err != nil {
				return err
			}
			if loser == src {
				continue
			}
		}
		if err := os.Rename(src, dst); err != nil {
			return err
		}
	}
	return os.Remove(from)
}

// profileTime is when the credentials of a profile were written; Docker changes other files of the folder on use.
func profileTime(path string) time.Time {
	st, err := os.Stat(filepath.Join(path, "config.json"))
	if err != nil {
		return time.Time{}
	}
	return st.ModTime()
}

func keepReplaced(path, to string) error {
	dir := filepath.Join(to, replacedDir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	target := filepath.Join(dir, filepath.Base(path))
	for i := 1; ; i++ {
		if _, err := os.Lstat(target); err != nil {
			return os.Rename(path, target)
		}
		target = filepath.Join(dir, fmt.Sprintf("%s-%d", filepath.Base(path), i))
	}
}
