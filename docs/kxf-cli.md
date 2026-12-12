# KXF CLI (`kxf` / `kaxf`) e alvos `bin-*`

O `kxf` (alias `kaxf`) é a linha de comandos principal do KaxaFirme (KXF) para o computador onde corre uma
instância local. Código em `cli/` (Go, módulo `kaxafirme/kxf`).

| Comando | O que faz |
| --- | --- |
| `kxf promote <args>` | Corre o `bin/promote` do checkout. O checkout é a pasta atual (ou uma acima), `KXF_HOME`, ou o guardado com `kxf home set <dir>`. Os comandos já portados para Go correm nativamente em qualquer SO, sem Bash (hoje: `stages list\|create\|remove`, mais as funções de versão em `cli/internal/promote`). Os restantes ainda delegam no `bin/promote` (Linux e macOS; no Windows falham com mensagem clara) até serem portados. |
| `kxf sign <args>` | Assinatura Authenticode remota (antigo `kxf-sign`; ver [binary-signing.md](binary-signing.md)). |
| `kxf desk start\|stop\|restart\|status\|logs` | Gere o serviço systemd do KaxaFirme Desk instalado (utilizador, depois sistema). |
| `kxf home [set <dir>]` | Mostra ou memoriza o checkout. |
| `kxf completion bash` | Completion do `kxf`/`kaxf`; `kxf promote <TAB>` usa o completion do `bin/promote`. |

## Alvos make

| Alvo | Efeito |
| --- | --- |
| `make bin-build[-cli\|-desk]` | Apaga os binários de versões anteriores e compila o CLI (`dist/bin/kxf-<versão>-<os>-<arch>` para linux/darwin amd64+arm64 e windows amd64, com `SHA256SUMS`) e o desk. |
| `make bin-release[-cli\|-desk]` | Publica em GitHub releases (`kxf-v<versão>`; o desk usa a sua convenção). Se não houver binários da versão atual, compila antes com `bin-build`. |
| `make bin-publish[-cli\|-desk]` | Compila sempre (`bin-build`) e publica (`bin-release`). `DRY_RUN=1` mostra os passos de publicação. |
| `make bin-install[-cli\|-desk]` | Instala o CLI em `~/.local/bin` (`KXF_BIN_PREFIX`) com o alias `kaxf`, `PATH` e bash completion via bloco em `~/.bashrc`; o desk com `desk/installer/install.sh --user`. Ignora se a versão atual já está instalada. |
| `make bin-reinstall[-cli\|-desk]` | Reinstala sempre. |
| `make bin-uninstall[-cli\|-desk]` | Para o serviço e os processos do desk e remove os binários, o bloco do `~/.bashrc` e o completion. Os dados do desk ficam (use `desk/installer/uninstall.sh --user --purge` para os apagar). |
| `make bin-clean[-cli\|-desk]` | Remove os binários compilados. |

A versão é a do ficheiro `VERSION`. O instalador do desk só corre em Linux; no Windows use `desk/installer/install.ps1`.

## Portar o `bin/promote` para Go

O objetivo é o `kxf promote` correr em Linux, macOS e Windows sem Bash. A porta é incremental: cada comando
portado entra em `native` (`cli/internal/promote/promote.go`) e deixa de delegar no Bash. Feito: `stages`
(preserva o resto do `promote.yml`, ao contrário do Bash, que o reescrevia só com `stages:`) e as funções de
versão (`CurrentVersion`, `IncrementVersion`, `ResolveVersions`). Por portar: `init`, `plan`, `stage`, `publish`,
`republish`, `build`, `pull`, `downgrade`, `status`, `normalize`, `auth`, `install`, `env`, `declare`, `run`,
`stop`, `dev`, `watch`, `check`, `context`.
