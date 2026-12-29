# Binários — KaxaFirme (KXF)

O manifesto canónico é `kaxf.yml`. `promote.yml` é uma ligação de compatibilidade
para os scripts antigos; editar sempre `kaxf.yml`. As definições de promoção,
ambientes, segredos e desenvolvimento foram preservadas.

The canonical manifest is `kaxf.yml`; `promote.yml` is a compatibility symlink.
All existing promotion, environment and development settings are preserved.

```sh
kaxf bin build '*' -p linux-amd64 -p windows-amd64
kaxf bin release '*'
kaxf bin publish '*' --platform linux-amd64,mac-arm64
kaxf bin installer '*' -p linux-amd64
kaxf bin install TARGET --build --reinstall --start
kaxf bin uninstall TARGET
kaxf bin clean '*'
```

`bin.release.repository: project` publica no repositório Git deste projeto;
sem a chave, o comportamento é igual. Para outro destino, usar `OWNER/REPO`.
Release uses this project's Git repository by default; set `OWNER/REPO` to override.
Para um repositório público partilhado entre projetos, `bin.release.tag: "{target}-v{version}"` dá a cada
target a sua release e um canal de atualização (`<target>-latest`); ver `kxf-manifest.md`.
A release usa a tag `v<VERSION>` (sem duplicar `v`). Se faltar, é criada no commit
HEAD do projeto; num repositório de distribuição separado usa a branch padrão.

Os targets Go declaram `dir`, `main`, `platforms`, `ldflags` e `installer`.
Os serviços web/Node/contentores estão inventariados em `bin.services`; não são
executáveis nativos e exigem uma receita de empacotamento antes de entrar em
`bin.targets`. `command` é uma lista de argumentos sem shell, com `{output}`,
`{version}`, `{platform}`, `{os}` e `{arch}`. `prepare` contém listas de comandos
executados uma vez por target antes dos builds, com `KXF_PLATFORMS` (as plataformas
a compilar). Um target com `scripts` (comandos por ação: `build`, `release`, `install`, …) serve para
bibliotecas e pacotes próprios e só corre quando indicado pelo nome; ver [manifesto](kxf-manifest.md). `cgo: true` requer compilador C
para o destino. Dependências externas, assets e configurações de runtime têm
de estar disponíveis; gerar um binário não provisiona bases de dados ou serviços.

Go targets specify their entry point and supported platforms. Web, Node and
container services are inventoried separately and require native packaging.
Native dependencies, runtime assets and database provisioning remain prerequisites.

`installer.mode`: `application`, `service` ou `both`; `flexible: true` permite
escolher outro modo na instalação, `false` fixa-o. `service_args` configura os
argumentos do processo em serviço. Linux usa systemd de utilizador; macOS usa
LaunchAgents; Windows usa SCM (requer administrador), com um host de serviço KXF.
Os binários de serviço Windows ficam em Program Files/KXF, com a conta limitada
LocalService; aplicações Windows ficam em LOCALAPPDATA/Programs. Os atalhos
ficam no menu Iniciar. Em macOS usa ~/Applications e no Linux ~/.local/share.
Application launchers are installed for the current user. Service mode is per-user
on Linux/macOS and requires elevation on Windows.

O instalador gerado abre um **assistente de instalação** no navegador predefinido
(servidor local em 127.0.0.1, com endereço aleatório): boas-vindas com o logo, escolha
do modo (se `flexible`), instalação, opção de abrir a aplicação e desinstalação. No
Windows é um programa GUI (sem janela de consola) e pede permissão de administrador
(UAC) só quando o modo inclui serviço. Sem sessão gráfica continua no terminal.
`--cli` (ou `--mode`, `--reinstall`, `--uninstall`) instala sem assistente.
A instalação guarda uma cópia do instalador (`uninstall[.exe]`) e cria o atalho
«Desinstalar …» no menu de aplicações (macOS: `~/Applications/kxf-…-uninstall.command`);
no Windows também regista a entrada em «Aplicações e funcionalidades».
The generated installer opens a setup wizard in the default browser (Windows: no
console, UAC only for service mode). `--cli`, `--mode`, `--reinstall` and `--uninstall`
run without the wizard; without a graphical session it falls back to the terminal.

