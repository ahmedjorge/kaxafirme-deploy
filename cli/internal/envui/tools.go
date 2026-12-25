package envui

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/netip"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// postCommand runs a generator typed by the user (openssl rand -hex 32), with their own shell and in the project
// folder. The KaxaFirme server does this in a sandbox because its users are not its owner; here they are.
func (s *server) postCommand(w http.ResponseWriter, r *http.Request, t text) {
	var in struct{ Command string }
	if !decode(w, r, &in) {
		return
	}
	if strings.TrimSpace(in.Command) == "" || len(in.Command) > 8192 || strings.ContainsRune(in.Command, 0) {
		fail(w, http.StatusBadRequest, errors.New(t("Informe um comando de até 8192 bytes.", "Enter a command of up to 8192 bytes.")))
		return
	}
	s.command.Lock()
	defer s.command.Unlock()
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	name, flag := "/bin/sh", "-c"
	if runtime.GOOS == "windows" {
		name, flag = "cmd.exe", "/C"
	}
	cmd := exec.CommandContext(ctx, name, flag, in.Command)
	cmd.Dir, cmd.WaitDelay = s.dir, time.Second
	var out, problem bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &problem
	err := cmd.Run()
	switch {
	case ctx.Err() != nil:
		err = errors.New(t("O comando excedeu o tempo limite.", "The command took too long."))
	case err != nil:
		detail := strings.TrimSpace(problem.String())
		if detail == "" {
			detail = err.Error()
		}
		if len(detail) > 500 {
			detail = detail[:500]
		}
		err = errors.New(t("O comando falhou: ", "The command failed: ") + detail)
	case out.Len() > 16384 || bytes.IndexByte(out.Bytes(), 0) >= 0:
		err = errors.New(t("A saída do comando não é texto ou excede 16 KB.", "The command's output is not text or exceeds 16 KB."))
	}
	if err != nil {
		fail(w, http.StatusUnprocessableEntity, err)
		return
	}
	reply(w, map[string]string{"value": strings.TrimRight(out.String(), "\r\n")})
}

// postNetworks resolves `@network:subnet:NAME` as the server does on deploy (network-subnet.ts): the subnets of
// <project>_<NAME>, creating the network with the labels Compose expects when asked to.
func (s *server) postNetworks(w http.ResponseWriter, r *http.Request, t text) {
	var in struct {
		Names  []string
		Create bool
	}
	if !decode(w, r, &in) {
		return
	}
	project, _, _ := readManifest(s.dir)
	out := map[string]string{}
	for _, name := range in.Names {
		if !stagePattern.MatchString(name) {
			fail(w, http.StatusBadRequest, errors.New(t("Rede inválida.", "Invalid network.")))
			return
		}
		subnets, err := networkSubnets(r.Context(), project, name, in.Create, t)
		if err != nil {
			fail(w, http.StatusUnprocessableEntity, err)
			return
		}
		out[name] = subnets
	}
	reply(w, map[string]any{"networks": out})
}

func networkSubnets(ctx context.Context, project, name string, create bool, t text) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	network := project + "_" + name
	docker := func(args ...string) (string, error) {
		cmd := exec.CommandContext(ctx, "docker", args...)
		var out, problem bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &problem
		if err := cmd.Run(); err != nil {
			if detail := strings.TrimSpace(problem.String()); detail != "" {
				err = errors.New(detail)
			}
			return "", err
		}
		return strings.TrimSpace(out.String()), nil
	}
	unavailable := func(err error) error {
		return errors.New(t("Não foi possível ler a rede "+network+" no Docker. Inicie o Docker ou escreva a sub-rede na variável. ",
			"The network "+network+" could not be read from Docker. Start Docker or type the subnet in the variable. ") + err.Error())
	}
	found, err := docker("network", "ls", "--filter", "name=^"+strings.ReplaceAll(network, ".", `\.`)+"$", "--format", "{{.Name}}")
	if err != nil {
		return "", unavailable(err)
	}
	if found == "" {
		if !create {
			return "", nil
		}
		if _, err := docker("network", "create", "--label", "com.docker.compose.project="+project, "--label", "com.docker.compose.network="+name, network); err != nil {
			return "", unavailable(err)
		}
	}
	list, err := docker("network", "inspect", network, "--format", "{{range .IPAM.Config}}{{.Subnet}} {{end}}")
	if err != nil {
		return "", unavailable(err)
	}
	var subnets []string
	for _, item := range strings.Fields(list) {
		if _, err := netip.ParsePrefix(item); err == nil {
			subnets = append(subnets, item)
		}
	}
	if len(subnets) == 0 {
		return "", errors.New(t("A rede "+network+" não tem sub-rede.", "The network "+network+" has no subnet."))
	}
	return strings.Join(subnets, ","), nil
}
