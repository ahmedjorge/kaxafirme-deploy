// kaxafirme-supervisor: arranca, vigia e para os processos nativos do KaxaFirme Desk (sem Docker)
// e serve o frontend estático + proxy reverso (substitui o nginx do contentor "frontend").
//
// Tudo escuta apenas em 127.0.0.1. A configuração é um JSON (config/supervisor.json) com
// ${ROOT}, ${DATA}, ${EXE} e variáveis de ambiente (${VAR} ou ${VAR:-omissão}).
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

type Proc struct {
	Name         string            `json:"name"`
	Cmd          string            `json:"cmd"`
	Args         []string          `json:"args"`
	Dir          string            `json:"dir"`
	Env          map[string]string `json:"env"`
	Inherit      bool              `json:"inherit"`      // herda todo o ambiente do supervisor (segredos incluídos); por omissão só o essencial
	Stdin        string            `json:"stdin"`        // texto enviado ao stdin
	Cleanup      []string          `json:"cleanup"`      // ficheiros apagados depois de o processo oneShot terminar (ex.: palavra-passe do initdb)
	WaitTCP      string            `json:"waitTcp"`      // host:port que deve responder antes de seguir
	OneShot      bool              `json:"oneShot"`      // tem de terminar com código 0
	DependsOn    []string          `json:"dependsOn"`    // têm de vir antes na lista
	SkipIfExists string            `json:"skipIfExists"` // salta se este caminho existir (ex.: PG_VERSION)
	SkipIfTCP    string            `json:"skipIfTcp"`    // salta se este host:port já responde (serviço já a correr)
	When         string            `json:"when"`         // só arranca se a variável de ambiente indicada for "true"
	Optional     bool              `json:"optional"`     // falhar/terminar não derruba o resto
	Stop         []string          `json:"stop"`         // comando de paragem graciosa (ex.: pg_ctl stop); registado também para oneShot
}

type Route struct {
	Prefix string `json:"prefix"`
	Target string `json:"target"`
}

type Config struct {
	Root    string   `json:"root"`
	Data    string   `json:"data"`
	Mkdirs  []string `json:"mkdirs"` // criados (0700) antes de arrancar
	Procs   []Proc   `json:"procs"`
	Gateway struct {
		Listen string  `json:"listen"`
		Static string  `json:"static"`
		Routes []Route `json:"routes"`
	} `json:"gateway"`
}

// baseEnvKeys: o único ambiente que processos sem "inherit" recebem.
var baseEnvKeys = []string{"PATH", "HOME", "USER", "USERNAME", "LOGNAME", "LANG", "LC_ALL", "TZ", "TMP", "TEMP", "TMPDIR",
	"SYSTEMROOT", "SystemRoot", "SystemDrive", "COMSPEC", "PATHEXT", "WINDIR", "ProgramData", "ProgramFiles", "USERPROFILE",
	"APPDATA", "LOCALAPPDATA", "XDG_RUNTIME_DIR", "XDG_DATA_HOME", "XDG_CONFIG_HOME", "XDG_STATE_HOME"}

func exeSuffix() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}

type expander struct{ root, data, state string }

// tmpRoot: diretório temporário dedicado do backend. O backend só limpa raízes sob /tmp, /var/tmp ou /dev/shm,
// por isso em Linux fica em /tmp/kaxafirme-desk-<uid>; em Windows dentro dos dados.
func (e expander) tmpRoot() string {
	if runtime.GOOS == "windows" {
		return filepath.Join(e.data, "tmp")
	}
	return fmt.Sprintf("/tmp/kaxafirme-desk-%d", os.Getuid())
}

func (e expander) node() string {
	if runtime.GOOS == "windows" {
		return filepath.Join(e.root, "deps", "node", "node.exe")
	}
	return filepath.Join(e.root, "deps", "node", "bin", "node")
}

