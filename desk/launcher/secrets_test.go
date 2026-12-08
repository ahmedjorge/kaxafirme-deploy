package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func testPaths(t *testing.T) Paths {
	t.Helper()
	d := t.TempDir()
	p := Paths{Root: d, State: d, Data: filepath.Join(d, "data"), Config: filepath.Join(d, "config"),
		Secrets: filepath.Join(d, "secrets.env"), SetupEnv: filepath.Join(d, "setup.env")}
	if err := p.ensureService(); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestEnsureSecretsGeneratesOnceAndKeepsExisting(t *testing.T) {
	p := testPaths(t)
	created, err := ensureSecrets(p)
	if err != nil || !created {
		t.Fatalf("created=%v err=%v", created, err)
	}
	first := parseEnvFile(p.Secrets)
	for _, s := range secretSpec {
		if len(first[s.Name]) != s.Bytes*2 {
			t.Errorf("%s: tamanho %d, esperado %d", s.Name, len(first[s.Name]), s.Bytes*2)
		}
	}
	if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(first["ENCRYPTION_KEY"]) {
		t.Error("ENCRYPTION_KEY tem de ter 64 caracteres hexadecimais")
	}
	if len(first["MINIO_ACCESS_KEY"]) > 20 {
		t.Error("MINIO_ACCESS_KEY tem de ter no máximo 20 caracteres")
	}
	if st, _ := os.Stat(p.Secrets); !isWindows && st.Mode().Perm() != 0o600 {
		t.Errorf("permissões %v, esperado 0600", st.Mode().Perm())
	}
	created, err = ensureSecrets(p)
	if err != nil || created {
		t.Fatalf("segunda execução não devia criar nada (created=%v err=%v)", created, err)
	}
	if again := parseEnvFile(p.Secrets); again["JWT_SECRET"] != first["JWT_SECRET"] || again["ENCRYPTION_KEY"] != first["ENCRYPTION_KEY"] {
		t.Fatal("segredos existentes foram alterados")
	}
}

func TestEnsureSecretsCompletesMissing(t *testing.T) {
	p := testPaths(t)
	os.WriteFile(p.Secrets, []byte("JWT_SECRET=mine\n"), 0o600)
	if created, err := ensureSecrets(p); err != nil || !created {
		t.Fatal(created, err)
	}
	got := parseEnvFile(p.Secrets)
	if got["JWT_SECRET"] != "mine" || got["REDIS_PASSWORD"] == "" {
		t.Fatalf("%v", got)
	}
}

func TestServicesEnvPrecedenceAndDerived(t *testing.T) {
	p := testPaths(t)
	os.WriteFile(p.Secrets, []byte("POSTGRES_PASSWORD=pw\nFRONTEND_URL=http://secrets\n"), 0o600)
	os.WriteFile(p.SetupEnv, []byte("FRONTEND_URL=http://setup:3100\nSMTP_HOST=\nDOCKER_ENABLED=true\n"), 0o640)
	m := envMap(servicesEnv(p))
	if m["FRONTEND_URL"] != "http://setup:3100" {
		t.Errorf("setup.env devia ganhar: %s", m["FRONTEND_URL"])
	}
	if m["BACKUP_AGENT_ENABLED"] != "true" {
		t.Error("BACKUP_AGENT_ENABLED devia seguir DOCKER_ENABLED")
	}
	if m["KAXAFIRME_DATA"] != p.Data || m["JWT_EXPIRES_IN"] != "7d" {
		t.Errorf("defaults/caminhos: %v", m["KAXAFIRME_DATA"])
	}
	os.WriteFile(p.SetupEnv, []byte("DOCKER_ENABLED=false\n"), 0o640)
	if envMap(servicesEnv(p))["BACKUP_AGENT_ENABLED"] != "false" {
		t.Error("sem Docker o agente de backup não deve arrancar")
	}
}

func TestRedisConfBindsLoopbackAndUsesPassword(t *testing.T) {
	p := testPaths(t)
	if err := writeRedisConf(p, map[string]string{"REDIS_PASSWORD": "abc"}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(p.Config, "redis.conf"))
	s := string(b)
	if !strings.Contains(s, "bind 127.0.0.1\n") || !strings.Contains(s, "requirepass abc\n") || !strings.Contains(s, "port 3153\n") {
		t.Fatalf("redis.conf inesperado:\n%s", s)
	}
	if writeRedisConf(p, map[string]string{}) == nil {
		t.Fatal("sem palavra-passe devia falhar")
	}
}

func TestStateDirFileOverride(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "config"), 0o755)
	os.WriteFile(filepath.Join(root, "config", "state-dir"), []byte("/var/lib/x\n"), 0o644)
	if got := defaultState(root); got != "/var/lib/x" {
		t.Fatalf("%s", got)
	}
}
