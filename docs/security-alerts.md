# Segurança — deteção de ataques e alertas

Estado: em implementação (branch `feat/security-alerts`, sobre `feat/agent-v2`). Pedido de 2026-12-07:
«modos de segurança que deem alerta para possíveis tentativas de ataques, DDoS ou outros tipos de
ataque dirigidos aos serviços».

## Visão geral

A deteção corre **no agente v2 de cada servidor** (pacote Go `agent/security`), de forma
autónoma: continua a funcionar sem nenhum KaxaFirme ligado. Os alertas ficam no SQLite do
agente (`/data/agent.db`), com deduplicação e estados, e todas as instalações do KaxaFirme que
conhecem o servidor veem os mesmos alertas e as mesmas regras.

```
nginx (logs Docker + ficheiros) ─┐
SSH (auth.log / journal) ────────┤
/proc/net/tcp{,6} ───────────────┤   eventos    ┌────────────┐  agregação 2 s  ┌──────────────────┐
eventos Docker ──────────────────┼────────────► │ Engine     │ ──────────────► │ security_alerts  │
integridade (nginx, crons) ──────┤  (canal 8k)  │ (detetores)│                 │ (SQLite, dedup)  │
recursos (CPU, memória, disco) ──┘              └─────┬──────┘                 └────────┬─────────┘
                                                      │ modo Proteger                    │ /v2/security/*
                                                      ▼                                  ▼
                                      conf.d/kaxafirme-security.conf     KaxaFirme: ecrã Segurança,
                                      (nginx -t, rollback, reload)       notificações por severidade
```

## Modos

| Modo | O que faz |
| --- | --- |
| **Monitorizar** (predefinido) | Deteta e alerta. Não altera nada no servidor. |
| **Proteger** | Além de alertar, gere `conf.d/kaxafirme-security.conf` do nginx KaxaFirme: `deny` para bloqueios (temporários ou permanentes), `limit_req` e `limit_conn` por cliente. Isola configurações nginx maliciosas. |

Garantias do modo Proteger:

- **Nunca usa iptables/firewall.** O agente não tem `NET_ADMIN` e não o deve ter.
- **Nunca bloqueia** endereços reservados ou de loopback, a allowlist, o IP do túnel SSH do
  KaxaFirme (peers atuais do sshd) nem os clientes com login SSH nas últimas 24 horas. A
  allowlist e os logins SSH também ficam isentos de `limit_req`/`limit_conn` (`geo $kxf_security_exempt`).
- Cada alteração é escrita num ficheiro temporário, validada com `nginx -t` e só depois
  recarregada (`nginx -s reload`); se o nginx a rejeitar, a versão anterior é reposta e é
  levantado o alerta `protect.apply-failed`.
- **Nunca recarrega uma configuração plantada.** Antes de qualquer reload, o agente analisa o
  `/etc/nginx` que o reload carregaria. Se encontrar diretivas críticas (log em crons ou `/etc`,
  `log_format` com linhas de cron, payloads de shell) ou logs fora dos caminhos permitidos (por
  exemplo `access_log` para uma pasta web, que planta uma web shell), não recarrega e levanta
  `protect.reload-refused` (crítico). No modo Proteger os ficheiros críticos são primeiro isolados
  em conjunto na quarentena do agente (`/data/quarantine`), com um único `nginx -t` e um único
  reload, e só se nada de arriscado ficar na configuração. Esta é exatamente a técnica do
  incidente nginx-ui de 2026-12-07: um reload ativou um `access_log` para `/etc/cron.d`.
- Voltar a Monitorizar remove o ficheiro gerido (também validado).

## Fontes e regras

