package domains

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func en(_, english string) string { return english }

// fakeAPI answers with the queued results of each "METHOD /path" (the last one repeats) and records the bodies.
type fakeAPI struct {
	answers map[string][]string
	calls   []string
	bodies  map[string]string
}

func (f *fakeAPI) call(method, path string, body, result any) error {
	key := method + " " + path
	f.calls = append(f.calls, key)
	if body != nil {
		data, _ := json.Marshal(body)
		f.bodies[key] = string(data)
	}
	queue := f.answers[key]
	if len(queue) == 0 {
		return errors.New("unexpected " + key)
	}
	if len(queue) > 1 {
		f.answers[key] = queue[1:]
	}
	if message, failed := strings.CutPrefix(queue[0], "!"); failed {
		return &apiError{409, message}
	}
	if result == nil {
		return nil
	}
	return json.Unmarshal([]byte(queue[0]), result)
}

const (
	stacks   = `[{"id":"s1","name":"Shop","serverId":"L"},{"id":"other","name":"shop","serverId":"R"}]`
	template = `{"found":true,"errors":[],"publications":[
	 {"input":{"name":"main.shop","domains":[],"alias":"web","port":80,"ssl":"bindnet","nginxOptions":{"routes":[1]}},"zones":null,"container":"shop-web-1","problems":[],"suggestedDomains":["shop.local.com"]},
	 {"input":{"name":"main.admin","domains":[],"alias":"web","port":80,"ssl":"bindnet"},"zones":[],"container":"shop-web-1","problems":[],"suggestedDomains":[]}]}`
	published = `{"id":"p1","name":"main.shop","domains":["shop.local.com"],"container":"shop-web-1","port":80,"ssl":"bindnet","status":"published","stackId":"s1"}`
	pending   = `{"id":"p1","name":"main.shop","domains":["shop.local.com"],"container":"shop-web-1","port":80,"ssl":"bindnet","status":"pending"}`
	foreign   = `{"id":"p9","name":"else","domains":["else.local.com"],"container":"else-web-1","port":80,"status":"published"}`
)

func run(t *testing.T, args, input string, answers map[string][]string) (string, *fakeAPI, error) {
	t.Helper()
	o, err := parseArgs(strings.Fields(args), en)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeAPI{answers: map[string][]string{
		"GET /servers": {`[{"id":"R","host":"203.0.113.7"},{"id":"L","host":"local"}]`}, "GET /stacks": {stacks},
		"GET /domain-publications/L/stack/s1/template": {template}, "GET /domain-publications/L": {"[" + foreign + "]"},
	}, bodies: map[string]string{}}
	for key, value := range answers {
		f.answers[key] = value
	}
	var out bytes.Buffer
	s := &session{api: f, options: o, t: en, in: bufio.NewReader(strings.NewReader(input)), out: &out, patience: time.Second,
		services: []service{{"shop", "/srv/shop", "web", "shop-web-1"}, {"shop", "/srv/shop", "db", "shop-db-1"}}}
	err = s.execute()
	return out.String(), f, err
}

func has(t *testing.T, text string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(text, part) {
			t.Errorf("missing %q in:\n%s", part, text)
		}
	}
}

func TestParseArgs(t *testing.T) {
	o, err := parseArgs(strings.Fields("publish web:8080 https://App.Local.com/ b.local.com --health /ok -y"), en)
	if err != nil || o.service != "web" || o.port != 8080 || !o.yes || !reflect.DeepEqual(o.domains, []string{"app.local.com", "b.local.com"}) {
		t.Fatalf("%+v %v", o, err)
	}
	for _, bad := range []string{"publish web", "publish web:0 a.b", "publish web notadomain", "publish --auto a.b c.d", "--auto", "publish --only", "publish --auto --only x",
		"publish --no-ssl", "publish --domain x", "publish --domain x=", "remove", "retry a b", "what", "list x", "publish web a.b --health ok", "publish --yes=no", "publish --auto --name x", "--nope"} {
		if _, err := parseArgs(strings.Fields(bad), en); err == nil {
			t.Errorf("accepted: %s", bad)
		}
	}
}

func TestProjectServices(t *testing.T) {
	root := realPath(t.TempDir())
	sub, link := filepath.Join(root, "a", "sub"), filepath.Join(root, "link")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	all := parseServices([]string{"shop\t" + filepath.Join(root, "a") + "\tweb\tshop-web-1", "two\t" + root + "\tweb\ttwo-web-1", "three\t" + root + "\tweb\tthree-web-1", "broken"})
	if got, err := projectServices(all, sub, "", en); err != nil || len(got) != 1 || got[0].project != "shop" {
		t.Fatal(got, err)
	}
	if os.Symlink(filepath.Join(root, "a"), link) == nil {
		if got, err := projectServices(all, link, "", en); err != nil || got[0].project != "shop" {
			t.Fatal(got, err)
		}
	}
	if _, err := projectServices(all, root, "", en); err == nil || !strings.Contains(err.Error(), "three, two") {
		t.Fatal(err)
	}
	if got, err := projectServices(all, root, "two", en); err != nil || got[0].container != "two-web-1" {
		t.Fatal(got, err)
	}
	if _, err := projectServices(all, t.TempDir(), "", en); err == nil {
		t.Fatal("found a stack in an empty folder")
	}
}

