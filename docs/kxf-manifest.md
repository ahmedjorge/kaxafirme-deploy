# Estrutura completa do manifesto KaxaFirme (KXF)

Este guia descreve o formato usado pelo CLI e a configuração deste projeto.
This guide documents the CLI manifest format and this project's configuration.

## Ficheiro, contexto e compatibilidade / File, context and compatibility

O ficheiro canónico deste checkout é `kaxf.yml`. Também são aceites `kaxf.yaml`,
`kxf.yml` e `kxf.yaml`, com a mesma estrutura YAML. Deve existir **apenas um**
destes quatro nomes na raiz; vários manifestos são um erro. Para adotar
`kaxf.yaml`, renomear o canónico e ajustar eventuais ligações de compatibilidade;
não criar uma segunda cópia. Todos os caminhos deste guia partem da raiz.

The four names are aliases of one format, not configuration layers. Keep exactly
one. `kxf bin` reads the **current directory**, not KXF_HOME or a parent project.
Run from the directory containing the manifest and VERSION. `kxf promote` retains
its existing project discovery and reads the unified manifest when available.

`promote.yml` legado continua suportado por `kxf promote`. Nos projetos migrados,
a ligação `promote.yml -> kaxf.yml` mantém os consumidores antigos. Editar o
canónico, nunca manter duas configurações divergentes. A ligação requer suporte
a symlinks no checkout; no Windows usar o CLI nativo com o canónico real.
Binary commands require a unified manifest; legacy promotion keys remain at the
top level, not under a new `promote:` wrapper.

## Contrato completo dos campos / Complete field contract

