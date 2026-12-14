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
on Linux/macOS and requires elevation on Windows. The generated installer accepts
`--mode`, `--reinstall`, `--uninstall` and `--help`; flexible mode prompts in a terminal.

Sem `KXF_URL`, o CLI descobre o backend KaxaFirme em execução no Docker local,
incluindo Docker Desktop e instalações sem porta da API publicada. Sem token,
usa autorização temporária de dois minutos, limitada ao produto, revogada após
cada pedido. Isto exige acesso administrativo ao socket Docker e uma conta de
administrador ativa no KaxaFirme; os pedidos passam pela API normal e são auditados.
Não exporta segredos da instalação nem grava tokens no projeto. A autoridade e o
produto devem estar previamente configurados em **Definições → Assinatura**.

Without `KXF_URL`, the CLI discovers the running KaxaFirme backend on local Docker,
including Docker Desktop and installations with no published API port. Without a
token, it uses a two-minute product-scoped token, revoked after each request.
This requires administrative access to the Docker socket and an active KaxaFirme
administrator account. Requests use the normal authenticated and audited API;
installation secrets are never exported and tokens are never saved to the project.
Configure the signing authority and product in **Settings → Signing** first.

Para usar outra instância, definir `KXF_URL` e `KXF_SIGN_TOKEN` no ambiente do
comando, nunca no manifesto. Uma URL explícita exige token explícito e nunca usa
credenciais da instalação local. Docker remoto e várias instalações locais exigem
esta configuração explícita; uma recusa de assinatura nunca é contornada.
O produto em `bin.product` deve estar registado no KXF. Windows usa Authenticode;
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
  release:
    repository: project # default; alternatively owner/repository
  platforms: [linux-amd64, windows-amd64, darwin-arm64]
  targets:
    api:
      dir: services/api
      main: ./cmd/server
      ldflags: -s -w -X main.version={version}
      installer:
        mode: service
        flexible: true
        service_args: [--headless]
    tool:
      dir: tools/cli
      main: .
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
