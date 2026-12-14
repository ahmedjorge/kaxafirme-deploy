package binary

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/tc-hib/winres"
	winversion "github.com/tc-hib/winres/version"
	xdraw "golang.org/x/image/draw"
)

// branding is what KXF embeds in a native artifact: the logo and the names shown by the OS.
type branding struct {
	Title, Product, Version string
	Icon                    image.Image // nil when the manifest declares no icon
	GUI                     bool
}

func targetBranding(dir string, c Config, n, v string) (branding, error) {
	t := c.Bin.Targets[n]
	b := branding{Title: t.Title, Product: c.Bin.Product, Version: v, GUI: t.GUI}
	if t.Icon == "" {
		return b, nil
	}
	f, e := os.Open(filepath.Join(dir, t.Icon))
	if e != nil {
		return b, fmt.Errorf(tr("cannot read icon of %s: %w"), n, e)
	}
	defer f.Close()
	img, e := png.Decode(f)
	if e != nil {
		return b, fmt.Errorf(tr("icon of %s is not a valid PNG: %w"), n, e)
	}
	b.Icon = img
	return b, nil
}

// scaled returns img fitted in a transparent size×size square.
func scaled(img image.Image, size int) *image.NRGBA {
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if w <= 0 || h <= 0 {
		return dst
	}
	rw, rh := size, size*h/w
	if h > w {
		rw, rh = size*w/h, size
	}
	off := image.Pt((size-rw)/2, (size-rh)/2)
	xdraw.CatmullRom.Scale(dst, image.Rectangle{off, off.Add(image.Pt(rw, rh))}, img, img.Bounds(), xdraw.Over, nil)
	return dst
}

func pngBytes(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if e := png.Encode(&buf, img); e != nil {
		return nil, e
	}
	return buf.Bytes(), nil
}

// launcherIcon is the PNG installed with Linux/macOS launchers (256×256).
func launcherIcon(b branding) ([]byte, error) {
	if b.Icon == nil {
		return nil, nil
	}
	return pngBytes(scaled(b.Icon, 256))
}

// icns builds a macOS icon file with PNG-encoded 256, 512 and 1024 pixel images.
func icns(img image.Image) ([]byte, error) {
	var body bytes.Buffer
	for _, e := range []struct {
		kind string
		size int
	}{{"ic08", 256}, {"ic09", 512}, {"ic10", 1024}} {
		data, err := pngBytes(scaled(img, e.size))
		if err != nil {
			return nil, err
		}
		body.WriteString(e.kind)
		_ = binary.Write(&body, binary.BigEndian, uint32(8+len(data)))
		body.Write(data)
	}
	var out bytes.Buffer
	out.WriteString("icns")
	_ = binary.Write(&out, binary.BigEndian, uint32(8+body.Len()))
	out.Write(body.Bytes())
	return out.Bytes(), nil
}

// fileVersion turns VERSION (e.g. v1.9.0-rc.1) into the four numbers Windows expects.
func fileVersion(v string) string {
	parts := strings.FieldsFunc(strings.TrimPrefix(v, "v"), func(r rune) bool { return r < '0' || r > '9' })
	n := []string{"0", "0", "0", "0"}
	for i := 0; i < len(parts) && i < 4; i++ {
		if x, e := strconv.ParseUint(parts[i], 10, 16); e == nil {
			n[i] = strconv.FormatUint(x, 10)
		}
	}
	return strings.Join(n, ".")
}

// windowsResources builds a COFF object (.syso) with the icon, version information and an
// application manifest (common controls v6, per-monitor DPI, no elevation).
func windowsResources(b branding, arch string) ([]byte, error) {
	rs := &winres.ResourceSet{}
	if b.Icon != nil {
		icon, e := winres.NewIconFromResizedImage(scaled(b.Icon, 256), []int{256, 128, 64, 48, 32, 24, 16})
		if e != nil {
			return nil, e
		}
		if e = rs.SetIcon(winres.Name("APPICON"), icon); e != nil {
			return nil, e
		}
	}
	rs.SetManifest(winres.AppManifest{ExecutionLevel: winres.AsInvoker, DPIAwareness: winres.DPIPerMonitorV2, UseCommonControlsV6: true, Description: b.Title})
	var vi winversion.Info
	vi.SetFileVersion(fileVersion(b.Version))
	vi.SetProductVersion(fileVersion(b.Version))
	for k, val := range map[string]string{winversion.ProductName: b.Title, winversion.FileDescription: b.Title, winversion.ProductVersion: b.Version, winversion.FileVersion: b.Version, winversion.CompanyName: b.Product} {
		if e := vi.Set(0x409, k, val); e != nil {
			return nil, e
		}
	}
	rs.SetVersionInfo(vi)
	var buf bytes.Buffer
	if e := rs.WriteObject(&buf, winres.Arch(arch)); e != nil {
		return nil, e
	}
	return buf.Bytes(), nil
}

// sysoLocks serializes Windows builds that share a main package, because every .syso in
// the package directory is linked into the executable.
var sysoLocks sync.Map

// withResources writes the Windows resource object into the main package for the duration
// of build. A package that already ships its own .syso keeps it and gets no KXF resources.
func withResources(pkg string, b branding, p Platform, out interface{ Write([]byte) (int, error) }, build func() error) error {
	if p.OS != "windows" {
		return build()
	}
	mu, _ := sysoLocks.LoadOrStore(pkg, &sync.Mutex{})
	mu.(*sync.Mutex).Lock()
	defer mu.(*sync.Mutex).Unlock()
	if own, _ := filepath.Glob(filepath.Join(pkg, "*.syso")); len(own) > 0 {
		fmt.Fprintf(out, tr("keeping the package's own Windows resources: %s\n"), filepath.Base(own[0]))
		return build()
	}
	data, e := windowsResources(b, p.Arch)
	if e != nil {
		return e
	}
	path := filepath.Join(pkg, "zz_kxf_resources_windows_"+p.Arch+".syso")
	if e = os.WriteFile(path, data, 0644); e != nil {
		return e
	}
	defer os.Remove(path)
	return build()
}