| Campo / Field | Tipo / Type | Obrigação, padrão e efeito / Requirement, default and behavior |
| --- | --- | --- |
| `project` | string | Obrigatório; prefixo dos artefactos. Começa por letra/número e só admite letras, números, ponto, `_` e `-`. Required artifact prefix; same allowed characters as target names. |
| `bin` | mapping | Configuração dos binários; coexiste com as chaves de promoção. Native distribution settings alongside promotion settings. |
| `bin.product` | string | Produto de assinatura registado no KXF; por omissão igual a `project`. Registered KXF signing product; defaults to project. |
| `bin.release.repository` | string | `project`, vazio ou omitido: repositório Git da pasta atual. `OWNER/REPO`: outro destino GitHub. Empty/omitted/project uses the current project's repository. |
| `bin.release.tag` | string | Modelo da tag; padrão `v{version}`. Marcadores: `{project}`, `{target}` e `{version}` (obrigatório). Com `{target}`, cada target tem a sua release, para um repositório público partilhado entre projetos. Tag template, default `v{version}`; `{target}` gives each target its own release in a shared repository. |
| `bin.platforms` | string[] | Plataformas padrão quando o target não declara a sua lista e não existe `-p`. Default platforms only when target platforms and CLI overrides are absent. |
| `bin.targets` | mapping | Cada chave é um target compilável; vazio impede operações bin até definir uma receita. Names identify executable targets, not container services. |
| `bin.targets.<nome>.dir` | string | Pasta relativa à raiz, padrão `.`; não pode sair do projeto. Relative module/build directory, defaults to project root. |
| `bin.targets.<nome>.main` | string | Pacote principal Go relativo a dir; padrão `.`. Go main package, e.g. `./cmd/server`; used only without command. |
| `bin.targets.<nome>.ldflags` | string | Flags de ligação do go build padrão; `{version}` é substituído pelo VERSION. No linker flags by default; custom commands must specify their own flags. |
| `bin.targets.<nome>.command` | string[] | Receita alternativa argv; substitui go build. Deve criar um único executável em `{output}`. Overrides default Go build; no implicit shell. |
| `bin.targets.<nome>.prepare` | string[][] | Comandos argv em dir, uma vez por target que precise de build, antes das plataformas em paralelo. Sequential preparation before platform jobs; omitted means none. |
| `bin.targets.<nome>.prepare_os` | mapping | Por sistema do computador que compila (`linux`, `windows`, `darwin`): substitui `prepare` nesse sistema. Um kxf anterior ignora o campo. Per host system, replaces `prepare`; older versions ignore it. |
| `bin.targets.<nome>.scripts` | mapping | Target de scripts: para cada ação (`build`, `release`, `publish`, `clean`, `install`, `reinstall`, `uninstall`, `installer`), a lista de comandos argv a correr em dir. Não é compatível com command/prepare. Script target: per bin action, the commands that do it. |
| `bin.targets.<nome>.platforms` | string[] | Lista padrão do target e limite de plataformas permitidas quando preenchida. CLI pode selecionar um subconjunto; plataforma fora da lista é recusada. Default target matrix and supported-platform restriction. |
| `bin.targets.<nome>.cgo` | boolean | Padrão false/CGO_ENABLED=0. true exige compilador C e bibliotecas para o destino. Does not install cross-compilers or native libraries. |
| `bin.icon` | string | Logo PNG (idealmente 512×512, relativo à raiz) usado por todos os targets: ícone do executável Windows, atalhos Linux/macOS e assistente de instalação. Default PNG logo for every target; SVG is not accepted. |
| `bin.targets.<nome>.icon` | string | Substitui `bin.icon` neste target. Per-target PNG logo override. |
| `bin.targets.<nome>.title` | string | Nome mostrado nos atalhos, nos recursos de versão Windows e no assistente; padrão `<project> <target>`. Display name. |
| `bin.targets.<nome>.gui` | boolean | Programa de ambiente de trabalho: no Windows liga com `-H=windowsgui` (sem janela de consola). Desktop program without a console window on Windows. |
| `bin.targets.<nome>.tags` | string[] | Build tags Go em todas as plataformas. Go build tags. |
| `bin.targets.<nome>.os_tags` | mapping | Build tags adicionais por SO (`linux`, `windows`, `darwin`), p. ex. `darwin: [notray]`. Extra tags per operating system. |
| `bin.targets.<nome>.installer.tray_args` | lista | Argumentos com que o programa arranca no login do utilizador quando corre como serviço (ícone na bandeja). Started at login when installed as a service. |
| `bin.update.policy` | enum | `auto`, `user-decide` (padrão) ou `auto-later`; publicada em cada release (`kxf-update.json`) e aplicada pelo KXF Updater. Update strategy published with each release. |
| `bin.update.urgency` | enum | `low`, `normal` (padrão) ou `critical`; `critical` instala de imediato. Critical releases are installed at once. |
| `bin.update.interval` | duration | Frequência da verificação, padrão `6h`, mínimo `5m`. Check interval. |
| `bin.targets.<nome>.update` | mapping | Substitui `bin.update` neste target. Per-target override. |
| `bin.targets.<nome>.installer.mode` | enum | `application` (padrão), `service` ou `both`. Application launchers, background service or both registrations. |
| `bin.targets.<nome>.installer.flexible` | boolean | Padrão false: modo fixo. true permite escolher --mode; o assistente de instalação mostra a escolha. Fixed policy by default; flexible installers let the user choose in the setup wizard. |
| `bin.targets.<nome>.installer.service_args` | string[] | Argumentos apenas do processo em serviço; padrão vazio. Arguments for the background service process, not the application launcher. |
| `bin.services` | mapping | Inventário documental dos serviços; não é interpretado como lista de builds pelo CLI. Service inventory metadata; not an executable target declaration. |
| `bin.services.<serviço>.kind` | string | Classificação: go-module, node-or-web, container, source-service ou external-source. Informational source/runtime classification. |
| `bin.services.<serviço>.native` | boolean | Indica se o inventário encontrou uma entrada nativa; não certifica compilação ou runtime. Static inventory indication, not build certification. |
| `bin.services.<serviço>.reason` | string | Motivo/código do inventário: empacotamento pendente, contentor ou entrada Go. Informational readiness reason. |
| `bin.services.<serviço>.build_scripts` | string[] | Scripts existentes no package.json para orientar receita futura; não são executados automaticamente. Existing npm script names, not automatic native packaging. |
| `bin.services.<serviço>.compose` | string | Ficheiro Compose onde o serviço foi encontrado; só metadados. Source Compose file, not an include directive. |
| `bin.prerequisites` | mapping | Metadados documentais para projetos sem manifesto antigo; o CLI verifica VERSION/assinatura em runtime. Informational prerequisites, not a second configuration engine. |
| `bin.prerequisites.version_file` | string | Documenta VERSION; não altera o caminho lido pelo CLI. Documentation only; VERSION path is fixed at cwd/VERSION. |
| `bin.prerequisites.version_present` | boolean | Fotografia do inventário; pode ficar desatualizada. Inventory snapshot, not an override of runtime validation. |
| `bin.prerequisites.signing_environment` | string[] | Nomes de variáveis exigidas; nunca contém os seus valores. Names only; never credentials. |

