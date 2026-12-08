package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestMain: o próprio binário de teste faz de "serviço falso" quando FAKE_SERVICE está definido
// (escuta numa porta, ou termina com o código pedido), o que permite testar o supervisor real sem binários externos.
func TestMain(m *testing.M) {
	if mode := os.Getenv("FAKE_SERVICE"); mode != "" {
		switch mode {
		case "listen":
			l, err := net.Listen("tcp", os.Getenv("FAKE_ADDR"))
			if err != nil {
				os.Exit(3)
			}
			if f := os.Getenv("FAKE_MARK"); f != "" {
				os.WriteFile(f, []byte(os.Getenv("FAKE_SECRET")+"|"+os.Getenv("SUPERVISOR_ONLY")), 0o644)
			}
			for {
				c, err := l.Accept()
				if err == nil {
					c.Close()
				}
			}
		case "exit0":
			if f := os.Getenv("FAKE_MARK"); f != "" {
				b, _ := os.ReadFile(f)
				os.WriteFile(f, append(b, []byte("x")...), 0o644)
			}
			os.Exit(0)
		case "exit1":
			os.Exit(1)
		case "stdin":
			var s string
			fmt.Scanln(&s)
			os.WriteFile(os.Getenv("FAKE_MARK"), []byte(s), 0o644)
			os.Exit(0)
		}
	}
	os.Exit(m.Run())
}

func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}

func build(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "sv")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return bin
}

func writeCfg(t *testing.T, dir string, cfg map[string]any) string {
	t.Helper()
	b, _ := json.Marshal(cfg)
	p := filepath.Join(dir, "sv.json")
	os.WriteFile(p, b, 0o644)
	return p
}

func wait(t *testing.T, cond func() bool, what string) {
	t.Helper()
	for i := 0; i < 100; i++ {
		if cond() {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("timeout: %s", what)
}

func TestSupervisorLifecycle(t *testing.T) {
	self, _ := os.Executable()
	dir := t.TempDir()
	svc, gw := freeAddr(t), freeAddr(t)
	mark, once := filepath.Join(dir, "mark"), filepath.Join(dir, "once")
	stopFile := filepath.Join(dir, "stop")
	pwMark := filepath.Join(dir, "pw")
	cfg := writeCfg(t, dir, map[string]any{
		"root": dir,
		"procs": []map[string]any{
			{"name": "init", "cmd": self, "oneShot": true, "skipIfExists": "${DATA}/done", "env": map[string]string{"FAKE_SERVICE": "exit0", "FAKE_MARK": once}},
			{"name": "stdin", "cmd": self, "oneShot": true, "stdin": "${SECRET_PW}\n", "env": map[string]string{"FAKE_SERVICE": "stdin", "FAKE_MARK": pwMark}},
			{"name": "svc", "cmd": self, "waitTcp": svc, "env": map[string]string{"FAKE_SERVICE": "listen", "FAKE_ADDR": svc, "FAKE_MARK": mark, "FAKE_SECRET": "${SECRET_PW}"}},
			{"name": "off", "cmd": "/nonexistent", "when": "ENABLE_OFF"},
			{"name": "optional", "cmd": "/nonexistent-optional", "optional": true},
			{"name": "reuse", "cmd": "/nonexistent", "skipIfTcp": svc},
		},
		"gateway": map[string]any{"listen": gw, "static": dir, "routes": []map[string]string{{"prefix": "/api/", "target": "http://" + svc}}},
	})
	os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html>spa</html>"), 0o644)
	cmd := exec.Command(build(t), "-config", cfg)
	cmd.Env = append(os.Environ(), "SECRET_PW=s3cr3t", "SUPERVISOR_ONLY=leak", "KAXAFIRME_STOP_FILE="+stopFile, "KAXAFIRME_DATA="+filepath.Join(dir, "d"), "KAXAFIRME_STATE="+dir)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	defer cmd.Process.Kill()

	get := func(path, host string) (int, string) {
		req, _ := http.NewRequest("GET", "http://"+gw+path, nil)
		if host != "" {
			req.Host = host
		}
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			return 0, ""
		}
		defer r.Body.Close()
		b := make([]byte, 64)
		n, _ := r.Body.Read(b)
		return r.StatusCode, string(b[:n])
	}
	wait(t, func() bool { c, _ := get("/gateway-health", ""); return c == 200 }, "gateway")

	if b, _ := os.ReadFile(once); string(b) != "x" {
		t.Errorf("oneShot devia correr uma vez, marca=%q", b)
	}
	if b, _ := os.ReadFile(pwMark); string(b) != "s3cr3t" {
		t.Errorf("stdin esperado s3cr3t, obtido %q", b)
	}
	// ambiente: o serviço sem "inherit" vê o env explícito (expandido) mas NÃO o do supervisor
	if b, _ := os.ReadFile(mark); string(b) != "s3cr3t|" {
		t.Errorf("ambiente do serviço = %q (esperado s3cr3t| — sem vazar SUPERVISOR_ONLY)", b)
	}
	if code, body := get("/", ""); code != 200 || !strings.Contains(body, "spa") {
		t.Errorf("estático: %d %q", code, body)
	}
	if code, _ := get("/rota/spa/profunda", ""); code != 200 {
		t.Errorf("fallback SPA: %d", code)
	}
	if code, _ := get("/gateway-health", "evil.example.com"); code != http.StatusMisdirectedRequest {
		t.Errorf("Host externo devia ser recusado, obtido %d", code)
	}
	os.WriteFile(stopFile, nil, 0o644)
	select {
	case err := <-exited:
		if err != nil {
			t.Errorf("paragem pedida devia sair com 0: %v", err)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("supervisor não parou com o ficheiro de paragem")
	}
	if c, err := net.DialTimeout("tcp", svc, 500*time.Millisecond); err == nil {
		c.Close()
		t.Error("serviço continuou vivo depois da paragem")
	}
}

func TestSupervisorFailsWhenCriticalOneShotFails(t *testing.T) {
	self, _ := os.Executable()
	dir := t.TempDir()
	cfg := writeCfg(t, dir, map[string]any{"root": dir, "procs": []map[string]any{
		{"name": "bad", "cmd": self, "oneShot": true, "env": map[string]string{"FAKE_SERVICE": "exit1"}},
	}, "gateway": map[string]any{"listen": freeAddr(t), "static": dir}})
	err := exec.Command(build(t), "-config", cfg).Run()
	if err == nil {
		t.Fatal("esperava saída diferente de zero")
	}
}

func TestSupervisorCheckAndDependsOn(t *testing.T) {
	dir := t.TempDir()
	cfg := writeCfg(t, dir, map[string]any{"procs": []map[string]any{{"name": "a", "cmd": "x", "dependsOn": []string{"b"}}, {"name": "b", "cmd": "x"}}})
	if err := exec.Command(build(t), "-check", "-config", cfg).Run(); err == nil {
		t.Fatal("dependência para um processo posterior devia falhar")
	}
}
