package envui

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

//go:embed ui
var uiFiles embed.FS

const api = "/api/env-resolver/"

// server gives one project folder to one page. Only 127.0.0.1 is served; the page gets its session cookie by opening
// the launch address, which works once, so the address seen in a process list is useless afterwards.
type server struct {
	dir, asked, lang string
	host             string
	session          string
	http             *http.Server
	done             chan struct{} // the page asked to close
	opened           chan struct{} // the launch address was used
	finish           sync.Once

	mu      sync.Mutex
	code    string
	saved   []string
	pages   int       // open pages (their /alive streams)
	leftAt  time.Time // when the last one went away
	command sync.Mutex
}

func randomToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func newServer(dir, stage, lang string) (*server, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	s := &server{dir: dir, asked: stage, lang: lang, host: listener.Addr().String(), session: randomToken(), code: randomToken(),
		done: make(chan struct{}), opened: make(chan struct{})}
	s.http = &http.Server{Handler: s.handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = s.http.Serve(listener) }()
	return s, nil
}

func (s *server) stop() {
	s.finish.Do(func() { close(s.done) })
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = s.http.Shutdown(ctx)
}

func (s *server) launchURL() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return "http://" + s.host + "/?code=" + s.code
}

func (s *server) savedFiles() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.saved)
}

// cookie names carry the port: cookies of 127.0.0.1 are shared by every port.
func (s *server) cookie() string {
	_, port, _ := net.SplitHostPort(s.host)
	return "kxf-env-" + port
}

func same(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

func (s *server) handler() http.Handler {
	static, _ := fs.Sub(uiFiles, "ui")
	files := http.FileServerFS(static)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		if code := r.URL.Query().Get("code"); code != "" {
			s.mu.Lock()
			valid := s.code != "" && same(code, s.code)
			if valid {
				s.code = ""
				close(s.opened)
			}
			s.mu.Unlock()
			if valid {
				http.SetCookie(w, &http.Cookie{Name: s.cookie(), Value: s.session, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
			}
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		files.ServeHTTP(w, r)
	})
	mux.HandleFunc("GET /locale.js", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/javascript")
		fmt.Fprintf(w, "localStorage.getItem('kaxafirme.locale')||localStorage.setItem('kaxafirme.locale','%s')", language(s.lang)("pt-PT", "en-US"))
	})
	mux.Handle("GET /", files)
	mux.HandleFunc("GET "+api+"project", s.private(s.getProject))
	mux.HandleFunc("GET "+api+"target", s.private(s.getTarget))
	mux.HandleFunc("GET "+api+"alive", s.private(s.alive))
	mux.HandleFunc("POST "+api+"networks", s.private(s.postNetworks))
	mux.HandleFunc("POST "+api+"save", s.private(s.postSave))
	mux.HandleFunc("POST "+api+"close", s.private(func(w http.ResponseWriter, _ *http.Request, _ text) {
		w.WriteHeader(http.StatusNoContent)
		// After the answer is out: closing the window ends the page.
		time.AfterFunc(200*time.Millisecond, func() { s.finish.Do(func() { close(s.done) }) })
	}))
	// The path KaxaFirme's own form uses for "generate the value with a command".
	mux.HandleFunc("POST /api/stacks/env-command", s.private(s.postCommand))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Any other Host is a name that was made to resolve to this computer (DNS rebinding).
		if r.Host != s.host {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; script-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		mux.ServeHTTP(w, r)
	})
}

// private requires the session of the page and, on writes, a JSON request made by the page itself.
func (s *server) private(next func(http.ResponseWriter, *http.Request, text)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		t := language(r.Header.Get("Accept-Language"))
		cookie, err := r.Cookie(s.cookie())
		if err != nil || !same(cookie.Value, s.session) {
			fail(w, http.StatusUnauthorized, errors.New(t("Esta página já não tem acesso ao projeto. Volte a executar kxf env resolve.", "This page no longer has access to the project. Run kxf env resolve again.")))
			return
		}
		if r.Method == http.MethodPost {
			kind, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if origin := r.Header.Get("Origin"); kind != "application/json" || origin != "" && origin != "http://"+s.host {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 2*maxFiles)
		}
		next(w, r, t)
	}
}

