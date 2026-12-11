#!/usr/bin/env bash
# Compila o kxf-sign e instala-o em ${KXF_SIGN_PREFIX:-~/.local/bin}, de onde os scripts de
# assinatura dos projetos o usam. Requer Go.
set -euo pipefail
cd "$(dirname "$0")"
DEST=${KXF_SIGN_PREFIX:-$HOME/.local/bin}
mkdir -p "$DEST"
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o "$DEST/kxf-sign" .
echo "kxf-sign instalado em $DEST/kxf-sign"
case ":$PATH:" in *":$DEST:"*) ;; *) echo "AVISO: $DEST não está no PATH; defina KXF_SIGN_BIN=$DEST/kxf-sign nas compilações." >&2 ;; esac
