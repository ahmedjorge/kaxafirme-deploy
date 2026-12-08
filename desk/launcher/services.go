package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const gatewayAddr = "127.0.0.1:" + gatewayPort

func gatewayURL() string {
	if v := os.Getenv("KAXAFIRME_URL"); v != "" {
		return v
	}
	return "http://localhost:" + gatewayPort
}

func healthy() bool {
	c := http.Client{Timeout: 2 * time.Second}
	r, err := c.Get("http://" + gatewayAddr + "/gateway-health")
	if err != nil {
		return false
	}
	defer r.Body.Close()
	io.Copy(io.Discard, r.Body)
	return r.StatusCode == 200
}

func envMap(env []string) map[string]string {
	m := map[string]string{}
	for _, e := range env {
		if k, v, ok := strings.Cut(e, "="); ok {
			m[k] = v
		}
	}
	return m
}

// runServices (modo --services) corre em primeiro plano: gera segredos (1.º arranque), prepara a configuração
// runtime e executa o supervisor. É o comando da tarefa agendada (Windows) e da unidade systemd (Linux).
func runServices(p Paths) int {
	if healthy() {
		return 0 // já está a correr
	}
	if _, err := os.Stat(p.Supervisor); err != nil {
		fmt.Fprintln(os.Stderr, "supervisor não encontrado:", p.Supervisor)
		return 2
	}
	if err := p.ensureService(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	restrictFile(p.Data)
	if created, err := ensureSecrets(p); err != nil {
		fmt.Fprintln(os.Stderr, "segredos:", err)
		return 2
	} else if created {
		logf("segredos gerados em %s", p.Secrets)
	}
	env := servicesEnv(p)
	if err := writeRedisConf(p, envMap(env)); err != nil {
		fmt.Fprintln(os.Stderr, "redis.conf:", err)
		return 2
	}
	if err := writePgInitPassword(p, envMap(env)); err != nil {
		fmt.Fprintln(os.Stderr, "initdb:", err)
		return 2
	}
	lf, err := os.OpenFile(p.ServicesLog, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o664)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	defer lf.Close()
	os.Remove(p.StopFile)
	os.WriteFile(p.PidFile, []byte(strconv.Itoa(os.Getpid())), 0o644)
	defer os.Remove(p.PidFile)
	c := exec.Command(p.Supervisor, "-config", p.SupervisorCfg)
	c.Dir = p.Root
	c.Env = append(env, "KAXAFIRME_STOP_FILE="+p.StopFile)
	c.Stdout, c.Stderr = lf, lf
	hiddenChild(c)
	if err := c.Start(); err != nil {
		fmt.Fprintln(lf, "supervisor não arrancou:", err)
		return 1
	}
	// SIGTERM/Ctrl-C (systemd, tarefa agendada) → paragem ordenada dos serviços pelo ficheiro de paragem do supervisor.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sig
		os.WriteFile(p.StopFile, nil, 0o666)
	}()
	if err := c.Wait(); err != nil {
		fmt.Fprintln(lf, "supervisor terminou:", err)
		return 1
	}
	return 0
}

// startServices lança `--services` desligado do launcher (ou usa o gestor do sistema) e devolve um canal
// que recebe um erro se o processo terminar (arranque falhado).
func startServices(p Paths) (<-chan error, error) {
	os.Remove(p.StopFile)
	if done, ok := platformStart(p); ok {
		return done, nil
	}
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	c := exec.Command(exe, "--services")
	c.Env = append(os.Environ(), "KAXAFIRME_ROOT="+p.Root, "KAXAFIRME_STATE="+p.State)
	hidden(c)
	if err := c.Start(); err != nil {
		return nil, err
	}
	done := make(chan error, 1)
	go func() { done <- c.Wait() }()
	return done, nil
}

func waitDown(d time.Duration) bool {
	end := time.Now().Add(d)
	for time.Now().Before(end) {
		if !healthy() {
			return true
		}
		time.Sleep(500 * time.Millisecond)
	}
	return false
}

func readPid(p Paths) int {
	b, err := os.ReadFile(p.PidFile)
	if err != nil {
		return 0
	}
	pid, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	return pid
}

// stopServices pede ao supervisor uma paragem ordenada (ficheiro de paragem: PostgreSQL com pg_ctl stop, etc.);
// só se não responder usa o gestor do sistema e, em último caso, termina a árvore de processos.
func stopServices(p Paths) error {
	pid := readPid(p)
	os.WriteFile(p.StopFile, nil, 0o666)
	if healthy() || (pid != 0 && processAlive(pid)) {
		end := time.Now().Add(45 * time.Second)
		for time.Now().Before(end) && (healthy() || (pid != 0 && processAlive(pid))) {
			time.Sleep(500 * time.Millisecond)
		}
	}
	if healthy() || (pid != 0 && processAlive(pid)) {
		platformStop(p)
		if pid != 0 {
			killTree(pid)
		}
		if !waitDown(30 * time.Second) {
			return errors.New("não foi possível parar os serviços (execute como administrador)")
		}
	}
	os.Remove(p.StopFile)
	return nil
}

var startingRe = regexp.MustCompile(`\[([\w.-]+)\] a iniciar`)

// progress devolve uma mensagem amigável com base na última linha "[serviço] a iniciar" do log.
func progress(p Paths) string {
	f, err := os.Open(p.ServicesLog)
	if err != nil {
		return ""
	}
	defer f.Close()
	st, _ := f.Stat()
	const tail = 8192
	off := st.Size() - tail
	if off < 0 {
		off = 0
	}
	buf := make([]byte, st.Size()-off)
	f.ReadAt(buf, off)
	m := startingRe.FindAllSubmatch(buf, -1)
	if len(m) == 0 {
		return ""
	}
	return "A iniciar " + string(m[len(m)-1][1]) + "…"
}

// waitHealthy espera pelo gateway; falha cedo se o processo de serviços terminar.
func waitHealthy(p Paths, exited <-chan error, timeout time.Duration, onProgress func(string)) error {
	end := time.Now().Add(timeout)
	last := ""
	for time.Now().Before(end) {
		if healthy() {
			return nil
		}
		select {
		case err := <-exited:
			if healthy() { // outra instância assumiu
				return nil
			}
			return fmt.Errorf("os serviços terminaram durante o arranque (%v); veja %s", err, p.ServicesLog)
		case <-time.After(700 * time.Millisecond):
		}
		if m := progress(p); m != "" && m != last {
			last = m
			onProgress(m)
		}
	}
	return fmt.Errorf("tempo esgotado a aguardar os serviços; veja %s", p.ServicesLog)
}