func reply(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

func fail(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"message": err.Error()})
}

func decode(w http.ResponseWriter, r *http.Request, into any) bool {
	if err := json.NewDecoder(r.Body).Decode(into); err != nil {
		fail(w, http.StatusBadRequest, err)
		return false
	}
	return true
}

func (s *server) getProject(w http.ResponseWriter, _ *http.Request, t text) {
	template, err := readProjectFile(s.dir, templateFile, t)
	if errors.Is(err, errMissing) {
		err = errors.New(t("O projeto já não tem .env.template.", "The project no longer has a .env.template."))
	}
	var files map[string]string
	if err == nil {
		files, err = templateFiles(s.dir, template, t)
	}
	if err != nil {
		fail(w, http.StatusUnprocessableEntity, err)
		return
	}
	name, stage, stages := readManifest(s.dir)
	if s.asked != "" {
		if stage = s.asked; !slices.Contains(stages, stage) {
			stages = append(stages, stage)
		}
	} else if !slices.Contains(stages, stage) {
		stage = stages[0]
	}
	type item struct {
		Stage  string `json:"stage"`
		File   string `json:"file"`
		Exists bool   `json:"exists"`
	}
	list := make([]item, 0, len(stages))
	for _, name := range stages {
		current, err := readTarget(s.dir, name, t)
		list = append(list, item{name, current.File, current.Exists || err != nil})
	}
	reply(w, map[string]any{"directory": s.dir, "project": name, "template": template, "files": files, "stages": list, "stage": stage})
}

func (s *server) getTarget(w http.ResponseWriter, r *http.Request, t text) {
	stage := r.URL.Query().Get("stage")
	if !validStage(stage) {
		fail(w, http.StatusBadRequest, errors.New(t("Stage inválido.", "Invalid stage.")))
		return
	}
	out, err := readTarget(s.dir, stage, t)
	if err != nil {
		fail(w, http.StatusUnprocessableEntity, err)
		return
	}
	reply(w, out)
}

func (s *server) postSave(w http.ResponseWriter, r *http.Request, t text) {
	var in struct{ Stage, Content, Revision string }
	if !decode(w, r, &in) {
		return
	}
	if !validStage(in.Stage) || strings.TrimSpace(in.Content) == "" || strings.ContainsRune(in.Content, 0) {
		fail(w, http.StatusBadRequest, errors.New(t("Pedido inválido.", "Invalid request.")))
		return
	}
	out, err := writeTarget(s.dir, in.Stage, in.Content, in.Revision, t)
	if errors.Is(err, errChanged) {
		fail(w, http.StatusConflict, errors.New(out.File+t(" foi alterado entretanto e não foi substituído. Mude de stage e volte, para o ler de novo.", " was changed in the meantime and was not replaced. Switch to another stage and back to read it again.")))
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	s.mu.Lock()
	if !slices.Contains(s.saved, out.File) {
		s.saved = append(s.saved, out.File)
	}
	s.mu.Unlock()
	reply(w, out)
}

// alive stays open while the page is: a browser tab has no process to wait for.
func (s *server) alive(w http.ResponseWriter, r *http.Request, _ text) {
	s.mu.Lock()
	s.pages++
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.pages--
		s.leftAt = time.Now()
		s.mu.Unlock()
	}()
	w.Header().Set("Content-Type", "text/event-stream")
	fmt.Fprint(w, ": kxf\n\n")
	_ = http.NewResponseController(w).Flush()
	select {
	case <-r.Context().Done():
	case <-s.done:
	}
}

// waitPage returns when the page asked to close, went away (a reload comes back in time) or ctx ended.
func (s *server) waitPage(ctx context.Context) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.done:
			return
		case <-tick.C:
			s.mu.Lock()
			gone := s.pages == 0 && !s.leftAt.IsZero() && time.Since(s.leftAt) > 8*time.Second
			s.mu.Unlock()
			if gone {
				return
			}
		}
	}
}
