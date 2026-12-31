# KXF CLI (`kxf` / `kaxf`) e alvos `bin-*`

O `kxf` (alias `kaxf`) é a linha de comandos principal do KaxaFirme (KXF) para o computador onde corre uma
instância local. Código em `cli/` (Go, módulo `kaxafirme/kxf`).

| Comando | O que faz |
| --- | --- |
| `kxf auth create\|copy\|setup\|list` | Gere os perfis Docker Hub. `create` e `list` funcionam fora de projetos; `copy` e `setup` usam o projeto selecionado. |
| `kxf init` | Inicializa o projeto na pasta atual, mesmo sem manifesto existente. |
| `kxf run\|stop\|dev\|watch` | Opera os serviços e o ambiente de desenvolvimento do projeto. |
| `kxf check\|env\|context` | Verifica requisitos, gera ficheiros de ambiente e exporta ou serve o contexto do projeto. |
| `kxf domains list\|publish\|retry\|remove` | Publica os domínios da stack local da pasta atual, pelo `publish.template`, automaticamente ou serviço a serviço; ver [guia](kxf-domains.md). |
| `kxf promote <args>` | Port nativo em Go de todo o `bin/promote` (plan, stage, publish, republish, build, pull, downgrade, status, stages, normalize, auth, install, env, declare, run, stop, dev, watch, check, init, context, `--dockerhub` multi-conta). Corre em Linux, macOS e Windows sem Bash. O projeto é a pasta atual (ou uma acima), `KXF_HOME`, ou o guardado com `kxf home set <dir>`; os assets (`bin/src/repo/*.yml`, `dockerize`, `context_export_*.py`) continuam a ser lidos de `bin/`. `tsc`, `node`, `python3` e `docker` continuam a ser necessários onde o Bash já os usava. |
| `kxf bin <action> [targets...]` | Builds nativos concorrentes, assinatura KXF, releases GitHub, limpeza, instalação e instaladores. Configuração em `kaxf.yml`; ver [guia](kxf-binaries.md). |
| `kxf sign <args>` | Assinatura Authenticode remota (antigo `kxf-sign`; ver [binary-signing.md](binary-signing.md)). |
| `kxf desk start\|stop\|restart\|status\|logs` | Gere o serviço systemd do KaxaFirme Desk instalado (utilizador, depois sistema). |
| `kxf self pull\|redeploy\|update [<stage>]` | Atualiza o checkout do KaxaFirme e reconstrói os seus serviços Docker Compose. |
| `kxf home [set <dir>]` | Mostra ou memoriza o checkout. |
| `kxf reinstall '*'\|cli\|desk` | Recompila e reinstala a partir do checkout KaxaFirme: corre `scripts/bin-tool.sh build` e `reinstall` para `cli`, `desk` ou, com `'*'` (ou `all`), os dois. Funciona dentro de qualquer projeto (`KXF_HOME`, pasta atual ou `kxf home set`). `kxf cli reinstall` continua a funcionar como sinónimo de `kxf reinstall cli`. Rebuilds and reinstalls kxf and/or Desk from the KaxaFirme checkout. |
| `kxf completion bash` | Completion do `kxf`/`kaxf`; `kxf promote <TAB>` usa o completion do `bin/promote`. |

Autenticação, inicialização, operação local, ambiente e contexto são comandos de raiz.
`promote` mantém os comandos do ciclo de publicação e promoção (`plan`, `stage`, `publish`,
`republish`, `build`, `pull`, `downgrade`, `status`, `stages` e `normalize`). `declare` e
`install` continuam nesse grupo: configuram segredos e templates de infraestrutura, e
`kxf bin install` e `kxf service` já tratam da instalação e gestão das aplicações nativas.
Os caminhos antigos, como `kxf promote auth copy <conta>` e `kxf promote run`, continuam
a funcionar como aliases de compatibilidade. Nenhum perfil ou diretório de credenciais é movido.

Authentication, initialization, local operation, environment and context are root commands.
`promote` retains the build, publication and stage promotion lifecycle. `declare` and `install`
remain there for stack secrets and infrastructure templates; native application installation
and management already belong to `kxf bin install` and `kxf service`. Legacy paths such as
`kxf promote auth copy <account>` and `kxf promote run` remain compatibility aliases.
Credential profiles stay in their existing directories.

```bash
kaxf auth create brainsoftstp
kaxf auth list
# Dentro do projeto / Inside the project:
kaxf auth copy brainsoftstp
kaxf promote publish next prod
kaxf run --no-logs
kaxf env generate dev
```

Quando só existe um perfil copiado e não há `config.json` antigo na raiz nem configuração
explícita, esse perfil é usado automaticamente. Com várias contas, escolha com
`--dockerhub <conta>` ou `--dockerhub '*'` para os perfis locais.

