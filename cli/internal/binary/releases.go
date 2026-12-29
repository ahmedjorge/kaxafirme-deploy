package binary

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
)

// releases is where the artifacts of a project are built, outside its source tree:
// ~/kaxf-apps/releases/<project> (KXF_RELEASES replaces ~/kaxf-apps/releases). It is empty without a home
// folder: releasesDir, called before anything is written, reports it.
func releases(c Config) string {
	if base := os.Getenv("KXF_RELEASES"); filepath.IsAbs(base) {
		return filepath.Join(base, c.Project)
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, "kaxf-apps", "releases", c.Project)
}

// checkout identifies the source folder that built an artifact. The releases folder is
// shared by every copy of a project (clones, git worktrees): a build of another copy, even
// of the same version, is never taken for this one. Only a digest is recorded, since the
// receipt is published with the release.
func checkout(dir string) string {
	abs, err := filepath.Abs(dir)
	if err != nil {
		abs = dir
	}
	sum := sha256.Sum256([]byte(abs))
	return hex.EncodeToString(sum[:8])
}

// releasesDir creates the releases folder of the project and returns it.
func releasesDir(c Config) (string, error) {
	dir := releases(c)
	if dir == "" {
		return "", errors.New(tr("the home folder is unknown: cannot choose where to build"))
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return "", err
	}
	return dir, outputDir(dir)
}
