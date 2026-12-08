# Reduzir falsos positivos (Defender / antivírus) — Windows

Binários Go sem metadados e sem assinatura que lançam processos, escrevem em `ProgramData` e se auto-atualizam são sinalizados por heurísticas.
O build aplica as práticas legítimas abaixo (mesmo critério do flowcore-win32).

| Medida | Onde |
|---|---|
| Versão, empresa, descrição e *manifest* (`asInvoker`, DPI, long paths) em `main.exe` e `kaxafirme-supervisor.exe` | `scripts/winres.sh` (go-winres) |
| Sem `-s -w`, com `-trimpath` e `-buildvcs=false` | `scripts/build-windows.sh` |
| Sem packers/UPX nem ofuscação | — |
| Assinatura Authenticode SHA-256 com carimbo de tempo dos `.exe` próprios (`bin/*.exe`, `main.exe`, `desktop/KaxaFirme.exe`) | `scripts/sign-windows.sh` |
| `SHA256SUMS` por release; o atualizador recusa pacotes com soma errada | `scripts/release.sh`, `launcher/update.go` |
| Elevação por `ShellExecuteEx` ("runas") em vez de `powershell Start-Process -Verb RunAs` | `launcher/proc_windows.go` |
| O instalador não cria exclusões no Defender nem desliga proteções | `installer/install.ps1` |

## Assinatura
`sign-windows.sh` assina sempre (falha se não conseguir; `SIGN=off` desativa). Sem configuração gera uma vez um certificado próprio em `~/.config/kaxafirme-signing/`
(fora do repositório, chave dentro do `.pfx`, permissões 600 — faça cópia de segurança, nunca o publique); o pacote leva `config/kaxafirme-codesign.cer` que o
`install.ps1` importa em `TrustedPublisher`/`Root`. **Um certificado próprio só ajuda nas máquinas onde foi importado**; para distribuição geral use um certificado de CA:
`SIGN_PFX=cert.pfx SIGN_PFX_PASS=… scripts/build-windows.sh`. Assine também o instalador `.exe` (Inno Setup `SignTool=` ou `signtool sign`).
Dependências de terceiros em `deps/` vêm assinadas pelos fornecedores e são verificadas por sha256 (`installer/deps.json`).
