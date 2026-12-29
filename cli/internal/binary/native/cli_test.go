package native

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Stamps are always built by Stamp(): a literal one would be embedded in kxf with the sources.

func TestCompareCLI(t *testing.T) {
	b := func(v string, commit, built int64) CLIBuild { return CLIBuild{v, commit, built} }
	for _, c := range []struct {
		a, b CLIBuild
		want int
		ok   bool
	}{
		{b("1.18.0", 1, 1), b("1.17.9", 9, 9), 1, true},
		{b("1.9.0", 9, 9), b("1.10.0", 1, 1), -1, true},
		{b("v2.0", 0, 0), b("1.99.99", 0, 0), 1, true},
		{b("1.17.0", 0, 0), b("1.17.0-rc1", 5, 5), 1, true},
		{b("1.17.0", 20, 1), b("1.17.0", 10, 9), 1, true},
		{b("1.17.0", 10, 9), b("1.17.0", 20, 1), -1, true},
		{b("1.17.0", 10, 30), b("1.17.0", 10, 20), 1, true},
		{b("1.17.0", 10, 20), b("1.17.0", 10, 20), 0, true},
		{b("1.17.0", 10, 30), b("1.17.0", 10, 0), 0, true}, // unstamped build of the same commit: kept
		{b("1.17.0", 10, 30), b("1.17.0", 0, 0), 0, true},
		{b("1.17.0", 1, 1), b("dev", 0, 0), 0, false},
		{b("", 1, 1), b("1.0.0", 0, 0), 0, false},
	} {
		got, ok := CompareCLI(c.a, c.b)
		if got != c.want || ok != c.ok {
			t.Errorf("%+v vs %+v: %d %v", c.a, c.b, got, ok)
		}
	}
	want := b("1.2.3-rc.1", 123, 456)
	data := append([]byte("xx"+stampPrefix()+"<version> "), []byte("yy"+want.Stamp()+"zz")...)
	if got, ok := ParseStamp(data); !ok || got != want {
		t.Fatalf("stamp: %+v %v", got, ok)
	}
}

// fakeKXF builds a program that Go identifies as module/pkg, stamped as given.
func fakeKXF(t *testing.T, module, pkg, stamp string) []byte {
	t.Helper()
	if _, e := exec.LookPath("go"); e != nil {
		t.Skip("go toolchain required")
	}
	dir := t.TempDir()
	for n, body := range map[string]string{
		"go.mod":                      "module " + module + "\n\ngo 1.22\n",
		filepath.Join(pkg, "main.go"): "package main\n\nvar stamp string\n\nfunc main() { println(stamp) }\n",
	} {
		if e := write(filepath.Join(dir, n), []byte(body), 0o600); e != nil {
			t.Fatal(e)
		}
	}
	cmd := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-ldflags", "-s -w -X main.stamp="+stamp, "-o", "out", "./"+filepath.ToSlash(pkg))
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOWORK=off", "GOFLAGS=")
	if out, e := cmd.CombinedOutput(); e != nil {
		t.Fatalf("%v\n%s", e, out)
	}
	b, e := os.ReadFile(filepath.Join(dir, "out"))
	if e != nil {
		t.Fatal(e)
	}
	return b
}

func carry(b CLIBuild, program []byte) CarriedCLI {
	sum := sha256.Sum256(program)
	return CarriedCLI{CLIBuild: b, SHA256: hex.EncodeToString(sum[:]), Program: program}
}

// reduced builds the KXF Updater (launcher and reduced kxf) of a build; full the developer kxf.
func reduced(t *testing.T, b CLIBuild) []byte {
	return fakeKXF(t, "kxf-updater", ".", b.Stamp())
}

func full(t *testing.T, b CLIBuild) []byte {
	return fakeKXF(t, "kaxafirme/kxf", "cmd/kxf", b.Stamp())
}

var older, mine, newer = CLIBuild{"1.16.0", 10, 10}, CLIBuild{"1.17.0", 20, 20}, CLIBuild{"1.17.0", 20, 30}

func put(t *testing.T, path string, data []byte) {
	t.Helper()
	if e := write(path, data, 0o755); e != nil {
		t.Fatal(e)
	}
}

func is(t *testing.T, path string, data []byte) {
	t.Helper()
	got, e := os.ReadFile(path)
	if data == nil {
		if !os.IsNotExist(e) {
			t.Errorf("%s should not exist", path)
		}
	} else if !bytes.Equal(got, data) {
		t.Errorf("unexpected content in %s (%v)", path, e)
	}
}

