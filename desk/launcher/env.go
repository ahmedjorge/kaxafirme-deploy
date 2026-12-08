package main

import (
	"bufio"
	"encoding/json"
	"os"
	"strings"
)

// parseEnvFile lê KEY=VALUE (ignora comentários/linhas vazias, remove aspas simples/duplas).
func parseEnvFile(path string) map[string]string {
	out := map[string]string{}
	f, err := os.Open(path)
	if err != nil {
		return out
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		if len(v) >= 2 && (v[0] == '"' && v[len(v)-1] == '"' || v[0] == '\'' && v[len(v)-1] == '\'') {
			v = v[1 : len(v)-1]
		}
		out[strings.TrimSpace(k)] = v
	}
	return out
}

// defaultEnv: valores não secretos de .env.example que se mantêm no desktop (tudo local, sem Docker).
// Os que o assistente de setup pode alterar vivem em desktop/src/setup.js; estes são os restantes.
func defaultEnv() map[string]string {
	return map[string]string{
		"NODE_ENV":     "production",
		"API_PREFIX":   "api",
		"FRONTEND_URL": "http://localhost:" + gatewayPort,

		"POSTGRES_USER":  "kaxafirme",
		"POSTGRES_DB":    "kaxafirme",
		"REDIS_USERNAME": "default",
		"MINIO_BUCKET":   "kaxafirme",
		"MINIO_USE_SSL":  "false",
		"JWT_EXPIRES_IN": "7d",

		"CENTRIFUGO_CHANNEL":                   "realtime",
		"CENTRIFUGO_TOKEN_EXPIRES_IN":          "10m",
		"CENTRIFUGO_TERMINAL_TOKEN_EXPIRES_IN": "2h",

		"BACKUP_WORKER_CONCURRENCY":             "3",
		"BACKUP_JOB_ATTEMPTS":                   "1",
		"BACKUP_STORAGE_UPLOAD_CONCURRENCY":     "3",
		"BACKUP_RETENTION_DELETE_CONCURRENCY":   "2",
		"BACKUP_JOBS_LIST_LIMIT":                "200",
		"BACKUP_AGENT_CONCURRENCY":              "3",
		"BACKUP_AGENT_FALLBACK_ENABLED":         "true",
		"BACKUP_WORK_CLEANUP_MAX_AGE_HOURS":     "168",
		"BACKUP_WORK_CLEANUP_PRESSURE_BYTES":    "268435456",
		"BACKUP_RESTORE_CONCURRENCY":            "2",
		"BACKUP_RESTORE_UPLOAD_MAX_BYTES":       "10737418240",
		"BACKUP_RESTORE_URL_TIMEOUT_MS":         "21600000",
		"BACKUP_RESTORE_URL_IDLE_TIMEOUT_MS":    "300000",
		"BACKUP_TEMP_MIN_FREE_BYTES":            "1073741824",
		"BACKUP_WORK_MIN_FREE_BYTES":            "1073741824",
		"BACKEND_TEMP_CLEANUP_MAX_AGE_HOURS":    "24",
		"BACKEND_TEMP_CLEANUP_INTERVAL_MINUTES": "30",
		"BACKEND_TEMP_CLEANUP_PRESSURE_BYTES":   "268435456",

		"MONITORING_ENABLED":              "true",
		"MONITORING_INTERVAL_SECONDS":     "60",
		"MONITORING_MEMORY_ALERT_PERCENT": "90",
		"MONITORING_DISK_ALERT_PERCENT":   "90",
		"DOCKER_DISK_USAGE_CACHE_SECONDS": "300",
		"DOCKER_BACKUP_HELPER_IMAGE":      "alpine:3.20",

		"RUN_DB_PUSH":          "false",
		"AGENT_V2_ENABLED":     "true",
		"SERVER_AGENT_ENABLED": "true",
		"DOCKER_ENABLED":       "false",
	}
}

// servicesEnv devolve o ambiente dos serviços: processo atual < defaults < secrets.env < setup.env.
// O setup.env (gravado pelo assistente do Desktop) tem sempre a última palavra (valores vazios não substituem).
// Os caminhos do desktop e as chaves derivadas (BACKUP_AGENT_ENABLED ← DOCKER_ENABLED) são impostos no fim.
func servicesEnv(p Paths) []string {
	merged := defaultEnv()
	for k, v := range parseEnvFile(p.Secrets) {
		merged[k] = v
	}
	for k, v := range parseEnvFile(p.SetupEnv) {
		if v != "" {
			merged[k] = v
		}
	}
	// O agente de backup só serve para volumes Docker: acompanha a monitorização Docker opcional.
	// (O agente é só Unix: em Windows o backend usa o caminho de reserva, BACKUP_AGENT_FALLBACK_ENABLED.)
	merged["BACKUP_AGENT_ENABLED"] = merged["DOCKER_ENABLED"]
	if isWindows {
		merged["BACKUP_AGENT_ENABLED"] = "false"
	}
	// Versão do KaxaFirme (os agentes que instala recusam KaxaFirmes mais antigos), como KAXAFIRME_VERSION no compose.
	if b, err := os.ReadFile(versionFile(p)); err == nil {
		var v struct {
			Version string `json:"version"`
		}
		if json.Unmarshal(b, &v) == nil && v.Version != "" {
			merged["KAXAFIRME_VERSION"] = "v" + strings.TrimPrefix(v.Version, "v")
		}
	}
	merged["KAXAFIRME_ROOT"] = p.Root
	merged["KAXAFIRME_STATE"] = p.State
	merged["KAXAFIRME_DATA"] = p.Data
	env := os.Environ()
	for k, v := range merged {
		env = append(env, k+"="+v)
	}
	return env
}
