package sign

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

type dockerRunner func(context.Context, []byte, ...string) ([]byte, error)

// A bridge/configuration failure is not permission to fall back to another signer.
type localSigningError struct{ message string }

func (e *localSigningError) Error() string { return e.message }

func runDocker(ctx context.Context, input []byte, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.Stdin = bytes.NewReader(input)
	// Never include Docker/Prisma diagnostics in errors: they can contain credentials.
	return cmd.Output()
}

// configuredClient never borrows local credentials for an explicitly configured URL.
// With no URL, requests travel over the local Docker socket, including on Docker Desktop
// installations that do not expose the API port to the host.
func configuredClient(ctx context.Context, base, token, product string, timeout time.Duration) (*client, error) {
	c, err := configureClient(ctx, base, token, product, timeout, runDocker)
	if err != nil || !c.local {
		return c, err
	}
	if transport, ok := c.http.Transport.(*dockerTransport); ok && transport.token == "" {
		if dir, err := os.Getwd(); err == nil {
			transport.cache = projectTokenFile(dir, product)
		}
	}
	return c, nil
}

func configureClient(ctx context.Context, base, token, product string, timeout time.Duration, docker dockerRunner) (*client, error) {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if base != "" {
		if strings.TrimSpace(token) == "" {
			return nil, errors.New(signText("KXF_SIGN_TOKEN is required when KXF_URL or --url is set"))
		}
		return newClient(base, token, timeout), nil
	}
	if !regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,39}$`).MatchString(product) {
		return nil, errors.New(signText("Invalid KXF signing product"))
	}
	discoveryCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	endpoint, err := docker(discoveryCtx, nil, "context", "inspect", "--format", "{{.Endpoints.docker.Host}}")
	if err != nil {
		if c, deskErr := deskClient(product, token, timeout); c != nil || deskErr != nil {
			return c, deskErr
		}
		return nil, errors.New(signText("Cannot access local Docker; set KXF_URL and KXF_SIGN_TOKEN to use another installation"))
	}
	host := strings.TrimSpace(string(endpoint))
	// DOCKER_HOST can override the selected context. Resolve it before probing and
	// pin every subsequent command to this endpoint, so a remote context is never used.
	// `docker context inspect` already applies DOCKER_HOST for the default context.
	if !strings.HasPrefix(host, "unix://") && !strings.HasPrefix(host, "npipe://") {
		return nil, errors.New(signText("Automatic signing requires a local Docker socket; set KXF_URL and KXF_SIGN_TOKEN for a remote instance"))
	}
	args := []string{"--host", host}
	ids, err := docker(discoveryCtx, nil, append(args, "ps", "--filter", "label=com.docker.compose.service=backend", "--format", "{{.ID}}")...)
	if err != nil {
		return nil, errors.New(signText("Cannot access local Docker; set KXF_URL and KXF_SIGN_TOKEN to use another installation"))
	}
	var matches []string
	for _, id := range strings.Fields(string(ids)) {
		if !regexp.MustCompile(`^[a-f0-9]{12,64}$`).MatchString(id) {
			continue
		}
		probe := `try { process.exit(require('./package.json').name === 'kaxafirme-api' ? 0 : 1) } catch { process.exit(1) }`
		if _, err := docker(discoveryCtx, nil, append(args, "exec", id, "node", "-e", probe)...); err == nil {
			matches = append(matches, id)
		}
	}
	if len(matches) == 0 {
		if c, deskErr := deskClient(product, token, timeout); c != nil || deskErr != nil {
			return c, deskErr
		}
		return nil, errors.New(signText("No running local KaxaFirme backend found; start it or set KXF_URL and KXF_SIGN_TOKEN"))
	}
	if len(matches) != 1 {
		return nil, errors.New(signText("Multiple local KaxaFirme installations found; select one with KXF_URL and KXF_SIGN_TOKEN"))
	}
	container := matches[0]
	run := func(ctx context.Context, input []byte) ([]byte, error) {
		return docker(ctx, input, append(args, "exec", "-i", container, "node", "-e", localRequest)...)
	}
	transport := &dockerTransport{run: run, product: product, token: token, timeout: timeout}
	return &client{base: "http://kxf.local", local: true, http: &http.Client{Transport: transport, Timeout: timeout}}, nil
}

// scriptRunner runs localRequest inside the KaxaFirme backend runtime with input on stdin.
type scriptRunner func(ctx context.Context, input []byte) ([]byte, error)

type dockerTransport struct {
	run            scriptRunner
	product, token string
	timeout        time.Duration
	cache          *tokenFile // nil: temporary tokens only
}

func (t *dockerTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	body := []byte{}
	if request.Body != nil {
		defer request.Body.Close()
		var err error
		body, err = io.ReadAll(io.LimitReader(request.Body, 1<<20))
		if err != nil {
			return nil, err
		}
	}
	send := func(token string, keep bool) (localResult, error) {
		return t.send(request, body, token, keep)
	}
	var result localResult
	var err error
	// Product registration needs broader permissions, so its token is never kept.
	if t.cache == nil || request.Method == http.MethodPut {
		result, err = send(t.token, false)
	} else {
		issueLock.Lock()
		defer issueLock.Unlock()
		saved := t.cache.load()
		if saved != "" {
			result, err = send(saved, false)
		}
		// Missing, expired or revoked: issue another one and keep it.
		if saved == "" || err == nil && (result.Status == http.StatusUnauthorized || result.Status == http.StatusForbidden) {
			result, err = send("", true)
		}
		if err == nil && result.Issued != "" && t.cache.save(result.Issued) != nil {
			return nil, &localSigningError{signText("Cannot save the signing token in the project's environment file")}
		}
	}
	if err != nil {
		return nil, err
	}
	return &http.Response{StatusCode: result.Status, Body: io.NopCloser(strings.NewReader(result.Body)), Header: make(http.Header), Request: request}, nil
}

type localResult struct {
	Status int    `json:"status"`
	Body   string `json:"body"`
	Issued string `json:"issued"`
}

func (t *dockerTransport) send(request *http.Request, body []byte, token string, keep bool) (localResult, error) {
	var result localResult
	payload, err := json.Marshal(map[string]any{"method": request.Method, "path": request.URL.RequestURI(), "body": string(body), "product": t.product, "token": token, "keep": keep, "timeout": t.timeout.Milliseconds()})
	if err != nil {
		return result, err
	}
	ctx, cancel := context.WithTimeout(request.Context(), t.timeout)
	defer cancel()
	raw, err := t.run(ctx, payload)
	if err != nil {
		return result, &localSigningError{signText("Local KaxaFirme signing failed; check the signing configuration and an active administrator account")}
	}
	if json.Unmarshal(raw, &result) != nil || result.Status < 100 || result.Status > 599 {
		return result, &localSigningError{signText("Invalid response from the local KaxaFirme signing service")}
	}
	return result, nil
}

// Docker access is administrative access to this installation. Instead of exporting
// its JWT secret, create a product-scoped token inside the backend and use the normal
// authenticated/audited API. A signing token the caller will keep (tokenFile) lasts 90 days;
// any other lasts two minutes and is deleted in finally.
// Secrets and request data only travel on stdin; private signing keys stay in the agent.
const localRequest = `
const { PrismaClient } = require('@prisma/client');
const { randomBytes, createHash } = require('node:crypto');
(async () => {
 let input = ''; for await (const chunk of process.stdin) input += chunk;
 const r = JSON.parse(input);
 if (!/^[a-z0-9][a-z0-9-]{0,39}$/.test(r.product)) throw Error('product');
 const certificate = '/api/signing/products/' + r.product + '/certificate';
 const register = r.method === 'PUT' && r.path === '/api/signing/products/' + r.product && JSON.parse(r.body).name === r.product;
 if (!(register || (r.method === 'GET' && r.path === certificate) ||
       (r.method === 'POST' && r.path === '/api/signing/sign' && JSON.parse(r.body).product === r.product))) throw Error('route');
 const db = new PrismaClient(); let id, keep = false, kept = false;
 try {
  let token = r.token;
  if (!token) {
   const user = await db.user.findFirst({where:{role:'ADMIN',status:'ACTIVE'},orderBy:{createdAt:'asc'},select:{id:true}});
   if (!user) throw Error('administrator');
   keep = r.keep === true && !register;
   // Clears what earlier commands left behind.
   if (keep) await db.apiToken.deleteMany({where:{name:{startsWith:'kxf local '},OR:[{revokedAt:{not:null}},{expiresAt:{lt:new Date()}}]}});
   token = 'kxf_' + randomBytes(32).toString('base64url');
   const record = await db.apiToken.create({data:{userId:user.id,name:(register?'kxf local product registration: ':'kxf local signing: ')+r.product,prefix:token.slice(0,11),tokenHash:createHash('sha256').update(token).digest('hex'),permissions:register?['settings.manage']:['signing.sign'],signingProducts:[r.product],expiresAt:new Date(Date.now()+(keep?90*86400000:120000))},select:{id:true}});
   id = record.id;
  }
  const port = Number(process.env.PORT || 3150);
  if (!Number.isInteger(port) || port < 1 || port > 65535) throw Error('port');
  const response = await fetch('http://127.0.0.1:'+port+r.path, {method:r.method,headers:{authorization:'Bearer '+token,'content-type':'application/json','user-agent':'kxf-sign/local'},body:r.method==='GET'?undefined:r.body,redirect:'error',signal:AbortSignal.timeout(Math.max(1,r.timeout-3000))});
  const body = await response.text(); if (body.length > 1048576) throw Error('response');
  kept = keep && response.status !== 401 && response.status !== 403;
  process.stdout.write(JSON.stringify({status:response.status,body,issued:kept?token:undefined}));
 } finally {
  try { if (id && !kept) await db.apiToken.deleteMany({where:{id}}); }
  finally { await db.$disconnect(); }
 }
})().catch(() => { process.exitCode = 1; });
`
