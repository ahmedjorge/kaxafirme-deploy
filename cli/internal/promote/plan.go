package promote

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// planEntry is one line of the plan file: SERVICE|STATUS|ACTION|BUILD_AT|IMG_SRC|IMG_DEST.
type planEntry struct{ Service, Status, Action, BuildAt, Src, Dest string }

func planFile() string            { return filepath.Join(os.TempDir(), "docker_promote_plan.txt") }
func (c *Ctx) reportFile() string { return c.Path("promotion_report.log") }

// GeneratePlan analyses a promotion and writes the plan file (generate_plan).
func (c *Ctx) GeneratePlan(from, to, fromVersion, toVersion, targets string) []planEntry {
	if fromVersion == "" {
		fromVersion = c.VersionOr("v1.0.0")
	}
	if toVersion == "" {
		toVersion = c.VersionOr("v1.0.0")
	}
	c.ValidateStage(from)
	c.ValidateStage(to)
	_ = os.WriteFile(planFile(), nil, 0o644)

	c.Info("Analyzing promotion: %s -> %s", from, to)
	c.Info("From version: %s, To version: %s", fromVersion, toVersion)
	if targets != "" {
		c.Info("Target services: %s", targets)
	}
	src := c.ComposeJSON(fromVersion, from)
	if src == nil {
		c.Error("Could not get compose config for source stage: %s", from)
		c.Exit(1)
	}
	services := src.BuildServices()
	if targets != "" {
		var filtered []string
		for _, t := range strings.Fields(targets) {
			found := false
			for _, s := range services {
				if s == t {
					found = true
				}
			}
			if found {
				filtered = append(filtered, t)
			} else {
				c.Warn("Service '%s' not found or has no build configuration", t)
			}
		}
		services = filtered
	}
	dst := c.ComposeJSON(toVersion, to)
	if dst == nil {
		c.Error("Could not get compose config for target stage: %s", to)
		c.Exit(1)
	}
	var entries []planEntry
	var lines []string
	// One registry lookup per service: they do not depend on each other.
	remote := c.eachService(c.registryJobs(), services, func(sub *Ctx, i int) bool {
		img := src.ServiceImage(services[i])
		return img != "null" && img != "" && sub.ImageExistsRemote(img)
	})
	for i, s := range services {
		e := planEntry{Service: s, Src: src.ServiceImage(s), Dest: dst.ServiceImage(s), BuildAt: "N/A"}
		if remote[i] {
			e.BuildAt = "REMOTE"
		}
		if e.BuildAt != "N/A" {
			e.Status, e.Action = "READY", "PROMOTE"
		} else {
			e.Status, e.Action = "MISSING", "BUILD_REQ"
		}
		entries = append(entries, e)
		lines = append(lines, fmt.Sprintf("%s|%s|%s|%s|%s|%s", e.Service, e.Status, e.Action, e.BuildAt, e.Src, e.Dest))
	}
	if len(lines) > 0 {
		_ = os.WriteFile(planFile(), []byte(strings.Join(lines, "\n")+"\n"), 0o644)
	}
	c.Success("Analysis complete. Plan saved to %s", planFile())
	c.Println("")
	c.DisplayPlan(entries)
	return entries
}

// DisplayPlan prints the plan (display_plan).
func (c *Ctx) DisplayPlan(entries []planEntry) {
	if len(entries) == 0 {
		c.Warn("No services found for promotion")
		return
	}
	c.Header("Promotion Plan")
	for _, e := range entries {
		c.Println("📦 Service: " + e.Service)
		c.Println("   Status: " + e.Status)
		c.Println("   Action: " + e.Action)
		c.Println("   Build At: " + e.BuildAt)
		c.Println("   Origin: " + e.Src)
		c.Println("   Target: " + e.Dest)
		c.Println(rule)
	}
}
