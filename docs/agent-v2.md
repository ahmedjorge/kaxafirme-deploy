# Agente remoto v2 — arquitetura

Estado: em implementação (branch `feat/agent-v2`). Pedido de 2026-12-07.

## Objetivo

O KaxaFirme passa a ser uma aplicação **local**: cada pessoa instala-o no seu próprio
computador. O trabalho pesado e o estado partilhado ficam no **agente v2**, injetado em cada
servidor gerido. Vários KaxaFirme que conheçam o mesmo servidor veem a mesma configuração
e os mesmos dados, porque a fonte de verdade é o próprio servidor.

## Princípios de segurança

1. **Uma única porta, só em loopback.** O agente escuta em `127.0.0.1:7391` (rede do host)
   e recusa arrancar com um endereço que não seja de loopback. Nenhuma porta fica
   exposta à Internet: a firewall só precisa de 22/80/443.
2. **Acesso apenas por túnel SSH.** O KaxaFirme abre `ssh -N -L <socket-local>:127.0.0.1:7391`
   com a chave SSH do servidor. A autorização para entrar no servidor é a autenticação SSH.
   Do lado local, o túnel termina num socket unix privado (0600), não numa porta TCP.
3. **Token como segunda barreira.** O agente gera `/data/token` (32 bytes aleatórios, 0600)
   no primeiro arranque. O KaxaFirme lê-o por SSH (`docker exec kaxafirme-agent-v2 /agent token`)
   e envia-o em `Authorization: Bearer`. A comparação é em tempo constante e as falhas são
   limitadas por janela (rate limit).
4. **Sem shell arbitrária.** A API só expõe operações com nome e argumentos validados
   (allowlist herdada do backup-agent). Cada pedido mutável fica no registo de auditoria
   com o ator (`X-Kaxafirme-Actor`: instalação e utilizador).
5. **Container restrito.** `--read-only`, `--security-opt no-new-privileges`, `--cap-drop ALL`
   com só as capacidades necessárias para ler e escrever volumes (`DAC_READ_SEARCH`,
   `DAC_OVERRIDE`, `CHOWN`, `FOWNER`), limites de memória, CPU e PIDs, `/tmp` em tmpfs `noexec`.
   O acesso ao `docker.sock` é inerente à função (gerir Docker); por isso o agente nunca
   aceita comandos fora da allowlist.
6. **Integridade da injeção.** O binário é enviado por SSH com verificação SHA-256 antes do
   `docker build` (como no agente v1).

## Componentes no servidor

| Componente | Função |
| --- | --- |
| `kaxafirme-agent-v2` (container) | API HTTP em loopback, coletor de monitorização, operações Docker, backups e restores. |
| Volume `kaxafirme-agent-data` | `/data/agent.db` (SQLite, WAL), `/data/token`, artefactos temporários de backup. |
| SQLite embutido | Base de dados partilhada: configuração por namespace com revisões (concorrência otimista), registo de instalações KaxaFirme, auditoria, histórico de execuções e alertas. |

Escolhemos SQLite embutido (driver Go puro, sem CGO) em vez de um container Postgres.
Todos os KaxaFirme passam pela API do agente, que é o único cliente da base de dados. Assim
não há outro serviço a consumir memória num servidor que já tem pouca margem, e o backup
da base é um ficheiro.

## Linguagem

Go. Os agentes v1 (coletor e backup-agent) já são Go e só usam a biblioteca padrão. O
binário estático (`CGO_ENABLED=0`) tem segurança de memória e gasta tipicamente
15–30 MB de RAM. A única dependência nova é o driver SQLite em Go puro.

## Ciclo de vida da injeção

Antes de injetar, o KaxaFirme verifica sempre o que já existe:

1. `docker inspect` às labels `io.kaxafirme.agent.protocol` e `io.kaxafirme.agent.version`
   de `kaxafirme-agent-v2`.
