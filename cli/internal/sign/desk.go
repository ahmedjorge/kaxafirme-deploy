package sign

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// deskRoots lists where KaxaFirme Desk (the native, Docker-free installation) may live.
func deskRoots(getenv func(string) string) []string {
	var roots []string
	if r := getenv("KAXAFIRME_ROOT"); r != "" {
		roots = append(roots, r)
	}
	if runtime.GOOS == "windows" {
		if pf := getenv("ProgramFiles"); pf != "" {
			roots = append(roots, filepath.Join(pf, "KaxaFirme Desk"))
		}
		return roots
	}
	roots = append(roots, "/opt/kaxafirme-desk")
	if h, err := os.UserHomeDir(); err == nil {
		roots = append(roots, filepath.Join(h, ".local", "opt", "kaxafirme-desk"))
	}
	return roots
}

// deskState mirrors desk/launcher/paths.go defaultState.
func deskState(root string, getenv func(string) string) string {
	if b, err := os.ReadFile(filepath.Join(root, "config", "state-dir")); err == nil {
		if v := strings.TrimSpace(strings.SplitN(strings.TrimSpace(string(b)), "\n", 2)[0]); v != "" {
			return v
		}
	}
	if runtime.GOOS == "windows" {
		if pd := getenv("ProgramData"); pd != "" {
			return filepath.Join(pd, "KaxaFirme")
		}
		return filepath.Join(root, "state")
	}
	if x := getenv("XDG_DATA_HOME"); x != "" {
		return filepath.Join(x, "kaxafirme-desk")
	}
	if h, err := os.UserHomeDir(); err == nil {
		return filepath.Join(h, ".local", "share", "kaxafirme-desk")
	}
	return filepath.Join(root, "state")
}

func readEnvFile(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := map[string]string{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		if len(v) >= 2 && (v[0] == '"' && v[len(v)-1] == '"' || v[0] == '\'' && v[len(v)-1] == '\'') {
			v = v[1 : len(v)-1]
		}
		out[strings.TrimSpace(k)] = v
	}
	return out, scanner.Err()
}

// deskClient returns (nil, nil) when no running Desk installation exists, so the caller keeps
// its own diagnostic. Like the Docker bridge it creates a short-lived, product-scoped token
// inside the backend runtime; reading the installation secrets is the administrative proof.
func deskClient(product, token string, timeout time.Duration) (*client, error) {
	return findDesk(product, token, timeout, os.Getenv, deskReachable)
}

func deskReachable() bool {
	conn, err := net.DialTimeout("tcp", "127.0.0.1:3150", 2*time.Second)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

func findDesk(product, token string, timeout time.Duration, getenv func(string) string, reachable func() bool) (*client, error) {
	var root string
	for _, r := range deskRoots(getenv) {
		if _, err := os.Stat(filepath.Join(r, "backend", "dist", "src", "main.js")); err == nil {
			root = r
			break
		}
	}
	if root == "" || !reachable() {
		return nil, nil
	}
	state := deskState(root, getenv)
	secrets, err := readEnvFile(filepath.Join(state, "secrets.env"))
	if err != nil {
		if errors.Is(err, os.ErrPermission) {
			return nil, errors.New(signText("KaxaFirme Desk found, but its secrets are not readable by this user; run as the service user or set KXF_URL and KXF_SIGN_TOKEN"))
		}
		return nil, errors.New(signText("KaxaFirme Desk found, but its secrets.env could not be read; set KXF_URL and KXF_SIGN_TOKEN"))
	}
	if secrets["POSTGRES_PASSWORD"] == "" {
		return nil, errors.New(signText("KaxaFirme Desk found, but its secrets.env could not be read; set KXF_URL and KXF_SIGN_TOKEN"))
	}
	node := filepath.Join(root, "deps", "node", "bin", "node")
	if runtime.GOOS == "windows" {
		node = filepath.Join(root, "deps", "node", "node.exe")
	}
	user, db := secrets["POSTGRES_USER"], secrets["POSTGRES_DB"]
	if user == "" {
		user = "kaxafirme"
	}
	if db == "" {
		db = "kaxafirme"
	}
	env := append(os.Environ(), "PORT=3150", "DATABASE_URL=postgresql://"+user+":"+secrets["POSTGRES_PASSWORD"]+"@127.0.0.1:3151/"+db+"?sslmode=disable")
	run := func(ctx context.Context, input []byte) ([]byte, error) {
		cmd := exec.CommandContext(ctx, node, "-e", localRequest)
		cmd.Dir = filepath.Join(root, "backend")
		cmd.Env = env
		cmd.Stdin = bytes.NewReader(input)
		return cmd.Output() // stderr is discarded: it may contain the database URL
	}
	transport := &dockerTransport{run: run, product: product, token: token, timeout: timeout}
	return &client{base: "http://kxf.local", local: true, http: &http.Client{Transport: transport, Timeout: timeout}}, nil
}
