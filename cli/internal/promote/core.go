package promote

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

// Stages reads the hierarchy from promote.yml, creating the default file when missing (ensure_stages_file).
func (c *Ctx) Stages() []string {
	if !c.Exists(stagesFile) {
		_ = os.WriteFile(c.Path(stagesFile), []byte(defaultStages), 0o644)
		c.Success("Created default stages file with: main, dev, test, prod")
	}
	cfg, err := loadConfig(c.Dir)
	if err != nil {
		return nil
	}
	return cfg.Stages()
}

// ValidateStage exits when the stage is not in the hierarchy.
func (c *Ctx) ValidateStage(stage string) {
	if !slices.Contains(c.Stages(), stage) {
		c.Error("Stage '%s' not found in hierarchy", stage)
		c.Info("Use 'bin/promote stages list' to see available stages")
		c.Exit(1)
	}
}

func (c *Ctx) PreviousStage(stage string) string { return PreviousStage(c.Stages(), stage) }
func (c *Ctx) NextStage(stage string) string     { return NextStage(c.Stages(), stage) }

// AllPublished reports whether every build service of a compose config has its image in the registry.
func (c *Ctx) allPublished(cfg *ComposeConfig) (services int, all bool) {
	names := cfg.BuildServices()
	for _, s := range names {
		if img := cfg.ServiceImage(s); img != "null" && img != "" {
			if !c.ImageExistsRemote(img) {
				return len(names), false
			}
		}
	}
	return len(names), true
}

// FindLastPublishedStage walks back from target looking for a stage whose images are all published.
func (c *Ctx) FindLastPublishedStage(target string) string {
	stages := c.Stages()
	idx := slices.Index(stages, target)
	if idx < 0 {
		return ""
	}
	for i := idx; i >= 0; i-- {
		cfg := c.ComposeJSON(c.VersionOr("v1.0.0"), stages[i])
		if cfg == nil {
			continue
		}
		n, all := c.allPublished(cfg)
		if n == 0 {
			continue
		}
		if all {
			return stages[i]
		}
	}
	return ""
}

// BuildPromotionChain lists the stages from `from` up to (excluding) `to`.
func (c *Ctx) BuildPromotionChain(from, to string) []string {
	stages := c.Stages()
	start, end := slices.Index(stages, from), slices.Index(stages, to)
	// the Bash loop keeps the last match, like slices.LastIndex for duplicates
	if start < 0 || end < 0 {
		c.Error("Invalid stage in promotion chain")
		c.Exit(1)
	}
	if start >= end {
		c.Error("Cannot promote: %s is after or equal to %s in hierarchy", from, to)
		c.Exit(1)
	}
	return slices.Clone(stages[start:end])
}

// VersionPublished reports whether all services of a version have their image in the registry for a stage.
func (c *Ctx) VersionPublished(version, stage string) bool {
	cfg := c.ComposeJSON(version, stage)
	if cfg == nil {
		return false
	}
	n, all := c.allPublished(cfg)
	return n > 0 && all
}

// ResolveVersionFlags mirrors resolve_version_flags, exiting on the invalid combinations.
func (c *Ctx) ResolveVersionFlags(from, to, version string) (string, string) {
	f, t, err := ResolveVersions(c.Dir, from, to, version)
	if err != nil {
		msg := strings.SplitN(err.Error(), "\n", 2)
		c.Error("%s", msg[0])
		if len(msg) > 1 {
			c.Info("%s", msg[1])
		}
		c.Exit(1)
	}
	return f, t
}

// ---- normalize naming (promote-normalize.sh)

// NormalizedImageName builds <user>/private:<project>-<service>-<stage>-<version>.
func (c *Ctx) NormalizedImageName(project, service, stage, version string) string {
	if stage == "" {
		stage = "main"
	}
	if version == "" {
		version = c.VersionOr("v1.0.0")
	}
	user := c.lookup("DOCKERHUB")
	if user == "" && c.Exists("DOCKERHUB") {
		b, _ := c.ReadFile("DOCKERHUB")
		user = strings.TrimRight(b, "\r\n")
	}
	if user == "" {
		if cfg := c.ComposeJSON(version, stage); cfg != nil {
			if img := cfg.ServiceImage(service); img != "null" && img != "" {
				user = strings.SplitN(strings.SplitN(img, "/", 2)[0], ".", 2)[0]
				if user == img {
					user = ""
				}
			}
		}
	}
	if user == "" {
		user = "brainsoftstp"
		c.Warn("DOCKERHUB not configured, using default: %s", user)
		c.Info("Set DOCKERHUB or create the DOCKERHUB file to override")
	}
	if !strings.HasPrefix(version, "v") {
		version = "v" + version
	}
	return fmt.Sprintf("%s/private:%s-%s-%s-%s", user, project, service, stage, version)
}
