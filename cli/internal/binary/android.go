package binary

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// An Android target (bin.targets.<name>.android) compiles an APK with the project's Gradle
// wrapper and keeps it with the other artifacts. Signing stays in the project's Gradle
// configuration: kxf never sees the keys. The SDK, the JDK and the Gradle cache are the
// ones shared by every project of the computer.
type Android struct {
	// Module is the Gradle application module (app by default); Variant is release or debug.
	Module  string `yaml:"module"`
	Variant string `yaml:"variant"`
	// Tasks run before the APK is assembled (for example :core:test); Args go to Gradle.
	Tasks []string `yaml:"tasks"`
	Args  []string `yaml:"args"`
}

func validateAndroid(name string, t Target) error {
	if t.Android == nil {
		return nil
	}
	if len(t.Scripts) > 0 || len(t.Command) > 0 {
		return fmt.Errorf(tr("android target %s cannot declare command or scripts"), name)
	}
	if !safeName.MatchString(t.Android.Module) || !safeName.MatchString(t.Android.Variant) {
		return fmt.Errorf(tr("invalid android module or variant in target %s"), name)
	}
	return nil
}

// splitAndroid separates the Android targets. Without being named, they are left out when
// platforms were asked (an APK has none) and of the actions that only apply to computers.
func splitAndroid(c Config, names []string, o options, out io.Writer) (android, rest []string, err error) {
	supported := o.action == "build" || o.action == "clean" || o.action == "install" || o.action == "uninstall"
	for _, n := range names {
		if c.Bin.Targets[n].Android == nil {
			rest = append(rest, n)
			continue
		}
		named := slices.Contains(o.names, n)
		switch {
		case named && !supported:
			return nil, nil, fmt.Errorf(tr("android target %s only supports build, clean, install and uninstall"), n)
		case named && len(o.platforms) > 0:
			return nil, nil, errors.New(tr("--platform does not apply to android targets"))
		case !named && (!supported || len(o.platforms) > 0 || o.action == "install" || o.action == "uninstall"):
			fmt.Fprintf(out, tr("skipping the android target %s (ask for it by name)")+"\n", n)
		default:
			android = append(android, n)
		}
	}
	return android, rest, nil
}

// androidEnv points Gradle at the shared SDK and JDK unless the environment already does.
func androidEnv(env func(string) string) (vars []string, sdk string) {
	home, _ := os.UserHomeDir()
	shared := filepath.Join(home, ".android-toolchain")
	sdk = env("ANDROID_HOME")
	if sdk == "" {
		sdk = filepath.Join(shared, "sdk")
		if _, e := os.Stat(sdk); e == nil {
			vars = append(vars, "ANDROID_HOME="+sdk, "ANDROID_SDK_ROOT="+sdk)
		}
	}
	if env("JAVA_HOME") == "" {
		jdk := filepath.Join(shared, "jdk")
		if _, e := os.Stat(jdk); e == nil {
			vars = append(vars, "JAVA_HOME="+jdk)
		}
	}
	return vars, sdk
}

func androidVariant(t Target, o options) string {
	if o.debug {
		return "debug"
	}
	return t.Android.Variant
}

// androidName is the artifact of a target and variant; extra tells split APKs apart.
func androidName(c Config, n, v, variant, extra string) string {
	name := c.Project + "-" + n + "-" + v + "-android"
	if variant != "release" {
		name += "-" + variant
	}
	if extra != "" {
		name += "-" + extra
	}
	return name + ".apk"
}

// buildAndroid compiles the APK and copies it beside the other artifacts, returning its
// paths and application ids.
func buildAndroid(dir string, c Config, v, n string, o options, env func(string) string, out, stderr io.Writer) ([]string, error) {
	t := c.Bin.Targets[n]
	project := filepath.Join(dir, t.Dir)
	wrapper := filepath.Join(project, "gradlew")
	if runtime.GOOS == "windows" {
		wrapper += ".bat"
	}
	if _, e := os.Stat(wrapper); e != nil {
		return nil, fmt.Errorf(tr("android target %s: no Gradle wrapper in %s"), n, project)
	}
	variant := androidVariant(t, o)
	vars, _ := androidEnv(env)
	vars = append(vars, "KXF_VERSION="+v, "KXF_TARGET="+n, "KXF_PROJECT="+c.Project)
	for _, argv := range t.Prepare {
		if len(argv) == 0 {
			return nil, fmt.Errorf(tr("empty prepare command: %s"), n)
		}
		if e := command(project, vars, out, stderr, argv[0], argv[1:]...); e != nil {
			return nil, e
		}
	}
	outputs := filepath.Join(project, t.Android.Module, "build", "outputs", "apk")
	// An APK of an earlier build must not pass for this one.
	for _, apk := range androidOutputs(outputs, variant) {
		if e := os.Remove(apk); e != nil {
			return nil, e
		}
	}
	task := ":" + t.Android.Module + ":assemble" + strings.ToUpper(variant[:1]) + variant[1:]
	args := append(append(append([]string{}, t.Android.Tasks...), task, "--console=plain"), t.Android.Args...)
	if e := command(project, vars, out, stderr, wrapper, args...); e != nil {
		return nil, e
	}
	found := androidOutputs(outputs, variant)
	if len(found) == 0 {
		return nil, fmt.Errorf(tr("android target %s: the build produced no %s APK"), n, variant)
	}
	dist, e := releasesDir(c)
	if e != nil {
		return nil, e
	}
	target := filepath.Join(dist, v)
	if e = os.MkdirAll(target, 0o755); e != nil {
		return nil, e
	}
	var built []string
	for _, apk := range found {
		extra := ""
		if len(found) > 1 {
			extra = strings.TrimSuffix(filepath.Base(apk), ".apk")
		}
		path := filepath.Join(target, androidName(c, n, v, variant, extra))
		if e = copyArtifact(apk, path); e != nil {
			return nil, e
		}
		fmt.Fprintln(out, path)
		built = append(built, path)
	}
	return built, nil
}

