package sign

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestConfiguredEndpointNeverFallsBackToDocker(t *testing.T) {
	docker := func(context.Context, []byte, ...string) ([]byte, error) {
		t.Fatal("explicit URL must never discover local credentials")
		return nil, nil
	}
	c, err := configureClient(context.Background(), "https://kxf.example/", "token", "product", time.Second, docker)
	if err != nil || c.base != "https://kxf.example" || c.token != "token" {
		t.Fatalf("explicit endpoint not preserved: %v", err)
	}
	if _, err := configureClient(context.Background(), "https://kxf.example", "", "product", time.Second, docker); err == nil {
		t.Fatal("explicit remote URL borrowed local authorization")
	}
}

func TestLocalDiscoveryFailsClosed(t *testing.T) {
	for _, test := range []struct {
		name, endpoint, ids string
		fail                bool
	}{
		{"remote context", "ssh://remote", "", false},
		{"remote tcp", "tcp://127.0.0.1:2375", "", false},
		{"no backend", "unix:///var/run/docker.sock", "", false},
		{"ambiguous", "unix:///var/run/docker.sock", "aaaaaaaaaaaa\nbbbbbbbbbbbb", false},
		{"docker unavailable", "", "", true},
		{"other backend", "unix:///var/run/docker.sock", "aaaaaaaaaaaa", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			docker := func(_ context.Context, _ []byte, args ...string) ([]byte, error) {
				if args[0] == "context" {
					if test.endpoint == "" {
						return nil, errors.New("private diagnostic")
					}
					return []byte(test.endpoint), nil
				}
				if !strings.HasPrefix(test.endpoint, "unix://") {
					t.Fatal("remote Docker was contacted")
				}
				if args[2] == "ps" {
					return []byte(test.ids), nil
				}
				if test.fail {
					return nil, errors.New("unrelated backend")
				}
				return nil, nil
			}
			_, err := configureClient(context.Background(), "", "", "product", time.Second, docker)
			if err == nil || strings.Contains(err.Error(), "private diagnostic") {
				t.Fatalf("discovery: %v", err)
			}
		})
	}
}

func TestLocalTransportUsesStdinAndPreservesAPIRefusals(t *testing.T) {
	for _, token := range []string{"", "supplied-local-secret"} {
		t.Run(fmt.Sprint(token == ""), func(t *testing.T) {
			requests := 0
			docker := func(_ context.Context, input []byte, args ...string) ([]byte, error) {
				if strings.Contains(strings.Join(args, " "), "supplied-local-secret") {
					t.Fatal("token leaked into process arguments")
				}
				if args[0] == "context" {
					return []byte("npipe:////./pipe/docker_engine"), nil
				}
				if args[2] == "ps" {
					return []byte("aaaaaaaaaaaa"), nil
				}
				if args[3] != "-i" {
					return nil, nil
				}
				requests++
				var r map[string]any
				if err := json.Unmarshal(input, &r); err != nil {
					t.Fatal(err)
				}
				if r["product"] != "product" || r["token"] != token || r["path"] != "/api/signing/products/product/certificate" {
					t.Fatalf("unexpected local request: product/path/token mismatch")
				}
				return []byte(`{"status":403,"body":"{\"message\":\"denied\"}"}`), nil
			}
			c, err := configureClient(context.Background(), "", token, "product", time.Second, docker)
			if err != nil {
				t.Fatal(err)
			}
			_, err = c.certificate(context.Background(), "product")
			var unavailable *unavailableError
			if err == nil || !strings.Contains(err.Error(), "403") || errors.As(err, &unavailable) || requests != 1 {
				t.Fatalf("refusal retried or bypassed: %v (%d)", err, requests)
			}
		})
	}
}

func TestLocalBridgeFailureDoesNotPermitFallback(t *testing.T) {
	run := func(context.Context, []byte) ([]byte, error) {
		return nil, errors.New("sensitive internal diagnostic")
	}
	transport := &dockerTransport{run: run, product: "product", timeout: time.Second}
	c := &client{base: "http://kxf.local", http: &http.Client{Transport: transport}}
	_, err := c.certificate(context.Background(), "product")
	var unavailable *unavailableError
	if err == nil || errors.As(err, &unavailable) || strings.Contains(err.Error(), "sensitive") {
		t.Fatalf("bridge failure allowed fallback or leaked secrets: %v", err)
	}
}