func (e expander) lookup(k string) string {
	name, def, hasDef := strings.Cut(k, ":-")
	switch name {
	case "ROOT":
		return e.root
	case "DATA":
		return e.data
	case "ROOT_SLASH":
		return filepath.ToSlash(e.root)
	case "STATE":
		return e.state
	case "EXE":
		return exeSuffix()
	case "NODE":
		return e.node()
	case "TMPROOT":
		return e.tmpRoot()
	case "PATHSEP":
		return string(os.PathListSeparator)
	}
	if v := os.Getenv(name); v != "" {
		return v
	}
	if hasDef {
		return def
	}
	return ""
}

func (e expander) expand(s string) string { return os.Expand(s, e.lookup) }

func waitTCP(addr string, d time.Duration) error {
	end := time.Now().Add(d)
	for time.Now().Before(end) {
		if c, err := net.DialTimeout("tcp", addr, time.Second); err == nil {
			c.Close()
			return nil
		}
		time.Sleep(400 * time.Millisecond)
	}
	return fmt.Errorf("timeout a aguardar %s", addr)
}

// prefixWriter acrescenta "[nome] " a cada linha, para o log único dos serviços ser legível.
type prefixWriter struct {
	mu     *sync.Mutex
	out    io.Writer
	prefix string
	buf    []byte
}

func (w *prefixWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.buf = append(w.buf, p...)
	for {
		i := strings.IndexByte(string(w.buf), '\n')
		if i < 0 {
			break
		}
		fmt.Fprintf(w.out, "%s%s\n", w.prefix, strings.TrimRight(string(w.buf[:i]), "\r"))
		w.buf = w.buf[i+1:]
	}
	return len(p), nil
}

func hostAllowed(h string, extra []string) bool {
	host := h
	if hh, _, err := net.SplitHostPort(h); err == nil {
		host = hh
	}
	host = strings.Trim(strings.ToLower(host), "[]")
	switch host {
	case "localhost", "127.0.0.1", "::1":
		return true
	}
	for _, e := range extra {
		if strings.EqualFold(strings.TrimSpace(e), host) {
			return true
		}
	}
	return false
}

func gateway(cfg *Config, ex expander) (*http.Server, error) {
	mux := http.NewServeMux()
	for _, r := range cfg.Gateway.Routes {
		u, err := url.Parse(ex.expand(r.Target))
		if err != nil {
			return nil, err
		}
		rp := httputil.NewSingleHostReverseProxy(u)
		rp.FlushInterval = -1 // SSE / http-stream do Centrifugo sem buffering
		orig := rp.Director
		rp.Director = func(req *http.Request) {
			host := req.Host
			orig(req)
			req.Header.Set("X-Forwarded-Host", host)
			req.Header.Set("X-Forwarded-Proto", "http")
		}
		mux.Handle(r.Prefix, rp)
	}
	static := ex.expand(cfg.Gateway.Static)
	fs := http.FileServer(http.Dir(static))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		p := filepath.Join(static, filepath.Clean("/"+r.URL.Path))
		if st, err := os.Stat(p); err != nil || st.IsDir() {
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeFile(w, r, filepath.Join(static, "index.html"))
			return
		} // SPA fallback
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		fs.ServeHTTP(w, r)
	})
	mux.HandleFunc("/gateway-health", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(`{"status":"ok"}`)) })
	extra := strings.Split(os.Getenv("KAXAFIRME_ALLOWED_HOSTS"), ",")
	// Proteção contra DNS rebinding: só aceita pedidos cujo Host seja local (ou explicitamente permitido).
	guard := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !hostAllowed(r.Host, extra) {
			http.Error(w, "host não permitido", http.StatusMisdirectedRequest)
			return
		}
		mux.ServeHTTP(w, r)
	})
	return &http.Server{Addr: ex.expand(cfg.Gateway.Listen), Handler: guard, ReadHeaderTimeout: 15 * time.Second}, nil
}

type running struct {
	p    Proc
	cmd  *exec.Cmd
	done chan struct{} // fechado quando o processo termina
}

