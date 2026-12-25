package envui

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

var pt = language("pt-PT")

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func start(t *testing.T, dir, stage string) *server {
	t.Helper()
	s, err := newServer(dir, stage, "pt-PT")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.stop)
	return s
}

// page is a client that opened the launch address, as the window does.
func page(t *testing.T, s *server) *http.Client {
	t.Helper()
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar, Timeout: 10 * time.Second}
	r, err := c.Get(s.launchURL())
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	if body, _ := io.ReadAll(r.Body); r.StatusCode != 200 || !strings.Contains(string(body), "app.js") {
		t.Fatalf("page: %d %.200s", r.StatusCode, body)
	}
	return c
}

func call(t *testing.T, c *http.Client, s *server, method, path string, in, out any) int {
	t.Helper()
	body, _ := json.Marshal(in)
	r, _ := http.NewRequest(method, "http://"+s.host+path, bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	res, err := c.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if out != nil {
		_ = json.NewDecoder(res.Body).Decode(out)
	}
	return res.StatusCode
}

func TestArguments(t *testing.T) {
	if o, err := parseArgs([]string{"prod", "--dir=/x", "--browser"}, pt); err != nil || o != (options{stage: "prod", dir: "/x", browser: true}) {
		t.Fatalf("%+v %v", o, err)
	}
	for _, args := range [][]string{{"--dir"}, {"--nope"}, {"a", "b"}, {"template"}, {"example"}, {"../x"}, {"a/b"}} {
		if _, err := parseArgs(args, pt); err == nil {
			t.Errorf("%v accepted", args)
		}
	}
}

func TestFindProject(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, templateFile, "A=1\n")
	write(t, dir, "sub/x", "")
	t.Chdir(filepath.Join(dir, "sub"))
	found, err := findProject("", pt)
	if real, _ := filepath.EvalSymlinks(dir); err != nil || found != real && found != dir {
		t.Fatalf("%q %v", found, err)
	}
	// An explicit folder is taken as it is.
	if _, err := findProject(filepath.Join(dir, "sub"), pt); err == nil {
		t.Fatal("a folder without template was accepted")
	}
}

func TestProjectAndStages(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, templateFile, "VERSION=!@file:./VERSION # note\nSTAGE=@ask\nX=@file:absent\n")
	write(t, dir, "VERSION", "v1.2.3\r\nrest")
	write(t, dir, "kaxf.yml", "project: demo\ncurrent_stage: test\nstages: [main, test, template]\n")
	write(t, dir, ".env.main", "A=1\n")
	s := start(t, dir, "qa")
	var got struct {
		Project, Stage string
		Files          map[string]string
		Stages         []struct {
			Stage, File string
			Exists      bool
		}
	}
	if code := call(t, page(t, s), s, "GET", api+"project", nil, &got); code != 200 {
		t.Fatal(code)
	}
	if got.Project != "demo" || got.Stage != "qa" || got.Files["VERSION"] != "v1.2.3" || len(got.Files) != 1 {
		t.Fatalf("%+v", got)
	}
	if len(got.Stages) != 3 || !got.Stages[0].Exists || got.Stages[1].Exists || got.Stages[2].File != ".env.qa" {
		t.Fatalf("%+v", got.Stages)
	}
	if _, current, _ := readManifest(dir); current != "test" {
		t.Fatal(current)
	}
	if name, _, stages := readManifest(t.TempDir()); name == "" || len(stages) != 4 {
		t.Fatal(name, stages)
	}
}

func TestTemplateFilesStayInsideTheProject(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	write(t, outside, "secret", "x")
	for _, path := range []string{"../secret", "/etc/hostname", "a//b", `a\b`} {
		if _, err := templateFiles(dir, "A=@file:"+path+"\n", pt); err == nil {
			t.Errorf("%s accepted", path)
		}
	}
	if err := os.Symlink(filepath.Join(outside, "secret"), filepath.Join(dir, "link")); err != nil {
		t.Skip(err)
	}
	if _, err := templateFiles(dir, "A=@file:link\n", pt); err == nil {
		t.Error("symbolic link accepted")
	}
}

