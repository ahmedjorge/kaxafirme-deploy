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
| SSH | `/var/log/auth.log` ou `secure` (se recentes), senão o journal do systemd (leitor binário próprio). | `ssh.bruteforce` (médio, alto ou crítico, ver «Gravidade»), `ssh.distributed`, `ssh.login-after-bruteforce` (crítico) |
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

## Gravidade e falsos positivos

Os detetores ajustam a gravidade pelo que de facto aconteceu, para o operador ser avisado do que importa:

| Situação | Gravidade |
| --- | --- |
| `http.exploit` e o servidor **recusou** o pedido (4xx, 444, redirecionamento) | um nível abaixo do padrão (mínimo `low`) |
| `http.exploit` e o servidor **respondeu 2xx** (por exemplo `/src/.env → 200`) | um nível acima do padrão. O alerta guarda a maior gravidade vista, por isso um sucesso entre centenas de recusas sobe. `params.outcome` = `served` ou `refused`. |
| `http.flood` com quase todos os pedidos recusados (≤ 10 % servidos) | um nível abaixo (a inundação verdadeira continua a ser servida; `http.ddos` cobre o servidor) |
| `http.auth-bruteforce` com respostas só 403 sobre muitos caminhos diferentes | passa a `http.scan` (`medium`): é um varrimento de ficheiros, não um ataque a uma conta. Com respostas 401 ou poucas rotas continua `http.auth-bruteforce`. |
| `http.scan` (404) | `medium` |
| `ssh.bruteforce` só contra utilizadores inexistentes (`Invalid user`) | `medium`; `high` se atinge contas reais ou persiste (3× o limite); `critical` a 10× |
| `ssh.login-after-bruteforce` | `critical`: um endereço sinalizado por força bruta na última hora iniciou sessão. Esse endereço não passa a cliente SSH de confiança. |

Containers do próprio KaxaFirme e efémeros:

- Os auxiliares que o KaxaFirme inicia (volumes, backups e o *shell* do anfitrião do SSH gate) têm nome
  `kaxafirme-helper-<finalidade>-<hex>` (ou `kaxafirme-sshgate-deadman`), a etiqueta `kaxafirme.helper` e a
  imagem `kaxafirme/helper` ou `alpine`. Com `docker.trustKaxafirmeHelpers` (ligado por omissão) o agente só os
  ignora quando **as três marcas coincidem**: um container que apenas copia a etiqueta continua a ser avaliado.
  Quem tem acesso ao Docker já é equivalente a root; desligue a opção se quiser ver também estes containers.
- Os containers criados com `--rm` partilham um único alerta por imagem (alvo `<imagem> (--rm)`), com a contagem
  de execuções; antes cada nome aleatório do Docker abria um alerta novo. `params.container` guarda o último nome.
- O ecrã Acesso lê o anfitrião (sessões SSH, estado do gancho) através de um auxiliar privilegiado; as leituras
  são partilhadas durante alguns segundos, para vários ecrãs abertos não multiplicarem containers.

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

## Zonas de acesso das portas (firewall do host)

As zonas de acesso dos sites (nginx, página Domínios) só cobrem HTTP/HTTPS. As restantes portas TCP
(SSH primeiro, depois qualquer porta à escuta escolhida na UI: bases de dados, MinIO, ...) têm as
suas próprias zonas, aplicadas na firewall do servidor (pacote `agent/firewall`, API `/v2/firewall`,
secção **Zonas de acesso das portas (firewall)** da página Domínios).

- **Modelo**: por porta, os países permitidos (ISO alpha-2, as mesmas redes por país enviadas pelo
  KaxaFirme a partir da base iptoasn); zona padrão com a mesma semântica dos sites (`nil` = CPLP,
  `[]` = abertas), aplicada automaticamente às novas portas públicas só se a opção estiver ligada
  (nunca às portas SSH). Portas publicadas pelo `kaxafirme-nginx` (80/443) são recusadas: usam as
  zonas dos sites.
- **Regras**: `ipset` (`kxf-c-<PAÍS>-4/6` hash:net, `kxf-allow-4/6`) e `iptables` em cadeias
  próprias: `KXF-ZONES` saltada em primeiro lugar a partir de `INPUT` (portas do host) e
  `KXF-ZONES-FWD` a partir de `DOCKER-USER` (portas publicadas pelo Docker, que nunca passam por
  `INPUT`; a porta original é lida com `-m conntrack --ctorigdstport`), mais uma cadeia `KXF-P<porta>`
  por porta. Aplicação atómica: conjuntos preenchidos num temporário e trocados (`ipset swap`),
  `iptables-restore --noflush` por família (IPv4 e IPv6). O primeiro rule de `KXF-ZONES` leva o hash
  do plano (`kxf:<hash>`) para detetar desvios.
- **Quem aplica**: o agente continua sem privilégios. Um contentor auxiliar de vida curta
  (`kaxafirme/helper:firewall-alpine-3.20`, criado na primeira utilização a partir de `alpine:3.20`
  com `iptables`/`ipset`; `--network host --cap-drop ALL --cap-add NET_ADMIN --cap-add NET_RAW
  --security-opt no-new-privileges`) é lançado pelo socket Docker. O vigilante Docker reconhece-o
  (selfexec) e não gera alertas.
