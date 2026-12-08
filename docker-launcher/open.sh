#!/usr/bin/env bash
# Sobe a stack Docker deste checkout e abre a aplicação no navegador (chamado pela entrada «KaxaFirme (Docker)»).
set -euo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT"
set -a; [ ! -f .env ] || . ./.env; set +a
docker compose up -d
exec xdg-open "http://127.0.0.1:${WEB_PORT:-3100}"