func TestSaveNeverOverwritesAnUnseenChange(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, templateFile, "A=@ask\n")
	s := start(t, dir, "")
	c := page(t, s)
	var first, second target
	if code := call(t, c, s, "GET", api+"target?stage=main", nil, &first); code != 200 || first.Exists {
		t.Fatal(code, first)
	}
	save := func(content, revision string, out *target) int {
		return call(t, c, s, "POST", api+"save", map[string]string{"stage": "main", "content": content, "revision": revision}, out)
	}
	if code := save("A=1\n", first.Revision, &second); code != 200 {
		t.Fatal(code)
	}
	path := filepath.Join(dir, ".env.main")
	if info, _ := os.Stat(path); runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatal(info.Mode())
	}
	write(t, dir, ".env.main", "A=other\n")
	if code := save("A=2\n", second.Revision, nil); code != 409 {
		t.Fatal(code)
	}
	if data, _ := os.ReadFile(path); string(data) != "A=other\n" {
		t.Fatalf("%q", data)
	}
	for _, stage := range []string{"template", "../x", ""} {
		if code := call(t, c, s, "POST", api+"save", map[string]string{"stage": stage, "content": "A=1", "revision": "new"}, nil); code != 400 {
			t.Errorf("stage %q: %d", stage, code)
		}
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "*.kxf-*")); len(left) != 0 {
		t.Fatal(left)
	}
	if files := s.savedFiles(); len(files) != 1 || files[0] != ".env.main" {
		t.Fatal(files)
	}
}

func TestOnlyTheWindowHasAccess(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, templateFile, "A=@ask\n")
	s := start(t, dir, "")
	launch := s.launchURL()
	c := page(t, s)
	jar, _ := cookiejar.New(nil)
	stranger := &http.Client{Jar: jar}
	if r, err := stranger.Get(launch); err != nil { // the address works once
		t.Fatal(err)
	} else {
		r.Body.Close()
	}
	if code := call(t, stranger, s, "GET", api+"project", nil, nil); code != 401 {
		t.Fatal("stranger:", code)
	}
	attempt := func(change func(*http.Request)) int {
		r, _ := http.NewRequest("POST", "http://"+s.host+"/api/stacks/env-command", strings.NewReader(`{"command":"echo hi"}`))
		r.Header.Set("Content-Type", "application/json")
		change(r)
		res, err := c.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	if code := attempt(func(r *http.Request) { r.Header.Set("Origin", "http://"+s.host) }); code != 200 {
		t.Fatal("own page:", code)
	}
	for name, change := range map[string]func(*http.Request){
		"origin": func(r *http.Request) { r.Header.Set("Origin", "http://evil.example") },
		"form":   func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") },
		"host":   func(r *http.Request) { r.Host = "evil.example" },
	} {
		if code := attempt(change); code != 403 {
			t.Errorf("%s: %d", name, code)
		}
	}
}

func TestCommandValue(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, templateFile, "A=@ask\n")
	s := start(t, dir, "")
	c := page(t, s)
	var out struct{ Value, Message string }
	if code := call(t, c, s, "POST", "/api/stacks/env-command", map[string]string{"command": "echo hello"}, &out); code != 200 || out.Value != "hello" {
		t.Fatal(code, out)
	}
	if code := call(t, c, s, "POST", "/api/stacks/env-command", map[string]string{"command": "exit 3"}, &out); code != 422 || out.Message == "" {
		t.Fatal(code, out)
	}
}

func TestGitIgnore(t *testing.T) {
	dir := t.TempDir()
	if !gitIgnores(dir, ".env.main") {
		t.Fatal("no repository: nothing to warn about")
	}
	if exec.Command("git", "init", "-q", dir).Run() != nil {
		t.Skip("git missing")
	}
	if gitIgnores(dir, ".env.main") {
		t.Fatal("not ignored")
	}
	write(t, dir, ".gitignore", ".env.*\n")
	if !gitIgnores(dir, ".env.main") {
		t.Fatal("ignored")
	}
}

func TestRunEndsWhenThePageCloses(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, templateFile, "A=@ask\n")
	s := start(t, dir, "")
	c := page(t, s)
	ended := make(chan struct{})
	go func() { s.waitPage(t.Context()); close(ended) }()
	if code := call(t, c, s, "POST", api+"close", map[string]string{}, nil); code != 204 {
		t.Fatal(code)
	}
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("still waiting")
	}
	var out, problem bytes.Buffer
	if code := Run([]string{"--dir", t.TempDir()}, func(string) string { return "en_US" }, &out, &problem); code != 1 || !strings.Contains(problem.String(), "there is no .env.template") {
		t.Fatal(code, problem.String())
	}
}