O YAML aceita dados de promoção específicos do projeto e metadados de inventário.
Isso não significa que chaves arbitrárias sejam executadas pelo motor bin.
Confirmar os nomes exatos acima; uma chave desconhecida não configura um build.
Extra promotion and inventory keys do not become binary build instructions.

## Plataformas e seleção / Platforms and selection

Sistemas: `linux`, `windows` (aliases `win`, `win32`) e `darwin` (aliases `mac`,
`macos`). Arquiteturas: `amd64` e `arm64`. Formas aceites: `linux-amd64`,
`linux/amd64`, `windows-arm64`, `mac-arm64`. Só o SO (`-p linux`) usa a arquitetura
do computador que executa o CLI, não necessariamente amd64. Os nomes dos
artefactos normalizam mac/macOS para `darwin`.

Ordem de seleção: opções `-p/--platform` do comando; caso ausentes, platforms do
target; depois bin.platforms; se todas faltarem, linux-amd64, windows-amd64,
darwin-amd64 e darwin-arm64. A lista do target continua a restringir a seleção
explícita. Para install/uninstall é sempre a plataforma do computador atual;
essas ações recusam --platform. No target list, no implicit portability is assumed.

CLI platform overrides take precedence, but cannot bypass a target's declared
supported platforms. Repeat `-p` or pass a comma-separated list. A quoted `'*'`
selects all declared targets. Omitting targets also selects all. Quote the star
to prevent the shell expanding it into filesystem names. Duplicate selections
are deduplicated. Targets build concurrently; --jobs limits the number of jobs.

## VERSION, nomes e saídas / Version, naming and output

VERSION é obrigatório na raiz para build/release/publish/install/installer.
O valor é lido sem espaços no início/fim e preservado, incluindo prefixo v.
Não existe incremento automático no comando bin. Seguir a norma de versionamento
do próprio projeto. A versão e os identificadores só admitem letras/números,
pontos, underscores e hífen, começando por letra ou número; . e .. não são versões.
Clean/uninstall do not require VERSION. Missing VERSION is an actionable prerequisite,
not a reason to invent a release number.

```text
dist/<VERSION>/
  <project>-<target>-<VERSION>-<os>-<arch>[.exe]
  <project>-<target>-<VERSION>-<os>-<arch>[.exe].kxf.json
  <project>-<target>-<VERSION>-<os>-<arch>.sig  # Linux/macOS
  <project>-<target>-<VERSION>-<os>-<arch>-installer[.exe]
  ...installer[.exe].kxf.json
  ...installer.sig                          # Linux/macOS
```

`.kxf.json` é um recibo com projeto, target, versão, plataforma e SHA-256.
A assinatura Windows fica no PE; as outras plataformas usam .sig destacado.
A pasta dist e as pastas de versão não podem ser symlinks. Um lock por projeto
em dist/.kxf-lock impede comandos bin concorrentes sobre a mesma árvore; os
jobs internos continuam em paralelo. Só remover um lock antigo depois de verificar
que nenhum build continua ativo.

## Receita Go e receita personalizada / Go and custom recipes

Sem command, o motor executa go build -trimpath -o OUTPUT [-ldflags FLAGS] MAIN
em dir, com GOOS/GOARCH da plataforma e CGO_ENABLED conforme cgo. Main e ldflags
não são aplicados automaticamente a um command personalizado.

Command e prepare são listas argv, não strings shell. Pipes, &&, expansões $VAR
e redirecionamentos não são interpretados. Quando necessário, chamar um script
versionado como executável, com argumentos explícitos. Prepare corre uma vez por
target que necessita de build, em dir, antes dos jobs de plataforma desse build.
Evitar que targets diferentes escrevam simultaneamente nos mesmos temporários.

Substituições em cada argumento de command / command argument substitutions:

| Placeholder | Valor / Value |
| --- | --- |
| `{output}` | Caminho absoluto e temporário onde deve ser criado o executável final. Absolute staging output file, not a directory. |
| `{version}` | Conteúdo de VERSION normalizado nos extremos. Trimmed root VERSION. |
| `{platform}` | SO-arquitetura normalizados, como linux-amd64. Normalized OS-architecture. |
| `{os}` | linux, windows ou darwin. |
| `{arch}` | amd64 ou arm64. |