func TestTemplate(t *testing.T) {
	post := "POST /domain-publications/L/shop-web-1"
	list := map[string][]string{post: {pending}, "GET /domain-publications/L": {"[]", "[" + pending + "]", "[" + published + "]"}}
	out, f, err := run(t, "publish", "\n-\ny\n", list)
	if err != nil {
		t.Fatal(err, out)
	}
	has(t, out, "✓ main.shop  https://shop.local.com")
	has(t, f.bodies[post], `"domains":["shop.local.com"]`, `"stackId":"s1"`, `"nginxOptions":{"routes":[1]}`)
	if strings.Contains(f.bodies[post], "zones") {
		t.Error("the default zones must not be sent")
	}

	// Nobody to answer: nothing is published.
	if _, f, err = run(t, "publish", "", nil); !errors.Is(err, errCancelled) || f.bodies[post] != "" {
		t.Fatal(err, f.calls)
	}
	// Without questions, a publication with no suggested domain is a failure that says what to do.
	out, _, err = run(t, "publish --yes", "", map[string][]string{post: {pending}, "GET /domain-publications/L": {"[]", "[" + published + "]"}})
	if !errors.Is(err, errFailed) {
		t.Fatal(err)
	}
	has(t, out, "--domain main.admin=<domain>", "✓ main.shop")

	_, f, err = run(t, "publish --yes --only main.admin --domain main.admin=admin.local.com", "", map[string][]string{post: {`{"id":"p1"}`}, "GET /domain-publications/L": {"[]", "[" + published + "]"}})
	if err != nil {
		t.Fatal(err)
	}
	has(t, f.bodies[post], `"domains":["admin.local.com"]`, `"zones":[]`)

	if _, _, err = run(t, "publish --only main.typo", "", nil); err == nil || !strings.Contains(err.Error(), "main.typo") {
		t.Fatal(err)
	}
	out, f, err = run(t, "publish --dry-run --only main.shop", "", nil)
	if err != nil || f.bodies[post] != "" {
		t.Fatal(err)
	}
	has(t, out, "https://shop.local.com")

	// Already up: reported and not published again.
	out, f, err = run(t, "publish --only main.shop", "", map[string][]string{"GET /domain-publications/L": {"[" + published + "]"}})
	if err != nil || f.bodies[post] != "" {
		t.Fatal(err)
	}
	has(t, out, "✓ main.shop")
	if _, _, err = run(t, "publish", "", map[string][]string{"GET /domain-publications/L/stack/s1/template": {`{"found":false}`}}); err == nil || !strings.Contains(err.Error(), "--auto") {
		t.Fatal(err)
	}
}

func TestFailuresAreReported(t *testing.T) {
	post := "POST /domain-publications/L/shop-web-1"
	failed := strings.Replace(pending, `"pending"`, `"failed","error":"O container deve estar ligado à rede wnet."`, 1)
	out, _, err := run(t, "publish --yes --only main.shop", "", map[string][]string{post: {pending}, "GET /domain-publications/L": {"[]", "[" + failed + "]"}})
	if !errors.Is(err, errFailed) {
		t.Fatal(err)
	}
	has(t, out, "✗ main.shop", "connected to the wnet network")
	out, _, err = run(t, "publish --yes --only main.shop", "", map[string][]string{post: {"!taken"}})
	if !errors.Is(err, errFailed) {
		t.Fatal(err)
	}
	has(t, out, "✗ main.shop: taken")
}

func TestUnknownStackIsAddedOnlyWhenAccepted(t *testing.T) {
	none := []string{`[]`}
	if _, f, err := run(t, "publish", "n\n", map[string][]string{"GET /stacks": none}); !errors.Is(err, errCancelled) || f.bodies["POST /stacks"] != "" {
		t.Fatal(err)
	}
	if _, _, err := run(t, "publish --dry-run", "", map[string][]string{"GET /stacks": none}); err == nil {
		t.Fatal("dry run without a stack")
	}
	_, f, _ := run(t, "publish --yes --only main.shop", "", map[string][]string{"GET /stacks": none, "POST /stacks": {`{"id":"s1"}`}, "POST /domain-publications/L/shop-web-1": {pending}, "GET /domain-publications/L": {"[]", "[" + published + "]"}})
	has(t, f.bodies["POST /stacks"], `"name":"shop"`, `"source":"manual"`, `"serverId":"L"`)
}

