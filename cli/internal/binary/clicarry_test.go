package binary

import (
	"crypto/sha256"
	"debug/buildinfo"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"kaxafirme/kxf/internal/binary/native"
)

// The reduced kxf of the installers is the KXF Updater program: identifiable without running it,
// with no developer command and no signing or token code compiled in.
func TestReducedKXF(t *testing.T) {
	before := self
	defer func() { self = before }()
	want := native.CLIBuild{Version: "9.8.7", Commit: 1700000000, Built: 1700000100}
	SetBuild("9.8.7", want.Stamp())
	if self != want {
		t.Fatalf("identity: %+v", self)
	}
	t.Setenv("KXF_SIGN_TIMESTAMP_URL", "")
	env, _ := signingServer(t)
	c := Config{Project: "sample"}
	c.Bin.Product = "product"
	allowed := []string{"fyne.io/systray", "github.com/godbus/dbus/v5", "github.com/jchv/go-webview2", "github.com/jchv/go-winloader", "golang.org/x/sys"}
	for _, p := range []Platform{{"linux", "amd64"}, {"windows", "amd64"}, {"darwin", "arm64"}} {
		program, e := updaterBinary(p, c, env, io.Discard, os.Stderr)
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("%s: reduced kxf %d bytes", p, len(program))
		data, e := cliSpecification(program)
		var spec native.CarriedCLI
		if e != nil || json.Unmarshal(data, &spec) != nil || spec.CLIBuild != want {
			t.Fatal(string(data), e)
		}
		if sum := sha256.Sum256(program); hex.EncodeToString(sum[:]) != spec.SHA256 {
			t.Fatal("hash")
		}
		out := filepath.Join(t.TempDir(), "kxf")
		if e = os.WriteFile(out, program, 0o700); e != nil {
			t.Fatal(e)
		}
		info, e := buildinfo.ReadFile(out)
		if e != nil || info.Path != "kxf-updater" {
			t.Fatal("package", e)
		}
		for _, d := range info.Deps {
			if !slices.Contains(allowed, d.Path) {
				t.Errorf("unexpected module in the reduced kxf: %s", d.Path)
			}
		}
		if b, ok := native.ParseStamp(program); !ok || b != want {
			t.Fatalf("stamp: %+v %v", b, ok)
		}
		for _, text := range []string{"kaxafirme/kxf/internal", "KXF_SIGN", "KXF_LOCAL_SIGN", "promote.yml"} {
			if strings.Contains(string(program), text) {
				t.Errorf("%s: developer code in the reduced kxf: %q", p, text)
			}
		}
		if p.OS != runtime.GOOS || p.Arch != runtime.GOARCH {
			continue
		}
		home := t.TempDir()
		run := func(args ...string) (string, int) {
			cmd := exec.Command(out, args...)
			cmd.Dir = home
			cmd.Env = []string{"HOME=" + home, "PATH=/nonexistent", "KXF_LANG=en"}
			b, _ := cmd.CombinedOutput()
			return string(b), cmd.ProcessState.ExitCode()
		}
		if got, code := run("version"); code != 0 || strings.TrimSpace(got) != "kxf runtime 9.8.7" {
			t.Fatal(code, got)
		}
		if got, code := run("help"); code != 0 || !strings.Contains(got, "kxf service") || !strings.Contains(got, "kxf updater") {
			t.Fatal(code, got)
		}
		for _, command := range []string{"bin", "promote", "sign", "env", "auth", "domains", "desk", "reinstall", "init", "run"} {
			if got, code := run(command); code != 2 || !strings.Contains(got, "not available in the KXF runtime") {
				t.Error(command, code, got)
			}
		}
		if got, code := run("service", "list"); code != 0 {
			t.Error("service list", code, got)
		}
	}
}

// The full kxf carries its own stamp, which is how an installer knows it and keeps it.
func TestFullKXFIsIdentifiable(t *testing.T) {
	want := native.CLIBuild{Version: "9.8.7", Commit: 1700000000, Built: 1700000100}
	out := filepath.Join(t.TempDir(), "kxf")
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags", "-s -w -X main.version=9.8.7 -X main.stamp="+want.Stamp(), "-o", out, "./cmd/kxf")
	cmd.Dir = filepath.Join("..", "..")
	if b, e := cmd.CombinedOutput(); e != nil {
		t.Fatalf("%v\n%s", e, b)
	}
	info, e := buildinfo.ReadFile(out)
	if e != nil || info.Path != "kaxafirme/kxf/cmd/kxf" {
		t.Fatal("package", e)
	}
	program, e := os.ReadFile(out)
	if b, ok := native.ParseStamp(program); e != nil || !ok || b != want {
		t.Fatalf("stamp: %+v %v %v", b, ok, e)
	}
}
