package domains

import (
	"bufio"
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

//go:embed bridge.js
var bridgeScript string

// api is the KaxaFirme API as the commands use it. body and result may be nil.
type api interface {
	call(method, path string, body, result any) error
}

type apiError struct {
	status  int
	message string
}

func (e *apiError) Error() string { return e.message }

// docker runs the docker client against one local endpoint. Its diagnostics are never shown: they may carry secrets.
type docker struct{ host string }

func (d docker) command(ctx context.Context, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, "docker", append([]string{"--host", d.host}, args...)...)
}

func (d docker) lines(args ...string) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	out, err := d.command(ctx, args...).Output()
	return strings.FieldsFunc(string(out), func(r rune) bool { return r == '\n' || r == '\r' }), err
}

// localDocker pins the endpoint, so a remote context (or DOCKER_HOST) is never used.
func localDocker(t text) (docker, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "docker", "context", "inspect", "--format", "{{.Endpoints.docker.Host}}").Output()
	host := strings.TrimSpace(string(out))
	if err != nil {
		return docker{}, errors.New(t("não foi possível aceder ao Docker deste computador", "cannot access Docker on this computer"))
	}
	if !strings.HasPrefix(host, "unix://") && !strings.HasPrefix(host, "npipe://") {
		return docker{}, errors.New(t("o contexto do Docker é remoto; este comando só publica stacks deste computador", "the Docker context is remote; this command only publishes stacks of this computer"))
	}
	return docker{host}, nil
}

var containerName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*$`)

// findBackend returns the container of the running KaxaFirme backend.
func findBackend(d docker, chosen string, t text) (string, error) {
	const probe = `try { process.exit(require('./package.json').name === 'kaxafirme-api' ? 0 : 1) } catch { process.exit(1) }`
	names := []string{chosen}
	if chosen == "" {
		var err error
		if names, err = d.lines("ps", "--filter", "label=com.docker.compose.service=backend", "--format", "{{.Names}}"); err != nil {
			return "", errors.New(t("não foi possível aceder ao Docker deste computador", "cannot access Docker on this computer"))
		}
	}
	var found []string
	for _, name := range names {
		if !containerName.MatchString(name) {
			continue
		}
		if _, err := d.lines("exec", name, "node", "-e", probe); err == nil {
			found = append(found, name)
		}
	}
	switch {
	case len(found) == 1:
		return found[0], nil
	case len(found) > 1:
		return "", errors.New(t("há várias instalações do KaxaFirme a correr; escolha uma com --kxf <container>: ", "several KaxaFirme installations are running; choose one with --kxf <container>: ") + strings.Join(found, ", "))
	case chosen != "":
		return "", errors.New(t("não é o backend de um KaxaFirme em execução: ", "not the backend of a running KaxaFirme: ") + chosen)
	}
	return "", errors.New(t("não há um KaxaFirme a correr no Docker deste computador; inicie-o primeiro", "no KaxaFirme is running in Docker on this computer; start it first"))
}

// bridge is one session with the API inside the backend container.
type bridge struct {
	cmd    *exec.Cmd
	cancel context.CancelFunc
	in     io.WriteCloser
	out    *bufio.Reader
	t      text
}

func openBridge(d docker, container string, t text) (*bridge, error) {
	ctx, cancel := context.WithCancel(context.Background())
	b := &bridge{cmd: d.command(ctx, "exec", "-i", container, "node", "-e", bridgeScript), cancel: cancel, t: t}
	detach(b.cmd) // Ctrl+C stops this command, which then closes the session: the token is always revoked.
	var err error
	if b.in, err = b.cmd.StdinPipe(); err != nil {
		cancel()
		return nil, err
	}
	out, err := b.cmd.StdoutPipe()
	if err == nil {
		err = b.cmd.Start()
	}
	if err != nil {
		cancel()
		return nil, err
	}
	b.out = bufio.NewReader(out)
	return b, nil
}

func (b *bridge) close() {
	b.in.Close()
	timer := time.AfterFunc(10*time.Second, b.cancel)
	defer timer.Stop()
	_ = b.cmd.Wait()
	b.cancel()
}

func (b *bridge) call(method, path string, body, result any) error {
	request, err := json.Marshal(map[string]any{"method": method, "path": "/api" + path, "body": body})
	if err != nil {
		return err
	}
	lost := errors.New(b.t("a ligação ao KaxaFirme foi interrompida", "the connection to KaxaFirme was lost"))
	if _, err := b.in.Write(append(request, '\n')); err != nil {
		return lost
	}
	line, err := b.out.ReadBytes('\n')
	if err != nil {
		return lost
	}
	return decodeAnswer(line, result, b.t)
}

func decodeAnswer(line []byte, result any, t text) error {
	var answer struct {
		Status  int             `json:"status"`
		Body    json.RawMessage `json:"body"`
		Failure string          `json:"failure"`
	}
	if err := json.Unmarshal(line, &answer); err != nil {
		return errors.New(t("resposta inválida do KaxaFirme", "invalid answer from KaxaFirme"))
	}
	switch answer.Failure {
	case "":
	case "administrator":
		return errors.New(t("o KaxaFirme ainda não tem um administrador ativo", "KaxaFirme has no active administrator yet"))
	case "timeout":
		return errors.New(t("o KaxaFirme não respondeu a tempo", "KaxaFirme did not answer in time"))
	default:
		return errors.New(t("o KaxaFirme não respondeu ao pedido", "KaxaFirme did not answer the request"))
	}
	if answer.Status >= 200 && answer.Status < 300 {
		if result == nil || len(answer.Body) == 0 || bytes.Equal(answer.Body, []byte("null")) {
			return nil
		}
		return json.Unmarshal(answer.Body, result)
	}
	var failure struct {
		Message any `json:"message"`
	}
	_ = json.Unmarshal(answer.Body, &failure)
	message := http.StatusText(answer.Status)
	switch value := failure.Message.(type) {
	case string:
		message = value
	case []any:
		parts := make([]string, len(value))
		for i, item := range value {
			parts[i] = fmt.Sprint(item)
		}
		message = strings.Join(parts, "; ")
	}
	return &apiError{answer.Status, serverMessage(message, t)}
}
