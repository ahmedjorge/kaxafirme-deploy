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
OUT=dist/linux; rm -rf "$OUT"; mkdir -p "$OUT/bin" "$OUT/config"

go_bin linux "$ROOT_DIR/supervisor" "$ROOT_DIR/$OUT/bin/kaxafirme-supervisor" .
go_bin linux "$ROOT_DIR/launcher"   "$ROOT_DIR/$OUT/kaxafirme-desk" . "-X main.version=$VER"
go_bin linux "$ROOT_DIR/uninstaller" "$ROOT_DIR/$OUT/kaxafirme-uninstall" .
build_backup_agent linux "$ROOT_DIR/$OUT/bin"
build_web "$ROOT_DIR/$OUT/web"
build_backend linux "$ROOT_DIR/$OUT/backend"
cp config/supervisor.template.json "$OUT/config/"

if [ -z "${SKIP_DESKTOP:-}" ]; then
  (cd desktop && (npm ci || npm install) && npm run pack:linux) || { echo "Falha ao empacotar o desktop (SKIP_DESKTOP=1 para saltar)." >&2; exit 1; }
  rm -rf "$OUT/desktop" && cp -r desktop/dist/linux-unpacked "$OUT/desktop"
fi
# instalador e desinstalador acompanham o pacote
mkdir -p "$OUT/installer"; cp installer/install.sh installer/uninstall.sh installer/fetch-deps.sh installer/deps.json "$OUT/installer/"
cp installer/kaxafirme-desk.desktop installer/kaxafirme-desk.service installer/kaxafirme-desk.svg "$OUT/installer/"
echo "Binários em $OUT"
[ -n "${NO_PACKAGE:-}" ] || ./scripts/release.sh linux