// androidOutputs lists the APKs of a variant (with flavours they sit one folder deeper).
func androidOutputs(root, variant string) []string {
	var found []string
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
		if e == nil && !d.IsDir() && strings.HasSuffix(p, ".apk") && filepath.Base(filepath.Dir(p)) == variant {
			found = append(found, p)
		}
		return nil
	})
	return found
}

func copyArtifact(from, to string) error {
	data, e := os.ReadFile(from)
	if e != nil {
		return e
	}
	tmp := to + ".tmp"
	if e = os.WriteFile(tmp, data, 0o644); e != nil {
		return e
	}
	return os.Rename(tmp, to)
}

// applicationID reads the package name Gradle records beside the APK.
func applicationID(dir string, t Target, variant string) (string, error) {
	var id string
	root := filepath.Join(dir, t.Dir, t.Android.Module, "build", "outputs", "apk")
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
		if e == nil && !d.IsDir() && d.Name() == "output-metadata.json" && filepath.Base(filepath.Dir(p)) == variant {
			var meta struct {
				ApplicationID string `json:"applicationId"`
			}
			if data, e := os.ReadFile(p); e == nil && json.Unmarshal(data, &meta) == nil {
				id = meta.ApplicationID
			}
		}
		return nil
	})
	if id == "" {
		return "", errors.New(tr("unknown application id; build the target first"))
	}
	return id, nil
}

// runAndroid does the bin action for the Android targets. install and uninstall use adb on
// the connected device; uninstall keeps the app data unless --purge is given.
func runAndroid(dir string, c Config, names []string, o options, env func(string) string, in io.Reader, out, stderr io.Writer) error {
	if o.action == "clean" {
		for _, n := range names {
			found, e := filepath.Glob(filepath.Join(releases(c), "*", c.Project+"-"+n+"-*-android*.apk"))
			if e != nil {
				return e
			}
			for _, p := range found {
				if e = os.Remove(p); e != nil {
					return e
				}
			}
		}
		return nil
	}
	_, sdk := androidEnv(env)
	adb := filepath.Join(sdk, "platform-tools", "adb")
	if _, e := os.Stat(adb); e != nil {
		if adb, e = exec.LookPath("adb"); e != nil && (o.action == "install" || o.action == "uninstall") {
			return e
		}
	}
	v, e := version(dir)
	if e != nil {
		return e
	}
	for _, n := range names {
		t := c.Bin.Targets[n]
		variant := androidVariant(t, o)
		if o.action == "uninstall" {
			id, e := applicationID(dir, t, variant)
			if e != nil {
				return e
			}
			args := []string{"shell", "pm", "uninstall", id}
			if !o.purge {
				args = []string{"shell", "pm", "uninstall", "-k", id}
			}
			if e = command(dir, nil, out, stderr, adb, args...); e != nil {
				return e
			}
			continue
		}
		apk := filepath.Join(releases(c), v, androidName(c, n, v, variant, ""))
		if _, e = os.Stat(apk); o.action == "build" || o.build || e != nil {
			built, e := buildAndroid(dir, c, v, n, o, env, out, stderr)
			if e != nil {
				return e
			}
			if o.action == "install" && len(built) != 1 {
				return fmt.Errorf(tr("android target %s builds several APKs; install one with adb"), n)
			}
			apk = built[0]
		}
		if o.action == "install" {
			if e = command(dir, nil, out, stderr, adb, "install", "-r", apk); e != nil {
				return e
			}
		}
	}
	return nil
}
