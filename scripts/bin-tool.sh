#!/usr/bin/env bash
# Build, release, install and remove the KaxaFirme (KXF) binaries: the `kxf` command line (alias `kaxf`,
# sources in cli/) and the native KaxaFirme Desk (desk/). Called by `kxf bin <action> cli|desk` (script targets in kaxf.yml) and
# `kxf reinstall`. On a machine without kxf yet, run `./scripts/bin-tool.sh install cli` directly.
#
#   bin-tool.sh build [cli|desk|all]        clean old binaries, then compile
#   bin-tool.sh release [cli|desk|all]      publish the built binaries as GitHub releases (builds them first if missing)
#   bin-tool.sh publish [cli|desk|all]      always build, then release
#   bin-tool.sh install [cli|desk|all]      install on this computer; skipped when the current version is already installed
#   bin-tool.sh reinstall [cli|desk|all]    install even if the current version is already installed
#   bin-tool.sh uninstall [cli|desk|all]    stop dependent services/processes and remove the binaries
#   bin-tool.sh clean [cli|desk|all]        remove the built binaries
#
# Variables: DRY_RUN=1 prints the publishing steps without executing them · RELEASE_REPO (default BrainsoftGIt/kaxafirme-deploy)
#            KXF_BIN_PREFIX (default ~/.local/bin) · KXF_BIN_TARGETS ("linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64")
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT"
MODE=${1:-}
WHAT=${2:-all}
case $WHAT in cli|desk|all) ;; *) echo "alvo inválido: $WHAT (cli|desk|all)" >&2; exit 2 ;; esac

VER=$(tr -d ' \r\n' < VERSION); VER=${VER#v}
[ -n "$VER" ] || { echo "VERSION vazio" >&2; exit 1; }
OUT="${KXF_DIST:-${KXF_RELEASES:-$HOME/kaxf-apps/releases}/kaxafirme}/cli"
REPO=${RELEASE_REPO:-BrainsoftGIt/kaxafirme-deploy}
TAG="kxf-v$VER"
# Identifies each build: installers never replace a kxf with an older one of the same version.
STAMP="kxfbuild/v1[$VER|$(git log -1 --format=%ct 2>/dev/null || echo 0)|$(date +%s)]"
TARGETS=${KXF_BIN_TARGETS:-"linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64"}
DESK_DIST="${KXF_DIST:-${KXF_RELEASES:-$HOME/kaxf-apps/releases}/kaxafirme}/desk"
PREFIX=${KXF_BIN_PREFIX:-$HOME/.local/bin}
MARK_BEGIN="# >>> kxf (KaxaFirme) >>>"
MARK_END="# <<< kxf (KaxaFirme) <<<"
CONFIG_DIR=${XDG_CONFIG_HOME:-$HOME/.config}/kxf

want() { [ "$WHAT" = all ] || [ "$WHAT" = "$1" ]; }
run() { echo "+ $*"; [ -n "${DRY_RUN:-}" ] || "$@"; }
asset_name() { local os=$1 arch=$2 ext=""; [ "$os" = windows ] && ext=.exe; echo "kxf-$VER-$os-$arch$ext"; }
host_os() { case $(uname -s) in Linux) echo linux ;; Darwin) echo darwin ;; *) echo windows ;; esac; }
host_arch() { case $(uname -m) in x86_64|amd64) echo amd64 ;; aarch64|arm64) echo arm64 ;; *) uname -m ;; esac; }
cli_built() {
  [ "$(cat "$OUT/VERSION" 2>/dev/null)" = "$VER" ] || return 1
  local t; for t in $TARGETS; do [ -f "$OUT/$(asset_name "${t%/*}" "${t#*/}")" ] || return 1; done
}

# ---------------------------------------------------------------- build / clean
clean_cli() { rm -rf "$OUT"; echo "kxf: binários locais removidos ($OUT)"; }
clean_desk() { ./desk/scripts/desk-build.sh clean; }