Command recebe KXF_OUTPUT, KXF_VERSION, KXF_PLATFORM, KXF_TARGET, KXF_PROJECT,
GOOS, GOARCH e CGO_ENABLED. Prepare recebe KXF_VERSION e o ambiente do processo;
não recebe uma plataforma específica, pois é anterior à matriz. Não existem
substituições de placeholders em prepare. `KXF_PLATFORMS` lista, separadas por vírgulas, as plataformas que
vão ser compiladas, para um script de preparação preparar só o necessário. The executable must include its needed
assets or supply them through a deliberate custom packaging recipe; the installer
embeds one executable, not arbitrary asset directories.

## Targets de scripts / Script targets

Para o que não é um único executável (bibliotecas, pacotes incluídos noutro programa, instaladores com
empacotamento próprio), um target declara `scripts` em vez da receita Go:

```yaml
bin:
  targets:
    desk:
      scripts:
        build: [[./desk/scripts/desk-build.sh, ensure]]
        publish: [[./desk/scripts/desk-build.sh, publish]]
```

`kxf bin build desk` corre os comandos de `build` por ordem, em `dir`, com o terminal ligado, e para no primeiro
erro. `--reinstall` usa `reinstall` se existir. Uma ação sem comandos é recusada antes de correr qualquer target.
Os comandos recebem `KXF_ACTION`, `KXF_TARGET`, `KXF_PROJECT`, `KXF_VERSION` (vazio sem VERSION),
`KXF_PLATFORMS` (as de `-p`, separadas por vírgulas) e `KXF_REINSTALL=1`. O kxf não assina, não regista nem
envia nada: o que o script produz é da responsabilidade dele. Como podem publicar ou instalar fora do kxf, estes
targets **só correm quando indicados pelo nome**; `'*'` e a omissão de targets não os incluem.

Script targets run the project's own commands for each action (no kxf artifact, signing, receipt or upload) and are
only selected by name. A missing action is refused before anything runs.

## Assinatura obrigatória / Mandatory signing

Definir KXF_URL e KXF_SIGN_TOKEN no ambiente; bin.product deve identificar um
produto de assinatura registado e autorizado para o token. Nunca guardar tokens,
chaves privadas nem credenciais no manifesto, exemplos ou Git.
Windows usa Authenticode SHA-256 e o serviço de timestamp configurado em
KXF_SIGN_TIMESTAMP_URL. Linux/macOS recebem uma assinatura destacada RSA/SHA-256
com o certificado do produto e da raiz. A chave privada permanece no KXF.
Uma falha de assinatura faz o build falhar; não existe fallback para publicar
um artefacto sem assinatura.

Detached signatures provide KXF integrity evidence and need a trusted KXF identity
for verification. They do not install a system trust root, provide Apple signing
or notarization, or by themselves satisfy macOS Gatekeeper. Windows trust also
depends on the signing chain trusted by the installation.

## Publicação GitHub / GitHub release repository

`bin.release.repository: project` e parâmetro ausente/vazio são equivalentes:
usa-se o repositório Git da pasta atual. GH_REPO herdado do shell é ignorado
nessa escolha. Para distribuição separada usar OWNER/REPO. Isto seleciona o
destino da release, não altera origin nem os remotes do checkout.
The publisher currently supports GitHub through gh, not arbitrary Git hosting.

A release tem tag v<VERSION>, sem duplicar um v inicial. Se a release faltar,
é criada; para o repositório do projeto usa HEAD como target da nova tag, que
precisa existir remotamente. Num repositório de distribuição separado usa a
branch padrão do destino. É necessário gh autenticado e permissão de escrita.
A upload replaces same-name assets (--clobber), uploads selected binaries, receipts
and detached signatures, plus current installers when already generated and valid.

Release só compila os artefactos da versão/plataforma pedidos que faltarem ou
cujo recibo/hash não corresponder. Publish recompila sempre e depois publica.
Recompilar um binário invalida o seu instalador antigo da mesma versão; executar
installer novamente antes de anexar um instalador atualizado.

### Repositório partilhado entre projetos / Shared distribution repository

Um repositório público de distribuição (por exemplo `BrainsoftGIt/releases`) pode receber os artefactos de
vários projetos para clientes públicos. Cada artefacto precisa então de tags próprias:

```yaml
bin:
  release:
    repository: BrainsoftGIt/releases
    tag: "{target}-v{version}"   # ou "{project}-{target}-v{version}" se os nomes dos targets colidirem
```

