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
kaxf bin install TARGET --build --reinstall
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
executados uma vez por target antes dos builds. `cgo: true` requer compilador C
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

`kaxf bin installer TARGET` creates the three flavours; `--kind` selects some of them.

`kaxf bin release|publish TARGET --installer` gera também o instalador nativo (`--installer-web`, `--installer-cli` para as outras variantes, combináveis) e
publica-os na release. / Also builds and uploads the installers.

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

- `auto`: descarrega, instala e reinicia o serviço e a aplicação em execução.
- `user-decide`: pergunta ao utilizador (no Windows uma janela do agente de sessão; no
  Linux zenity/kdialog; no macOS um diálogo); uma recusa vale até à versão seguinte.
- `auto-later`: descarrega e deixa pronto; aplica quando o programa não está em execução
  ou no próximo arranque do serviço de atualizações.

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

### Desinstalação

O desinstalador guardado na pasta da instalação corre sempre como cópia temporária separada,
para a pasta não ter ficheiros abertos. Para e remove o serviço, termina todos os processos que
correm da instalação (aplicação, ícone na bandeja, host do serviço) e só depois apaga os ficheiros;
a cópia temporária é apagada quando termina.

The uninstaller runs as a separate temporary copy; it stops and removes the service and ends
every process of the installation before deleting its files.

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
