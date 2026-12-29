package native

import (
	"bytes"
	"crypto/sha256"
	"debug/buildinfo"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Every installer carries the KXF programs at the build of the kxf that generated it: the KXF
// Updater, which also is the KXF Launcher and the reduced kxf of a client computer (service,
// updater, version — no developer commands). The same rule holds for the three: what is older is
// replaced, what is equal or newer stays, and nothing here fails the installation. The full
// developer kxf is never replaced.
//
// What is installed at the destination is read from the file itself (Go build information and the
// build stamp): nothing found there is executed to learn what it is.

const (
	cliPackage     = "kaxafirme/kxf/cmd/kxf"
	runtimePackage = "kxf-updater" // the KXF Updater, also the launcher and the reduced kxf
	maxProgramSize = 256 << 20
)

// CLIBuild identifies a build of the kxf command line. The version (file VERSION) does not change
// with every change, so builds of one version are ordered by commit time, then compilation time.
type CLIBuild struct {
	Version string `json:"version"`
	Commit  int64  `json:"commit,omitempty"` // Unix time of the source commit
	Built   int64  `json:"built,omitempty"`  // Unix time of the compilation
}

// The stamp is assembled while running, so that only a value set at link time matches it.
func stampPrefix() string { return strings.Join([]string{"kxfbuild", "v1["}, "/") }

var stampFields = regexp.MustCompile(`^([0-9A-Za-z.+-]{1,64})\|([0-9]{1,12})\|([0-9]{1,12})\]`)

// Stamp is the value a build of kxf receives in -X main.stamp.
func (b CLIBuild) Stamp() string {
	return fmt.Sprintf("%s%s|%d|%d]", stampPrefix(), b.Version, b.Commit, b.Built)
}

// ParseStamp finds the build stamp in a kxf program (or in the value of -X main.stamp).
func ParseStamp(data []byte) (CLIBuild, bool) {
	prefix := []byte(stampPrefix())
	for {
		i := bytes.Index(data, prefix)
		if i < 0 {
			return CLIBuild{}, false
		}
		data = data[i+len(prefix):]
		if m := stampFields.FindSubmatch(data[:min(len(data), 100)]); m != nil {
			commit, _ := strconv.ParseInt(string(m[2]), 10, 64)
			built, _ := strconv.ParseInt(string(m[3]), 10, 64)
			return CLIBuild{Version: string(m[1]), Commit: commit, Built: built}, true
		}
	}
}

var semantic = regexp.MustCompile(`^v?([0-9]{1,9})\.([0-9]{1,9})(?:\.([0-9]{1,9}))?(?:-([0-9A-Za-z.-]+))?(?:\+[0-9A-Za-z.-]+)?$`)

// CompareCLI orders two builds (1: a is newer). ok is false when a version cannot be read ("dev").
// What only one of them knows (commit or compilation time) does not order them.
func CompareCLI(a, b CLIBuild) (int, bool) {
	x, y := semantic.FindStringSubmatch(a.Version), semantic.FindStringSubmatch(b.Version)
	if x == nil || y == nil {
		return 0, false
	}
	for i := 1; i <= 3; i++ {
		n, _ := strconv.Atoi(x[i])
		m, _ := strconv.Atoi(y[i])
		if n != m {
			return order(int64(n), int64(m)), true
		}
	}
	switch { // a release is newer than its pre-releases
	case x[4] == "" && y[4] != "":
		return 1, true
	case x[4] != "" && y[4] == "":
		return -1, true
	case x[4] != y[4]:
		return strings.Compare(x[4], y[4]), true
	}
	if a.Commit != 0 && b.Commit != 0 && a.Commit != b.Commit {
		return order(a.Commit, b.Commit), true
	}
	if a.Built != 0 && b.Built != 0 && a.Built != b.Built {
		return order(a.Built, b.Built), true
	}
	return 0, true
}

func order(a, b int64) int {
	if a > b {
		return 1
	}
	if a < b {
		return -1
	}
	return 0
}

// CarriedCLI is the reduced kxf of an installer (its KXF Updater program), with its hash pinned
// in the installer.
type CarriedCLI struct {
	CLIBuild
	SHA256  string `json:"sha256"`
	Program []byte `json:"-"`
}

func (c CarriedCLI) program() ([]byte, error) {
	sum := sha256.Sum256(c.Program)
	if !strings.EqualFold(hex.EncodeToString(sum[:]), c.SHA256) {
		return nil, errors.New(Text("the kxf in this installer does not match its hash"))
	}
	return c.Program, nil
}

// supersedes reports whether the carried build replaces an installed one. A carried build without
// a version replaces nothing; an installed one without it (before stamps, "dev") is older.
func supersedes(carried, installed CLIBuild) bool {
	if _, ok := CompareCLI(carried, carried); !ok {
		return false
	}
	n, ok := CompareCLI(carried, installed)
	return !ok || n > 0
}

// replaces reports whether the carried KXF program (the updater or the launcher) goes over the one
// at path: when there is none, when what is there is not one, or when it is older. The installed
// file is only read.
func replaces(program []byte, path string) bool {
	old, e := os.ReadFile(path)
	if e != nil {
		return true
	}
	if bytes.Equal(old, program) {
		return false
	}
	if info, e := buildinfo.Read(bytes.NewReader(old)); e != nil || info.Path != runtimePackage {
		return true // damaged, or something else in KXF's own folder
	}
	carried, _ := ParseStamp(program)
	installed, _ := ParseStamp(old)
	return supersedes(carried, installed)
}

// keptPrograms are the programs of the user's folders that were newer than the carried ones and
// stayed: unlike the carried ones, their content was not verified by this installer.
var keptPrograms = map[string]bool{}

// keep records that the program at path stays instead of program.
func keep(path string, program []byte) {
	if b, e := os.ReadFile(path); e == nil && !bytes.Equal(b, program) {
		keptPrograms[path] = true
	}
}

// mayExecute: an installer running as administrator executes nothing that it did not verify and
// that a user can change.
func mayExecute(path string) bool {
	return !keptPrograms[path] || !privileged() || adminOnly(path)
}

// cliHost is the destination computer, as the running installer sees it.
type cliHost struct {
	windows             bool
	privileged          bool // administrator or root: changes only admin-only folders
	userDir, machineDir string
	path                []string
	adminOnly           func(path string) bool
	addPath             func(dir string, machine bool) error
}

func systemCLIHost() cliHost {
	h := cliHost{windows: runtime.GOOS == "windows", privileged: privileged(), path: filepath.SplitList(os.Getenv("PATH")), adminOnly: adminOnly, addPath: addToPath}
	if h.windows {
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			h.userDir = filepath.Join(local, "Programs", "KXF", "bin")
		}
		if pf := os.Getenv("ProgramFiles"); pf != "" {
			h.machineDir = filepath.Join(pf, "KXF", "bin")
		}
		return h
	}
	if home, e := os.UserHomeDir(); e == nil {
		h.userDir = filepath.Join(home, ".local", "bin")
	}
	h.machineDir = "/usr/local/bin"
	return h
}

