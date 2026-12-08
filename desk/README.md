# desk/ — KaxaFirme Desk (distribuição nativa, sem Docker)

> Esta pasta vive no `kaxafirme-deploy` (migrada do antigo repositório `kaxafirme-desk`). A stack Docker da raiz continua a ser o deploy por omissão e não é tocada; `desk/` só acrescenta a geração de pacotes Linux/Windows e o arranque fora do Docker. Todos os comandos abaixo correm a partir de `desk/` (ou usam `desk/scripts/...`). Projeto de release mantido: `kaxafirme-desk-linux` / `kaxafirme-desk-win32` (nome do produto «KaxaFirme Desk»; as tags `kaxafirme-desk-*-v<versão>` não colidem com o deploy).

KaxaFirme (plataforma de backup e restore de stacks Docker, bases de dados e snapshots de servidores) como **aplicação desktop
para Linux e Windows, sem Docker**: tudo corre nativamente no computador do utilizador, ligado **apenas a 127.0.0.1**.
O Docker só é usado, **se existir e se o utilizador o ativar**, para a monitorização opcional de containers; a aplicação nunca corre dentro de Docker.

Parte do [`kaxafirme-deploy`](https://github.com/BrainsoftGIt/kaxafirme-deploy) (compose) e segue a abordagem do `flowcore-win32`.

## Do compose para processos nativos

| Serviço (compose) | Aqui | Porta (127.0.0.1) |
|---|---|---|
| `postgres:15` | PostgreSQL 15 (`deps/postgres`: Zonky em Linux, EDB em Windows), `initdb` no 1.º arranque, `pg_ctl` | 3151 |
| `redis:7` | Redis 7 (`deps/redis`; Linux compilado da fonte oficial, Windows build `redis-windows`), `redis.conf` gerado (palavra-passe fora da linha de comandos) | 3153 |
| `minio` (`pgsty/silo`) | Silo (`deps/silo`, mesma release fixada no compose) | API 3154 · consola 3155 |
| `centrifugo:v6` | Centrifugo 6 (`deps/centrifugo`) | 3156 |
| `backend` (NestJS) | Node 22 empacotado (`deps/node`) + `backend/` (compilado, `node_modules` de produção, Prisma, agentes Go para servidores remotos) · migrações por `backend/desk/migrate.cjs` | 3150 |
| `backup-agent` (Go) | `bin/kaxafirme-backup-agent` (patch de build para escutar só em 127.0.0.1) — **só Linux, e só arranca com a monitorização Docker ativada**; em Windows o agente não compila (usa `syscall.Statfs`) e o backend usa o caminho de reserva (`BACKUP_AGENT_FALLBACK_ENABLED=true`) | 3160 |
| `frontend` (nginx) | `web/` estático servido pelo gateway do supervisor (SPA, proxy `/api/`, `/connection/`, `/emulation`) | **3190** |

| Pasta | Conteúdo |
|---|---|
| `../services/` | Submódulos do próprio deploy (não duplicados): `app` (frontend), `server` (backend), `backup-agent`. O build usa os commits fixados pelo deploy |
| `supervisor/` | `kaxafirme-supervisor`: arranca/vigia/para os processos pela ordem do `config/supervisor.template.json`, ambiente mínimo por processo, paragem ordenada (`pg_ctl stop`), gateway 127.0.0.1 com guarda de `Host` |
| `launcher/` | `kaxafirme-desk` (Linux) / `main.exe` (Windows): splash → serviços → Electron. Gera os segredos, junta `secrets.env` + `setup.env` ao ambiente, atualiza por releases GitHub. Modos: `--services` `--restart` `--stop` `--update` `--no-desktop` |
| `desktop/` | Shell Electron: splash, **assistente de setup em passos** (Acesso · Sessão · Alertas · Monitorização · Backups · Revisão) → `setup.env` |
| `overlay/backend/desk/` | `migrate.cjs`: cria a BD e aplica o Prisma (substitui `bin/entrypoint.sh`, que exige `sh`/`psql`) |
| `installer/` | Linux: `install.sh`, `uninstall.sh`, `.desktop`, unidade systemd · Windows: `install.ps1`, `kaxafirme-desk.iss` (Inno Setup) · `deps.json` (URLs + sha256) e `fetch-deps.sh` |
| `scripts/` | `build-linux.sh`, `build-windows.sh`, `release.sh`, `sign-windows.sh`, `winres.sh`, `lib.sh` |

## Onde ficam os dados

| | Linux (utilizador) | Linux (sistema) | Windows |
|---|---|---|---|
| Instalação (só leitura) | `~/.local/opt/kaxafirme-desk` | `/opt/kaxafirme-desk` | `%ProgramFiles%\KaxaFirme Desk` |
| Estado partilhado (`setup.env`, `logs/`, `run/`) | `~/.local/share/kaxafirme-desk` | `/var/lib/kaxafirme-desk` (grupo `kaxafirme`) | `%ProgramData%\KaxaFirme` |
| Dados dos serviços (`data/`: PostgreSQL, Redis, MinIO, stacks, backups em trabalho) e `secrets.env` | dentro do estado | dentro do estado (só utilizador `kaxafirme`) | dentro do estado (ACL: SYSTEM + Administradores) |

`secrets.env` é gerado **no primeiro arranque** dos serviços (`POSTGRES_PASSWORD`, `REDIS_PASSWORD`, `JWT_SECRET`, `ENCRYPTION_KEY` (64 hex), `BACKUP_AGENT_TOKEN`,
`MINIO_ACCESS_KEY`/`MINIO_SECRET_KEY`, `CENTRIFUGO_API_KEY`, `CENTRIFUGO_TOKEN_HMAC_SECRET`), nunca é sobrescrito e **tem de ter cópia de segurança**:
sem `ENCRYPTION_KEY` as credenciais guardadas ficam ilegíveis; sem `POSTGRES_PASSWORD` a base de dados fica inacessível.

## Setup inicial (envs)
Na primeira execução o Desktop mostra o assistente e grava `<estado>/setup.env`; depois reinicia os serviços (`--restart`).
Os campos derivam de `.env.example` / `docker-compose.services.yml`: `FRONTEND_URL`, origens do Centrifugo, `CICD_PUBLIC_URL`, expirações (`JWT_EXPIRES_IN`,
`CENTRIFUGO_*_EXPIRES_IN`), SMTP/WhatsApp, monitorização (`MONITORING_*`), `DOCKER_ENABLED`/`DOCKER_HOST`, concorrência de backups e `BACKUP_RESTORE_ALLOWED_HOSTS`.
O resto de `.env.example` está fixado em `launcher/env.go` (`defaultEnv`) ou no template do supervisor. Precedência: processo < defaults < `secrets.env` < `setup.env`.

## Monitorização Docker (opcional)
Desligada por omissão (o assistente sugere ativá-la se encontrar o comando `docker`). Ativada, o backend usa o CLI `docker` do utilizador dos serviços
(`DOCKER_HOST` opcional) e, em Linux, arranca o `kaxafirme-backup-agent` para volumes Docker. Em Linux de sistema use `install.sh --docker` (grupo `docker`).
Sem Docker, as funcionalidades de containers falham de forma isolada; o resto funciona.

## Compilar
Requisitos: Go ≥ 1.22, Node 22 + npm, `rsync`, `zip`; `gh` (opcional); para Windows também Java ou `osslsigncode` (assinatura).
```bash
git clone --recurse-submodules https://github.com/BrainsoftGIt/kaxafirme-deploy && cd kaxafirme-deploy/desk   # os submódulos são repositórios privados BrainsoftGIt
scripts/build-linux.sh     # -> dist/linux  + dist/release/linux/kaxafirme-desk-linux-<versão>-linux-amd64.zip
scripts/build-windows.sh   # -> dist/win32  (cross-compilação) + dist/release/windows/...zip ; instalador: iscc /DVersion=<v> installer/kaxafirme-desk.iss (no Windows)
```
Variáveis: `SKIP_DESKTOP=1`, `NO_PACKAGE=1`, `SIGN=off`, `SIGN_PFX`/`SIGN_PFX_PASS`.
A versão é a do `VERSION` da raiz do deploy e os submódulos são os commits fixados em `../services` (o build não os atualiza nem modifica; para mudar de commit, atualize-os no deploy). Os builds Node/Go correm em cópias em `desk/build/` (ignorado pelo git); resultados em `desk/dist/` (ignorado).

## Instalar
```bash
# Linux (pacote extraído; descarrega e verifica as dependências nativas; Redis é compilado: precisa de make + gcc)
sudo ./installer/install.sh          # sistema: /opt + systemd + atalho   (termine e reinicie a sessão: grupo "kaxafirme")
./installer/install.sh --user        # utilizador: ~/.local + systemd --user
kaxafirme-desk                       # ou «KaxaFirme Desk» no menu
```
Windows (administrador): `FileName.exe` do Inno Setup, ou `powershell -ExecutionPolicy Bypass -File installer\install.ps1` — descarrega as dependências, regista a tarefa agendada `KaxaFirme` (SYSTEM, no arranque) e cria o atalho.

## Releases e atualizações
`scripts/release.sh <linux|windows>` gera `dist/release/<plataforma>/kaxafirme-desk-<linux|win32>-<versão>-<plataforma>-amd64.zip` + `SHA256SUMS`; com `PUBLISH=1` publica a release
`kaxafirme-desk-<linux|win32>-v<versão>` em `RELEASE_REPO` (omissão `BrainsoftGIt/kaxafirme-deploy`; as releases são criadas com `--latest=false` para não afetar a «latest» do deploy). **Nenhuma release foi publicada.**
O launcher consulta a maior release estável do seu projeto, confere o sha256, pára os serviços, aplica `bin/ web/ backend/ desktop/ launcher config/supervisor.template.json`
com rollback (nunca `deps/`, dados nem segredos) e só depois arranca. Sem permissão de escrita pede elevação (UAC / `pkexec`). `KAXAFIRME_UPDATE=off` desativa;
`KAXAFIRME_UPDATE_REPO` muda o repositório; com o repositório **privado** é preciso `KAXAFIRME_UPDATE_TOKEN` (token com leitura de *contents*).

## Segurança
Tudo escuta em `127.0.0.1` (o backend escuta em `0.0.0.0` no código original; `backend/desk/loopback.cjs`, pré-carregado por `NODE_OPTIONS`, força loopback sem alterar o submódulo); o gateway recusa pedidos cujo `Host` não seja local (anti DNS-rebinding; `KAXAFIRME_ALLOWED_HOSTS` acrescenta nomes). Cada processo recebe um ambiente mínimo
(só backend/agente herdam os segredos). O `setup.env` e o `secrets.env` não são legíveis por outros utilizadores. Ver `docs/ANTIVIRUS.md` para a assinatura dos `.exe`.

## Estado / o que ainda não foi validado
- **Windows nunca foi executado**: o build cruzado compila, mas `install.ps1`, a tarefa agendada, `pg_ctl` como SYSTEM, o Redis `redis-windows`, o Silo `.exe`, node-pty e as rotas do backend em Windows precisam de teste real.
- Reiniciar serviços após o setup (`--restart`) em Windows exige permissão para executar a tarefa `KaxaFirme` (administrador); em Linux de sistema usa-se `systemctl` com regra polkit instalada pelo `install.sh`.
- Backend em Windows: a limpeza de temporários só aceita raízes `/tmp`, `/var/tmp`, `/dev/shm` (o job falha e regista erro, sem impedir o arranque); `psql`/`pg_dump` vêm do EDB; `ssh` tem de existir (OpenSSH do Windows).
- Em Linux, `pg_dump`/`psql` e `ssh` vêm do sistema (`postgresql-client`, `openssh-client`); o binário PostgreSQL empacotado não os inclui.
- `migrate.cjs` não reproduz as reconciliações manuais de migrações históricas falhadas do `entrypoint.sh` (só relevantes em instalações Docker antigas).
- Só `amd64`. O Electron usa o ícone predefinido (sem ícone próprio). O instalador `.exe` e o `install.ps1` não estão assinados.
- Os submódulos apontam para repositórios privados da organização BrainsoftGIt: é preciso acesso para os clonar.

## Coexistência com o Docker e desinstalação

- O gateway do desk usa a porta **3190** (a stack Docker publica a **3100** em `WEB_PORT`), por isso as duas versões correm ao mesmo tempo. Instalações antigas que gravaram `FRONTEND_URL=http://localhost:3100` no `setup.env` devem passar a `3190` no assistente.
- No launcher do SO aparecem duas entradas distintas: **KaxaFirme Desk (nativo)** (ícone azul) e **KaxaFirme (Docker)** (ícone âmbar, registada por `docker-launcher/install.sh`).
- Fechar a janela do desktop pára também os serviços (`kaxafirme-desk --stop`).
- `kaxafirme-uninstall` (na raiz da instalação): `--app` remove a aplicação e os atalhos e mantém o estado/dados; `--all` remove também o estado e os dados (pede `APAGAR`); `--system` para instalações em `/opt`; `--yes`, `--dry-run`. No Windows use o desinstalador do instalador.

## Comandos `make` (todas as plataformas)

```bash
make publish    # compila tudo e PUBLICA: imagens no Docker Hub (bin/promote publish --build) + release no GitHub
                # (pacotes Linux/Windows) + compose.yml e compose.env.example anexados à(s) release(s) (BrainsoftGIt/kaxafirme-deploy)
make release    # publica o build disponível (mesma VERSION; imagens locais já construídas); se faltar, compila o que falta e publica
```

`make build` constrói as imagens Docker e, no fim, o desk para todas as plataformas (reutiliza o build se as fontes não mudaram; `DESK_FORCE=1` força). `DRY_RUN=1 make release` mostra o que faria sem executar nem publicar (gera o `compose.yml` em `desk/dist/release/docker` para revisão). O orquestrador é `desk/scripts/desk-build.sh`; o passo Docker é `desk/scripts/release-docker.sh`; as variáveis dos scripts de build/release (`SIGN=off`, `SKIP_DESKTOP=1`, `SKIP_WEB=1`, `GPG_KEY`, `RELEASE_REPO`) passam inalteradas. `release` só reutiliza um build cujo `version.json` tem a `VERSION` atual (dist/linux e dist/win32). O `compose.yml` publicado fixa as imagens exatas do Docker Hub, não tem blocos `build` nem segredos (as variáveis ficam como `${...}`; ver `compose.env.example`). Publicar é uma ação do operador; é preciso `docker login` e `gh auth login`.

**Incrementar a versão antes de publicar:** `make publish INCREMENT=1` ou `make release INCREMENT=1` (também `make publish incremente`) somam 1 ao último número da `VERSION` (ex.: `v1.3.44.12` → `v1.3.44.13`) antes de compilar e publicar; sem isto, publicar uma versão cujos assets já existem falha (os assets nunca se sobrescrevem). `DRY_RUN=1` mostra a nova versão sem a gravar. O `make` recusa `--incremente` (rejeita opções que não conhece antes de ler o Makefile), por isso use `INCREMENT=1`, a palavra `incremente` ou os atalhos `make publish-increment` / `make release-increment`.

**Windows e antivírus:** os `.exe` próprios levam recurso de versão e manifest `asInvoker`, não são empacotados (sem UPX nem `-s -w`) e são assinados (Authenticode + carimbo de tempo). `scripts/verify-windows.py` audita-os no fim do build (`VERIFY=off` salta). Um certificado autoassinado não evita avisos do SmartScreen/Defender: use `SIGN_PFX` com um certificado de CA pública (OV/EV) e submeta os binários em https://www.microsoft.com/wdsi/filesubmission.

**Credenciais do Docker Hub:** `make publish`/`make release` usam o perfil copiado com `./bin/promote auth copy <utilizador>` (fica em `.promote/<utilizador>/`, fora do git). Com um só perfil usam-no; com vários perguntam em qual publicar; sem terminal exigem `DOCKERHUB_PROFILE=<utilizador>`. Sem perfis usam a sessão normal do docker.

**Limpeza:** depois de publicar com sucesso, `make publish`/`make release` apagam sozinhos os artefactos de build do desk (pacotes, builds por plataforma, cópias de trabalho; tudo ignorado pelo git) para poupar espaço; `KEEP_DIST=1` mantém-nos. `make clean` faz essa limpeza à mão (no wharnex, `make clean` também pára a stack e limpa o resto, e `make desk-clean` limpa só o desk). Não apaga `node_modules`; o build seguinte volta a compilar tudo.
