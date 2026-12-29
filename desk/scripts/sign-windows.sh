#!/usr/bin/env bash
# Assina (Authenticode SHA-256 + carimbo de tempo) os executáveis próprios em dist/win32 — por omissão SEMPRE.
#
# Certificado, por ordem:
#   1. SIGN_PFX (+ SIGN_PFX_PASS): certificado real de uma CA pública (recomendado: confiável em qualquer PC, SmartScreen).
#   2. Certificado de assinatura PRÓPRIO gerado uma vez em $SIGN_HOME (omissão ~/.config/kaxafirme-signing; fora do repositório,
#      chave 600). É confiável apenas nas máquinas onde o instalador importa kaxafirme-codesign.cer (ver installer/install.ps1).
#   0. KXF_URL + KXF_SIGN_TOKEN: a assinatura é pedida ao KaxaFirme (kxf-sign). A chave fica no servidor do KaxaFirme e só
#      o resumo SHA-256 do ficheiro sai desta máquina. Produto: KXF_SIGN_PRODUCT (omissão kaxafirme). Se o KaxaFirme recusar, a
#      compilação falha; se estiver inacessível, também — exceto com KXF_SIGN_FALLBACK=local, que usa o certificado local (2).
# Ferramenta: osslsigncode → signtool.exe → jsign (Java; descarregado e verificado por sha256 para $SIGN_HOME/tools).
#   SIGN=off                  salta a assinatura (não recomendado)
#   SIGN_TIMESTAMP_URL        omissão http://timestamp.digicert.com ("" desativa o carimbo)
set -euo pipefail
cd "$(dirname "$0")/.."
OUT=${1:-${KXF_DIST:-${KXF_RELEASES:-$HOME/kaxf-apps/releases}/kaxafirme}/desk/win32}
[ "${SIGN:-on}" != off ] || { echo "AVISO: SIGN=off — binários NÃO assinados." >&2; exit 0; }