| Fonte | Lê | Regras (severidade) |
| --- | --- | --- |
| HTTP (nginx) | Logs do container `io.kaxafirme.nginx=1` pela API Docker **e** os ficheiros `*.log` em `/var/log/nginx` do container (montagem/volume ou camada `UpperDir`), mais `http.logFiles`; sem container com o label, os ficheiros do `http.fallbackContainer` (`cpanel-nginx-ui-1`). | `http.flood` (alto; crítico a 5×), `http.scan` (404), `http.auth-bruteforce` (401/403), `http.exploit` (injeção de comandos, SQL, traversal, ficheiros sensíveis, JNDI…), `http.ddos` (total do servidor ou excesso de clientes; crítico) |
| SSH | `/var/log/auth.log` ou `secure` (se recentes), senão o journal do systemd (leitor binário próprio). | `ssh.bruteforce` (alto; crítico a 10×), `ssh.distributed` |
| Rede | `/proc/net/tcp` e `tcp6` do host (sem privilégios). | `net.syn-flood` (crítico), `net.syn-flood-ip`, `net.conn-flood` |
| Docker | Inspeção inicial e eventos. | `docker.privileged`, `docker.socket-mount`, `docker.host-mount`, `docker.capabilities`, `docker.host-pid`, `docker.exec-suspicious` (crítico), `docker.exec` (info), `docker.unknown-image`, `docker.restart-loop`, `docker.oom` |
| Integridade | Configuração nginx (volumes, camada do container e `/etc/nginx` do host; nunca chaves nem certificados) e crons do host e dos containers (linha de base por SHA-256). | `integrity.nginx-log-path`, `integrity.nginx-log-format`, `integrity.nginx-malicious`, `integrity.nginx-hidden-file`, `integrity.cron-malicious`, `integrity.cron-changed` |
| Recursos | `/proc/stat`, `/proc/meminfo`, `statfs` da raiz do host. | `resource.cpu`, `resource.memory`, `resource.disk` (sustentados) |
| Agente | — | `protect.apply-failed`, `protect.reload-refused`, `protect.quarantined`, `protect.quarantine-failed`, `protect.capacity`, `security.overflow` |

Os inventários do BrainsoftSTP confirmaram que o nginx usa o formato `main` (compatível com o
parser) e que os sites migrados não têm `access_log` próprio; os ficheiros por site, quando
existirem, são lidos pela camada do container porque não aparecem na API de logs do Docker.

As regras ficam na configuração partilhada `/v2/config/security/rules` (JSON validado, com
revisão; uma regra inválida mantém a última versão válida e é mostrada no estado do agente).
Valores por omissão principais: 600 pedidos/min por cliente, 120 respostas 404/min, 60
respostas 401/403/min, 20 000 pedidos/min no servidor, 10 falhas SSH em 10 min, 256 ligações
SYN_RECV, 200 ligações por cliente às portas 80/443, CPU/memória/disco a 90 % durante 5 min.
A allowlist por omissão contém loopback e redes privadas.

## Alertas

- Impressão digital `regra|alvo`: eventos repetidos incrementam a contagem do alerta aberto
  (até 5 linhas de evidência, sanitizadas). Uma escalada de severidade reabre um alerta
  reconhecido.
- Estados: `open` → `acknowledged` → `resolved` (com nota e ator). Resolução automática sem
  atividade (`autoResolveHours`, 24 h) e limpeza dos resolvidos (`retentionDays`, 30 dias).
- Agregação em memória a cada 2 s (máximo 5000 alertas pendentes; acima disso `security.overflow`),
  canal de 8192 eventos com contagem de descartes.

## API do agente

Todas as rotas exigem o token e as mutações ficam no registo de auditoria com o ator.

| Método e rota | Função |
| --- | --- |
| `GET /v2/security/alerts` | Lista com filtros `state`, `severity`, `source`, `rule`, `search`, `since`, `limit`, `offset`. |
| `GET /v2/security/alerts/{id}` | Detalhe. |
| `POST /v2/security/alerts/{id}/acknowledge` · `…/resolve` | Transição com `{note}`; 409 se o estado não o permitir. |
| `POST /v2/security/notifications/claim` | Reserva atómica dos alertas por notificar (`minSeverity`, `limit`): uma notificação por alerta, mesmo com várias instalações. |
| `GET` · `PUT /v2/security/rules` | Regras efetivas, valores por omissão, revisão, autor e erro; `PUT` com `If-Match`. |
| `GET /v2/security/stats` | Contagens por estado, severidade, origem e regra, 24 barras horárias e estado do agente (fontes, memória, eventos descartados, modo Proteger). |
| `GET /v2/security/stream` | NDJSON: `hello`, `alert`, `rules`, `block`, `unblock`, `heartbeat`. |
| `GET` · `POST /v2/security/blocks`, `DELETE /v2/security/blocks/{ip}` | Bloqueios; um endereço protegido devolve 409 com o motivo. |