func TestApplyCLI(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("uses Linux fixtures")
	}
	program, oldProgram, newerProgram := reduced(t, mine), reduced(t, older), reduced(t, newer)
	unstamped := fakeKXF(t, "kxf-updater", ".", "")
	oldFull, newFull := full(t, older), full(t, newer)
	c := carry(mine, program)

	type box struct {
		h             cliHost
		user, machine string
	}
	setup := func(t *testing.T) *box {
		root := t.TempDir()
		b := &box{user: filepath.Join(root, "user"), machine: filepath.Join(root, "machine")}
		b.h = cliHost{userDir: b.user, machineDir: b.machine, path: []string{b.user, b.machine, "relative"},
			adminOnly: func(p string) bool { return strings.HasPrefix(p, b.machine) }}
		return b
	}

	t.Run("none: installed for the user with its alias", func(t *testing.T) {
		b := setup(t)
		r := b.h.apply(c, false)
		is(t, filepath.Join(b.user, "kxf"), program)
		if to, _ := os.Readlink(filepath.Join(b.user, "kaxf")); to != "kxf" || len(r.Warnings) != 0 {
			t.Fatal(to, r.Warnings)
		}
		is(t, filepath.Join(b.machine, "kxf"), nil)
		// Again: nothing to do, the alias stays an alias.
		if r = b.h.apply(c, false); len(r.Changed)+len(r.Warnings) != 0 {
			t.Fatal(r)
		}
	})
	t.Run("none, elevated: installed for the machine", func(t *testing.T) {
		b := setup(t)
		b.h.privileged = true
		b.h.apply(c, false)
		is(t, filepath.Join(b.machine, "kxf"), program)
		is(t, filepath.Join(b.user, "kxf"), nil)
	})
	t.Run("elevated, the user has one of their own: none added", func(t *testing.T) {
		b := setup(t)
		b.h.privileged = true
		b.h.apply(c, true)
		is(t, filepath.Join(b.machine, "kxf"), nil)
	})
	t.Run("older and unstamped are replaced; no temporary files left", func(t *testing.T) {
		b := setup(t)
		put(t, filepath.Join(b.user, "kxf"), oldProgram)
		put(t, filepath.Join(b.user, "kaxf"), unstamped)
		r := b.h.apply(c, false)
		is(t, filepath.Join(b.user, "kxf"), program)
		is(t, filepath.Join(b.user, "kaxf"), program)
		entries, _ := os.ReadDir(b.user)
		if len(entries) != 2 || len(r.Warnings) != 0 {
			t.Fatal(entries, r.Warnings)
		}
	})
	t.Run("newer is never downgraded, and nothing shadows it", func(t *testing.T) {
		for _, privileged := range []bool{false, true} {
			b := setup(t)
			b.h.privileged = privileged
			put(t, filepath.Join(b.machine, "kxf"), newerProgram)
			r := b.h.apply(c, false)
			is(t, filepath.Join(b.machine, "kxf"), newerProgram)
			is(t, filepath.Join(b.user, "kxf"), nil)
			if len(r.Changed)+len(r.Warnings) != 0 {
				t.Fatal(r)
			}
		}
	})
	t.Run("a full kxf is never replaced by the reduced one", func(t *testing.T) {
		for _, privileged := range []bool{false, true} {
			for _, have := range []struct {
				program  []byte
				warnings int
			}{{oldFull, 1}, {newFull, 0}} {
				b := setup(t)
				b.h.privileged = privileged
				for _, dir := range []string{b.user, b.machine} {
					b.h.userDir, b.h.machineDir = b.user, b.machine
					put(t, filepath.Join(dir, "kxf"), have.program)
					r := b.h.apply(c, false)
					is(t, filepath.Join(dir, "kxf"), have.program)
					if len(r.Changed) != 0 || len(r.Warnings) != have.warnings || r.NeedsAdmin {
						t.Fatal(privileged, dir, r)
					}
					_ = os.Remove(filepath.Join(dir, "kxf"))
				}
			}
		}
	})
	t.Run("elevated never changes a user folder", func(t *testing.T) {
		b := setup(t)
		b.h.privileged = true
		put(t, filepath.Join(b.user, "kxf"), oldProgram)
		r := b.h.apply(c, false)
		is(t, filepath.Join(b.user, "kxf"), oldProgram)
		is(t, filepath.Join(b.machine, "kxf"), program) // the machine gets its own
		if len(r.Warnings) != 0 {
			t.Fatal(r.Warnings)
		}
	})
	t.Run("machine copy without privileges: asks for administrator", func(t *testing.T) {
		b := setup(t)
		put(t, filepath.Join(b.machine, "kxf"), oldProgram)
		r := b.h.apply(c, false)
		is(t, filepath.Join(b.machine, "kxf"), oldProgram)
		is(t, filepath.Join(b.user, "kxf"), nil)
		if !r.NeedsAdmin || len(r.Warnings) != 1 {
			t.Fatal(r)
		}
	})
	t.Run("something else named kxf is left alone", func(t *testing.T) {
		b := setup(t)
		script := []byte("#!/bin/sh\necho 'kxf 0.1'\n")
		put(t, filepath.Join(b.user, "kxf"), script)
		r := b.h.apply(c, false)
		is(t, filepath.Join(b.user, "kxf"), script)
		is(t, filepath.Join(b.user, "kaxf"), nil)
		if len(r.Changed) != 0 {
			t.Fatal(r)
		}
	})
	t.Run("in use", func(t *testing.T) {
		b := setup(t)
		path := filepath.Join(b.user, "kxf")
		put(t, path, oldProgram)
		f, e := os.Open(path)
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		b.h.apply(c, false)
		is(t, path, program)
	})
	t.Run("wrong hash or unwritable folder only warn", func(t *testing.T) {
		b := setup(t)
		path := filepath.Join(b.user, "kxf")
		put(t, path, oldProgram)
		bad := c
		bad.SHA256 = strings.Repeat("0", 64)
		if r := b.h.apply(bad, false); len(r.Warnings) != 1 || len(r.Changed) != 0 {
			t.Fatal(r)
		}
		is(t, path, oldProgram)
		b = setup(t)
		if e := write(b.user, []byte("a file where the folder should be"), 0o600); e != nil {
			t.Fatal(e)
		}
		if r := b.h.apply(c, false); len(r.Warnings) != 1 || len(r.Changed) != 0 {
			t.Fatal(r)
		}
	})
}