Logo: `bin.icon` (ou `icon` no target) aponta para um PNG do projeto. O KXF gera os
recursos Windows (ícone, versão, manifesto) durante o build, sem os deixar no código;
um pacote com o seu próprio `.syso` mantém-no. Linux recebe o ícone no atalho
`.desktop` e macOS um `.icns` no bundle. `gui: true` evita a janela de consola no
Windows; `tags`/`os_tags` passam build tags Go (p. ex. `os_tags: {darwin: [notray]}`).
Logo, title and GUI flags are applied to the default Go build; custom `command`
recipes receive `{tags}`, `{gui_ldflags}`, `KXF_TAGS` and `KXF_GUI_LDFLAGS`.

Autocompletar / Completion: `source <(kxf completion bash)` completa ações, targets
do `kaxf.yml` da pasta atual, plataformas (`-p`, também em listas com vírgulas) e modos.

Sem `KXF_URL`, o CLI descobre o backend KaxaFirme em execução no Docker local,
incluindo Docker Desktop e instalações sem porta da API publicada; sem Docker, usa
uma instalação KaxaFirme Desk (nativa) em execução neste computador. Se o produto
de `bin.product` ainda não existir, é registado automaticamente nessa instância
local (nunca numa instância indicada por `KXF_URL`). Sem token,
usa autorização temporária de dois minutos, limitada ao produto, revogada após
cada pedido. Isto exige acesso administrativo ao socket Docker e uma conta de
administrador ativa no KaxaFirme; os pedidos passam pela API normal e são auditados.
Não exporta segredos da instalação nem grava tokens no projeto. A autoridade (servidor
e raiz) deve estar configurada em **Definições → Assinatura**; o produto é criado pelo CLI.

Without `KXF_URL`, the CLI discovers the running KaxaFirme backend on local Docker,
including Docker Desktop and installations with no published API port, or else a
running native KaxaFirme Desk installation. A missing signing product is registered
automatically on that local instance (never on an explicit `KXF_URL`). Without a
token, it uses a two-minute product-scoped token, revoked after each request.
This requires administrative access to the Docker socket and an active KaxaFirme
administrator account. Requests use the normal authenticated and audited API;
installation secrets are never exported and tokens are never saved to the project.
Configure the signing authority (server and root) in **Settings → Signing** first; the CLI creates the product.

Para usar outra instância, definir `KXF_URL` e `KXF_SIGN_TOKEN` no ambiente do
comando, nunca no manifesto. Uma URL explícita exige token explícito e nunca usa
credenciais da instalação local. Docker remoto e várias instalações locais exigem
esta configuração explícita; uma recusa de assinatura nunca é contornada.
O produto em `bin.product` é registado automaticamente na instância local; com `KXF_URL` tem de existir. Windows usa Authenticode;
Linux/macOS recebem assinatura destacada `.sig` (não substitui assinatura Apple).
To select another instance, set `KXF_URL` and `KXF_SIGN_TOKEN` in the command
environment. Explicit URLs always require explicit credentials; the CLI never
borrows local credentials for them. Remote Docker contexts and multiple local
instances require explicit configuration. Signing refusals are never bypassed.
All builds require KXF signing;
Linux/macOS detached signatures do not provide Apple notarization.

O acesso à assinatura é verificado antes dos comandos `prepare` e da compilação,
para detetar configuração em falta sem repetir builds dispendiosos.
Signing access is checked before preparation and compilation, so missing
configuration fails before expensive build steps.

Artefactos: `dist/<VERSION>/<project>-<target>-<VERSION>-<os>-<arch>[.exe]`.
Só artefactos com recibos KXF são limpos, por target/plataforma. Builds com erro
preservam a versão anterior. Instaladores usam sufixo `-installer[.exe]`.
Only KXF-managed artifacts are cleaned; failed builds retain the previous version.

