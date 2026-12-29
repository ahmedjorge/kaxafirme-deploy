#!/usr/bin/env bash
# Empacota dist/<plataforma> e (opcionalmente) publica como GitHub Release.
#   uso: release.sh [all|linux|windows]   (omissão: all = compila as duas plataformas e publica)
# Convenção: tag <projeto>-v<versão>; assets <projeto>-<versão>-<linux|windows>-amd64.zip + SHA256SUMS (um projeto por plataforma).
#   RELEASE_REPO     repositório das releases (omissão: BrainsoftGIt/kaxafirme-deploy)
#   RELEASE_PROJECT  nome do projeto na tag (omissão: kaxafirme-desk-linux | kaxafirme-desk-win32)
#   PUBLISH=1        publica (gh autenticado com escrita). Em "all" é a omissão (PUBLISH=0 só gera); com uma plataforma explícita só gera o pacote em dist/release/ sem PUBLISH=1.
# A release é criada como rascunho, os ficheiros são enviados com repetição e só então é publicada.
# corpo em bloco: o bash lê o bloco inteiro antes de executar, por isso alterar este ficheiro durante uma
# publicação longa não corrompe a execução em curso
{
set -euo pipefail
# gh consulta a cor de fundo do terminal quando há cores; as respostas ficavam coladas no prompt depois do make
export NO_COLOR=1 GH_PROMPT_DISABLED=1
PATH="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/gh-shim:$PATH"   # gh sem terminal (ver gh-shim/gh)
cd "$(dirname "$0")/.."
# Sem argumento (ou "all"): compila Linux e Windows e PUBLICA (PUBLISH=0 só gera os pacotes).
# Os build-*.sh empacotam chamando este script com a plataforma, herdando PUBLISH.
if [ "${1:-all}" = all ]; then
  : "${PUBLISH:=1}"; export PUBLISH
  [ "$PUBLISH" != 0 ] || unset PUBLISH
  ./scripts/build-linux.sh
  ./scripts/build-windows.sh
  exit 0
fi
PLAT=$1
DIST="${KXF_DIST:-${KXF_RELEASES:-$HOME/kaxf-apps/releases}/kaxafirme}/desk"
case $PLAT in
  linux)   OUT=$DIST/linux; LAUNCHER=kaxafirme-desk; DEFAULT_PROJECT=kaxafirme-desk-linux ;;
  windows) OUT=$DIST/win32; LAUNCHER=main.exe;       DEFAULT_PROJECT=kaxafirme-desk-win32 ;;
  *) echo "plataforma inválida" >&2; exit 1 ;;
esac
# Um projeto (= prefixo de tag) por plataforma: o atualizador só considera releases do seu próprio projeto.
PROJECT=${RELEASE_PROJECT:-$DEFAULT_PROJECT}
REPO=${RELEASE_REPO:-BrainsoftGIt/kaxafirme-deploy}
VER=$(tr -d ' \r\n' < ../VERSION); VER=${VER#v}
[ -n "$VER" ] || { echo "VERSION vazio" >&2; exit 1; }
TAG="$PROJECT-v$VER"
ASSET="$PROJECT-$VER-$PLAT-amd64.zip"
REL=$DIST/release/$PLAT; rm -rf "$REL"; mkdir -p "$REL"

# version.json: lido pelo launcher para saber projeto/versão/repositório de atualizações
printf '{"project":"%s","version":"%s","repo":"%s"}\n' "$PROJECT" "$VER" "$REPO" > "$OUT/version.json"

# Pacote: só o que o atualizador pode substituir (nunca deps/, dados, segredos nem config gerada)
INCLUDE=(bin "$LAUNCHER" version.json config/supervisor.template.json)
[ -f "$OUT/config/kaxafirme-codesign.cer" ] && INCLUDE+=(config/kaxafirme-codesign.cer)
[ -f "$OUT/kaxafirme-uninstall" ] && INCLUDE+=(kaxafirme-uninstall)
for d in web backend desktop installer; do [ -e "$OUT/$d" ] && INCLUDE+=("$d"); done
if command -v zip >/dev/null; then
  (cd "$OUT" && zip -qr "$REL/$ASSET" "${INCLUDE[@]}")
else
  python3 - "$OUT" "$REL/$ASSET" "${INCLUDE[@]}" <<'PY'
import os, sys, zipfile
root, dst, *items = sys.argv[1:]
with zipfile.ZipFile(dst, "w", zipfile.ZIP_DEFLATED) as z:
    for it in items:
        p = os.path.join(root, it)
        if os.path.isdir(p):
            for d, _, fs in os.walk(p):
                for f in fs:
                    fp = os.path.join(d, f); z.write(fp, os.path.relpath(fp, root).replace(os.sep, "/"))
        else:
            z.write(p, it)
PY
fi
(cd "$REL" && sha256sum "$ASSET" > SHA256SUMS)
echo "Pacote: $REL/$ASSET"; cat "$REL/SHA256SUMS"

if [ -z "${PUBLISH:-}" ] || [ "$PUBLISH" = 0 ]; then echo "PUBLISH não definido: release NÃO publicada (só o pacote local)."; exit 0; fi
command -v gh >/dev/null || { echo "gh (GitHub CLI) em falta" >&2; exit 1; }
gh api "repos/$REPO" >/dev/null 2>&1 || { echo "Repositório '$REPO' inexistente ou sem acesso." >&2; exit 1; }
if gh release view "$TAG" --repo "$REPO" >/dev/null 2>&1; then
  if [ "$(gh release view "$TAG" --repo "$REPO" --json isDraft --jq .isDraft)" = true ]; then
    echo "Rascunho anterior de $TAG encontrado; a refazer…"
    gh release delete "$TAG" --repo "$REPO" --yes
  else
    echo "A release $TAG já está publicada em $REPO; aumente o VERSION (não se sobrescrevem releases)." >&2; exit 1
  fi
fi
gh release create "$TAG" --repo "$REPO" --draft --title "$PROJECT $VER" --notes "KaxaFirme Desk $VER. sha256 em SHA256SUMS."
for attempt in 1 2 3; do
  if gh release upload "$TAG" "$REL/$ASSET" "$REL/SHA256SUMS" --repo "$REPO" --clobber; then ok=1; break; fi
  echo "Envio falhou (tentativa $attempt/3); a repetir…" >&2; sleep $((attempt * 5))
done
[ -n "${ok:-}" ] || { echo "Envio falhou; o rascunho $TAG ficou em $REPO." >&2; exit 1; }
for f in "$ASSET" SHA256SUMS; do
  gh release view "$TAG" --repo "$REPO" --json assets --jq ".assets[].name" | grep -qx "$f" || { echo "Asset $f em falta; não publicado." >&2; exit 1; }
done
gh release edit "$TAG" --repo "$REPO" --draft=false --latest=false
echo "Publicado: $TAG em $REPO"
}
exit $?
