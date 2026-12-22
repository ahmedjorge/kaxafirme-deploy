#!/usr/bin/env bash
# Sobe a stack Docker deste checkout e abre a aplicação no navegador (chamado pela entrada «KaxaFirme (Docker)»).
set -euo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT"
set -a; [ ! -f .env ] || . ./.env; set +a
docker compose up -d
# No host port is published: the app is served by Bindnet's nginx on the local domain.
exec xdg-open "${KXF_LOCAL_URL:-https://kaxafirme.local.com}"