build_cli() {
  clean_cli   # nenhuma versão anterior sobrevive a um novo build
  command -v go >/dev/null || { echo "Go em falta: é preciso para compilar o kxf" >&2; exit 1; }
  # A janela do `kxf env resolve` é o formulário de services/app; sem o submódulo instalado usa-se a versão do repositório.
  if [ -d services/app/node_modules ]; then (cd services/app && npm run build:env-resolver); fi
  (cd cli && go vet ./... && go test ./...)
  mkdir -p "$OUT"
  local t os arch
  for t in $TARGETS; do
    os=${t%/*}; arch=${t#*/}
    echo "kxf $VER → $os/$arch"
    (cd cli && CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags "-s -w -X main.version=$VER -X main.stamp=$STAMP" -o "$OUT/$(asset_name "$os" "$arch")" ./cmd/kxf)
  done
  (cd "$OUT" && sha256sum kxf-* > SHA256SUMS)
  printf '%s\n' "$VER" > "$OUT/VERSION"
}
build_desk() { clean_desk; ./desk/scripts/desk-build.sh build; }

# ---------------------------------------------------------------- release
release_cli() {
  cli_built || build_cli
  command -v gh >/dev/null || { echo "gh em falta: é preciso para publicar" >&2; exit 1; }
  if gh release view "$TAG" --repo "$REPO" >/dev/null 2>&1; then
    if [ "$(gh release view "$TAG" --repo "$REPO" --json isDraft --jq .isDraft)" = true ]; then
      run gh release delete "$TAG" --repo "$REPO" --yes
    else
      echo "A release $TAG já existe em $REPO: a juntar/substituir os ficheiros."
      run gh release upload "$TAG" "$OUT"/kxf-* "$OUT/SHA256SUMS" --repo "$REPO" --clobber
      return 0
    fi
  fi
  run gh release create "$TAG" --repo "$REPO" --draft --title "kxf $VER" --notes "KaxaFirme command line (kxf, alias kaxf) $VER. sha256 em SHA256SUMS."
  run gh release upload "$TAG" "$OUT"/kxf-* "$OUT/SHA256SUMS" --repo "$REPO" --clobber
  run gh release edit "$TAG" --repo "$REPO" --draft=false --latest=false
}
release_desk() { ./desk/scripts/desk-build.sh release; }

# ---------------------------------------------------------------- install / uninstall
installed_cli_version() { [ -x "$PREFIX/kxf" ] && "$PREFIX/kxf" version 2>/dev/null || true; }
installed_desk_version() {
  local f=$HOME/.local/opt/kaxafirme-desk/version.json
  [ -f "$f" ] && sed -n 's/.*"version":"\([^"]*\)".*/\1/p' "$f" | head -1 || true
}

write_bashrc_block() {
  local rc=$HOME/.bashrc
  touch "$rc"
  strip_bashrc_block
  {
    echo "$MARK_BEGIN"
    echo "case \":\$PATH:\" in *\":$PREFIX:\"*) ;; *) export PATH=\"$PREFIX:\$PATH\" ;; esac"
    echo "command -v kxf >/dev/null 2>&1 && eval \"\$(kxf completion bash)\""
    echo "$MARK_END"
  } >> "$rc"
}
strip_bashrc_block() {
  local rc=$HOME/.bashrc
  [ -f "$rc" ] || return 0
  sed -i "/^$(printf '%s' "$MARK_BEGIN" | sed 's/[][\.*^$/]/\\&/g')\$/,/^$(printf '%s' "$MARK_END" | sed 's/[][\.*^$/]/\\&/g')\$/d" "$rc"
}