When exactly one profile has been copied, and there is no legacy root `config.json` or explicit
configuration, it is selected automatically. With multiple accounts, select one with
`--dockerhub <account>` or use `--dockerhub '*'` for all local profiles.

`kaxf auth copy` só copia a credencial depois de confirmar que o git a ignora; se `.kaxf/` já estiver
versionado ou o `.gitignore` não puder ser escrito, para com erro. Protege também um `config.json` antigo
na raiz com credenciais Docker.

`kaxf auth copy` copies the credentials only after confirming that git ignores them; it stops with an error
if `.kaxf/` is already tracked or `.gitignore` cannot be written. It also protects an old root
`config.json` that has Docker credentials.

As credenciais ficam em `.kaxf/`, que substitui `.promote/`. Qualquer comando `kaxf` muda a pasta antiga
do projeto e a de `~`, depois de acrescentar `/.kaxf/` ao `.gitignore`. Se as duas existirem, fica a credencial
mais recente de cada conta e a outra vai para `.kaxf/.old/`.

Credentials live in `.kaxf/`, which replaces `.promote/`. Any `kaxf` command moves the old folder of the
project and the one in `~`, after adding `/.kaxf/` to `.gitignore`. When both exist, the most recent
credentials of each account stay and the others go to `.kaxf/.old/`.

Qualquer comando `kaxf` dentro de um repositório git instala também um hook `pre-push`, que recusa o envio de
commits com credenciais Docker (`config.json` com `auths` preenchido, `.kaxf/` ou `.promote/`), mesmo que o
ficheiro já tenha sido apagado num commit posterior, e de históricos que foram reescritos para retirar uma senha
(`cli/internal/guard/replaced.go`). O que já está no servidor não é recusado. Um hook `pre-push` que já existisse
passa a `pre-push.local` e continua a correr. O hook só protege as máquinas com esta versão do `kaxf`, e
`git push --no-verify` ignora-o: não substitui a troca da senha.

Any `kaxf` command inside a git repository also installs a `pre-push` hook, which refuses commits with Docker
credentials (`config.json` with filled `auths`, `.kaxf/` or `.promote/`), even if a later commit deleted the file,
and histories that were rewritten to remove a password (`cli/internal/guard/replaced.go`). What the server already
has is not refused. An existing `pre-push` hook becomes `pre-push.local` and still runs. The hook only protects
computers with this version of `kaxf`, and `git push --no-verify` skips it: it does not replace changing the
password.

Ao terminar cada comando, a CLI escreve em `stderr` o tempo total de execução e a data/hora
local de conclusão, com o desvio UTC, incluindo em caso de erro. A saída em `stdout` mantém-se
adequada para scripts. O idioma segue `KXF_LANG`, depois `LC_ALL` e `LANG`; sem configuração,
usa português (`pt-PT`), e com `KXF_LANG=en-US` usa inglês.

After each command, the CLI writes the total execution time and local completion date/time,
including the UTC offset, to `stderr`, also on failure. `stdout` remains suitable for scripts.
Language follows `KXF_LANG`, then `LC_ALL` and `LANG`, defaulting to Portuguese (`pt-PT`);
set `KXF_LANG=en-US` for English.

## Atualizar o KaxaFirme com Docker Compose / Update KaxaFirme with Docker Compose

```bash
kaxf self pull
kaxf self redeploy
kaxf self update
kaxf self update dev
```

- `self pull` atualiza o ramo a partir do upstream configurado, só por fast-forward, e põe
  todos os submódulos nos commits registados, incluindo os aninhados. Para se houver
  divergência, alterações locais por resolver ou falha do Git. Se falhar num submódulo,
  o ramo principal pode já ter avançado. Corrija a causa e volte a executar o comando.
- `self redeploy [<stage>]` executa `docker compose --env-file .env.<stage> up --build -d`
  no checkout do KaxaFirme. Usa o stage indicado, depois `STAGE`, depois `current_stage`
  no manifesto, com `main` como predefinição. O ficheiro de ambiente tem de existir.
- `self update [<stage>]` só executa o redeploy quando o pull e a atualização de todos os
  submódulos terminarem com sucesso. Use `KXF_HOME` ou `kxf home set` para identificar
  o checkout quando corre o comando a partir de outra pasta.

- `self pull` fast-forwards the branch from its configured upstream and checks out every
  submodule at its recorded commit, including nested submodules. It stops on divergent
  history, unresolved local changes or Git failures. If a submodule fails, the top-level
  branch may already have advanced. Resolve the cause and rerun the command.
- `self redeploy [<stage>]` runs `docker compose --env-file .env.<stage> up --build -d`
  in the KaxaFirme checkout. It uses the explicit stage, then `STAGE`, then
  `current_stage` in the manifest, defaulting to `main`. The environment file must exist.
