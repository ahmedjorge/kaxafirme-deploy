#!/usr/bin/env bash
# Descarrega e instala as dependências nativas (binários de infraestrutura) de installer/deps.json para <destino>/<nome>/.
# Verifica sempre o sha256. Idempotente: salta o que já está instalado (apaga <destino>/<nome> para forçar).
#   uso: fetch-deps.sh <linux-amd64|windows-amd64> <destino> [deps.json]
# Linux: o PostgreSQL vem dos binários Zonky (extraídos do .jar), o Redis é compilado da fonte oficial (precisa de make+gcc).
set -euo pipefail
PLATFORM=${1:?plataforma}; DEST=${2:?destino}
JSON=${3:-$(dirname "$0")/deps.json}
mkdir -p "$DEST"
TMP=$(mktemp -d); trap 'rm -rf "$TMP"' EXIT

jget() { # jget <dep> -> linhas "kind url sha256 strip"
  if command -v python3 >/dev/null; then
    python3 - "$JSON" "$1" "$PLATFORM" <<'PY'
import json, sys
d = json.load(open(sys.argv[1]))[sys.argv[2]][sys.argv[3]]
print(d["kind"], d["url"], d["sha256"], d.get("strip", 0))
PY
  elif command -v jq >/dev/null; then
    jq -r --arg d "$1" --arg p "$PLATFORM" '.[$d][$p] | "\(.kind) \(.url) \(.sha256) \(.strip // 0)"' "$JSON"
  else
    echo "precisa de python3 ou jq" >&2; exit 1
  fi
}

extract() { # extract <kind> <ficheiro> <destino> <strip>
  local kind=$1 file=$2 out=$3 strip=$4
  mkdir -p "$out"
  case $kind in
    tar.gz) tar xzf "$file" -C "$out" --strip-components="$strip" ;;
    tar.xz) tar xJf "$file" -C "$out" --strip-components="$strip" ;;
    zip) if command -v unzip >/dev/null; then
           local x="$TMP/zip.$$"; rm -rf "$x"; mkdir -p "$x"; unzip -q "$file" -d "$x"
           local src="$x"; for _ in $(seq 1 "$strip"); do src=$(find "$src" -mindepth 1 -maxdepth 1 -type d | head -1); done
           cp -a "$src"/. "$out"/
         else echo "precisa de unzip" >&2; exit 1; fi ;;
  esac
}

for dep in $(python3 -c 'import json,sys;print(" ".join(json.load(open(sys.argv[1]))))' "$JSON" 2>/dev/null || jq -r 'keys[]' "$JSON"); do
  out="$DEST/$dep"
  [ -e "$out/.installed" ] && { echo "[$dep] já instalado"; continue; }
  read -r kind url sha strip < <(jget "$dep")
  file="$TMP/$(basename "$url")"
  echo "[$dep] a descarregar $url"
  curl -fsSL --retry 3 --retry-delay 2 -o "$file" "$url"
  got=$(sha256sum "$file" | cut -d' ' -f1)
  [ "$got" = "$sha" ] || { echo "[$dep] sha256 inválido (esperado $sha, obtido $got)" >&2; exit 1; }
  rm -rf "$out.partial"; mkdir -p "$out.partial"
  case $kind in
    zonky-jar)
      unzip -q "$file" -d "$TMP/jar"; txz=$(ls "$TMP"/jar/*.txz)
      tar xJf "$txz" -C "$out.partial"
      rm -rf "$TMP/jar" ;;
    redis-source)
      command -v make >/dev/null && command -v cc >/dev/null || { echo "[redis] precisa de make e gcc para compilar (ou instale redis-server >= 7 e ligue-o em $out/redis-server)" >&2; exit 1; }
      mkdir -p "$TMP/redis-src"; tar xzf "$file" -C "$TMP/redis-src" --strip-components=1
      (cd "$TMP/redis-src" && make -j"$(nproc)" BUILD_TLS=no >/dev/null)
      cp "$TMP/redis-src/src/redis-server" "$TMP/redis-src/src/redis-cli" "$out.partial"/ ;;
    *) extract "$kind" "$file" "$out.partial" "$strip" ;;
  esac
  touch "$out.partial/.installed"
  rm -rf "$out"; mv "$out.partial" "$out"
  echo "[$dep] instalado"
done