Exemplo / Example:

```yaml
project: my-project
bin:
  product: my-signing-product
  icon: docs/brand/logo-512.png
  release:
    repository: project # default; alternatively owner/repository
  platforms: [linux-amd64, windows-amd64, darwin-arm64]
  targets:
    api:
      dir: services/api
      main: ./cmd/server
      ldflags: -s -w -X main.version={version}
      icon: docs/brand/api.png # opcional; por omissão bin.icon
      installer:
        mode: service
        flexible: true
        service_args: [--headless]
    tool:
      dir: tools/cli
      main: .
      title: My Tool
      gui: true
      os_tags: {darwin: [notray]}
      installer:
        mode: application
        flexible: false
```

Se `bin.release.repository` não existir, assume `project`. Uma string `OWNER/REPO`
seleciona o repositório de distribuição para todas as operações de release.
An omitted repository always uses the project's Git remote, even if `GH_REPO`
is set in the shell. Publication currently uses GitHub through `gh`.

Comandos de build personalizados recebem `KXF_OUTPUT`, `KXF_VERSION`,
`KXF_PLATFORM`, `KXF_TARGET`, `KXF_PROJECT`, `GOOS` e `GOARCH`. Devem escrever
um único executável em `{output}`; assets e runtimes devem estar embutidos ou
empacotados pelo comando. A assinatura é obrigatória e nunca é omitida numa falha.
Custom build commands must produce one self-contained executable at `{output}`.
`--jobs N` limits simultaneous builds. Parallel invocations in one project are
refused by a lock at `dist/.kxf-lock`; after an interrupted command, verify that
no build is running before removing a stale lock.

Idioma / Language: `KXF_LANG=pt-PT` ou `KXF_LANG=en-US`; por omissão usa
`LC_ALL`/`LANG` (português se não houver idioma configurado). Diagnósticos das
ferramentas externas conservam o idioma dessas ferramentas.

A estrutura completa e descritiva do manifesto, com todos os campos e os targets deste projeto, está no [guia do manifesto](kxf-manifest.md).
Full field reference and project-specific targets: [manifest guide](kxf-manifest.md).


## Instaladores / Installers

`kaxf bin installer TARGET` gera três variantes para cada plataforma; `--kind native|web|cli`
(repetível ou com vírgulas) gera só as indicadas:

| Ficheiro | Variante |
|---|---|
| `…-installer[.exe]` | **native**: janelas nativas, sem navegador (Windows: TaskDialog com o logo; Linux: zenity/kdialog; macOS: diálogos do sistema). Sem sessão gráfica usa o terminal. |
| `…-installer-web[.exe]` | **web**: assistente no navegador predefinido (servidor local 127.0.0.1). |
| `…-installer-cli[.exe]` | **cli**: terminal (`--mode`, `--reinstall`, `--uninstall`); no Windows é um programa de consola. |

Por omissão os comandos geram só o instalador **nativo**: `kaxf bin installer TARGET` e
`kaxf bin release|publish TARGET` (que o publica na release). `--no-installer` desativa-o;
`--installer-web` e `--installer-cli` (combináveis) acrescentam essas variantes; `--kind`
escolhe exatamente as variantes. / By default only the native installer is built (and
uploaded by release/publish); `--no-installer` turns it off, `--installer-web` and
`--installer-cli` add those flavours, `--kind` selects exactly.

Cada comando `kaxf bin` reserva o projeto com `dist/.kxf-lock` (PID do dono). Um lock cujo
processo já não existe (morto, Ctrl+C) é removido sozinho; Ctrl+C liberta-o. `kaxf bin
unlock` para o comando bin ainda em execução e remove o lock; `--force` faz o mesmo antes de
qualquer comando. / Stale locks are taken over; `unlock` or `--force` stops the owner.

