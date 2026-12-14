package binary

import (
	"fmt"
	"regexp"
	"strings"
)

// defaultTag is the release tag of a project repository: one release per version for all targets.
const defaultTag = "v{version}"

var tagPlaceholder = regexp.MustCompile(`\{[^}]*\}`)
var safeTag = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

func tagTemplate(c Config) string {
	if t := strings.TrimSpace(c.Bin.Release.Tag); t != "" {
		return t
	}
	return defaultTag
}

// perTarget says whether each target has its own release (the template names {target}), as in a distribution
// repository shared by several artifacts (for example OWNER/releases).
func perTarget(c Config) bool { return strings.Contains(tagTemplate(c), "{target}") }

func renderTag(c Config, target, v string) string {
	return strings.NewReplacer("{project}", c.Project, "{target}", target, "{version}", strings.TrimPrefix(v, "v")).
		Replace(tagTemplate(c))
}

// releaseTag is the tag of version v of target: v<VERSION> by default.
func releaseTag(c Config, target, v string) string { return renderTag(c, target, v) }

// channelTag is the release that always holds the newest kxf-update.json of a target. Empty for the default
// template, whose updates follow the repository's latest release. In a shared repository the latest release
// belongs to whichever artifact published last, so each target has its own channel: the tag with "latest"
// in place of the version (flowcore-agentic-v{version} → flowcore-agentic-latest).
func channelTag(c Config, target string) string {
	if tagTemplate(c) == defaultTag {
		return ""
	}
	tag := renderTag(c, target, "latest")
	return strings.Replace(tag, "-vlatest", "-latest", 1)
}

// validateTag accepts the placeholders {project}, {target} and {version}; {version} is required and a
// template without {target} keeps one release for all targets.
func validateTag(c Config) error {
	t := tagTemplate(c)
	for _, p := range tagPlaceholder.FindAllString(t, -1) {
		if p != "{project}" && p != "{target}" && p != "{version}" {
			return fmt.Errorf(tr("invalid placeholder %s in bin.release.tag; use {project}, {target} and {version}"), p)
		}
	}
	if !strings.Contains(t, "{version}") || !safeTag.MatchString(renderTag(c, "target", "1.0.0")) {
		return fmt.Errorf(tr("invalid bin.release.tag %q; it must contain {version} and only letters, digits, '.', '_' and '-'"), t)
	}
	return nil
}
