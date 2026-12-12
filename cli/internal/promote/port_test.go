package promote

import (
	"reflect"
	"strings"
	"testing"
)

func TestSameNamesIgnoresShellCollationOrder(t *testing.T) {
	if !sameNames([]string{"b", "A", "c"}, []string{"A", "b", "c"}) {
		t.Fatal("same set in another order must match")
	}
	if sameNames([]string{"a", "b"}, []string{"a", "c"}) {
		t.Fatal("different sets must not match")
	}
}

func TestPathWithinNormalisesSpelling(t *testing.T) {
	cases := []struct {
		changed, host string
		want          bool
	}{
		{"src/a.txt", "./src", true},
		{"./src/a.txt", "src/", true},
		{"src", "./src", true},
		{"srcx/a.txt", "./src", false},
		{"pkg.json", "./pkg.json", true},
	}
	for _, c := range cases {
		if got := pathWithin(c.changed, c.host); got != c.want {
			t.Errorf("pathWithin(%q,%q)=%v", c.changed, c.host, got)
		}
	}
}

func TestDisableRestartForcesNoOnEveryService(t *testing.T) {
	out := disableRestart("services:\n  a:\n    image: x\n    restart: always\n  b:\n    image: y\n")
	if strings.Count(out, `restart: "no"`) != 2 || strings.Contains(out, "always") {
		t.Fatalf("restart not disabled:\n%s", out)
	}
}

const watchYml = `project: demo
dev:
  watch:
    backend:
      actions:
        - path: ./src
          action: sync+exec
          target: /app/src
          exec:
            - echo hi
            - echo there
        - path: ./pkg.json
          action: restart
    web:
      actions:
        - path: ./web
          action: rebuild
other: 1
`

func TestWatchParsesNamesAndEntries(t *testing.T) {
	if got := WatchNames(watchYml); !reflect.DeepEqual(got, []string{"backend", "web"}) {
		t.Fatalf("names %v", got)
	}
	e := WatchEntries(watchYml, "backend")
	if len(e) != 2 || e[0].Path != "./src" || e[0].Action != "sync+exec" || e[0].Target != "/app/src" ||
		!reflect.DeepEqual(e[0].Execs, []string{"echo hi", "echo there"}) || e[1].Action != "restart" {
		t.Fatalf("entries %+v", e)
	}
	if w := WatchEntries(watchYml, "web"); len(w) != 1 || w[0].Action != "rebuild" {
		t.Fatalf("web %+v", w)
	}
}

func TestParseWatchSpec(t *testing.T) {
	for spec, want := range map[string][3]string{
		"./src:/app/src:sync+exec": {"./src", "/app/src", "sync+exec"},
		"./pkg.json::restart":      {"./pkg.json", "", "restart"},
		"./a:/b":                   {"./a", "/b", "sync"},
		"./a:-:exec":               {"./a", "", "exec"},
	} {
		h, c, a := parseWatchSpec(spec)
		if [3]string{h, c, a} != want {
			t.Errorf("%s -> %q %q %q", spec, h, c, a)
		}
	}
}