`kaxf bin build TARGET -p linux-amd64 --start [-- ARGS]` executa, no fim do build, o binário
desta plataforma (com o terminal ligado e os argumentos depois de `--`), já sem o lock.
Há uma só instância por target: o kxf que a iniciou escuta num socket de controlo
(`$TMPDIR/kxf-start-<hash>.sock`) e o novo build pede-lhe, por esse socket, que encerre o
binário anterior (e os processos que ele iniciou) antes de arrancar o novo; instâncias sem
socket (kxf antigo ou morto) são encontradas pelo PID ou pelo programa em `dist/` e paradas.
O lock do projeto só é libertado depois de o novo binário arrancar. / One instance per
target: the new build asks the previous kxf, through its control socket, to stop it. / Runs the built
binary of this computer when the build ends.

## Atualizações automáticas / Automatic updates

A estratégia fica no repositório do projeto, não nos binários. `bin.update` (ou
`update` no target) é publicada em cada release como `kxf-update.json`, assinado pelo
KXF (`kxf-update.json.sig`), com o SHA-256 de cada artefacto:

```yaml
bin:
  update:
    policy: user-decide   # auto | user-decide | auto-later (padrão: user-decide)
    urgency: normal       # low | normal | critical (critical instala de imediato)
    interval: 6h          # frequência da verificação (mínimo 5m)
```

Cada release pode impor a política só para essa versão, em `kaxf bin release|publish`:

| Opção | Política | Comportamento |
|---|---|---|
| `--update-immediately` | `auto` | descarrega, instala e reinicia já o serviço e a aplicação em execução. |
| `--update-on-restart` | `auto-later` | descarrega e deixa pronto; o **KXF Launcher** aplica-a no próximo arranque da aplicação ou do serviço, antes de o iniciar (ou o updater, no seu arranque). |
| `--update-on-demand` | `user-decide` | abre a janela «Novas versões disponíveis» do KXF Updater; o utilizador instala já ou «Mais tarde». |

Cada opção aceita os targets a que se aplica (até à opção seguinte); sem targets aplica-se
a todos os outros publicados. Ao publicar vários targets (ou `'*'`):

```sh
kaxf bin publish '*' --update-immediately app1 srv2 --update-on-restart app3 --update-on-demand srv4 srv7 app0
```

Sem opção vale `bin.update.policy` (ou a do target). Um target não pode ter duas
políticas, só uma opção pode vir sem targets, e os targets indicados têm de estar a ser
publicados.

- `user-decide` (on demand): a janela lista **todas** as aplicações e serviços com nova
  versão à espera (Windows: janela WebView2 com «Instalar agora», «Mais tarde» e «Instalar
  todas»; Linux: zenity/kdialog; macOS: diálogos do sistema). «Mais tarde» adia até ao
  próximo arranque do KXF Updater na sessão (login ou arranque do computador), em que a
  janela volta a mostrar tudo o que está pendente.

O **KXF Updater** (`kxf-updater`) é instalado pelos instaladores e corre sempre como
serviço, partilhado por todas as aplicações KXF: no Windows um serviço do sistema
(`kxf-updater`, LocalSystem) mais um agente de sessão no arranque do utilizador; no Linux
um serviço `systemd --user`; no macOS um LaunchAgent. Encontra as instalações KXF, lê o
`kxf-update.json` da última release do repositório registado em cada instalação, valida
a assinatura contra a raiz KXF fixada na instalação e o SHA-256 do artefacto da sua
plataforma, e aplica-o. Logs: `%ProgramData%\KXF\updates\updater.log`,
`~/.local/state/kxf-updater/updater.log`, `~/Library/Application Support/KXF/updater/updater.log`.
Releases de repositórios privados não são acessíveis ao serviço.

O **KXF Updater** também é uma aplicação: atalho «KXF Updater» no menu de aplicações (Windows:
menu Iniciar; Linux: entrada `.desktop`). A janela lista as aplicações KXF instaladas — versão,
aplicação/serviço/ambos, em execução — procura atualizações e instala-as a pedido. No Windows é
uma janela nativa desenhada pelo WebView2 do sistema (sem navegador); aplicações com serviço
são atualizadas pelo serviço KXF Updater, que tem os privilégios necessários. No Linux/macOS usa
os diálogos do sistema.

