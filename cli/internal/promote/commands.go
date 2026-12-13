package promote

import "strings"

// versionOptions are the flags shared by plan, stage and downgrade.
type versionOptions struct {
	from, to, fromVersion, toVersion, version string
	force                                     bool
	services                                  []string
}

// parseStageArgs parses --from/--to/--from-version/--to-version/--version/--dockerhub/--service(/--force).
// allowForce and allowService say which of the two optional switches the command accepts.
func (c *Ctx) parseStageArgs(args []string, allowForce, allowService bool) versionOptions {
	var o versionOptions
	need := func(i int) string {
		if i+1 < len(args) {
			return args[i+1]
		}
		return ""
	}
	for i := 0; i < len(args); {
		switch a := args[i]; {
		case a == "--from":
			o.from, i = need(i), i+2
		case a == "--to":
			o.to, i = need(i), i+2
		case a == "--from-version":
			o.fromVersion, i = need(i), i+2
		case a == "--to-version":
			o.toVersion, i = need(i), i+2
		case a == "--version":
			o.version, i = need(i), i+2
		case a == "--dockerhub":
			if !c.SetDockerHubOverride(need(i)) {
				c.Exit(1)
			}
			i += 2
		case a == "--service" && allowService:
			o.services, i = append(o.services, need(i)), i+2
		case a == "--force" && allowForce:
			o.force, i = true, i+1
		default:
			c.Error("Unknown option: %s", a)
			c.Exit(1)
		}
	}
	return o
}

func (o versionOptions) targetServices() string { return strings.Join(o.services, " ") }

// CmdPlan implements `promote plan`.
func (c *Ctx) CmdPlan(args []string) int {
	if len(args) > 0 && (args[0] == "--help" || args[0] == "-h") {
		c.ShowHelp("plan")
		return 0
	}
	o := c.parseStageArgs(args, false, true)
	from, to := o.from, o.to
	fromV, toV := c.ResolveVersionFlags(o.fromVersion, o.toVersion, o.version)
	switch {
	case from == "" && to == "":
		from = c.StageOr("main")
		if to = c.NextStage(from); to == "" {
			c.Error("Cannot auto-detect target stage. '%s' is the last stage in hierarchy.", from)
			c.Info("Use --to to specify target stage explicitly.")
			c.Exit(1)
		}
	case from == "":
		if from = c.PreviousStage(to); from == "" {
			c.Error("Cannot auto-detect source stage. '%s' is the first stage in hierarchy.", to)
			c.Info("Use --from to specify source stage explicitly.")
			c.Exit(1)
		}
	case to == "":
		if to = c.NextStage(from); to == "" {
			c.Error("Cannot auto-detect target stage. '%s' is the last stage in hierarchy.", from)
			c.Info("Use --to to specify target stage explicitly.")
			c.Exit(1)
		}
	}
	c.Info("Promotion: %s -> %s", from, to)
	if fromV != "" {
		c.Info("From version: %s", fromV)
	}
	if toV != "" {
		c.Info("To version: %s", toV)
	}
	if t := o.targetServices(); t != "" {
		c.Info("Services: %s", t)
	}
	if fromV != "" && fromV != toV && !c.VersionPublished(fromV, from) {
		c.Error("Version %s has not been published to stage %s", fromV, from)
		c.Info("Please publish this version first before promoting from it")
		c.Exit(1)
	}
	c.GeneratePlan(from, to, fromV, toV, o.targetServices())
	return 0
}

// CmdStage implements `promote stage|promote`.
func (c *Ctx) CmdStage(args []string) int {
	if len(args) > 0 && (args[0] == "--help" || args[0] == "-h") {
		c.ShowHelp("stage")
		return 0
	}
	o := c.parseStageArgs(args, true, true)
	c.EnsureDockerContext()
	fromV, toV := c.ResolveVersionFlags(o.fromVersion, o.toVersion, o.version)
	from, to := o.from, o.to
	if from == "" && to == "" {
		from = c.StageOr("main")
		if to = c.NextStage(from); to == "" {
			c.Error("Cannot auto-detect target stage. '%s' is the last stage in hierarchy.", from)
			c.Exit(1)
		}
	}
	c.Info("Promotion chain to: %s", to)
	if from != "" {
		c.Info("Starting from: %s (user specified)", from)
	}
	show := func(v string) string {
		if v == "" {
			return "(current) " + c.VersionOr("v1.0.0")
		}
		return v
	}
	c.Info("From version: %s", show(fromV))
	c.Info("To version: %s", show(toV))
	if t := o.targetServices(); t != "" {
		c.Info("Services: %s (user specified)", t)
	}
	if fromV != "" && fromV != toV && from != "" && !c.VersionPublished(fromV, from) {
		c.Error("Version %s has not been published to stage %s", fromV, from)
		c.Info("Please publish this version first before promoting from it")
		c.Exit(1)
	}
	var last string
	if from != "" {
		last = from
	} else if last = c.FindLastPublishedStage(to); last == "" {
		c.Info("No published images found. Starting from main...")
		last = "main"
		c.Info("Publishing main images...")
		c.CmdRepublish(nil)
	} else {
		c.Info("Last published stage: %s", last)
	}
	if failures := c.ExecutePromotionChain(last, to, fromV, toV, o.targetServices()); failures != 0 {
		return failures
	}
	return 0
}

// CmdDowngrade implements `promote downgrade`.
func (c *Ctx) CmdDowngrade(args []string) int {
	o := c.parseStageArgs(args, false, false)
	c.EnsureDockerContext()
	fromV, toV := c.ResolveVersionFlags(o.fromVersion, o.toVersion, o.version)
	from, to := o.from, o.to
	switch {
	case from == "" && to == "":
		from = c.StageOr("main")
		if to = c.PreviousStage(from); to == "" {
			c.Error("Cannot auto-detect target stage. '%s' is the first stage in hierarchy.", from)
			c.Exit(1)
		}
	case from == "":
		if from = c.NextStage(to); from == "" {
			c.Error("Cannot auto-detect source stage. '%s' is the last stage in hierarchy.", to)
			c.Exit(1)
		}
	case to == "":
		if to = c.PreviousStage(from); to == "" {
			c.Error("Cannot auto-detect target stage. '%s' is the first stage in hierarchy.", from)
			c.Exit(1)
		}
	}
	if fromV != "" && fromV != toV && from != "" && !c.VersionPublished(fromV, from) {
		c.Error("Version %s has not been published to stage %s", fromV, from)
		c.Info("Please publish this version first before downgrading from it")
		c.Exit(1)
	}
	c.ExecuteDowngrade(from, to, fromV, toV)
	return 0
}

// CmdNormalize implements `promote normalize <service> [stage] [version]`.
func (c *Ctx) CmdNormalize(args []string) int {
	if len(args) > 0 && (args[0] == "--help" || args[0] == "-h") {
		c.ShowHelp("normalize")
		return 0
	}
	arg := func(i int, def string) string {
		if i < len(args) && args[i] != "" {
			return args[i]
		}
		return def
	}
	service := arg(0, "")
	stage := arg(1, c.StageOr("main"))
	version := arg(2, c.VersionOr("v1.0.0"))
	if service == "" {
		c.Error("Service name required")
		c.Info("Usage: bin/promote normalize <service-name> [stage] [version]")
		c.Exit(1)
	}
	name := c.NormalizedImageName(c.Project(), service, stage, version)
	c.Info("Normalized image name for '%s':", service)
	c.Println(name)
	return 0
}