- **Persistência**: no arranque do agente e a cada minuto o auxiliar lê as regras (`iptables-save -c`,
  `ipset list`); se faltarem (reinício, Docker, alteração manual) ou não forem as do plano, são
  reaplicadas (alerta `fw.drift`). Com as zonas desligadas nenhum auxiliar corre.

### Segurança (não fechar a porta a ninguém)

- Passam sempre: `ESTABLISHED,RELATED`, loopback, redes privadas (10/8, 172.16/12, 192.168/16,
  100.64/10, 169.254/16, fc00::/7, fe80::/10), as exceções temporárias das zonas dos sites, os
  endereços extra permanentes (administradores), o endereço da ligação do KaxaFirme (`$SSH_CLIENT`
  de uma sessão SSH nova, 30 dias), os endereços com login SSH aceite nas últimas 24 h (log de
  autenticação) e os pares SSH ligados há mais de 3 minutos (24 h).
- Uma zona numa porta SSH que não deixe entrar a ligação atual do KaxaFirme (pelos países, rede
  privada, exceção ou endereço extra — os "pins" não contam) é **recusada** (`lockout`).
- **Interruptor de homem-morto**: qualquer alteração com uma porta SSH com zona arma primeiro um
  contentor auxiliar destacado (`kaxafirme-helper-firewall-deadman-*`) que, ao fim de N minutos (1 a
  30, por omissão 5), remove todas as regras do KaxaFirme — mesmo que o agente pare. Se o arranque
  desse contentor falhar, nada é aplicado. O KaxaFirme confirma de imediato por uma **nova** ligação
  SSH (`ssh ... docker exec kaxafirme-agent-v2 /agent firewall confirm <código>`); a confirmação
  remove o contentor. Sem confirmação, o agente volta à última configuração confirmada (alerta
  `fw.reverted`). O código só é devolvido ao KaxaFirme que aplicou; a UI mostra a contagem
  decrescente e o botão **Confirmar agora**.
- **Pré-visualização** (`POST /v2/firewall/preview`): as regras exatas IPv4/IPv6, os conjuntos e
  quantas entradas têm, o veredicto de segurança e se vai ser pedida confirmação — sem aplicar nada.
- **Remover todas as regras** (`DELETE /v2/firewall`, botão na UI): apaga os saltos, todas as cadeias
  `KXF-*` e todos os conjuntos `kxf-*`; as escolhas ficam guardadas.

### Monitorização

- `fw.zone-blocked`: pacotes bloqueados por porta no último minuto, com as origens principais (o
  KaxaFirme junta o país de cada IP e a contagem por país). Cada porta com zona tem um conjunto
  `kxf-s<porta>` com contadores por origem (1 h).
- `net.port-scan`: um endereço tentou 6 ou mais portas TCP diferentes do host em 10 minutos
  (conjunto `kxf-scan`, só com as zonas ativas).
- `net.new-port`: uma porta TCP passou a estar à escuta num endereço público (fonte `network`, não
  precisa da firewall; a primeira amostra só cria a lista de portas conhecidas).
- `fw.apply-failed`, `fw.reverted`, `fw.drift`; fonte **Firewall (zonas das portas)** no estado.

### Primeira ativação recomendada (BrainsoftSTP)

1. Publicar o agente novo e o KaxaFirme; abrir Domínios → Zonas de acesso das portas e confirmar que
   a lista mostra 22 (sshd), 3154/3155 (MinIO), 9532, 40568, 49786.
2. Em **Endereços extra permitidos** pôr os IPs atuais dos administradores.
3. Selecionar só a porta 22, zona CPLP, prazo 5 min, **Pré-visualizar regras** e rever.
4. **Aplicar na firewall** e confirmar que chega "confirmadas por uma nova ligação SSH"; abrir uma
   sessão SSH nova de um administrador antes de fechar a atual.
5. Acompanhar `fw.zone-blocked` alguns dias antes de zonar outras portas. Em caso de dúvida:
   **Remover todas as regras**, ou num shell do host `docker exec kaxafirme-agent-v2 /agent firewall
   remove`. Sem agente: `docker run --rm --network host --cap-add NET_ADMIN
   kaxafirme/helper:firewall-alpine-3.20 sh -c 'for t in iptables ip6tables; do while $t -D INPUT -p
   tcp -j KXF-ZONES; do :; done; while $t -D DOCKER-USER -p tcp -j KXF-ZONES-FWD; do :; done; done'`
   (sem os saltos, as cadeias e conjuntos que sobram não filtram nada).

## Por fazer

- Subir a `VERSION` do agente para que os servidores instalados atualizem.
- Ativar o modo Proteger primeiro num servidor de teste; no BrainsoftSTP começar em Monitorizar e
  rever falsos positivos (limiares por site) antes de proteger.
- Severidade mínima e canais das notificações por servidor (hoje são globais, por variáveis de ambiente).