No Windows e no Linux o KXF Updater mostra um ícone na bandeja desde o login (estado das
atualizações, abrir a janela, procurar agora); fechar o ícone não para as atualizações. No macOS
ainda não há ícone. / A tray icon (Windows, Linux) shows the update state and opens the window.

### Onde ficam os artefactos

Nada é gerado dentro do projeto: os artefactos, o lock e o estado do `--start` ficam em
`~/kaxf-apps/releases/<projeto>/` (`KXF_RELEASES` muda a base). Os scripts e o `prepare` recebem a
pasta do projeto em `KXF_DIST`. Cópias do mesmo projeto (clones, worktrees) partilham a pasta: um
build de outra cópia é sempre recompilado, nunca reutilizado.

Artifacts are built in `~/kaxf-apps/releases/<project>/`, never inside the project; scripts get it as
`KXF_DIST`.

### Programas com serviço próprio

Um programa que instala o próprio serviço não precisa de nada no `kaxf.yml`: basta trazer no binário o
texto `kxf-self-service/v1` e responder aos comandos `kxf-setup` (corre depois de instalar) e
`kxf-remove` (corre antes de desinstalar). Ambos correm como o utilizador; o programa pede ele próprio a
autorização de administrador e só termina quando acabar. Se `kxf-remove` falhar, nada é apagado. Só em
instalações em modo aplicação.

A program that installs its own service carries `kxf-self-service/v1` and answers `kxf-setup` and
`kxf-remove`; no manifest entry is needed. It elevates itself and returns when done.

### Desinstalação

O desinstalador guardado na pasta da instalação corre sempre como cópia temporária separada,
para a pasta não ter ficheiros abertos. Para e remove o serviço, termina todos os processos que
correm da instalação (aplicação, ícone na bandeja, host do serviço) e só depois apaga os ficheiros;
a cópia temporária é apagada quando termina.

The uninstaller runs as a separate temporary copy; it stops and removes the service and ends
every process of the installation before deleting its files.

No Windows, um ficheiro que continue preso (a imagem de um programa em execução, como um `.old`
deixado por uma atualização) não faz falhar a remoção: sai da pasta da instalação com outro nome
(`~removed-…`, ao lado dela) e é apagado no reinício seguinte. Vale também para o KXF Updater.
Sem permissão de administrador não há apagamento no reinício e esse ficheiro fica no disco.

On Windows a file still locked (a running image) does not fail the removal: it is moved beside
the folder and deleted at the next restart (administrator rights; otherwise it stays on disk).

### Desinstalar o KXF Updater

O KXF Updater tem desinstalador próprio: a entrada «Desinstalar KXF Updater» do menu de
aplicações (e, no Windows, «KXF Updater» em Aplicações e funcionalidades) e o botão com o mesmo
nome no rodapé da janela KXF Updater. Pergunta o que remover:

- **Apenas o KXF Updater** — remove o serviço de atualizações, o agente de login (ícone na
  bandeja), as entradas do menu e o `kxf` reduzido no PATH (o do utilizador e, no Windows ou como root, o da máquina; nunca o `kxf` completo). As
  aplicações continuam instaladas e a funcionar (o KXF Launcher fica), mas sem atualizações
  automáticas; voltar a instalar qualquer aplicação KXF reinstala o updater.
- **O KXF Updater e todas as aplicações** — corre primeiro o desinstalador de cada aplicação
  KXF instalada e depois remove o updater, o KXF Launcher e o estado das atualizações. Se alguma
  aplicação não for removida, o KXF Launcher fica (os atalhos dela precisam dele) e o erro é
  mostrado no fim.

No Windows o serviço e a pasta em `Program Files` são removidos com permissão de administrador
(pedido UAC); a remoção corre de uma cópia temporária, apagada no fim.