- `self update [<stage>]` redeploys only after the pull and every submodule update succeed.
  Use `KXF_HOME` or `kxf home set` to identify the checkout when running from another folder.

## Alvos make

| Comando | Efeito |
| --- | --- |
| `kaxf bin build cli desk` | `cli`: apaga os binários de versões anteriores e compila o CLI (`dist/bin/kxf-<versão>-<os>-<arch>` para linux/darwin amd64+arm64 e windows amd64, com `SHA256SUMS`). `desk`: gera os pacotes, só se as fontes mudaram (`DESK_FORCE=1` força). |
| `kaxf bin release cli desk` | Publica em GitHub releases (`kxf-v<versão>`; o desk usa a sua convenção), compilando antes o que faltar. |
| `kaxf bin publish cli desk` | Compila sempre e publica. `DRY_RUN=1` mostra os passos; `INCREMENT=1` sobe antes a versão (desk). |
| `kaxf bin install cli desk` | Instala o CLI em `~/.local/bin` (`KXF_BIN_PREFIX`) com o alias `kaxf`, `PATH` e bash completion via bloco em `~/.bashrc`; o desk com `desk/installer/install.sh --user`. Ignora se a versão atual já está instalada. Sem `kxf` ainda: `./scripts/bin-tool.sh install cli`. |
| `kaxf bin install cli desk --reinstall` | Reinstala sempre. |
| `make reinstall-cli` | Compila e (re)instala só o CLI, mesmo num computador ainda sem `kxf` (requer Go). `make bin-reinstall-cli` faz o mesmo. |
| `kaxf bin uninstall cli desk` | Para o serviço e os processos do desk e remove os binários, o bloco do `~/.bashrc` e o completion. Os dados do desk ficam (use `desk/installer/uninstall.sh --user --purge` para os apagar). |
| `kaxf bin clean cli desk` | Remove os binários compilados. |

`cli` e `desk` são targets de scripts de `kaxf.yml`: indicam-se sempre pelo nome (`'*'` não os inclui).

A versão é a do ficheiro `VERSION`. O instalador do desk só corre em Linux; no Windows use `desk/installer/install.ps1`.

## Portar o `bin/promote` para Go

O `kxf promote` está totalmente portado para Go (`cli/internal/promote`) e já não delega no Bash. Verificação: testes
unitários e uma comparação diferencial `bin/promote` vs `kxf promote` com um `docker` falso (mesmas saídas e mesmas
chamadas ao Docker, sem tocar no Docker Hub real).

Diferenças deliberadas face ao Bash (bugs do Bash corrigidos):
- `stages` lê só a chave `stages:` (o Bash lia todas as linhas `  - x` do ficheiro); `stages create|remove` preservam o resto do `promote.yml`; `status` itera os stages reais.
- `stage --from X --to Y` com X depois de Y falha com uma só mensagem (o Bash tratava o texto do erro como cadeia).
- `--dockerhub *` sem aspas é reconhecido mesmo que o shell ordene os nomes de outra forma (o Bash compara a ordem exata).
- `watch` usa eventos nativos (fsnotify) com polling de fallback, em vez de `inotifywait`/`md5sum`.
- `jq` já não é necessário (o `docker compose config --format json` é lido nativamente).

No Windows, `bin/promote.ps1` delega no `kxf promote` quando o `kxf` está no `PATH` (`PROMOTE_FORCE_BASH=1` força o Bash via Git Bash).

## Verificação

- `go test ./...` inclui testes de deriva: os textos de ajuda do Go têm de ser iguais aos do Bash (`bin/src/*.sh`).
- `.github/workflows/kxf-cli.yml` corre `go vet`, `go test`, a compilação e um teste de fumo (`kxf promote stages list`) em Linux, macOS e Windows. É a verificação real nos sistemas que não se podem correr localmente.
- Foi também comparado com o `bin/promote` contra um daemon Docker real (sem publicar nada): `run`, `stop`, `dev`, `watch` (com `docker cp`, `exec` e `restart` reais), `init`, `install` e `auth setup` interativos num terminal real (pseudo-tty), com ficheiros gerados idênticos e validados por `docker compose config`.

Comportamentos do Bash reproduzidos de propósito (para o Go e o Bash darem o mesmo resultado):
- `install` pede a versão do serviço mas nunca pergunta as variáveis de ambiente (o `[ -t 0 ]` do Bash é falso dentro do ciclo que lê o bloco): usa os valores por omissão.
- `install` exige `docker-compose.base.yml`, mas o `init` só cria `docker-compose.services.yml`: sem esse ficheiro `install` falha com "docker-compose.base.yml not found" (a corrigir em `bin/`).

Os comandos `kxf bin` usam o manifesto da pasta atual e `dist/<VERSION>`. Os
targets de scripts `cli` e `desk` conservam as suas convenções de saída e release.