SIGN_HOME=${SIGN_HOME:-$HOME/.config/kaxafirme-signing}
TS=${SIGN_TIMESTAMP_URL-http://timestamp.digicert.com}
JSIGN_VERSION=7.1
JSIGN_SHA256=cfb48b07fdd2ee199bfc9e71d8dccdde67a799c4793602e446c7a101be62b3c4
CER_DEST="$OUT/config/kaxafirme-codesign.cer"
umask 077

# Só os nossos executáveis (as dependências de terceiros em deps/ vêm assinadas pelos fornecedores)
FILES=()
for f in "$OUT"/bin/*.exe "$OUT/main.exe" "$OUT/desktop/KaxaFirme.exe"; do [ -f "$f" ] && FILES+=("$f"); done
[ ${#FILES[@]} -gt 0 ] || { echo "Nada para assinar em $OUT" >&2; exit 1; }

# KaxaFirme (KXF): assinatura remota com o certificado do produto; o kxf-sign verifica cada ficheiro e falha se algum ficar por assinar.
if [ -n "${KXF_URL:-}" ] && [ -n "${KXF_SIGN_TOKEN:-}" ] && [ -z "${SIGN_PFX:-}" ]; then
  KXF_SIGN=${KXF_SIGN_BIN:-$(command -v kxf-sign || true)}
  KXF_SIGN_ARGS=()
  if [ -z "$KXF_SIGN" ] && command -v kxf >/dev/null 2>&1; then KXF_SIGN=$(command -v kxf); KXF_SIGN_ARGS=(sign); fi
  [ -n "$KXF_SIGN" ] && [ -x "$KXF_SIGN" ] || { echo "kxf em falta: instale-o (./scripts/bin-tool.sh install cli) ou defina KXF_SIGN_BIN" >&2; exit 1; }
  rc=0
  "$KXF_SIGN" "${KXF_SIGN_ARGS[@]}" --product "${KXF_SIGN_PRODUCT:-kaxafirme}" --name "KaxaFirme" --root-out "$CER_DEST" ${SIGN_TIMESTAMP_URL+--timestamp-url "$SIGN_TIMESTAMP_URL"} "${FILES[@]}" || rc=$?
  [ "$rc" -ne 0 ] || exit 0
  if [ "$rc" -eq 3 ] && [ "${KXF_SIGN_FALLBACK:-off}" = local ]; then
    echo "AVISO: KaxaFirme inacessível — a assinar com o certificado local (KXF_SIGN_FALLBACK=local)." >&2
  else
    exit "$rc"
  fi
fi

if [ -n "${SIGN_PFX:-}" ]; then
  [ -f "$SIGN_PFX" ] || { echo "SIGN_PFX não encontrado: $SIGN_PFX" >&2; exit 1; }
  PFX=$SIGN_PFX; PASS=${SIGN_PFX_PASS:-}
  rm -f "$CER_DEST"   # certificado público de CA: não é preciso importar nada nas máquinas
else
  command -v openssl >/dev/null || { echo "openssl em falta (necessário para gerar o certificado de assinatura)" >&2; exit 1; }
  mkdir -p "$SIGN_HOME"; chmod 700 "$SIGN_HOME"
  PFX=$SIGN_HOME/kaxafirme-codesign.pfx
  if [ ! -f "$PFX" ]; then
    echo "A gerar o certificado de assinatura em $SIGN_HOME (uma vez; faça cópia de segurança, mantenha-o privado)…"
    openssl rand -base64 24 > "$SIGN_HOME/pfx.pass"
    openssl req -x509 -newkey rsa:3072 -sha256 -days 3650 -nodes \
      -keyout "$SIGN_HOME/key.pem" -out "$SIGN_HOME/cert.pem" \
      -subj "/CN=${SIGN_CN:-Manoxum KaxaFirme Desk}/O=${SIGN_ORG:-Manoxum}" \
      -addext "basicConstraints=critical,CA:FALSE" -addext "keyUsage=critical,digitalSignature" \
      -addext "extendedKeyUsage=critical,codeSigning" 2>/dev/null
    openssl pkcs12 -export -inkey "$SIGN_HOME/key.pem" -in "$SIGN_HOME/cert.pem" -out "$PFX" \
      -name KaxaFirme -passout "file:$SIGN_HOME/pfx.pass"
    openssl x509 -in "$SIGN_HOME/cert.pem" -outform der -out "$SIGN_HOME/kaxafirme-codesign.cer"
    rm -f "$SIGN_HOME/key.pem"   # a chave fica só dentro do .pfx
  fi
  PASS=$(cat "$SIGN_HOME/pfx.pass")
  mkdir -p "$(dirname "$CER_DEST")"; cp "$SIGN_HOME/kaxafirme-codesign.cer" "$CER_DEST"
fi

jsign_jar() {
  local jar=$SIGN_HOME/tools/jsign-$JSIGN_VERSION.jar
  if [ ! -f "$jar" ]; then
    mkdir -p "$SIGN_HOME/tools"
    curl -fsSL -o "$jar.part" "https://github.com/ebourg/jsign/releases/download/$JSIGN_VERSION/jsign-$JSIGN_VERSION.jar"
    echo "$JSIGN_SHA256  $jar.part" | sha256sum -c - >/dev/null || { rm -f "$jar.part"; echo "sha256 do jsign inválido" >&2; exit 1; }
    mv "$jar.part" "$jar"
  fi
  echo "$jar"
}

if command -v osslsigncode >/dev/null; then
  for f in "${FILES[@]}"; do
    osslsigncode sign -pkcs12 "$PFX" -pass "$PASS" -h sha256 ${TS:+-ts "$TS"} -n KaxaFirme -in "$f" -out "$f.signed" >/dev/null && mv "$f.signed" "$f"
  done
elif command -v signtool.exe >/dev/null; then
  for f in "${FILES[@]}"; do
    signtool.exe sign /f "$PFX" ${PASS:+/p "$PASS"} /fd sha256 ${TS:+/tr "$TS" /td sha256} /d KaxaFirme "$f"
  done
elif command -v java >/dev/null; then
  java -jar "$(jsign_jar)" --keystore "$PFX" --storepass "$PASS" --alg SHA-256 ${TS:+--tsaurl "$TS" --tsretries 3} --name KaxaFirme "${FILES[@]}"
else
  echo "Sem ferramenta de assinatura: instale osslsigncode, ou Java (usa o jsign), ou use signtool.exe" >&2; exit 1
fi

# Verificação: a tabela de certificados do PE tem de estar preenchida
python3 - "${FILES[@]}" <<'PY'
import struct, sys
bad = []
for p in sys.argv[1:]:
    d = open(p, 'rb').read()
    pe = struct.unpack_from('<I', d, 0x3C)[0]
    magic = struct.unpack_from('<H', d, pe + 24)[0]
    off = pe + 24 + (112 if magic == 0x20B else 96) + 4 * 8   # data dir[4] = Certificate Table
    va, size = struct.unpack_from('<II', d, off)
    if not (va and size): bad.append(p)
if bad: print('SEM assinatura:', *bad, sep='\n  '); sys.exit(1)
print(f'{len(sys.argv)-1} executáveis assinados')
PY