// Execute the actual Docker-side script with a fake Prisma module and an HTTP API.
// This verifies credential scope, expiry, revocation on failure, and route restrictions.
func TestLocalRequestTemporaryAuthorization(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("Node.js is required for the backend bridge test")
	}
	for _, scenario := range []string{"success", "sign digest", "wrong product", "refused", "network failure", "explicit token", "invalid route", "no administrator", "keep"} {
		t.Run(scenario, func(t *testing.T) {
			dir := t.TempDir()
			module := filepath.Join(dir, "node_modules", "@prisma", "client")
			if err := os.MkdirAll(module, 0755); err != nil {
				t.Fatal(err)
			}
			stub := `const fs=require('node:fs');
const record=(event,data)=>fs.appendFileSync('events.jsonl',JSON.stringify({event,data})+'\n');
exports.PrismaClient=class {
 user={findFirst:async()=>process.env.KXF_TEST_NO_ADMIN?'':{id:'local-admin'}};
 apiToken={create:async({data})=>{record('create',data);return {id:'temporary'}},deleteMany:async(q)=>{record(q.where.id?'delete':'sweep',q)}};
 async $disconnect(){record('disconnect',{})}
};`
			if err := os.WriteFile(filepath.Join(module, "index.js"), []byte(stub), 0600); err != nil {
				t.Fatal(err)
			}
			seenToken := make(chan string, 1)
			method, path, body := "GET", "/api/signing/products/product/certificate", ""
			if scenario == "sign digest" || scenario == "wrong product" {
				method, path, body = "POST", "/api/signing/sign", `{"product":"product","hash":"sha256","digest":"test"}`
				if scenario == "wrong product" {
					body = `{"product":"other"}`
				}
			}
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				seenToken <- strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
				if r.URL.Path != path || r.Method != method || r.Header.Get("User-Agent") != "kxf-sign/local" {
					t.Error("incorrect API route or audit identity")
				}
				if scenario == "refused" {
					w.WriteHeader(403)
				}
				fmt.Fprint(w, `{"ok":true}`)
			}))
			defer srv.Close()
			u, _ := url.Parse(srv.URL)
			if scenario == "network failure" {
				srv.Close()
			}
			if scenario == "invalid route" {
				path = "/api/users"
			}
			token := ""
			if scenario == "explicit token" {
				token = "configured-secret"
			}
			input, _ := json.Marshal(map[string]any{"method": method, "path": path, "body": body, "product": "product", "token": token, "keep": scenario == "keep", "timeout": 10000})
			cmd := exec.Command("node", "-e", localRequest)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "PORT="+u.Port(), "KXF_TEST_NO_ADMIN=")
			if scenario == "no administrator" {
				cmd.Env = append(cmd.Env, "KXF_TEST_NO_ADMIN=1")
			}
			cmd.Stdin = bytes.NewReader(input)
			output, err := cmd.CombinedOutput()
			failure := scenario == "network failure" || scenario == "invalid route" || scenario == "wrong product" || scenario == "no administrator"
			if (err != nil) != failure {
				t.Fatalf("unexpected script exit: %v (%s)", err, output)
			}
			if failure && len(output) != 0 {
				t.Fatal("bridge leaked a diagnostic or credential")
			}
			events, _ := os.ReadFile(filepath.Join(dir, "events.jsonl"))
			created := scenario != "explicit token" && scenario != "invalid route" && scenario != "wrong product" && scenario != "no administrator"
			if strings.Contains(string(events), `"event":"create"`) != created || strings.Contains(string(events), `"event":"delete"`) != (created && scenario != "keep") {
				t.Fatalf("temporary token not revoked: %s", events)
			}
			if created {
				line := strings.Split(string(events), "\n")[0]
				var event struct {
					Data struct {
						Permissions, SigningProducts []string
						ExpiresAt                    time.Time
						TokenHash                    string
					}
				}
				if scenario == "keep" {
					line = strings.Split(string(events), "\n")[1] // the sweep comes first
				}
				if err := json.Unmarshal([]byte(line), &event); err != nil {
					t.Fatal(err)
				}
				if strings.Join(event.Data.Permissions, ",") != "signing.sign" || strings.Join(event.Data.SigningProducts, ",") != "product" ||  len(event.Data.TokenHash) != 64 {
					t.Fatal("temporary credential has excessive scope or lifetime")
				}
				lifetime := time.Until(event.Data.ExpiresAt)
				if scenario == "keep" && (lifetime < 89*24*time.Hour || lifetime > 90*24*time.Hour) ||
					scenario != "keep" && (lifetime < time.Minute || lifetime > 2*time.Minute) {
					t.Fatalf("unexpected lifetime: %s", lifetime)
				}
			}
			if !failure {
				got := <-seenToken
				if (token != "" && got != token) || (token == "" && (!strings.HasPrefix(got, "kxf_") || len(got) != 47)) {
					t.Fatal("invalid API authorization")
				}
				if strings.Contains(string(output), got) != (scenario == "keep") || strings.Contains(string(events), got) {
					t.Fatal("raw token was persisted or returned")
				}
				var response struct{ Status int }
				if json.Unmarshal(output, &response) != nil || (scenario == "refused" && response.Status != 403) {
					t.Fatalf("API refusal not preserved: %s", output)
				}
			}
		})
	}
}
