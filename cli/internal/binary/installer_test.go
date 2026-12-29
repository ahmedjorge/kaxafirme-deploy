package binary

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"kaxafirme/kxf/internal/binary/native"
)

func testLogo() image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, 64, 40))
	for x := 0; x < 64; x++ {
		for y := 0; y < 40; y++ {
			img.Set(x, y, color.NRGBA{R: uint8(x * 4), G: 90, B: 200, A: 255})
		}
	}
	return img
}

// The generated installer program (runtime + wizard) must compile for every OS, with
// the Windows GUI subsystem flag and KXF resources.
func TestInstallerSourceBuildsForEveryOS(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain required")
	}
	files, err := installerSource()
	if err != nil {
		t.Fatal(err)
	}
	spec, _ := json.Marshal(native.Spec{Project: "p", Target: "t", Version: "1.0.0", Mode: "application", Flexible: true, Title: "P T"})
	icon, _ := pngBytes(scaled(testLogo(), 256))
	ic, err := icns(testLogo())
	if err != nil {
		t.Fatal(err)
	}
	for n, b := range map[string][]byte{"payload": []byte("x"), "service-host": {}, "spec.json": spec, "icon.png": icon, "icon.icns": ic, "updater": {}, "updater-icon.png": kxfIcon, "cli.json": []byte("{}")} {
		files[n] = b
	}
	for _, c := range []struct {
		p    Platform
		kind string
	}{{Platform{"linux", "amd64"}, "native"}, {Platform{"linux", "amd64"}, "web"}, {Platform{"windows", "amd64"}, "native"}, {Platform{"windows", "arm64"}, "cli"}, {Platform{"darwin", "arm64"}, "native"}} {
		p := c.p
		files["flavor.go"] = []byte("package main\n\nconst flavor = \"" + c.kind + "\"\n")
		t.Run(p.String()+"-"+c.kind, func(t *testing.T) {
			dir := t.TempDir()
			for n, b := range files {
				if err := os.WriteFile(filepath.Join(dir, n), b, 0600); err != nil {
					t.Fatal(err)
				}
			}
			flags := "-s -w"
			if p.OS == "windows" {
				flags += " -H=windowsgui"
			}
			err := withResources(dir, branding{Title: "P T", Product: "p", Version: "1.0.0", Icon: testLogo()}, p, os.Stdout, func() error {
				cmd := exec.Command("go", "build", "-trimpath", "-ldflags", flags, "-o", filepath.Join(dir, "out"), ".")
				cmd.Dir = dir
				cmd.Env = append(os.Environ(), "GOOS="+p.OS, "GOARCH="+p.Arch, "CGO_ENABLED=0", "GOWORK=off", "GOFLAGS=-mod=mod")
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("%v\n%s", err, out)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if matches, _ := filepath.Glob(filepath.Join(dir, "*.syso")); len(matches) != 0 {
				t.Fatal("resource object left in the package")
			}
			if p.OS == "windows" {
				exe, _ := os.ReadFile(filepath.Join(dir, "out"))
				if !bytes.Contains(exe, []byte("P\x00 \x00T\x00")) {
					t.Fatal("version resource missing from the executable")
				}
			}
		})
	}
}

func TestIconFormats(t *testing.T) {
	b, err := launcherIcon(branding{Icon: testLogo()})
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil || img.Bounds().Dx() != 256 || img.Bounds().Dy() != 256 {
		t.Fatalf("launcher icon: %v %v", err, img.Bounds())
	}
	ic, _ := icns(testLogo())
	if string(ic[:4]) != "icns" || string(ic[8:12]) != "ic08" {
		t.Fatalf("bad icns header %q", ic[:12])
	}
	if res, err := windowsResources(branding{Title: "x", Version: "v1.2.3-rc.4", Icon: testLogo()}, "amd64"); err != nil || len(res) == 0 {
		t.Fatalf("syso: %v", err)
	}
	if fileVersion("v1.9.0-rc.2") != "1.9.0.2" || fileVersion("dev") != "0.0.0.0" {
		t.Fatal(fileVersion("v1.9.0-rc.2"))
	}
}

func TestBuildTagsAndConfig(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "kaxf.yml"), []byte("project: demo\nbin:\n  icon: brand/logo.png\n  targets:\n    app:\n      gui: true\n      tags: [a]\n      os_tags: {darwin: [notray]}\n    other:\n      icon: other.png\n      title: Other App\n"), 0644)
	c, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if c.Bin.Targets["app"].Icon != "brand/logo.png" || c.Bin.Targets["other"].Icon != "other.png" || c.Bin.Targets["app"].Title != "demo app" || c.Bin.Targets["other"].Title != "Other App" {
		t.Fatalf("icon/title defaults: %+v", c.Bin.Targets)
	}
	if got := buildTags(c.Bin.Targets["app"], Platform{"darwin", "arm64"}); len(got) != 2 || got[1] != "notray" {
		t.Fatal(got)
	}
	if got := buildTags(c.Bin.Targets["app"], Platform{"windows", "amd64"}); len(got) != 1 {
		t.Fatal(got)
	}
	for _, bad := range []string{"  icon: ../logo.png\n", "  icon: logo.svg\n"} {
		_ = os.WriteFile(filepath.Join(dir, "kaxf.yml"), []byte("project: demo\nbin:\n"+bad+"  targets:\n    app: {}\n"), 0644)
		if _, err := load(dir); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
}

// The kxf-updater program (updaterkit as package main) must compile for every OS.
func TestUpdaterSourceBuildsForEveryOS(t *testing.T) {
	files, err := updaterSource()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []Platform{{"linux", "amd64"}, {"windows", "amd64"}, {"darwin", "arm64"}} {
		dir := t.TempDir()
		for n, b := range files {
			_ = os.MkdirAll(filepath.Dir(filepath.Join(dir, n)), 0700)
			_ = os.WriteFile(filepath.Join(dir, n), b, 0600)
		}
		cmd := exec.Command("go", "build", "-mod=mod", "-o", filepath.Join(dir, "out"), ".")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOOS="+p.OS, "GOARCH="+p.Arch, "CGO_ENABLED=0", "GOWORK=off")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", p, err, out)
		}
	}
}