- Com `{target}` no modelo, cada target publica a sua release (`flowcore-agentic-v8.38.90.1`), com os seus
  binários, instaladores e `kxf-update.json`. Sem `{target}`, todos os targets partilham a release do modelo.
- Num repositório partilhado, a release «latest» do GitHub é de quem publicou por último. Por isso, um modelo
  diferente do padrão cria também um canal por target: a release `<tag com latest no lugar da versão>`
  (`flowcore-agentic-latest`). O canal só guarda `kxf-update.json` e a assinatura, e o publish substitui-os
  depois de enviar os artefactos da versão. As releases versionadas e o canal são criados com `--latest=false`.
- O instalador grava o canal no recibo (`Spec.Channel`). O KXF Updater lê o manifesto desse canal, e não de
  `releases/latest`, e descarrega os binários da tag versionada indicada no manifesto. Instalações anteriores sem
  canal continuam a ler `releases/latest` do repositório onde foram instaladas: reinstale-as para passarem a
  seguir o canal.
- Os nomes dos targets têm de ser únicos no repositório partilhado; use `{project}` no modelo se não forem.

In a shared repository the GitHub latest release belongs to whoever published last, so a custom template adds a
per-target channel release that only holds the newest signed `kxf-update.json`; installers record it and the
updater reads it instead of `releases/latest`.

## Instalação, serviço e aplicação / Installation policy and OS locations

Mode application regista a aplicação no launcher; service regista um processo
em segundo plano; both regista ambos. Flexible false fixa o modo no manifesto.
Flexible true permite --mode application|service|both; o instalador autónomo
pergunta no terminal se não foi indicado. O CLI direto usa o padrão do manifesto.
--reinstall é obrigatório para substituir uma instalação identificada. --build
obriga a reconstruir antes de instalar; sem ele reutiliza o build atual válido
ou compila o que faltar. --start abre a aplicação no fim, sem prender o terminal
(um serviço já fica a correr). Uninstall só remove instalações geridas pelo KXF.

| Sistema | Aplicação / Application | Serviço / Service |
| --- | --- | --- |
| Linux | ~/.local/share/kxf-PROJECT-TARGET e entrada .desktop em ~/.local/share/applications | Unidade systemd --user em ~/.config/systemd/user; requer sessão systemd de utilizador. |
| macOS | ~/Applications/kxf-PROJECT-TARGET.app | LaunchAgent em ~/Library/LaunchAgents; requer sessão do utilizador. |
| Windows | LOCALAPPDATA/Programs/kxf-PROJECT-TARGET e atalho no menu Iniciar do utilizador | Program Files/KXF/kxf-PROJECT-TARGET; SCM com conta LocalService e host de serviço KXF assinado; exige administrador. |

O serviço Windows usa um host dedicado para executar e controlar o processo filho;
não exige que o binário da aplicação implemente SCM. Service args só afeta esse
processo. O serviço precisa de permissões/configurações próprias para ficheiros,
rede e dados; não herda automaticamente o ambiente interativo do utilizador.
Instalação como serviço não transforma um comando de execução única num daemon.

Standalone installers embed the selected executable and Windows service host when
needed. They accept --mode, --reinstall, --uninstall and --help. They do not
provision databases, network infrastructure, drivers, runtimes or third-party
services, and application registration does not imply a graphical UI exists.

## Comandos e limpeza / Command lifecycle

| Comando / Command | Efeito / Effect |
| --- | --- |
| bin build TARGET... | Executa prepare/build/assinatura; publica a nova versão em dist e remove versões anteriores dos mesmos targets/plataformas após sucesso. |
| bin release TARGET... | Reutiliza artefactos atuais válidos, compila os ausentes e faz upload para a release. |
| bin publish TARGET... | Executa sempre build e depois release para a mesma seleção. |
| bin clean TARGET... | Remove artefactos/instaladores com recibo KXF nas versões locais; -p restringe plataformas. Não apaga ficheiros alheios nem releases remotas. |
| bin install TARGET... | Seleciona apenas o SO/arquitetura atuais, obtém o build e instala a aplicação/serviço configurados. |
| bin uninstall TARGET... | Remove os registos e ficheiros da instalação KXF do utilizador/plataforma atuais. Não apaga dados externos do serviço. |
| bin installer TARGET... | Obtém builds atuais e compila executáveis de instalação autónomos para as plataformas pedidas. |

