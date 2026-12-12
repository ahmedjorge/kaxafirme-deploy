package promote

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestIncrementVersionFollowsTheBashRules(t *testing.T) {
	cases := []struct {
		in    string
		flags VersionFlags
		want  string
	}{
		{"v1.2.3", VersionFlags{Patch: true}, "v1.2.4"},
		{"v1.2.3", VersionFlags{Minor: true}, "v1.3.0"},
		{"1.2.3", VersionFlags{Major: true}, "v2.0.0"},
		{"v1.2.3", ParseVersionFlags([]string{"--bump"}), "v2.1.0"},
		{"v1.2.3", ParseVersionFlags([]string{"--full"}), "v2.1.1"},
		{"v1.2", VersionFlags{Patch: true}, "v1.2.1"},
	}
	for _, c := range cases {
		if got := IncrementVersion(c.in, c.flags); got != c.want {
			t.Errorf("%s %+v = %s, want %s", c.in, c.flags, got, c.want)
		}
	}
}

func TestResolveVersions(t *testing.T) {
	dir := t.TempDir()
	if v := CurrentVersion(dir); v != "v1.0.0" {
		t.Fatalf("default version %q", v)
	}
	_ = SetVersion(dir, "v2.0.0")
	if f, to, _ := ResolveVersions(dir, "", "", ""); f != "v2.0.0" || to != "v2.0.0" {
		t.Fatalf("%s %s", f, to)
	}
	if f, to, _ := ResolveVersions(dir, "a", "b", "v9"); f != "v9" || to != "v9" {
		t.Fatalf("%s %s", f, to)
	}
	if _, _, err := ResolveVersions(dir, "", "b", ""); err == nil || !strings.Contains(err.Error(), "--from-version is missing") {
		t.Fatalf("err %v", err)
	}
}

func TestStagesKeepTheRestOfPromoteYml(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	src := "# header\nstages:\n  - main\n  - test\n  - prod\n\ncurrent_stage: main\nproject: demo\n"
	if err := os.WriteFile(filepath.Join(dir, "promote.yml"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	env := func(string) string { return "" }
	var out bytes.Buffer
	if code := runStages([]string{"create", "dev", "--after", "main"}, env, &out, &out); code != 0 {
		t.Fatalf("create: %d %s", code, out.String())
	}
	c, _ := loadConfig(dir)
	if got := c.Stages(); !reflect.DeepEqual(got, []string{"main", "dev", "test", "prod"}) {
		t.Fatalf("stages %v", got)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "promote.yml"))
	if !strings.Contains(string(data), "project: demo") || !strings.Contains(string(data), "# header") {
		t.Fatalf("other content lost:\n%s", data)
	}
	out.Reset()
	if code := runStages([]string{"remove", "main"}, env, &out, &out); code != 1 || !strings.Contains(out.String(), "Cannot remove 'main'") {
		t.Fatalf("remove main: %d %s", code, out.String())
	}
	if code := runStages([]string{"create", "dev"}, env, &out, &out); code != 1 {
		t.Fatalf("duplicate must fail: %d", code)
	}
	out.Reset()
	runStages([]string{"list"}, env, &out, &out)
	if !strings.Contains(out.String(), "[0] main ← current") {
		t.Fatalf("list:\n%s", out.String())
	}
	if PreviousStage(c.Stages(), "dev") != "main" || NextStage(c.Stages(), "prod") != "" {
		t.Fatal("previous/next stage")
	}
}