type cliKind int

const (
	cliUnknown   cliKind = iota // something else named kxf: never touched
	cliDeveloper                // the full developer kxf
	cliRuntime                  // the reduced kxf that installers put in the PATH
)

// inspectCLI reads what the program at path is, without running it.
func inspectCLI(path string) (cliKind, CLIBuild) {
	info, e := os.Stat(path)
	if e != nil || !info.Mode().IsRegular() || info.Size() > maxProgramSize {
		return cliUnknown, CLIBuild{}
	}
	bi, e := buildinfo.ReadFile(path)
	if e != nil {
		return cliUnknown, CLIBuild{}
	}
	kind := cliDeveloper
	switch bi.Path {
	case runtimePackage:
		kind = cliRuntime
	case cliPackage:
	default:
		return cliUnknown, CLIBuild{}
	}
	if data, e := os.ReadFile(path); e == nil {
		if b, ok := ParseStamp(data); ok {
			return kind, b
		}
	}
	var b CLIBuild
	for _, s := range bi.Settings {
		if s.Key == "vcs.time" {
			if t, e := time.Parse(time.RFC3339, s.Value); e == nil {
				b.Commit = t.Unix()
			}
		}
	}
	return kind, b
}

type cliFound struct {
	path  string
	kind  cliKind
	build CLIBuild
}

// find lists every kxf and kaxf of the user's folder, the machine's folder and the PATH.
func (h cliHost) find() []cliFound {
	names := []string{"kxf", "kaxf"}
	if h.windows {
		names = []string{"kxf.exe", "kaxf.exe", "kxf.cmd", "kxf.bat", "kaxf.cmd", "kaxf.bat"}
	}
	var paths []string
	seen := map[string]bool{}
	for _, dir := range append([]string{h.userDir, h.machineDir}, h.path...) {
		dir = strings.Trim(dir, `"`)
		if dir == "" || !filepath.IsAbs(dir) {
			continue
		}
		for _, name := range names {
			p := filepath.Join(dir, name)
			key := p
			if h.windows {
				key = strings.ToLower(p)
			}
			if info, e := os.Lstat(p); e == nil && !info.IsDir() && !seen[key] {
				seen[key], paths = true, append(paths, p)
			}
		}
	}
	var out []cliFound
	for _, p := range paths {
		// An alias (kaxf -> kxf) of another kxf found here follows it.
		if info, e := os.Lstat(p); e == nil && info.Mode()&os.ModeSymlink != 0 {
			if to, e := filepath.EvalSymlinks(p); e == nil && to != p && seen[to] {
				continue
			}
		}
		kind, build := inspectCLI(p)
		out = append(out, cliFound{p, kind, build})
	}
	return out
}

// HasOwnCLI reports whether the user has a kxf that did not come from an installer: the
// elevated part of the setup then does not add another one for the whole machine.
func HasOwnCLI() bool {
	for _, f := range systemCLIHost().find() {
		if f.kind != cliRuntime {
			return true
		}
	}
	return false
}

// CLIReport is what happened to kxf.
type CLIReport struct {
	Changed    []string // updated or installed
	Warnings   []string // what could not be updated, to show to the user
	NeedsAdmin bool     // an older kxf is in a folder only an administrator can change
}