// The KXF Updater and the launcher follow the same rule.
func TestReplaces(t *testing.T) {
	program := reduced(t, mine)
	dev := reduced(t, CLIBuild{Version: "dev"})
	path := filepath.Join(t.TempDir(), "kxf-updater")
	if !replaces(program, path) {
		t.Fatal("none installed")
	}
	for name, c := range map[string]struct {
		installed []byte
		want      bool
	}{
		"same program":            {program, false},
		"older":                   {reduced(t, older), true},
		"from before stamps":      {fakeKXF(t, "kxf-updater", ".", ""), true},
		"dev":                     {dev, true},
		"damaged":                 {program[:100], true},
		"newer":                   {reduced(t, newer), false},
		"same build, other bytes": {append(bytes.Clone(program), "signature"...), false},
	} {
		put(t, path, c.installed)
		if got := replaces(program, path); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
		is(t, path, c.installed) // only read
		if c.want && name != "damaged" && name != "from before stamps" {
			continue
		}
		if name != "same program" && name != "damaged" && replaces(dev, path) {
			t.Errorf("%s: a build without version replaced it", name)
		}
	}
	// What stays without being ours is not executed by an elevated installer.
	put(t, path, reduced(t, newer))
	keep(path, program)
	if !keptPrograms[path] || mayExecute(path) != !privileged() {
		t.Fatal("kept program")
	}
	delete(keptPrograms, path)
	if !mayExecute(path) {
		t.Fatal("verified program")
	}
}

func TestOlderDeveloper(t *testing.T) {
	for _, c := range []struct {
		installed CLIBuild
		want      bool
	}{{older, true}, {mine, false}, {newer, false}, {CLIBuild{Commit: 10}, true}, {CLIBuild{Commit: 20}, false}, {CLIBuild{}, false}} {
		if olderDeveloper(mine, c.installed) != c.want {
			t.Error(c.installed)
		}
	}
}

func TestAdminOnly(t *testing.T) {
	if runtime.GOOS != "linux" || os.Geteuid() == 0 {
		t.Skip("unprivileged Linux")
	}
	if adminOnly(filepath.Join(t.TempDir(), "kxf")) {
		t.Fatal("a user folder is not admin-only")
	}
	if !adminOnly("/usr/bin/kxf") {
		t.Fatal("/usr/bin is admin-only")
	}
}
