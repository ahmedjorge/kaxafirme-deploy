package promote

import (
	"bytes"
	"io"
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
		// no flag: the last segment is bumped, so a 3-segment version behaves as a patch bump
		{"v1.2.3", VersionFlags{}, "v1.2.4"},
		{"v1.2", VersionFlags{}, "v1.2.1"},
	}
	for _, c := range cases {
		if got := IncrementVersion(c.in, c.flags); got != c.want {
			t.Errorf("%s %+v = %s, want %s", c.in, c.flags, got, c.want)
		}
	}
}

// Projects that version with 4 segments (major.minor.patch.build) keep 4 segments after a bump.
func TestIncrementVersionKeepsFourSegments(t *testing.T) {
	cases := []struct {
		in    string
		flags VersionFlags
		want  string
	}{
		{"v8.38.13.1", VersionFlags{}, "v8.38.13.2"},
		{"v8.38.13.1", VersionFlags{Patch: true}, "v8.38.14.0"},
		{"v8.38.13.1", VersionFlags{Minor: true}, "v8.39.0.0"},
		{"v8.38.13.1", VersionFlags{Major: true}, "v9.0.0.0"},
		{"v8.38.13.1", ParseVersionFlags([]string{"--bump"}), "v9.1.0.0"},
		{"v8.38.13.1", ParseVersionFlags([]string{"--full"}), "v9.1.1.0"},
		{"v1.2.3.4.5", VersionFlags{}, "v1.2.3.5"},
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

func stagesCtx(t *testing.T, dir string, out *bytes.Buffer) *Ctx {
	t.Helper()
	c := NewCtx(dir, filepath.Join(dir, "bin"), func(string) string { return "" }, nil, out, out)
	c.Setenv("STAGE", "main")
	return c
}

func TestStagesKeepTheRestOfPromoteYml(t *testing.T) {
	dir := t.TempDir()
	src := "# header\nstages:\n  - main\n  - test\n  - prod\n\ncurrent_stage: main\nproject: demo\ncompose_files:\n  - docker-compose.yml\n"
	if err := os.WriteFile(filepath.Join(dir, "promote.yml"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	c := stagesCtx(t, dir, &out)
	if code := Guard(func() int { return c.CmdStages([]string{"create", "dev", "--after", "main"}) }); code != 0 {
		t.Fatalf("create: %d %s", code, out.String())
	}
	cfg, _ := loadConfig(dir)
	if got := cfg.Stages(); !reflect.DeepEqual(got, []string{"main", "dev", "test", "prod"}) {
		t.Fatalf("stages %v", got)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "promote.yml"))
	if !strings.Contains(string(data), "project: demo") || !strings.Contains(string(data), "# header") || !strings.Contains(string(data), "docker-compose.yml") {
		t.Fatalf("other content lost:\n%s", data)
	}
	out.Reset()
	if code := Guard(func() int { return c.CmdStages([]string{"remove", "main"}) }); code != 1 || !strings.Contains(out.String(), "Cannot remove 'main'") {
		t.Fatalf("remove main: %d %s", code, out.String())
	}
	if code := Guard(func() int { return c.CmdStages([]string{"create", "dev"}) }); code != 1 {
		t.Fatalf("duplicate must fail: %d", code)
	}
	out.Reset()
	c.CmdStages([]string{"list"})
	if !strings.Contains(out.String(), "[0] main ← current") || strings.Contains(out.String(), "docker-compose") {
		t.Fatalf("list:\n%s", out.String())
	}
	if PreviousStage(cfg.Stages(), "dev") != "main" || NextStage(cfg.Stages(), "prod") != "" {
		t.Fatal("previous/next stage")
	}
}

// A kaxf.yml without a stages key keeps the default hierarchy and is not rewritten.
func TestManifestWithoutStagesUsesDefaults(t *testing.T) {
	dir := t.TempDir()
	src := "project: demo\nbin:\n  product: demo\n"
	if err := os.WriteFile(filepath.Join(dir, "kaxf.yml"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	c := stagesCtx(t, dir, &out)
	if got := c.Stages(); !reflect.DeepEqual(got, []string{"main", "dev", "test", "prod"}) {
		t.Fatalf("stages %v", got)
	}
	if code := Guard(func() int { c.ValidateStage("prod"); return 0 }); code != 0 {
		t.Fatalf("prod must be valid: %d %s", code, out.String())
	}
	if data, _ := os.ReadFile(filepath.Join(dir, "kaxf.yml")); string(data) != src {
		t.Fatalf("manifest rewritten:\n%s", data)
	}
}

// The build policy forces BUILD_WITH_TEST=false over the caller's environment and the .env files.
func TestBuildPolicyOverridesCallerAndEnvFiles(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"promote.yml": "project: fixture\ncurrent_stage: main\n",
		".env.main":   "BUILD_WITH_TEST=true\nPROFILE=default\n",
		"VERSION":     "v1.0.0\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	getenv := func(k string) string {
		if k == "BUILD_WITH_TEST" {
			return "true"
		}
		return ""
	}
	var out bytes.Buffer
	c := NewCtx(dir, filepath.Join(dir, "bin"), getenv, nil, &out, &out)
	c.LoadEnv("")
	c.Setenv("BUILD_WITH_TEST", "false")
	if got := c.Getenv("BUILD_WITH_TEST"); got != "false" {
		t.Fatalf("BUILD_WITH_TEST = %q", got)
	}
	for _, kv := range c.Environ() {
		if strings.HasPrefix(kv, "BUILD_WITH_TEST=") && kv != "BUILD_WITH_TEST=false" {
			t.Fatalf("child environment leaks %q", kv)
		}
	}
}

func TestUnifiedManifestPreservesPromotionAndBinaryConfiguration(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "kaxf.yml")
	original := "project: demo\nstages: [main, test]\ncurrent_stage: main\nbin:\n  targets:\n    cli: {dir: cli, main: ./cmd/kxf}\n"
	if err := os.WriteFile(file, []byte(original), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err = CreateStage(logger{out: io.Discard}, cfg, "prod", "", ""); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "cli: {dir: cli, main: ./cmd/kxf}") || !strings.Contains(string(data), "prod") {
		t.Fatal(string(data))
	}
	if _, err = os.Stat(filepath.Join(dir, "promote.yml")); !os.IsNotExist(err) {
		t.Fatal("created legacy manifest")
	}
	c := NewCtx(dir, filepath.Join(dir, "bin"), func(string) string { return "" }, strings.NewReader(""), io.Discard, io.Discard)
	if c.topLevelScalar("project") != "demo" {
		t.Fatal("promotion ignored unified manifest")
	}
}