install_cli() {
  local force=$1
  if [ "$force" != force ] && [ "$(installed_cli_version)" = "$VER" ]; then
    echo "kxf $VER já está instalado em $PREFIX: nada a fazer (kaxf bin install cli --reinstall força)."
    return 0
  fi
  local os arch bin
  os=$(host_os); arch=$(host_arch); bin=$OUT/$(asset_name "$os" "$arch")
  # Compila de novo sempre que a instalação é forçada (reinstall), o binário falta, é de outra versão, ou as fontes
  # do CLI são mais recentes do que ele: a versão não muda a cada alteração, por isso não basta comparar versões.
  if [ "$force" = force ] || [ ! -f "$bin" ] || [ "$(cat "$OUT/VERSION" 2>/dev/null)" != "$VER" ] \
     || [ -n "$(find cli -type f \( -name '*.go' -o -name go.mod -o -name go.sum -o -path '*/envui/*' \) -newer "$bin" -print -quit)" ]; then
    echo "A compilar o kxf $VER para $os/$arch…"
    mkdir -p "$OUT"
    (cd cli && CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags "-s -w -X main.version=$VER -X main.stamp=$STAMP" -o "$bin" ./cmd/kxf)
  fi
  mkdir -p "$PREFIX"
  install -m 0755 "$bin" "$PREFIX/kxf.new" && mv -f "$PREFIX/kxf.new" "$PREFIX/kxf"   # substituição atómica, mesmo com o kxf em uso
  ln -sf kxf "$PREFIX/kaxf"
  local comp=${XDG_DATA_HOME:-$HOME/.local/share}/bash-completion/completions
  mkdir -p "$comp"
  "$PREFIX/kxf" completion bash > "$comp/kxf"
  ln -sf kxf "$comp/kaxf"
  mkdir -p "$CONFIG_DIR" && printf '%s\n' "$ROOT" > "$CONFIG_DIR/home"
  write_bashrc_block
  echo "kxf $VER instalado em $PREFIX (alias kaxf). Abra um novo terminal, ou: source ~/.bashrc"
}

uninstall_cli() {
  rm -f "$PREFIX/kxf" "$PREFIX/kaxf" "$PREFIX/kxf.new"
  local comp=${XDG_DATA_HOME:-$HOME/.local/share}/bash-completion/completions
  rm -f "$comp/kxf" "$comp/kaxf"
  rm -rf "$CONFIG_DIR"
  strip_bashrc_block
  echo "kxf removido (PATH e completion limpos de ~/.bashrc)."
}

install_desk() {
  local force=$1
  [ "$(host_os)" = linux ] || { echo "O desk só se instala por aqui em Linux; use desk/installer/install.ps1 no Windows." >&2; exit 1; }
  if [ "$force" != force ] && [ "$(installed_desk_version)" = "$VER" ]; then
    echo "KaxaFirme Desk $VER já está instalado: nada a fazer (kaxf bin install desk --reinstall força)."
    return 0
  fi
  if ! { [ -f "$DESK_DIST/linux/kaxafirme-desk" ] && grep -q "\"version\":\"$VER\"" "$DESK_DIST/linux/version.json" 2>/dev/null; }; then
    ./desk/scripts/build-linux.sh
  fi
  "$DESK_DIST/linux/installer/install.sh" --user
}

uninstall_desk() {
  # Para o serviço e os processos que dependem dos binários antes de os remover.
  systemctl --user stop kaxafirme-desk.service 2>/dev/null || true
  pkill -u "$(id -u)" -f "$HOME/.local/opt/kaxafirme-desk/" 2>/dev/null || true
  if [ -x desk/installer/uninstall.sh ]; then desk/installer/uninstall.sh --user; fi
}

# ---------------------------------------------------------------- dispatch
# `want` fails for an unselected part, so each step runs inside an `if` (a bare `&&` list would end the script with that status).
step() { if want "$1"; then shift; "$@"; fi; }
case $MODE in
  build)     step cli build_cli; step desk build_desk ;;
  release)   step cli release_cli; step desk release_desk ;;
  publish)   step cli build_cli; step cli release_cli; step desk build_desk; step desk release_desk ;;
  install)   step cli install_cli soft; step desk install_desk soft ;;
  reinstall) step cli install_cli force; step desk install_desk force ;;
  uninstall) step desk uninstall_desk; step cli uninstall_cli ;;
  clean)     step cli clean_cli; step desk clean_desk ;;
  *) sed -n '2,15p' "$0" >&2; exit 2 ;;
esac
