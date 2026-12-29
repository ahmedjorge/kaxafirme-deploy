#!/usr/bin/env bash
# Gera a distribuição nativa Windows (sem Docker) em dist/win32/ por cross-compilação (Linux/macOS/WSL/Git Bash).
#   SKIP_DESKTOP=1 · NO_PACKAGE=1 · SIGN=off · SIGN_PFX/SIGN_PFX_PASS  (ver build-linux.sh)
# NÃO foi validado num Windows real: ver README.
set -euo pipefail
cd "$(dirname "$0")/.."
source scripts/lib.sh
need go; need node; need npm; need rsync
check_services
VER=$(version)
DIST="${KXF_DIST:-${KXF_RELEASES:-$HOME/kaxf-apps/releases}/kaxafirme}/desk"
OUT=$DIST/win32; rm -rf "$OUT"; mkdir -p "$OUT/bin" "$OUT/config"

# Metadados Windows (versão/manifest) nos executáveis próprios; sem -s -w (símbolos retirados aumentam os falsos positivos)
./scripts/winres.sh supervisor "KaxaFirme Desk Supervisor" kaxafirme-supervisor.exe "$VER"
./scripts/winres.sh launcher   "KaxaFirme Desk"            main.exe "$VER"
go_bin windows "$ROOT_DIR/supervisor" "$OUT/bin/kaxafirme-supervisor.exe" .
# main.exe: launcher de entrada (subsistema GUI: sem janela de consola)
go_bin windows "$ROOT_DIR/launcher" "$OUT/main.exe" . "-H=windowsgui -X main.version=$VER"
# O backup-agent usa syscall.Statfs (só Unix) e opera sobre /var/lib/docker/volumes: não existe para Windows
# (o backend usa o seu próprio caminho de reserva: BACKUP_AGENT_FALLBACK_ENABLED=true). Ver README.
build_web "$OUT/web"
build_backend windows "$OUT/backend"
cp config/supervisor.template.json "$OUT/config/"

if [ -z "${SKIP_DESKTOP:-}" ]; then
  # signAndEditExecutable=false evita exigir wine em Linux (sem ícone/versão embutidos no .exe)
  (cd desktop && (npm ci || npm install) && npm run pack:win -- "-c.directories.output=$DIST/desktop") || { echo "Falha ao empacotar o desktop (SKIP_DESKTOP=1 para saltar)." >&2; exit 1; }
  rm -rf "$OUT/desktop" && cp -r "$DIST/desktop/win-unpacked" "$OUT/desktop"
fi
# Assinatura Authenticode (por omissão sempre; ver scripts/sign-windows.sh)
./scripts/sign-windows.sh "$OUT"
# Auditoria anti falsos positivos (versão, manifest, sem empacotadores, assinatura); VERIFY=off salta
[ "${VERIFY:-on}" = off ] || python3 -I ./scripts/verify-windows.py "$OUT"
echo "Binários em $OUT"
[ -n "${NO_PACKAGE:-}" ] || ./scripts/release.sh windows