func TestAuto(t *testing.T) {
	path := "POST /domain-publications/L/stack/s1/auto-publish"
	plan := `{"baseDomain":"shop.local.com","items":[{"name":"main.shop","container":"shop-web-1","domains":["shop.local.com"],"skip":null},{"name":"old","container":"shop-web-1","domains":["o.local.com"],"skip":"exists"}]}`
	answers := func() map[string][]string {
		return map[string][]string{path + "/preview": {plan}, path: {`{"published":["main.shop"],"failed":[]}`}, "GET /domain-publications/L": {"[" + published + "]"}}
	}
	out, f, err := run(t, "publish --auto --own-certificates", "\ny\n", answers())
	if err != nil {
		t.Fatal(err)
	}
	has(t, out, "= old  already published", "✓ main.shop")
	has(t, f.bodies[path], `"baseDomain":"shop.local.com"`, `"sharedCertificate":false`)
	if _, f, err = run(t, "publish --auto x.local.com --dry-run", "", answers()); err != nil || f.bodies[path] != "" {
		t.Fatal(err)
	}
	has(t, f.bodies[path+"/preview"], "x.local.com")
	failing := answers()
	failing[path] = []string{`{"published":[],"failed":[{"name":"main.shop","error":"Domínio inválido ou repetido."}]}`}
	if out, _, err = run(t, "publish --auto -y", "", failing); !errors.Is(err, errFailed) {
		t.Fatal(err)
	}
	has(t, out, "✗ main.shop: Invalid or repeated domain.")
	if _, _, err = run(t, "publish --auto -y", "", map[string][]string{path + "/preview": {`{"baseDomain":"","items":[]}`}}); err == nil {
		t.Fatal("published without a base domain")
	}
}

func TestDirect(t *testing.T) {
	get, post := "GET /resources/containers/L/shop-web-1/publication-target", "POST /domain-publications/L/shop-web-1"
	target := []string{`{"aliases":["shop-web-1","web","main.web.shop.wnet"],"ports":[80,443]}`}
	if _, _, err := run(t, "publish web a.local.com", "", map[string][]string{get: target}); err == nil || !strings.Contains(err.Error(), "80 443") {
		t.Fatal(err)
	}
	_, f, err := run(t, "publish web:80 a.local.com --no-ssl -y", "", map[string][]string{get: target, post: {pending}, "GET /domain-publications/L": {"[" + published + "]"}})
	if err != nil {
		t.Fatal(err)
	}
	has(t, f.bodies[post], `"alias":"main.web.shop.wnet"`, `"name":"a.local.com"`, `"ssl":"none"`, `"forceHttps":false`)
	if strings.Contains(f.bodies[post], "stackId") {
		t.Error("a direct publication is not linked to the template")
	}
	if _, _, err := run(t, "publish nope a.local.com", "", nil); err == nil || !strings.Contains(err.Error(), "db, web") {
		t.Fatal(err)
	}
}

func TestListRetryRemove(t *testing.T) {
	both := []string{"[" + published + "," + foreign + "]"}
	out, _, err := run(t, "", "", map[string][]string{"GET /domain-publications/L": both})
	if err != nil || strings.Contains(out, "else") {
		t.Fatal(err, out)
	}
	if _, _, err = run(t, "remove else -y", "", map[string][]string{"GET /domain-publications/L": both}); err == nil {
		t.Fatal("removed a publication of another stack")
	}
	remove := "DELETE /domain-publications/p1"
	if _, _, err = run(t, "remove shop.local.com", "n\n", map[string][]string{"GET /domain-publications/L": both}); !errors.Is(err, errCancelled) {
		t.Fatal(err)
	}
	if out, _, err = run(t, "remove shop.local.com main.shop -y", "", map[string][]string{"GET /domain-publications/L": both, remove: {`{}`}}); err != nil || strings.Count(out, "Removed") != 1 {
		t.Fatal(err, out)
	}
	if _, _, err = run(t, "retry main.shop", "", map[string][]string{"GET /domain-publications/L": both, "POST /domain-publications/p1/retry": {`{}`}}); err != nil {
		t.Fatal(err)
	}
}

func TestDecodeAnswer(t *testing.T) {
	for line, want := range map[string]string{
		`{"status":403,"body":{"message":["a","b"]}}`:                "a; b",
		`{"status":400,"body":{"message":"YAML inválido: linha 3"}}`: "Invalid YAML: linha 3",
		`{"status":0,"failure":"administrator"}`:                     "KaxaFirme has no active administrator yet",
		`{"status":0,"failure":"request"}`:                           "KaxaFirme did not answer the request",
		`nonsense`:                                                   "invalid answer from KaxaFirme",
	} {
		if err := decodeAnswer([]byte(line), nil, en); err == nil || err.Error() != want {
			t.Errorf("%s: %v", line, err)
		}
	}
	if err := decodeAnswer([]byte(`{"status":200,"body":null}`), &struct{}{}, en); err != nil {
		t.Error(err)
	}
}
