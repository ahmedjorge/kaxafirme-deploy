package binary

import "testing"

func TestReleaseTagTemplates(t *testing.T) {
	var c Config
	c.Project = "flowcore"
	if releaseTag(c, "flowcore-agentic", "v8.1.0") != "v8.1.0" || channelTag(c, "x") != "" || perTarget(c) || validateTag(c) != nil {
		t.Fatal("the default template must keep v<VERSION> on the latest release")
	}
	c.Bin.Release.Tag = "{target}-v{version}"
	if got := releaseTag(c, "flowcore-agentic", "v8.1.0"); got != "flowcore-agentic-v8.1.0" || !perTarget(c) {
		t.Fatalf("shared template: %s", got)
	}
	if got := channelTag(c, "flowcore-agentic"); got != "flowcore-agentic-latest" {
		t.Fatalf("channel: %s", got)
	}
	c.Bin.Release.Tag = "{project}-{version}"
	if got := channelTag(c, "app"); got != "flowcore-latest" || perTarget(c) {
		t.Fatalf("project channel: %s", got)
	}
	for _, bad := range []string{"{target}", "{target}-{branch}-{version}", "rel/{version}", "{version} x"} {
		c.Bin.Release.Tag = bad
		if validateTag(c) == nil {
			t.Errorf("%q must be refused", bad)
		}
	}
}
