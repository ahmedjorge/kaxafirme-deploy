package binary

import (
	"bufio"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// The KXF control contract (kxf-control/1): every Go binary built by kxf bin carries a small
// runtime (templates/control.go.txt) that listens on the socket named by KXF_CONTROL and
// answers hello, status, stop, reload, focus and logs. kxf build --start and the KXF
// Launcher set KXF_CONTROL; kxf uses it to stop an instance gracefully before replacing it.

//go:embed templates/control.go.txt
var controlTemplate string

// controlOverlay writes the control runtime for the package in pkgDir and returns the
// `go build -overlay` file that adds it, or "" when the package is not a Go main package,
// the target disabled it (control: false) or it already declares the runtime.
func controlOverlay(tmp, pkgDir string, c Config, target, v string) (string, error) {
	if t := c.Bin.Targets[target]; t.Control != nil && !*t.Control {
		return "", nil
	}
	pkgs, err := parser.ParseDir(token.NewFileSet(), pkgDir, func(fi os.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, parser.SkipObjectResolution)
	if err != nil {
		return "", nil // not a plain Go package: the build decides
	}
	main, ok := pkgs["main"]
	if !ok {
		return "", nil
	}
	hook := "_ = cmd"
	if declares(main.Files, "kxfControl") {
		hook = "hooked, handled = kxfControl(cmd)"
	}
	if declares(main.Files, "kxfctlHandle") {
		return "", nil
	}
	src := strings.NewReplacer("{{package}}", "main", "{{hook}}", hook, "{{project}}", strconv.Quote(c.Project),
		"{{target}}", strconv.Quote(target), "{{version}}", strconv.Quote(v)).Replace(controlTemplate)
	file := filepath.Join(tmp, "kxf_control_gen.go")
	if err = os.WriteFile(file, []byte(src), 0o644); err != nil {
		return "", err
	}
	abs, err := filepath.Abs(filepath.Join(pkgDir, "kxf_control_gen.go"))
	if err != nil {
		return "", err
	}
	data, _ := json.Marshal(map[string]any{"Replace": map[string]string{abs: file}})
	overlay := filepath.Join(tmp, "kxf-overlay.json")
	return overlay, os.WriteFile(overlay, data, 0o644)
}

// declares reports whether package main declares a top-level function name.
func declares(files map[string]*ast.File, name string) bool {
	for _, f := range files {
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == name {
				return true
			}
		}
	}
	return false
}

// controlSocket is the KXF_CONTROL socket of a --start instance of a target.
func controlSocket(dir, target string, p Platform) string {
	return strings.TrimSuffix(startSocket(dir, target, p), ".sock") + ".ctl"
}

// controlRequest sends one command to a program's control socket and returns its data.
func controlRequest(sock, cmd string, timeout time.Duration) (json.RawMessage, error) {
	conn, err := net.DialTimeout("unix", sock, 2*time.Second)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))
	if err = json.NewEncoder(conn).Encode(map[string]string{"cmd": cmd}); err != nil {
		return nil, err
	}
	line, err := bufio.NewReader(conn).ReadBytes('\n')
	if err != nil {
		return nil, err
	}
	var reply struct {
		OK    bool            `json:"ok"`
		Data  json.RawMessage `json:"data"`
		Error string          `json:"error"`
	}
	if err = json.Unmarshal(line, &reply); err != nil {
		return nil, err
	}
	if !reply.OK {
		return nil, &appError{reply.Error}
	}
	return reply.Data, nil
}

// gracefulStop asks the program to stop through its control socket and waits for it.
func gracefulStop(sock string, pid int, wait time.Duration) bool {
	if _, err := controlRequest(sock, "stop", 5*time.Second); err != nil {
		return false
	}
	deadline := time.Now().Add(wait)
	for time.Now().Before(deadline) {
		if !processAlive(pid) {
			return true
		}
		time.Sleep(100 * time.Millisecond)
	}
	return !processAlive(pid)
}

// controlCommand is `kxf bin control TARGET CMD`: sends CMD to the --start instance of
// TARGET on this computer and prints the answer.
func controlCommand(dir string, c Config, names []string, out interface{ Write([]byte) (int, error) }) error {
	if len(names) != 2 {
		return errors.New(tr("usage: kxf bin control TARGET hello|status|stop|reload|focus|logs"))
	}
	if _, ok := c.Bin.Targets[names[0]]; !ok {
		return fmt.Errorf(tr("unknown target %q; quote '*' to prevent shell expansion"), names[0])
	}
	host := hostPlatform()
	data, err := controlRequest(controlSocket(dir, names[0], host), names[1], 30*time.Second)
	var refused *appError
	if errors.As(err, &refused) {
		return fmt.Errorf(tr("%s answered: %s"), names[0], refused.msg)
	}
	if err != nil {
		return fmt.Errorf(tr("%s does not answer on its control socket: %w"), names[0], err)
	}
	if len(data) == 0 {
		data = json.RawMessage(`{}`)
	}
	var pretty any
	_ = json.Unmarshal(data, &pretty)
	b, _ := json.MarshalIndent(pretty, "", "  ")
	fmt.Fprintln(out, string(b))
	return nil
}

func hostPlatform() Platform { return Platform{OS: runtime.GOOS, Arch: runtime.GOARCH} }

// appError is a refusal answered by the program (unsupported, unknown command).
type appError struct{ msg string }

func (e *appError) Error() string { return e.msg }