Builds com erro mantêm as versões anteriores desse target/plataforma. Não alterar
recibos à mão. A limpeza é local e seletiva. A geração dos instaladores exige o
Go toolchain; a execução do instalador gerado não exige Go. Builds personalizados
podem exigir outras ferramentas, que devem ser disponibilizadas pelo operador.
Default build concurrency is min(4, number of CPUs); --jobs N selects another
positive limit. KXF_LANG=pt-PT/en-US selects CLI-owned message language.

## Exemplo completo / Full example

O exemplo seguinte demonstra todos os campos executáveis. É um exemplo de formato,
não substitui automaticamente os targets reais listados mais abaixo. Command é
alternativo à receita Go; remover command para usar dir/main/ldflags diretamente.
The example shows the full shape, not a claim that every service is portable.

```yaml
project: kaxafirme
bin:
  product: kaxafirme
  release:
    repository: project
  platforms:
  - linux-amd64
  - windows-amd64
  - darwin-arm64
  targets:
    example:
      dir: services/example
      main: ./cmd/server
      ldflags: -s -w -X main.version={version}
      prepare:
      - - go
        - mod
        - download
      command:
      - go
      - build
      - -trimpath
      - -ldflags
      - -s -w -X main.version={version}
      - -o
      - '{output}'
      - ./cmd/server
      platforms:
      - linux-amd64
      - windows-amd64
      - darwin-arm64
      cgo: false
      installer:
        mode: application
        flexible: true
        service_args:
        - --headless
  services:
    example-web:
      kind: node-or-web
      native: false
      reason: requires-native-packaging
      build_scripts:
      - build
```

## Configuração específica deste projeto / This project's configuration

Projeto / Project: `kaxafirme`. Produto de assinatura / Signing product: `kaxafirme`.
Repositório / Repository: `project`. VERSION atual / Current VERSION: `v1.12.0`.

| Target | dir | main | Plataformas / Platforms | Instalação / Installation |
| --- | --- | --- | --- | --- |
| `kxf` | `cli` | `./cmd/kxf` | `linux-amd64`, `linux-arm64`, `windows-amd64`, `darwin-amd64`, `darwin-arm64` | application; flexible=true |
| `kxf-sign` | `cli` | `./cmd/kxf-sign` | `linux-amd64`, `linux-arm64`, `windows-amd64`, `darwin-amd64`, `darwin-arm64` | application; flexible=true |
| `backup-agent` | `services/backup-agent` | `./cmd/backup-agent` | `linux-amd64`, `linux-arm64` | service; flexible=true |
| `agent` | `services/server/agent` | `.` | `linux-amd64`, `linux-arm64` | service; flexible=true |
| `vaultd` | `services/server/agent` | `./vault/vaultd` | `linux-amd64`, `linux-arm64` | service; flexible=true |
| `desk-launcher` | `desk/launcher` | `.` | `linux-amd64`, `windows-amd64` | application; flexible=true |
| `desk-supervisor` | `desk/supervisor` | `.` | `linux-amd64`, `windows-amd64` | application; flexible=true |
| `desk-uninstaller` | `desk/uninstaller` | `.` | `linux-amd64`, `windows-amd64` | application; flexible=true |

## Promoção preservada / Preserved promotion

Os seguintes blocos continuam na raiz do mesmo YAML. As suas semânticas pertencem ao tooling promote já usado pelo projeto; os comandos bin só interpretam project e bin.
Existing promotion blocks stay at the root; binary commands interpret project and bin only.

