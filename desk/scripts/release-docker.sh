#!/usr/bin/env bash
# Passo Docker da release do desk (chamado por desk-build.sh nos modos publish e release):
#   release-docker.sh images build   constrói e publica no Docker Hub as imagens do projeto
#   release-docker.sh images reuse   publica as imagens já construídas; se faltar alguma, constrói primeiro
#   release-docker.sh attach         gera compose.yml (+ compose.env.example) e anexa-os à(s) release(s) no GitHub
# O compose.yml é gerado sem interpolar variáveis: nenhum segredo do .env entra no ficheiro (ver release-compose.py).
# DRY_RUN=1 gera o compose localmente mas não constrói, não publica nem envia nada.
# corpo em bloco: o bash lê o bloco inteiro antes de executar, por isso alterar este ficheiro durante uma
# publicação longa não corrompe a execução em curso
{
REPO_REL=../..
OUT_DIR="${KXF_DIST:-${KXF_RELEASES:-$HOME/kaxf-apps/releases}/kaxafirme}/desk/release/docker"
configure() {
  RELEASE_REPO_DEFAULT=BrainsoftGIt/kaxafirme-deploy
  TAGS=("kaxafirme-desk-linux-v$VER" "kaxafirme-desk-win32-v$VER")
  # PROJECT e os ficheiros Compose de build vêm do promote.yml (a mesma fonte que o bin/promote usa)
  eval "$(python3 - "$REPO_DIR/promote.yml" <<'PY'
import sys, yaml
c = yaml.safe_load(open(sys.argv[1]))
print("PROMOTE_PROJECT=%s" % c["project"])
print("COMPOSE_FILES=(%s)" % " ".join(c.get("compose_files") or ["docker-compose.yml"]))
PY
)"
  SUBS=("PROJECT=$PROMOTE_PROJECT" "STAGE=main" "VERSION=$VERRAW")
  FORCED=()
}
publish_images() { # $1=1 se falta construir
  local need=$1
  choose_profile
  local df=(); [ -z "$PROFILE" ] || df=(--dockerhub "$PROFILE")
  if [ "$need" = 1 ]; then act "$REPO_DIR/bin/promote" publish --build "${df[@]}"; else act "$REPO_DIR/bin/promote" publish "${df[@]}"; fi
}

# ---- corpo comum ----
set -euo pipefail
# gh consulta a cor de fundo do terminal quando há cores; as respostas ficavam coladas no prompt depois do make
export NO_COLOR=1 GH_PROMPT_DISABLED=1
PATH="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/gh-shim:$PATH"   # gh sem terminal (ver gh-shim/gh)
CMD=${1:-}; ARG=${2:-}
HERE=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
REPO_DIR=$(cd "$HERE/$REPO_REL" && pwd)
VERRAW=$(tr -d ' \r\n' < "$REPO_DIR/VERSION"); VER=${VERRAW#v}
[ -n "$VER" ] || { echo "VERSION vazio" >&2; exit 1; }
OUT=$OUT_DIR
say() { echo "== $*"; }
act() { echo "+ $*"; [ -n "${DRY_RUN:-}" ] || "$@"; }
gen() { python3 "$HERE/release-compose.py" "$@" --repo "$REPO_DIR"; }
usage() { echo "uso: release-docker.sh images <build|reuse> | attach" >&2; exit 2; }

# Perfil do Docker Hub: DOCKERHUB_PROFILE, ou o copiado com `./bin/promote auth copy <utilizador>` para .kaxf/<utilizador>/.
# Um só perfil é usado diretamente; vários → pergunta qual (precisa de terminal; sem terminal falha e lista-os).
# Sem perfis, o promote/docker usa a sessão normal. Define PROFILE (vazio se não houver).
choose_profile() {
  PROFILE=${DOCKERHUB_PROFILE:-${PROMOTE_DOCKERHUB_PROFILE:-${WHARNEX_DOCKERHUB_PROFILE:-}}}
  local found=() d n i dir=.kaxf
  [ -d "$REPO_DIR/.kaxf" ] || dir=.promote # nome antigo, até o kaxf ou o bin/promote o mudarem
  for d in "$REPO_DIR/$dir"/*/; do [ -f "${d}config.json" ] && found+=("$(basename "$d")"); done
  if [ -n "$PROFILE" ]; then
    [ -f "$REPO_DIR/$dir/$PROFILE/config.json" ] || { echo "Perfil '$PROFILE' inexistente: execute ./bin/promote auth copy $PROFILE" >&2; exit 1; }
    return
  fi
  case ${#found[@]} in
    0) return ;;
    1) PROFILE=${found[0]} ;;
    *)
      if [ -r /dev/tty ] && { : </dev/tty; } 2>/dev/null; then
        {
          echo "Vários perfis do Docker Hub em $dir/. Em qual publicar?"
          for i in "${!found[@]}"; do echo "  $((i + 1))) ${found[$i]}"; done
        } >/dev/tty
        while :; do
          printf 'Número (1-%s): ' "${#found[@]}" >/dev/tty; read -r n </dev/tty || exit 1
          [[ "$n" =~ ^[0-9]+$ ]] && [ "$n" -ge 1 ] && [ "$n" -le "${#found[@]}" ] && break
        done
        PROFILE=${found[$((n - 1))]}
      elif [ -n "${DRY_RUN:-}" ]; then
        PROFILE=${found[0]}; echo "(dry-run sem terminal: perfil ${PROFILE})" >&2
      else
        echo "Vários perfis do Docker Hub (${found[*]}) e sem terminal: defina DOCKERHUB_PROFILE=<perfil>." >&2; exit 1
      fi ;;
  esac
  say "Perfil do Docker Hub: $PROFILE"
}
configure   # define COMPOSE_FILES, SUBS, FORCED, publish_images(), RELEASE_REPO_DEFAULT, TAGS

args_files() { for f in "${COMPOSE_FILES[@]}"; do printf -- '-f\n%s\n' "$f"; done; }
mapfile -t FARGS < <(args_files)
EXTRA=()
for s in "${SUBS[@]:-}"; do [ -z "$s" ] || EXTRA+=(--sub "$s"); done
for s in "${FORCED[@]:-}"; do [ -z "$s" ] || EXTRA+=(--image "$s"); done

case "$CMD" in
  images)
    case "$ARG" in build|reuse) ;; *) usage ;; esac
    mapfile -t IMAGES < <(gen images "${FARGS[@]}" "${EXTRA[@]}")
    missing=0
    for i in "${IMAGES[@]}"; do docker image inspect "$i" >/dev/null 2>&1 || { missing=1; echo "Imagem local em falta: $i"; }; done
    [ "$ARG" = build ] && missing=1
    publish_images "$missing" "${IMAGES[@]}" ;;
  attach)
    REPO=${RELEASE_REPO:-$RELEASE_REPO_DEFAULT}
    gen compose --out "$OUT" "${FARGS[@]}" "${EXTRA[@]}"
    command -v gh >/dev/null || [ -n "${DRY_RUN:-}" ] || { echo "gh (GitHub CLI) em falta." >&2; exit 1; }
    for tag in "${TAGS[@]}"; do
      act gh release upload "$tag" "$OUT/compose.yml" "$OUT/compose.env.example" --repo "$REPO" --clobber
    done ;;
  *) usage ;;
esac
}
exit $?
