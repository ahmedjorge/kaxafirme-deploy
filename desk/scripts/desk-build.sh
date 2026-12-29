#!/usr/bin/env bash
# Orquestra os builds do desk para TODAS as plataformas (Linux e Windows).
#   desk-build.sh ensure    como build, mas só recompila se as fontes mudaram (kaxf bin build desk)
#   desk-build.sh clean     apaga os artefactos de build do desk (feito automaticamente após publicar; KEEP_DIST=1 mantém)
#   desk-build.sh build     compila todas as plataformas e gera os pacotes; NÃO publica        (sem alvo make; uso interno)
#   desk-build.sh publish   compila todas as plataformas e PUBLICA: imagens Docker Hub + release GitHub + compose.yml   (kaxf bin publish desk)
#   desk-build.sh release   usa o build disponível (a mesma VERSION) e publica; se faltar, compila só o que falta
#                           e publica (idem)   (kaxf bin release desk)
# Variáveis: DRY_RUN=1 mostra o que faria sem executar nem publicar; as dos scripts de build/release
# (SIGN=off, SKIP_DESKTOP=1, SKIP_WEB=1, GPG_KEY, RELEASE_REPO…) passam inalteradas.
# Publicar é uma ação do operador: só os modos publish e release publicam.
# corpo em bloco: o bash lê o bloco inteiro antes de executar, por isso alterar este ficheiro durante uma
# publicação longa não corrompe a execução em curso
{
set -euo pipefail
# gh consulta a cor de fundo do terminal quando há cores; as respostas ficavam coladas no prompt depois do make
export NO_COLOR=1 GH_PROMPT_DISABLED=1
PATH="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/gh-shim:$PATH"   # gh sem terminal (ver gh-shim/gh)
MODE=${1:-}
run() { echo "+ $*"; [ -n "${DRY_RUN:-}" ] || "$@"; }
usage() { sed -n "2,9p" "$0" >&2; exit 2; }
cd "$(dirname "$0")/.."   # desk/
VER=$(tr -d ' \r\n' < ../VERSION); VER=${VER#v}
# Incremento da versão antes de publicar: INCREMENT=1 (INCREMENT=1 kaxf bin publish desk) ou o argumento --increment/--incremente.
# Soma 1 ao último número da VERSION (v1.3.44.12 → v1.3.44.13), mantendo o prefixo e o número de partes.
VFILE=../VERSION
INC=${INCREMENT:-}
for a in "$@"; do case $a in --increment|--incremente|increment|incremente) INC=1 ;; esac; done
if [ -n "$INC" ] && { [ "$MODE" = publish ] || [ "$MODE" = release ]; }; then
  cur=$(tr -d ' \r\n' < "$VFILE")
  nv=$(python3 -I -c 'import re,sys; v=sys.argv[1]; m=re.fullmatch(r"(v?)((?:\d+\.)*)(\d+)",v); print(m.group(1)+m.group(2)+str(int(m.group(3))+1)) if m else sys.exit(1)' "$cur") \
    || { echo "VERSION '$cur' não é numérica: não é possível incrementar" >&2; exit 1; }
  echo "Versão: $cur → $nv"
  [ -n "${DRY_RUN:-}" ] || printf '%s\n' "$nv" > "$VFILE"
  VER=${nv#v}
fi
built() { [ -f "$1/$2" ] && grep -q "\"version\":\"$VER\"" "$1/version.json" 2>/dev/null; }
REPO="$(cd .. && pwd)"
# Impressão digital das fontes e carimbo do último build completo (evita recompilar sem necessidade).
fingerprint() { { git -C "$REPO" rev-parse HEAD 2>/dev/null; git -C "$REPO" diff HEAD --submodule=diff 2>/dev/null; git -C "$REPO" submodule status --recursive 2>/dev/null; } | sha256sum | cut -d' ' -f1; }
DIST="${KXF_DIST:-${KXF_RELEASES:-$HOME/kaxf-apps/releases}/kaxafirme}/desk"
STAMP=$DIST/.desk-fingerprint
all_built() { built "$DIST/linux" kaxafirme-desk && built "$DIST/win32" main.exe; }
do_build() {
    run env -u PUBLISH ./scripts/build-linux.sh
    run env -u PUBLISH ./scripts/build-windows.sh
}
# Artefactos de build do desk (todos ignorados pelo git): pacotes, builds por plataforma e cópias de trabalho. Apaga-se
# automaticamente depois de publicar com sucesso (KEEP_DIST=1 mantém); `kaxf bin clean desk` faz o mesmo à mão.
clean_artifacts() {
  local d freed=0
  for d in "$DIST" desktop/dist build; do
    [ -e "$d" ] || continue
    freed=$((freed + $(du -sk "$d" 2>/dev/null | cut -f1)))
    run rm -rf "$d"
  done
  echo "Limpeza do desk: $((freed / 1024)) MB libertados."
}
case "$MODE" in
  build) do_build ;;
  clean) clean_artifacts ;;
  fingerprint) fingerprint ;;
  ensure)
    fp=$(fingerprint)
    if [ -z "${DESK_FORCE:-}" ] && [ -f "$STAMP" ] && [ "$(cat "$STAMP")" = "$fp" ] && all_built; then
      echo "Desk já construído para estas fontes (DESK_FORCE=1 força a recompilação)."
    else
      do_build
      if [ -z "${DRY_RUN:-}" ]; then mkdir -p "$(dirname "$STAMP")"; printf '%s\n' "$fp" > "$STAMP"; fi
    fi ;;
  publish)
    run ./scripts/release-docker.sh images build
    run env PUBLISH=1 ./scripts/release.sh all
    run ./scripts/release-docker.sh attach
    [ -n "${KEEP_DIST:-}" ] || clean_artifacts ;;
  release)
    built "$DIST/linux" kaxafirme-desk && echo "Build Linux $VER disponível." || run env -u PUBLISH ./scripts/build-linux.sh
    built "$DIST/win32" main.exe     && echo "Build Windows $VER disponível." || run env -u PUBLISH ./scripts/build-windows.sh
    run ./scripts/release-docker.sh images reuse
    run env PUBLISH=1 ./scripts/release.sh linux
    run env PUBLISH=1 ./scripts/release.sh windows
    run ./scripts/release-docker.sh attach
    [ -n "${KEEP_DIST:-}" ] || clean_artifacts ;;
  *) usage ;;
esac
}
exit $?