// ApplyCLI brings the reduced kxf of this computer up to the one carried by the installer. found
// says that the unelevated setup saw a kxf of the user's own (HasOwnCLI).
func ApplyCLI(c CarriedCLI, found bool) (r CLIReport) {
	defer func() { // never at the cost of the installation
		if p := recover(); p != nil {
			r.Warnings = append(r.Warnings, fmt.Sprintf(Text("kxf was not updated: %v"), p))
		}
	}()
	return systemCLIHost().apply(c, found)
}

// olderDeveloper: the full kxf of a build is older than the carried one. Builds before stamps
// only say when their source was committed.
func olderDeveloper(carried, installed CLIBuild) bool {
	if installed.Version != "" {
		n, ok := CompareCLI(carried, installed)
		return ok && n > 0
	}
	return installed.Commit != 0 && carried.Commit > installed.Commit
}

func (h cliHost) apply(c CarriedCLI, found bool) (r CLIReport) {
	var program []byte
	load := func() ([]byte, error) {
		var e error
		if program == nil {
			program, e = c.program()
		}
		return program, e
	}
	warn := func(format string, args ...any) {
		r.Warnings = append(r.Warnings, fmt.Sprintf(Text(format), args...))
	}
	put := func(path string) bool {
		b, e := load()
		if e == nil {
			e = replaceProgram(path, b)
		}
		if e != nil {
			warn("kxf at %s was not updated: %v", path, e)
			return false
		}
		r.Changed = append(r.Changed, path)
		return true
	}
	present := found
	for _, f := range h.find() {
		// A reduced kxf in a user folder does not count for the elevated part, which cannot
		// change it: the machine gets its own.
		if f.kind != cliRuntime || !h.privileged || h.adminOnly(f.path) {
			present = true
		}
		switch f.kind {
		case cliUnknown:
			continue
		case cliDeveloper: // never replaced by the reduced one
			if olderDeveloper(c.CLIBuild, f.build) {
				warn("the full kxf at %s is older than version %s and was kept: update it the way it was installed (for example `kxf reinstall cli`)", f.path, c.Version)
			}
			continue
		}
		if !supersedes(c.CLIBuild, f.build) || h.privileged && !h.adminOnly(f.path) {
			continue // the unelevated part of the setup updates the user's folders
		}
		if !h.privileged && h.adminOnly(f.path) {
			r.NeedsAdmin = true
			warn("kxf at %s is older and only an administrator can update it", f.path)
			continue
		}
		put(f.path)
	}
	if present {
		return r
	}
	// None on this computer: for the whole machine when elevated, else for the user.
	dir, name, alias := h.userDir, "kxf", "kaxf"
	if h.privileged {
		dir = h.machineDir
		if dir == "" || !h.adminOnly(filepath.Join(dir, name)) {
			warn("kxf was not installed: %s is not a folder that only an administrator can change", dir)
			return r
		}
	}
	if dir == "" {
		return r
	}
	if h.windows {
		name, alias = name+".exe", alias+".exe"
	}
	if !put(filepath.Join(dir, name)) {
		return r
	}
	link := filepath.Join(dir, alias)
	if _, e := os.Lstat(link); os.IsNotExist(e) {
		if h.windows {
			put(link)
		} else if e = os.Symlink(name, link); e != nil {
			warn("kxf at %s was not updated: %v", link, e)
		}
	}
	if h.windows && h.addPath != nil {
		if e := h.addPath(dir, h.privileged); e != nil {
			warn("kxf was installed in %s, which could not be added to the PATH: %v", dir, e)
		}
	}
	return r
}

// replaceProgram puts program at path atomically: a temporary file beside it is renamed over it.
// Windows refuses that for a running program, which is renamed aside first.
func replaceProgram(path string, program []byte) error {
	dir := filepath.Dir(path)
	if e := os.MkdirAll(dir, 0o755); e != nil {
		return e
	}
	// Leftovers of earlier replacements whose program was still running.
	if old, _ := filepath.Glob(path + ".old-*"); len(old) > 0 {
		for _, p := range old {
			_ = os.Remove(p)
		}
	}
	f, e := os.CreateTemp(dir, ".kxf-new-*") // exclusive: nothing planted there is followed
	if e != nil {
		return e
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	_, e = f.Write(program)
	if e == nil {
		e = f.Chmod(0o755)
		if runtime.GOOS == "windows" {
			e = nil
		}
	}
	if e == nil {
		e = f.Sync()
	}
	if x := f.Close(); e == nil {
		e = x
	}
	if e != nil {
		return e
	}
	if e = os.Rename(tmp, path); e == nil || runtime.GOOS != "windows" {
		return e
	}
	aside := path + ".old-" + strconv.FormatInt(time.Now().UnixNano(), 36)
	if x := os.Rename(path, aside); x != nil {
		return e
	}
	if e = os.Rename(tmp, path); e != nil {
		_ = os.Rename(aside, path)
		return e
	}
	if os.Remove(aside) != nil {
		deleteAtRestart(aside)
	}
	return nil
}