| Chave / Key | Responsabilidade / Responsibility |
| --- | --- |
| `stages` | Hierarquia de ambientes de promoção; a ordem define as etapas. |
| `current_stage` | Ambiente ativo; não é a branch Git nem a versão do binário. |
| `profile` | Perfil Compose padrão usado pelos fluxos promote. |
| `project` | Nome de promoção e prefixo de artefactos; preservar identificadores de compatibilidade. |
| `dist` | Diretório de deployment do promote; não altera a saída fixa dist/<VERSION> dos binários. |
| `secrets` | Declarações de geração de segredos por ambiente; não são valores literais nem tokens de assinatura. |
| `compose_files` | Ficheiros Compose usados na orquestração do projeto. |
| `backup` | Backup proposto antes de atualizar a stack; ver [Backup antes de atualizar](#backup-antes-de-atualizar--backup-before-updating). |
| `dev` | Overrides, volumes e watchers do desenvolvimento; preservados no manifesto unificado. |

Estrutura dos blocos existentes (caminhos, sem expor valores) / Existing key paths, values omitted:

```text
stages
current_stage
profile
project
dist
secrets
secrets.JWT_SECRET
secrets.JWT_SECRET.type
secrets.JWT_SECRET.length
secrets.ENCRYPTION_KEY
secrets.ENCRYPTION_KEY.type
secrets.ENCRYPTION_KEY.length
secrets.POSTGRES_PASSWORD
secrets.POSTGRES_PASSWORD.type
secrets.POSTGRES_PASSWORD.length
secrets.MINIO_SECRET_KEY
secrets.MINIO_SECRET_KEY.type
secrets.MINIO_SECRET_KEY.length
secrets.BACKUP_AGENT_TOKEN
secrets.BACKUP_AGENT_TOKEN.type
secrets.BACKUP_AGENT_TOKEN.length
compose_files
dev
dev.dockerfile
dev.compose_files
dev.services
dev.services.backend
dev.services.backend.volumes
dev.services.frontend
dev.services.frontend.volumes
dev.volumes
dev.volumes.develop_be_node_modules
dev.volumes.develop_app_node_modules
dev.volumes.develop_app_watch_change
dev.watch
dev.watch.frontend
dev.watch.frontend[]
dev.watch.frontend[].path
dev.watch.frontend[].action
dev.watch.frontend[].exec
dev.watch.backend
dev.watch.backend[]
dev.watch.backend[].path
dev.watch.backend[].action
dev.watch.backend[].exec
```

## Backup antes de atualizar / Backup before updating

`backup.before_update` marca os componentes críticos do projeto, a modalidade (estratégia) de backup de cada um e se o
backup vem ativo quando a stack é atualizada no KXF («Atualizar stack»). É o ponto de partida: no momento da atualização
o utilizador pode ativar ou desativar o backup, selecionar ou retirar componentes e trocar a modalidade.
Lido do repositório da stack (raiz ou pasta do Compose); só se aplica a stacks Git.

`backup.before_update` marks the critical components, the backup method of each one and whether the backup comes on when
the stack is updated in KXF. It is only the starting point: the operator can change all of it. Git stacks only.

```yaml
backup:
  before_update:
    enabled: true              # true: já ativo / already on; false (padrão / default): o utilizador ativa / the user turns it on
    compression: medium        # none | low | medium (padrão / default) | high
    stages: [test, prod]       # só vem ativo nestes stages / comes on in these stages only
    components:
      - service: postgres      # nome do serviço no Compose / Compose service
        methods:               # lista única, ou uma por stage / one list, or one per stage
          default: [pg_dump]
          prod: [pg_dumpall]
      - service: redis
        methods: [redis_rdb_full]
      - volume: uploads        # nome do volume no Compose / Compose volume
        stages: [prod]         # só proposto em prod / proposed in prod only
      - stack: true            # snapshot de toda a stack / whole stack
        interruption: none
        enabled: false         # crítico, mas não selecionado / critical, not selected
```

| Campo / Field | Efeito / Effect |
| --- | --- |
| `enabled` | Backup ativo à partida. Padrão / default: `false`. |
| `stages` | Stages em que vem ativo; nos outros o utilizador pode ativá-lo. Sem ele, todos. Uma stack sem `STAGE` só fica ativa sem esta lista. / Stages where it comes on; absent: all. |
| `compression` | `none`, `low`, `medium` (padrão / default) ou `high`. Feita no servidor da stack, antes da rede. / Done on the stack's server, before the network. |
| `components[].service`, `.volume`, `.stack` | Exatamente um por componente / exactly one per component. |
| `components[].stages` | Stages em que o componente é proposto. Sem ele, todos. / Stages where the component is proposed; absent: all. |
| `components[].methods` | Lista, ou uma lista por stage com `default`. Modalidades por preferência; usa-se a primeira que exista para o recurso. Sem ela, a rápida e segura. / In order of preference; without it, the quick and safe one. |
| `components[].enabled` | Selecionado à partida. Padrão / default: `true`. |
| `components[].interruption` | Só `stack`: `none`, `stack` (padrão / default) ou `all`. |

| Recurso / Resource | Modalidades / Methods | Rápida e segura / Quick and safe |
| --- | --- | --- |
| Qualquer serviço / any service | `container`, `volume` (os volumes que usa / the volumes it mounts) | `volume` |
| PostgreSQL, PostGIS, TimescaleDB | `pg_dump`, `pg_dumpall`, `pg_dump_schema`, `pgbackrest_full`, `pgbackrest_diff`, `pgbackrest_incr` | `pg_dump` |
| MySQL, Percona | `mysqldump`, `mysqldump_all`, `mysqldump_schema`, `xtrabackup_full`, `xtrabackup_diff`, `xtrabackup_incr` | `mysqldump` |
| MariaDB | `mysqldump`, `mysqldump_all`, `mysqldump_schema`, `mariadb-backup_full`, `mariadb-backup_diff`, `mariadb-backup_incr` | `mysqldump` |
| MongoDB | `mongodump`, `mongodump_oplog`, `mongodump_db` | `mongodump` |
| Redis, Valkey, KeyDB | `redis_rdb_*`, `valkey_rdb_*`, `keydb_rdb_*` (`full`, `diff`, `incr`) | `*_rdb_full` |

`pg_dump`, `mysqldump` e `mongodump_db` copiam a base indicada nas variáveis do container (`POSTGRES_DB`,
`MYSQL_DATABASE`, `MONGO_INITDB_DATABASE`); se não a definir, escolher a modalidade de todas as bases.
These copy the database named by the container's variables; without one, choose the all-databases method.

O manifesto só aceita identificadores, nunca comandos. Os backups correm um de cada vez, com compressão moderada na origem e sem teste de
restauro, e só depois a atualização é guardada e aplicada; se um falhar, nada é guardado nem aplicado. O Git pull é anterior.
The manifest takes ids, never commands. If one backup fails, nothing is saved or applied. The Git pull runs earlier.

O stage é o que a stack tem **antes** da atualização (variável `STAGE`), porque é dele que são os dados.
The stage is the one the stack has before the update.

## Serviços partilhados / Shared services

`shared_services` indica os serviços de infraestrutura do Compose que o projeto recomenda usar a partir de um
[serviço partilhado](shared-services.md) do servidor. Só o KXF o lê: `docker compose up` e o resto do `kaxf` ignoram-no, e o
projeto continua a declarar e a usar o seu próprio serviço. É uma proposta. Ao criar a stack, vem escolhido o primeiro
partilhado compatível; ao atualizar, é recomendado e só se aplica se o utilizador o escolher, porque a stack para durante a cópia.

`shared_services` lists the Compose services the project recommends to take from a shared one of the server. Only KXF reads it.
A new stack starts with the first compatible shared service selected; an update only recommends it, since moving data stops the stack.

```yaml
shared_services:
  - service: mongo          # nome do serviço no Compose / Compose service
  - service: redis
    stages: [main, test]    # opcional; sem ele, todos / optional; absent: all
```

Stacks Git apenas. As credenciais não se declaram aqui: o KXF reconhece-as no Compose, ou pela diretiva `# @shared`.
Git stacks only. Credentials are not declared here: KXF reads them in the Compose files, or from `# @shared`.

Com o serviço já partilhado, um componente `service` de `backup.before_update` copia só as bases dessa stack (MongoDB).
Once shared, a `service` component of `backup.before_update` copies only that stack's databases (MongoDB).

## Inventário e limitações / Inventory and readiness

| Serviço / Service | Tipo / Kind | Nativo no inventário / Native | Motivo / Reason |
| --- | --- | --- | --- |
| `services/app` | node-or-web | false | requires-native-packaging |
| `services/server` | node-or-web | false | requires-native-packaging |
| `desk/desktop` | node-or-web | false | requires-native-packaging |
| `backend` | container | false | container-service |
| `backup-agent` | container | false | container-service |
| `frontend` | container | false | container-service |
| `postgres` | container | false | container-service |
| `redis` | container | false | container-service |
| `minio` | container | false | container-service |
| `centrifugo` | container | false | container-service |

Um serviço web/Node, uma imagem Docker externa, uma biblioteca Go sem main ou um
projeto Java/Python não se torna um executável por ser listado em services.
Definir primeiro uma receita de empacotamento correta em targets; validar assets,
framework, bibliotecas nativas e dependências do serviço. Não copiar comandos
Go para um serviço sem pacote main. A análise estática de entrada executável
não substitui o build, a assinatura real ou os testes de instalação em cada SO.

To add a target: identify its executable entry point, build/asset preparation,
platform support and required runtime dependencies; declare the target; configure
the signing product and version; build a single platform first; test the actual
executable/installer; then expand the matrix. Keep runtime data and secrets out
of distribution artifacts and preserve existing product versioning conventions.
