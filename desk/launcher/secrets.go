package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// secretSpec: segredos gerados no primeiro arranque (bytes aleatórios em hexadecimal).
// ENCRYPTION_KEY tem de ter exatamente 64 caracteres hex; MINIO_ACCESS_KEY no máximo 20 (ver .env.example).
var secretSpec = []struct {
	Name  string
	Bytes int
}{
	{"POSTGRES_PASSWORD", 24},
	{"REDIS_PASSWORD", 24},
	{"JWT_SECRET", 32},
	{"ENCRYPTION_KEY", 32},
	{"BACKUP_AGENT_TOKEN", 32},
	{"MINIO_ACCESS_KEY", 10},
	{"MINIO_SECRET_KEY", 32},
	{"CENTRIFUGO_API_KEY", 32},
	{"CENTRIFUGO_TOKEN_HMAC_SECRET", 32},
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// ensureSecrets cria <State>/secrets.env com os segredos em falta (nunca altera os existentes: mudar
// ENCRYPTION_KEY ou POSTGRES_PASSWORD depois de haver dados tornaria esses dados ilegíveis/inacessíveis).
// Devolve true se criou/completou o ficheiro.
func ensureSecrets(p Paths) (bool, error) {
	cur := parseEnvFile(p.Secrets)
	var added []string
	for _, s := range secretSpec {
		if cur[s.Name] != "" {
			continue
		}
		v, err := randomHex(s.Bytes)
		if err != nil {
			return false, err
		}
		cur[s.Name] = v
		added = append(added, s.Name)
	}
	if len(added) == 0 {
		return false, nil
	}
	keys := make([]string, 0, len(cur))
	for k := range cur {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString("# Segredos do KaxaFirme Desk (gerados no primeiro arranque). Faça cópia de segurança: sem ENCRYPTION_KEY\n")
	b.WriteString("# as credenciais guardadas ficam ilegíveis e sem POSTGRES_PASSWORD a base de dados fica inacessível.\n")
	for _, k := range keys {
		fmt.Fprintf(&b, "%s=%s\n", k, cur[k])
	}
	tmp := p.Secrets + ".tmp"
	if err := os.WriteFile(tmp, []byte(b.String()), 0o600); err != nil {
		return false, err
	}
	restrictFile(tmp)
	if err := os.Rename(tmp, p.Secrets); err != nil {
		return false, err
	}
	return true, nil
}

// writeRedisConf gera <State>/config/redis.conf (a palavra-passe não vai na linha de comandos, visível a outros utilizadores).
func writeRedisConf(p Paths, env map[string]string) error {
	pw := env["REDIS_PASSWORD"]
	if pw == "" {
		return fmt.Errorf("REDIS_PASSWORD em falta")
	}
	dir := filepath.ToSlash(filepath.Join(p.Data, "redis"))
	if err := os.MkdirAll(filepath.Join(p.Data, "redis"), 0o700); err != nil {
		return err
	}
	conf := fmt.Sprintf("bind 127.0.0.1\nport 3153\nprotected-mode yes\nrequirepass %s\ndir \"%s\"\nappendonly yes\nappendfsync everysec\nsave \"\"\nloglevel notice\n", pw, dir)
	f := filepath.Join(p.Config, "redis.conf")
	if err := os.WriteFile(f, []byte(conf), 0o600); err != nil {
		return err
	}
	restrictFile(f)
	return nil
}

// writePgInitPassword escreve o ficheiro de palavra-passe do `initdb --pwfile` (0600) só quando o cluster ainda não existe;
// o supervisor apaga-o logo que o initdb termina. Se o cluster já existe, remove restos de uma execução interrompida.
func writePgInitPassword(p Paths, env map[string]string) error {
	f := filepath.Join(p.Config, "pg-init.pw")
	if _, err := os.Stat(filepath.Join(p.Data, "postgres", "PG_VERSION")); err == nil {
		os.Remove(f)
		return nil
	}
	if env["POSTGRES_PASSWORD"] == "" {
		return fmt.Errorf("POSTGRES_PASSWORD em falta")
	}
	if err := os.WriteFile(f, []byte(env["POSTGRES_PASSWORD"]+"\n"), 0o600); err != nil {
		return err
	}
	restrictFile(f)
	return nil
}