```bash
kxf-updater uninstall-updater                      # pergunta (janela/diálogo ou terminal)
kxf-updater uninstall-updater --updater-only --yes
kxf-updater uninstall-updater --apps --yes
kxf updater uninstall [--updater-only|--apps]      # o mesmo pelo kxf reduzido
```

KXF Updater has its own uninstaller («Uninstall KXF Updater» in the applications menu, Apps &
features on Windows, and the window footer): it removes the KXF Updater only (applications stay,
without automatic updates) or every KXF application and then the updater.

### Ícone na bandeja de um serviço

Um serviço corre fora da sessão do utilizador e não mostra ícone na bandeja.
`installer.tray_args` declara os argumentos com que o programa arranca no login do utilizador
quando é instalado como serviço (por exemplo, só o ícone na bandeja ligado ao serviço):

```yaml
installer:
  mode: application
  flexible: true
  service_args: [-headless]
  tray_args: [-service-tray]
```

The KXF Updater window (applications menu) lists the installed KXF applications and installs
their updates. `installer.tray_args` starts the program at login when it runs as a service.

The update strategy lives in the project repository and is published with every release
(`kxf-update.json`, KXF-signed). The KXF Updater service, shared by all KXF applications,
verifies it against the root pinned at installation and applies auto, user-decide or
auto-later updates; critical releases are installed at once.

## KXF Launcher

Os instaladores instalam o **KXF Launcher** (`kxf-launcher`, uma cópia do programa KXF
Updater), o ponto de entrada único de cada instalação. Atalhos do menu, serviços
(systemd, LaunchAgent, serviço Windows), entradas de login (tray) e de desinstalação
(atalho «Desinstalar …» e «Aplicações e funcionalidades») iniciam o launcher, nunca o
binário: `kxf-launcher launch <recibo> <binário> [args]` aplica uma atualização pendente
(on-restart ou aprovada) e inicia o binário; `kxf-launcher uninstall <recibo>` abre o
desinstalador. Os atalhos mantêm o **ícone da aplicação** (Windows: `IconLocation` do
executável; Linux: `Icon=` da entrada; macOS: o bundle executa um script que chama o
launcher). Locais: `%LOCALAPPDATA%\Programs\KXF\kxf-launcher.exe` (no modo serviço do
Windows, uma cópia junto do binário em `%ProgramFiles%\KXF\…`),
`~/.local/share/kxf-updater/kxf-launcher`, `~/Library/Application Support/KXF/kxf-launcher`.
Instalações anteriores e `kaxf bin install` (sem updater) continuam a iniciar o binário.
/ Installers add the KXF Launcher: every shortcut, service, login and uninstall entry
starts it; it applies a pending update before starting the binary and keeps each
shortcut's own icon.

## Contrato de controlo / Control contract (kxf-control/1)

Todo o binário Go compilado por `kaxf bin` (pacote `main`) leva um runtime de controlo
gerado no build (`kxf_control_gen.go`, adicionado com `go build -overlay` — os ficheiros do
projeto não mudam; alvos com `command` próprio recebem-no por `GOFLAGS`/`KXF_OVERLAY`).
`control: false` no target desativa-o.

Quando o kxf (`build --start`) ou o KXF Launcher iniciam o binário, `KXF_CONTROL` indica um
socket local (Unix domain socket; no Windows 10+ AF_UNIX). O runtime escuta nele (e retira a
variável do ambiente, para os processos filhos não a herdarem) e responde a um pedido JSON
por linha com `{"ok":true,"data":…}` ou `{"ok":false,"error":"…"}`:

| Comando | Por omissão |
|---|---|
| `hello` | protocolo, projeto, target, versão, PID, SO/arquitetura e comandos |
| `status` | PID, início e uptime (+ `app` com o que o programa reporta) |
| `stop` | paragem graciosa: sinal Interrupt (Linux/macOS); `os.Exit(0)` no Windows sem hook |
| `reload`, `focus`, `logs` | `unsupported`, salvo hook do programa |

O programa estende o comportamento declarando em `package main`:

```go
func kxfControl(cmd string) (result any, handled bool)
```

Usos: `build --start` pede `stop` à instância anterior antes de a substituir (sinais só se
não responder) e limpa os processos que ela deixou; `kaxf bin control TARGET
hello|status|stop|reload|focus|logs` fala com a instância do `--start`; o KXF Launcher dá a
cada instalação e papel (`app`, `service`, `tray`) o seu socket
(`$TMPDIR/kxf-<id>-<papel>-<uid>.ctl`) e, ao abrir a aplicação já em execução, pede `focus`
em vez de iniciar outra instância. Binários não Go podem implementar o mesmo protocolo.
/ Every Go binary built by kxf answers hello, status, stop, reload, focus and logs on the
socket named by KXF_CONTROL; programs extend it with `kxfControl`.

## `kxf service` — aplicações instaladas no terminal / installed apps in the terminal

```sh
kxf service list                      # aplicações e serviços KXF deste computador
kxf service status [ID...]            # estado, versão e atualização disponível
kxf service start|stop|restart ID...  # o serviço (ou a aplicação, sem serviço)
kxf service update [ID...|--all]      # instalar já a atualização disponível
kxf service check                     # pedir ao KXF Updater uma verificação imediata
kxf service logs ID [-f] [-n 200]     # log do serviço (journalctl no Linux; ficheiro no Windows)
kxf service open ID                   # abrir a aplicação (pelo KXF Launcher)
kxf service control ID CMD            # kxf-control/1: hello, status, stop, reload, focus, logs
kxf service uninstall ID              # iniciar o desinstalador
```

`ID` é `kxf-<projeto>-<target>`, o target ou o título (sem distinguir maiúsculas). `stop`
pede primeiro uma paragem graciosa pelo contrato de controlo.

### O `kxf` reduzido e o KXF Updater em cada instalador / The reduced `kxf` and the KXF Updater

Todos os instaladores levam o programa KXF Updater, que é também o KXF Launcher e o **`kxf` reduzido** do
computador de cliente: só `kxf service …` (ver, arrancar, parar, atualizar, registos e desinstalar as
aplicações instaladas), `kxf updater [uninstall]` e `kxf version`. Os comandos de desenvolvimento (`bin`,
`promote`, `sign`, `env`, `auth`, …) e o código de assinatura e de tokens **não são compilados** nele. Fica
marcado com o build do `kxf` que gerou o instalador (`kxf version` → `kxf runtime <VERSION>`), com o SHA-256
fixado no instalador. / Every installer carries the KXF Updater program, which is also the KXF Launcher and
the reduced `kxf` of a client computer: `service`, `updater` and `version` only. Developer commands, signing
and token code are not compiled into it. It is stamped with the build of the generating `kxf`.

**Uma regra para os três.** O que for mais antigo é substituído no mesmo sítio, de forma atómica; o que for
igual ou mais recente fica. Um instalador mais antigo nunca rebaixa o KXF Updater, o KXF Launcher nem o
`kxf`. Uma falha nunca estraga a instalação da aplicação. / Older is replaced, equal or newer stays; an older
installer never downgrades any of them.

**O `kxf` no computador.** O instalador procura `kxf`/`kaxf` na pasta do utilizador, na da máquina e no `PATH`:

- `kxf` reduzido mais antigo: substituído;
- `kxf` **completo** (de desenvolvimento): nunca é substituído; se for mais antigo, fica e aparece um aviso;
- outro programa chamado `kxf` (um script, por exemplo): não é tocado;
- nenhum: é instalado, com o alias `kaxf`, em `~/.local/bin` (Linux, macOS; `/usr/local/bin` como root) ou em
  `%ProgramFiles%\KXF\bin` (Windows com administrador, junto ao `PATH` da máquina; sem administrador,
  `%LOCALAPPDATA%\Programs\KXF\bin`).

No Windows o `PATH` da máquina vem antes do do utilizador: quem instalar depois um `kxf` completo num
computador com o reduzido em `Program Files` tem de remover primeiro o reduzido (desinstalar o KXF Updater).

