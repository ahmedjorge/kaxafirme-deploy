#!/usr/bin/env bash
# Gera o recurso Windows (versão, empresa, manifest) como <dir>/rsrc_windows_amd64.syso para um módulo Go.
# Executáveis sem metadados/manifest são tratados com muito mais desconfiança por antivírus/SmartScreen.
#   uso: winres.sh <dir-do-módulo-go> <descrição> <nome-original.exe> <versão>
set -euo pipefail
DIR=$1; DESC=$2; ORIG=$3; VER=$4
# versão numérica com 4 partes (a.b.c.d)
VER=${VER#v}
IFS=. read -r a b c d _ <<<"$VER.0.0.0"; V="${a:-0}.${b:-0}.${c:-0}.${d:-0}"
CO=${WINRES_COMPANY:-Manoxum}
mkdir -p "$DIR/winres"
cat > "$DIR/winres/winres.json" <<JSON
{
  "RT_MANIFEST": {"#1": {"0409": {
    "identity": {"name": "$CO.KaxaFirmeDesk.${ORIG%.exe}", "version": "$V"},
    "description": "$DESC",
    "minimum-os": "win7",
    "execution-level": "as invoker",
    "ui-access": false,
    "auto-elevate": false,
    "dpi-awareness": "per monitor v2",
    "long-path-aware": true
  }}},
  "RT_VERSION": {"#1": {"0000": {
    "fixed": {"file_version": "$V", "product_version": "$V"},
    "info": {"0409": {
      "CompanyName": "$CO", "FileDescription": "$DESC", "FileVersion": "$V",
      "InternalName": "${ORIG%.exe}", "LegalCopyright": "© $CO",
      "OriginalFilename": "$ORIG", "ProductName": "KaxaFirme Desk", "ProductVersion": "$V"
    }}
  }}}
}
JSON
(cd "$DIR" && GOOS= GOARCH= CGO_ENABLED= go run github.com/tc-hib/go-winres@v0.3.3 make --in winres/winres.json --arch amd64 --out rsrc >/dev/null)