2. **Não existe:** instala e cria o volume de dados.
3. **Versão mais antiga do que a do KaxaFirme:** atualiza com um lock atómico (container
   `kaxafirme-agent-v2-lock`), para que dois KaxaFirme não atualizem ao mesmo tempo. O
   container antigo é renomeado e fica para rollback; o novo reutiliza o mesmo volume. Se
   o novo não responder a `/agent version`, o antigo é reposto.
4. **Mesma versão:** só garante que está a correr.
5. **Versão mais recente do que a do KaxaFirme:** não faz downgrade. Usa-o se o protocolo for
   compatível e avisa que este KaxaFirme está desatualizado.

## API (prefixo `/v2`)

| Método e caminho | Auth | Descrição |
| --- | --- | --- |
| `GET /v2/version` | não | Protocolo, versão e protocolo mínimo do cliente. |
| `GET /v2/snapshot` | sim | Último instantâneo de saúde (memória, disco, containers). |
| `GET /v2/subscribe` | sim | Stream NDJSON de saúde e estatísticas (parâmetros como no v1). |
| `GET /v2/processes` | sim | Processos geridos. |
| `POST /v2/clients/hello` | sim | Regista ou atualiza a instalação KaxaFirme (id, nome, utilizador, versão). |
| `GET /v2/clients` | sim | Instalações KaxaFirme que conhecem este servidor. |
| `GET /v2/config/{ns}` · `GET/PUT/DELETE /v2/config/{ns}/{key}` | sim | Configuração partilhada com revisão (`If-Match`). |
| `GET /v2/audit` | sim | Registo de auditoria. |
| `/v2/cicd/...` | sim | CI/CD de stacks: pipelines, verificação, webhooks e execuções (ver [cicd.md](cicd.md)). |
| `POST /v2/artifacts`, `POST /v2/docker/command`, `GET /v2/docker/usage`, `GET /v2/docker/volumes/{name}/size`, `POST /v2/docker/volumes/clone`, `POST /v2/restores/{kind}/{target}`, `GET /v2/system/memory`, `GET /v2/system/disk` | sim | Operações herdadas do backup-agent, com os mesmos contratos. |

## Fases

1. **Fundação (atual):** agente unificado v2 (coletor e operações do backup-agent), servidor
   em loopback com token, SQLite, auditoria e registo de clientes. No KaxaFirme: túnel SSH,
   cliente, verificação e atualização na injeção, e monitorização e operações de
   backup/restore pelo agente v2 com fallback para SSH.
2. **Migração de funções:** stacks (compose), objetos de bases de dados, exportação e
   importação, pgBackRest e recursos Docker passam a operações do agente.
3. **Autonomia:** agendador de backups no agente (os jobs, a retenção e os destinos são
   sincronizados a partir da configuração partilhada, com as credenciais cifradas com uma
   chave local do agente), alertas, clones entre servidores e builds de imagem.
4. **KaxaFirme só local:** a configuração por servidor sai da base central e passa a ser lida do
   agente; a base local guarda apenas os servidores conhecidos, as chaves SSH e as preferências.

## Compatibilidade

O agente v1 (`kaxafirme-server-agent-v1`) e o acesso por SSH continuam ativos durante a
migração. Cada funcionalidade migrada tenta primeiro o agente v2 e recorre ao caminho
atual se ele não estiver disponível. Variável `AGENT_V2_ENABLED` (por omissão `false`
até à validação em produção).

## Todos os KaxaFirme são servidos por igual

O agente **não recusa** KaxaFirmes por versão. Antes (agente ≤ 2.6.0) o container era criado com
`KXF_MIN_CLIENT_VERSION` igual à versão do KaxaFirme que o instalou, e as instalações mais antigas
(ou sem `KAXAFIRME_VERSION`) recebiam HTTP 426 e não conseguiam carregar domínios, limpeza nem
segurança. Desde o agente 2.6.1 o mínimo deixou de existir; um agente antigo com esse mínimo é
substituído na próxima ligação de qualquer KaxaFirme com agente ≥ 2.6.1. Uma instalação antiga
continua recusada por um agente ainda fixado até que um KaxaFirme atualizado se ligue ao servidor.