**Comparação.** Primeiro a versão (ficheiro `VERSION` da raiz, subido à mão). Como a versão não muda a cada
alteração, builds da mesma versão são ordenados pela data do commit e depois pela data de compilação,
gravadas no `kxf` por `scripts/bin-tool.sh` (`-X main.stamp=…`) e passadas ao programa do instalador. Um
`kxf` sem essa marca usa a data do commit que o Go regista. Programas instalados antes desta marca contam
como mais antigos. Um instalador gerado por um `kxf` com versão `dev` não substitui nada. / The version
(root `VERSION` file, bumped by hand) comes first; builds of one version are ordered by commit time, then
compilation time. Programs from before the stamp count as older.

**Segurança.** A versão é lida do ficheiro, sem o executar. Um instalador a correr como administrador (ou
root) só altera o `kxf` de pastas que só o administrador pode mudar e não executa um programa KXF que já
estivesse numa pasta do utilizador (o botão «Abrir» pede então o atalho). Num Windows elevado, o `kxf` das
pastas do utilizador é atualizado pela parte não elevada do assistente. / Versions are read without executing
anything; an elevated installer only changes admin-only copies of `kxf`.

**Instaladores antigos.** Os gerados antes desta regra continuam a substituir o KXF Updater, o Launcher e o
`kxf` reduzido pelos seus, mesmo mais antigos: convém voltar a gerá-los. / Installers generated before this
rule still downgrade them: generate them again.

## Dados, configurações e desinstalação

Os binários e os dados nunca partilham pasta. Os binários ficam na pasta de instalação, apagada em qualquer desinstalação ou reinstalação. Cada instalação tem uma pasta própria de dados, com `data/` e `config/`:

| Sistema | Pasta |
| --- | --- |
| Linux | `~/.local/share/kxf-data/kxf-<projeto>-<target>` |
| Windows (aplicação) | `%LOCALAPPDATA%\KXF\data\kxf-<projeto>-<target>` |
| Windows (serviço) | `%ProgramData%\KXF\kxf-<projeto>-<target>` |
| macOS | `~/Library/Application Support/KXF/kxf-<projeto>-<target>` |

O KXF Launcher indica-as em `KXF_DATA_DIR` e `KXF_CONFIG_DIR` e arranca o programa na pasta de dados. O que uma instalação antiga tenha escrito junto do binário passa para `data/recovered` em vez de ser apagado.

A desinstalação **mantém** os dados. Os assistentes perguntam «manter» ou «remover tudo»; na linha de comandos usa-se `--uninstall --purge` no instalador ou `kxf bin uninstall --purge`. A remoção silenciosa (Aplicações e funcionalidades, «remover todas» do KXF Updater) mantém os dados.

Um programa que guarde dados noutro sítio traz no binário o texto `kxf-data/v1` e responde a `<programa> kxf-purge`, que corre depois de desinstalar quando a pessoa escolhe remover tudo. Sem isso, «remover tudo» só apaga as pastas do KXF.

## APK Android

```yaml
bin:
  targets:
    mobile:
      dir: services/app-android     # pasta com o gradlew
      android:
        module: app                 # por omissão
        variant: release            # por omissão; --debug força debug
        tasks: [":core:test"]       # opcional, antes de gerar o APK
        args: []                    # opcional, argumentos do Gradle
```

`kxf bin build mobile` gera `~/kaxf-apps/releases/<projeto>/<versão>/<projeto>-mobile-<versão>-android.apk`. A assinatura é a do Gradle do projeto; o `kxf` não lê chaves. Usa o SDK e o JDK partilhados de `~/.android-toolchain` quando `ANDROID_HOME`/`JAVA_HOME` não estão definidos.

`install` envia o APK ao dispositivo ligado (`adb install -r`); `uninstall` mantém os dados da aplicação, salvo com `--purge`. `release` e `publish` ainda não publicam APK: com `'*'` o target é ignorado.
