package binary

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"kaxafirme/kxf/internal/binary/native"
)

func TestInstallerDefaults(t *testing.T) {
	cases := map[string][]string{
		"release x":                                   {"native"},
		"release x --no-installer":                    nil,
		"release x --installer-cli":                   {"native", "cli"},
		"publish x --no-installer --installer-web":    {"web"},
		"installer x":                                 {"native"},
		"installer x --installer-web --installer-cli": {"native", "web", "cli"},
		"installer x --kind web":                      {"web"},
	}
	for line, want := range cases {
		o, err := parse(strings.Fields(line))
		if err != nil {
			t.Fatal(line, err)
		}
		if got := o.installerSet(); !slices.Equal(got, want) {
			t.Errorf("%s: %v, want %v", line, got, want)
		}
	}
}

func TestUpdateFlags(t *testing.T) {
	for _, action := range []string{"release", "publish"} {
		for flag, policy := range updateFlags {
			o, err := parse([]string{action, "x", flag, "x"})
			if err != nil || o.policies["x"] != policy {
				t.Errorf("%s %s: %v %v", action, flag, o.policies, err)
			}
		}
	}
	o, err := parse(strings.Fields("publish * --update-immediately app1 srv2 --update-on-restart app3 --update-on-demand srv4 srv7 app0 -p linux"))
	want := map[string]string{"app1": "auto", "srv2": "auto", "app3": "auto-later", "srv4": "user-decide", "srv7": "user-decide", "app0": "user-decide"}
	if err != nil || !maps.Equal(o.policies, want) || !slices.Equal(o.names, []string{"*"}) || !slices.Equal(o.platforms, []string{"linux"}) {
		t.Fatal(o.policies, o.names, err)
	}
	if _, err := parse(strings.Fields("publish * --update-immediately a --update-on-demand a")); err == nil {
		t.Error("two policies for one target accepted")
	}
	if _, err := parse(strings.Fields("publish * --update-immediately a --update-on-demand")); err != nil {
		t.Error("named and default policy refused:", err)
	}
	if _, err := parse([]string{"publish", "x", "--update-immediately", "--update-on-demand"}); err == nil {
		t.Error("two default policies accepted")
	}
	if _, err := parse([]string{"build", "x", "--update-on-restart"}); err == nil {
		t.Error("policy accepted for build")
	}
}

func TestStartFlag(t *testing.T) {
	o, err := parse([]string{"build", "x", "--start", "--", "serve", "--port", "1"})
	if err != nil || !o.start || !slices.Equal(o.startArgs, []string{"serve", "--port", "1"}) || !slices.Equal(o.names, []string{"x"}) {
		t.Fatal(o, err)
	}
	if o, err := parse([]string{"install", "x", "--build", "--reinstall", "--start"}); err != nil || !o.start || !o.build || !o.reinstall {
		t.Error("--start refused for install:", err)
	}
	if _, err := parse([]string{"release", "x", "--start"}); err == nil {
		t.Error("--start accepted for release")
	}
}

func TestHelpTranslated(t *testing.T) {
	t.Setenv("KXF_LANG", "pt-PT")
	if native.Text(help) == help {
		t.Error("help has no Portuguese translation")
	}
}
