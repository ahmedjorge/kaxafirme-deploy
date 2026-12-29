package binary

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestAndroidBuild(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX fake gradlew")
	}
	dir := t.TempDir()
	write := func(name, text string) {
		p := filepath.Join(dir, name)
		if e := os.MkdirAll(filepath.Dir(p), 0o755); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(p, []byte(text), 0o755); e != nil {
			t.Fatal(e)
		}
	}
	write("kaxf.yml", "project: p\nbin:\n  targets:\n    mobile:\n      dir: android\n      android: {}\n")
	write("VERSION", "v1.2.3")
	write("android/gradlew", "#!/bin/sh\ncase \"$1\" in :app:assembleDebug) v=debug;; *) v=release;; esac\nmkdir -p app/build/outputs/apk/$v && echo $v > app/build/outputs/apk/$v/app-$v.apk\n")
	c, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	env := func(string) string { return "" }
	run := func(o options) {
		if e := execute(dir, o, env, nil, io.Discard, io.Discard); e != nil {
			t.Fatal(e)
		}
	}
	release := filepath.Join(releases(c), "v1.2.3", "p-mobile-v1.2.3-android.apk")
	debug := filepath.Join(releases(c), "v1.2.3", "p-mobile-v1.2.3-android-debug.apk")
	run(options{action: "build"})
	run(options{action: "build", names: []string{"mobile"}, debug: true})
	for _, p := range []string{release, debug} {
		if _, e := os.Stat(p); e != nil {
			t.Fatal(e)
		}
	}
	// '*' leaves the APK out of what only computers have.
	run(options{action: "release"})
	if e := execute(dir, options{action: "release", names: []string{"mobile"}}, env, nil, io.Discard, io.Discard); e == nil {
		t.Fatal("release of an android target")
	}
	run(options{action: "clean"})
	if _, e := os.Stat(release); !os.IsNotExist(e) {
		t.Fatal("clean kept the APK")
	}
}
