package binary

import (
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"kaxafirme/kxf/internal/binary/updaterkit"
	"kaxafirme/kxf/internal/sign"
)

// repository returns OWNER/REPO of the release: bin.release.repository or the project's own.
func repository(dir string, c Config) (string, error) {
	if r := c.Bin.Release.Repository; r != "" && r != "project" {
		return r, nil
	}
	cmd := exec.Command("gh", "repo", "view", "--json", "nameWithOwner", "-q", ".nameWithOwner")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GH_REPO=")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// updateManifest writes <releases>/<VERSION>/kxf-update.json (and its KXF signature): the update
// strategy of each target, taken from kaxf.yml at release time, and the SHA-256 of every
// artifact. The KXF updater service on each computer reads it from the latest release.
func updateManifest(dir string, c Config, v, tag, repo string, jobs []job, policies map[string]string, env func(string) string, out, stderr io.Writer) (string, error) {
	m := updaterkit.Manifest{Schema: "kxf-update/v1", Project: c.Project, Version: v, Tag: tag, Repository: repo, Published: time.Now().UTC(), Targets: map[string]updaterkit.TargetRelease{}}
	for _, j := range jobs {
		t := c.Bin.Targets[j.Name]
		tr, ok := m.Targets[j.Name]
		if !ok {
			p := t.Update.Policy
			// --update-immediately, --update-on-restart or --update-on-demand, for this target
			// or (given without targets) for every target.
			if q, ok := policies[j.Name]; ok {
				p = q
			} else if q, ok := policies[""]; ok {
				p = q
			}
			tr = updaterkit.TargetRelease{Policy: p, Urgency: t.Update.Urgency, Interval: t.Update.Interval, Platforms: map[string]updaterkit.Asset{}}
		}
		name := artifact(c, j.Name, v, j.Platform)
		path := filepath.Join(releases(c), v, name)
		sum, err := digest(path)
		if err != nil {
			return "", err
		}
		info, err := os.Stat(path)
		if err != nil {
			return "", err
		}
		tr.Platforms[j.Platform.String()] = updaterkit.Asset{Name: name, SHA256: sum, Size: info.Size()}
		m.Targets[j.Name] = tr
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return "", err
	}
	path := filepath.Join(releases(c), v, updaterkit.ManifestName)
	if err = os.WriteFile(path, data, 0o644); err != nil {
		return "", err
	}
	// A detached KXF signature (as for Linux artifacts), verified by the updater against the
	// root pinned at installation.
	return path, sign.Artifact(path, c.Bin.Product, "linux", env, out, stderr)
}