func baseCmdEnv(p Proc, ex expander) []string {
	var env []string
	if p.Inherit {
		env = os.Environ()
	} else {
		for _, k := range baseEnvKeys {
			if v, ok := os.LookupEnv(k); ok {
				env = append(env, k+"="+v)
			}
		}
	}
	for k, v := range p.Env {
		env = append(env, k+"="+ex.expand(v))
	}
	return env
}

func buildCmd(p Proc, ex expander, out io.Writer, mu *sync.Mutex) *exec.Cmd {
	args := make([]string, len(p.Args))
	for i, a := range p.Args {
		args[i] = ex.expand(a)
	}
	c := exec.Command(ex.expand(p.Cmd), args...)
	c.Dir = ex.expand(p.Dir)
	c.Env = baseCmdEnv(p, ex)
	if p.Stdin != "" {
		c.Stdin = strings.NewReader(ex.expand(p.Stdin))
	}
	pw := &prefixWriter{mu: mu, out: out, prefix: "[" + p.Name + "] "}
	c.Stdout, c.Stderr = pw, pw
	prepare(c)
	return c
}

func main() {
	cfgPath := flag.String("config", "config/supervisor.json", "ficheiro de configuração")
	check := flag.Bool("check", false, "só valida a configuração e termina")
	flag.Parse()
	raw, err := os.ReadFile(*cfgPath)
	if err != nil {
		log.Fatal(err)
	}
	var cfg Config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		log.Fatal(err)
	}
	root := cfg.Root
	if v := os.Getenv("KAXAFIRME_ROOT"); v != "" {
		root = v
	}
	if root == "" || strings.Contains(root, "${") { // template não substituído: usa o diretório atual
		root, _ = os.Getwd()
	}
	data := cfg.Data
	if v := os.Getenv("KAXAFIRME_DATA"); v != "" {
		data = v
	}
	if data == "" {
		data = filepath.Join(root, "data")
	}
	state := os.Getenv("KAXAFIRME_STATE")
	if state == "" {
		state = filepath.Dir(data)
	}
	ex := expander{root: root, data: data, state: state}
	os.MkdirAll(ex.tmpRoot(), 0o700)
	for _, d := range cfg.Mkdirs {
		os.MkdirAll(ex.expand(d), 0o700)
	}
	seen := map[string]bool{}
	for _, p := range cfg.Procs {
		for _, d := range p.DependsOn {
			if !seen[d] {
				log.Fatalf("%s depende de %s, que tem de vir antes", p.Name, d)
			}
		}
		seen[p.Name] = true
	}
	if *check {
		fmt.Printf("configuração válida: %d processos\n", len(cfg.Procs))
		return
	}

	log.SetFlags(log.LstdFlags)
	var mu sync.Mutex
	ctx, stopAll := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopAll()

	var started []running
	var wg sync.WaitGroup
	var failed atomic.Bool
	shuttingDown := func() bool { return ctx.Err() != nil }
	fatal := func(format string, a ...any) {
		log.Printf(format, a...)
		shutdown(started, ex, &mu)
		wg.Wait()
		os.Exit(1)
	}

	for _, p := range cfg.Procs {
		if p.When != "" && os.Getenv(p.When) != "true" {
			log.Printf("[%s] desativado (%s != true)", p.Name, p.When)
			continue
		}
		if p.SkipIfExists != "" {
			if _, err := os.Stat(ex.expand(p.SkipIfExists)); err == nil {
				log.Printf("[%s] já feito (%s existe)", p.Name, ex.expand(p.SkipIfExists))
				continue
			}
		}
		if p.SkipIfTCP != "" {
			if c, err := net.DialTimeout("tcp", ex.expand(p.SkipIfTCP), time.Second); err == nil {
				c.Close()
				log.Printf("[%s] já em execução (%s); a reutilizar", p.Name, ex.expand(p.SkipIfTCP))
				if len(p.Stop) > 0 {
					started = append(started, running{p: p, cmd: &exec.Cmd{Env: baseCmdEnv(p, ex)}})
				}
				continue
			}
		}
		if shuttingDown() {
			break
		}
		c := buildCmd(p, ex, os.Stdout, &mu)
		log.Printf("[%s] a iniciar", p.Name)
		if err := c.Start(); err != nil {
			if p.Optional {
				log.Printf("[%s] não arrancou (opcional): %v", p.Name, err)
				continue
			}
			fatal("[%s] %v", p.Name, err)
		}
		if p.OneShot {
			err := c.Wait()
			for _, f := range p.Cleanup {
				os.Remove(ex.expand(f))
			}
			if err != nil {
				if p.Optional {
					log.Printf("[%s] falhou (opcional): %v", p.Name, err)
					continue
				}
				fatal("[%s] falhou: %v", p.Name, err)
			}
			if len(p.Stop) > 0 { // ex.: pg_ctl start — o serviço fica fora do supervisor, mas é parado por ele
				started = append(started, running{p: p, cmd: c})
			}
			if p.WaitTCP != "" {
				if err := waitTCP(ex.expand(p.WaitTCP), 120*time.Second); err != nil {
					fatal("[%s] %v", p.Name, err)
				}
			}
			continue
		}
		done := make(chan struct{})
		started = append(started, running{p, c, done})
		wg.Add(1)
		go func(p Proc, c *exec.Cmd) {
			defer wg.Done()
			err := c.Wait()
			close(done)
			if shuttingDown() {
				return
			}
			log.Printf("[%s] terminou: %v", p.Name, err)
			if !p.Optional {
				failed.Store(true)
				stopAll()
			}
		}(p, c)
		if p.WaitTCP != "" {
			if err := waitTCP(ex.expand(p.WaitTCP), 120*time.Second); err != nil {
				if p.Optional {
					log.Printf("[%s] %v (opcional)", p.Name, err)
					continue
				}
				fatal("[%s] %v", p.Name, err)
			}
		}
	}

	// Paragem pedida pelo launcher (funciona igual em Windows e Linux, sem sinais).
	if sf := os.Getenv("KAXAFIRME_STOP_FILE"); sf != "" {
		go func() {
			for ctx.Err() == nil {
				if _, err := os.Stat(sf); err == nil {
					log.Print("paragem pedida")
					stopAll()
					return
				}
				time.Sleep(500 * time.Millisecond)
			}
		}()
	}

	var srv *http.Server
	if !shuttingDown() {
		srv, err = gateway(&cfg, ex)
		if err != nil {
			fatal("gateway: %v", err)
		}
		go func() {
			log.Printf("gateway em %s", srv.Addr)
			if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Printf("gateway: %v", err)
				stopAll()
			}
		}()
	}
	<-ctx.Done()
	log.Print("a parar…")
	if srv != nil {
		sc, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		srv.Shutdown(sc)
		cancel()
	}
	shutdown(started, ex, &mu)
	wg.Wait()
	log.Print("parado")
	if failed.Load() {
		os.Exit(1)
	}
}

// shutdown pára os processos em ordem inversa: comando de paragem próprio (se existir) ou sinal gracioso, depois kill.
func shutdown(rs []running, ex expander, _ *sync.Mutex) {
	for i := len(rs) - 1; i >= 0; i-- {
		r := rs[i]
		if r.done != nil && r.cmd.Process == nil {
			continue
		}
		log.Printf("[%s] a parar", r.p.Name)
		if len(r.p.Stop) > 0 {
			args := make([]string, len(r.p.Stop)-1)
			for j, a := range r.p.Stop[1:] {
				args[j] = ex.expand(a)
			}
			sc := exec.Command(ex.expand(r.p.Stop[0]), args...)
			sc.Env = r.cmd.Env
			prepare(sc)
			if err := sc.Run(); err != nil {
				log.Printf("[%s] paragem graciosa falhou: %v", r.p.Name, err)
			}
		} else if r.cmd.Process != nil {
			terminate(r.cmd.Process)
		}
		if r.done == nil {
			continue // serviço fora do supervisor: o comando de paragem já correu
		}
		select {
		case <-r.done:
		case <-time.After(25 * time.Second):
			log.Printf("[%s] sem resposta; a forçar", r.p.Name)
			r.cmd.Process.Kill()
		}
	}
}