`KXF_AGENT_SECURITY=off` desativa as fontes (a API continua disponível).

## KaxaFirme

- Backend: módulo `security` (`/api/security/servers/:id/...`), com o agente v2 através do túnel
  SSH; leitura com `SERVERS_VIEW`, mutações com `SERVERS_MANAGE`, âmbito do utilizador verificado.
- Notificações: `SecurityNotifierService` reserva os alertas a partir de
  `SECURITY_NOTIFY_MIN_SEVERITY` (por omissão `high`) a cada `SECURITY_NOTIFY_INTERVAL_SECONDS`
  (60 s) e envia-os pelos canais de alerta (email e WhatsApp). `SECURITY_NOTIFICATIONS=false` desliga.
- Ecrã **Segurança** (menu lateral): métricas, separadores Alertas, Regras (editor visual e JSON),
  Bloqueios e Estado do agente; pt-PT e en-US.

## Testes e consumo medido

- **Go** (`go test ./...`, também em `golang:1.23-alpine`): regras, parsers (nginx, SSH, `/proc/net/tcp`,
  journal, multiplexação Docker), detetores, dedup/estados/notificações, integridade (configuração
  do incidente, crons, links simbólicos que escapam de `/host`), modo Proteger (allowlist, túnel e
  logins SSH nunca bloqueados, rollback, quarentena em conjunto, recusa de reload com diretivas
  plantadas), API e um pipeline sintético de flood.
- **Pipeline sintético**: 300 000 linhas de log em cerca de 1 s (≈290 000 linhas/s com deteção de
  exploits), +1,9 MiB de heap, 4 alertas, 0 eventos descartados. `BenchmarkAccessPipeline`:
  ≈2,9 µs e 5 alocações por linha.
- **E2E** num host Docker-in-Docker com sshd (agente instalado pelo túnel SSH, como em produção,
  `--cpus 0.5 --memory 256m`), através do `SecurityService` e do `SecurityNotifierService` do backend:
  todas as fontes ativas; flood, varrimento, exploits e DDoS; ficheiro de log do site lido pela
  camada do container; força bruta SSH; container privilegiado com socket e raiz do host e `docker exec`
  suspeito; IOCs do incidente nginx-ui (log para `/etc/cron.d`, `log_format` de cron, ficheiro oculto,
  cron malicioso no container); modo Proteger (ficheiro gerido, quarentena, bloqueio automático com
  403 a seguir, rollback de `nginx -t`, bloqueio/desbloqueio manual); estados, notificações únicas
  e auditoria; regresso a Monitorizar.

| Medição (agente no e2e) | Valor |
| --- | --- |
| Flood sustentado em Monitorizar (30 000 pedidos em 20 s, ≈1 500/s, 50 % de 404 e exploits) | CPU máx. 9 % (limite 50 %), memória máx. 12,5 MiB |
| Rajada em Monitorizar (30 000 pedidos em 1,5 s, ≈20 000/s) | CPU máx. 8 %, memória máx. 10 MiB |
| Flood em Proteger (30 000 pedidos a ≈1 400/s e a ≈12 400/s, atacante bloqueado durante o flood) | CPU máx. 7 % e 17 %, memória máx. 13,3 MiB |
| Em repouso | CPU 0,05 %, ≈13 MiB (runtime Go 13,8 MiB, heap ≈3 MiB, ≈30 goroutines), 0 eventos descartados |
| Binário do agente | ≈11 MiB (`-s -w`) |

Os contadores do modo Proteger contam linhas do log de erros do nginx: um pedido pode ser
limitado e recusado ao mesmo tempo (o `error_page 503` da configuração por omissão é redirecionado
internamente e passa pelo `deny`).

## Por fazer

- Subir a `VERSION` do agente para que os servidores instalados atualizem.
- Ativar o modo Proteger primeiro num servidor de teste; no BrainsoftSTP começar em Monitorizar e
  rever falsos positivos (limiares por site) antes de proteger.
- Severidade mínima e canais das notificações por servidor (hoje são globais, por variáveis de ambiente).
