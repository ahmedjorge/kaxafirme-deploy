#!/usr/bin/env bash
# Gera a distribuição nativa Linux (sem Docker) em dist/linux/ e o pacote de release (dist/release/).
#   SKIP_DESKTOP=1        não empacota o Electron
# Os submódulos usados são os de ../services (commits fixados pelo deploy); a versão é a de ../VERSION.
#   NO_PACKAGE=1          não gera dist/release/*.zip
set -euo pipefail
cd "$(dirname "$0")/.."
source scripts/lib.sh
need go; need node; need npm; need rsync
check_services
VER=$(version)
DIST="${KXF_DIST:-${KXF_RELEASES:-$HOME/kaxf-apps/releases}/kaxafirme}/desk"
OUT=$DIST/linux; rm -rf "$OUT"; mkdir -p "$OUT/bin" "$OUT/config"

go_bin linux "$ROOT_DIR/supervisor" "$OUT/bin/kaxafirme-supervisor" .
go_bin linux "$ROOT_DIR/launcher"   "$OUT/kaxafirme-desk" . "-X main.version=$VER"
go_bin linux "$ROOT_DIR/uninstaller" "$OUT/kaxafirme-uninstall" .
build_backup_agent linux "$OUT/bin"
build_web "$OUT/web"
build_backend linux "$OUT/backend"
cp config/supervisor.template.json "$OUT/config/"

if [ -z "${SKIP_DESKTOP:-}" ]; then
  (cd desktop && (npm ci || npm install) && npm run pack:linux -- "-c.directories.output=$DIST/desktop") || { echo "Falha ao empacotar o desktop (SKIP_DESKTOP=1 para saltar)." >&2; exit 1; }
  rm -rf "$OUT/desktop" && cp -r "$DIST/desktop/linux-unpacked" "$OUT/desktop"
fi
# instalador e desinstalador acompanham o pacote
mkdir -p "$OUT/installer"; cp installer/install.sh installer/uninstall.sh installer/fetch-deps.sh installer/deps.json "$OUT/installer/"
cp installer/kaxafirme-desk.desktop installer/kaxafirme-desk.service installer/kaxafirme-desk.svg "$OUT/installer/"
echo "Binários em $OUT"
[ -n "${NO_PACKAGE:-}" ] || ./scripts/release.sh linux
