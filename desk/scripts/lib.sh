#!/usr/bin/env bash
# Funções partilhadas por build-linux.sh e build-windows.sh (fazer `source`, não executar).
# Todos os builds de Node/Go correm em cópias de trabalho em build/ (os submódulos nunca são alterados).

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)   # desk/
REPO_ROOT=$(cd "$ROOT_DIR/.." && pwd)                       # raiz do kaxafirme-deploy (services/, VERSION)
SERVICES=$REPO_ROOT/services                                # submódulos do deploy (nunca duplicados nem alterados)
WORK=$ROOT_DIR/build                                        # cópias de trabalho (ignorado pelo git)

# check_services: os submódulos têm de estar inicializados (git submodule update --init services/app services/server services/backup-agent)
check_services() {
  for s in app server backup-agent; do
    [ -e "$SERVICES/$s/.git" ] && [ -n "$(ls -A "$SERVICES/$s" 2>/dev/null | head -1)" ] || { echo "Submódulo services/$s não inicializado: git submodule update --init services/app services/server services/backup-agent" >&2; exit 1; }
  done
}

need() { command -v "$1" >/dev/null || { echo "Em falta: $1" >&2; exit 1; }; }

# copy_clean <origem> <destino>: cópia sem .git, node_modules, dist, segredos e lixo de runtime
copy_clean() {
  rm -rf "$2"; mkdir -p "$2"
  need rsync
  rsync -a --exclude .git --exclude node_modules --exclude dist --exclude '.env' --exclude '.env.*' \
    --exclude '*.pem' --exclude '*.key' --exclude .harness --exclude runtime "$1"/ "$2"/
}

# go_bin <GOOS> <módulo-dir> <saída> <pacote> [ldflags]
go_bin() {
  local os=$1 dir=$2 out=$3 pkg=$4 ld=${5:-}
  (cd "$dir" && GOOS=$os GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -buildvcs=false -tags timetzdata ${ld:+-ldflags="$ld"} -o "$out" "$pkg")
}

# build_backup_agent <GOOS> <outdir/bin> (só linux; não compila para Windows): o agente escuta em todas as interfaces (":3160"); no desktop tem de ser só 127.0.0.1,
# por isso aplica-se um patch à cópia de trabalho (o submódulo fica intocado) e o build falha se o padrão deixar de existir.
build_backup_agent() {
  local os=$1 out=$2 w=$WORK/backup-agent suffix=""
  [ "$os" = windows ] && suffix=.exe
  copy_clean "$SERVICES/backup-agent" "$w"
  local f=$w/cmd/backup-agent/main.go
  grep -q 'Addr:              ":" + env("PORT", "3160"),' "$f" || { echo "backup-agent: padrão do Addr mudou; atualize o patch em scripts/lib.sh" >&2; exit 1; }
  sed -i 's|Addr:              ":" + env("PORT", "3160"),|Addr:              env("BIND_ADDR", "127.0.0.1") + ":" + env("PORT", "3160"),|' "$f"
  go_bin "$os" "$w" "$out/kaxafirme-backup-agent$suffix" ./cmd/backup-agent
}

# build_server_agent <outdir/agent/dist>: agentes Go instalados nos SERVIDORES REMOTOS geridos (sempre linux), como no Dockerfile.
build_server_agent() {
  local out=$1; mkdir -p "$out"
  local w=$WORK/server-agent
  copy_clean "$SERVICES/server/agent" "$w"
  for arch in amd64 arm64; do
    (cd "$w" && GOOS=linux GOARCH=$arch CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w" -o "$out/server-agent-linux-$arch" .)
  done
  cp "$w/VERSION" "$out/VERSION"
}

# build_geoip <outdir/geoip>: países dos IPs (melhor esforço, como o Dockerfile; sem estes ficheiros o painel fica sem países)
build_geoip() {
  mkdir -p "$1"
  for f in iptoasn-country-ipv4-num.csv iptoasn-country-ipv6-num.csv; do
    curl -fsSL --retry 2 -m 120 -o "$1/$f" "https://github.com/sapics/ip-location-db/releases/download/latest/$f" || { rm -f "$1/$f"; echo "aviso: geoip $f indisponível" >&2; }
  done
}

# build_web <outdir/web>: frontend Vite (mesmo build do Dockerfile) + env-config.js estático (mesma origem pelo gateway)
build_web() {
  local out=$1 w=$WORK/app
  copy_clean "$SERVICES/app" "$w"
  (cd "$w" && (npm ci --prefer-offline --no-audit --no-fund || npm install --no-audit --no-fund) \
    && VITE_DATA_MODE=api VITE_API_BASE_URL=/api VITE_REALTIME_BASE_URL=/connection/websocket npm run build -- --mode production)
  rm -rf "$out"; cp -r "$w/dist" "$out"
  cat > "$out/env-config.js" <<'JS'
window._env_ = {
  VITE_DATA_MODE: "api",
  VITE_API_BASE_URL: "/api",
  VITE_REALTIME_BASE_URL: "/connection/websocket"
};
JS
}

# build_backend <linux|windows> <outdir/backend>
# NestJS compilado + node_modules de produção + CLI do Prisma (migrações) + motores nativos do SO alvo.
build_backend() {
  local os=$1 out=$2 b=$WORK/server-build r=$WORK/server-runtime
  # alvos do motor nativo do Prisma (lista para o CLI e JSON para o schema)
  local ptargets=debian-openssl-3.0.x,rhel-openssl-3.0.x pjson='"debian-openssl-3.0.x", "rhel-openssl-3.0.x"'
  [ "$os" = windows ] && { ptargets=windows; pjson='"windows"'; }
  # 1) compilação (dependências completas)
  copy_clean "$SERVICES/server" "$b"
  cp "$SERVICES/server/.nest-ts-trigger.ts" "$b/" 2>/dev/null || true
  (cd "$b" && (npm ci --prefer-offline --no-audit --no-fund || npm install --no-audit --no-fund) && DATABASE_URL=postgresql://x:x@127.0.0.1:1/x npx prisma generate && npm run build)
  # 2) runtime: só dependências de produção + prisma CLI (mesma versão do lockfile)
  rm -rf "$r"; mkdir -p "$r"
  cp "$b/package.json" "$b/package-lock.json" "$r/"
  local pv; pv=$(node -p "require('$b/node_modules/prisma/package.json').version")
  local npmflags=(--omit=dev --prefer-offline --no-audit --no-fund)
  # node-pty traz binários pré-compilados para win32; no build cruzado (Linux→Windows) não se correm scripts de instalação
  [ "$os" = windows ] && [ "$(uname -s)" != MINGW64_NT ] && npmflags+=(--ignore-scripts)
  (cd "$r" && npm ci "${npmflags[@]}" && npm install --no-save --no-audit --no-fund "${npmflags[@]:1}" "prisma@$pv")
  rm -rf "$out"; mkdir -p "$out"
  cp -r "$b/dist" "$b/prisma" "$b/prisma.config.ts" "$b/package.json" "$out/"
  cp -r "$r/node_modules" "$out/node_modules"
  # schema do runtime com o motor do SO alvo (o query engine do Prisma é nativo)
  sed -i "0,/provider *= *\"prisma-client-js\"/s//provider      = \"prisma-client-js\"\n  binaryTargets = [$pjson]/" "$out/prisma/schema.prisma"
  grep -q binaryTargets "$out/prisma/schema.prisma" || { echo "schema.prisma: gerador não encontrado para binaryTargets" >&2; exit 1; }
  (cd "$out" && PRISMA_CLI_BINARY_TARGETS="$ptargets" DATABASE_URL=postgresql://x:x@127.0.0.1:1/x node node_modules/prisma/build/index.js generate)
  # motor de migrações (schema-engine) do SO alvo: o `prisma generate` só traz o query engine
  (cd "$out" && PRISMA_CLI_BINARY_TARGETS="$ptargets" node node_modules/@prisma/engines/dist/scripts/postinstall.js) \
    || echo "aviso: schema-engine para $ptargets não descarregado (as migrações podem descarregá-lo na 1.ª execução)" >&2
  mkdir -p "$out/desk"; cp "$ROOT_DIR/overlay/backend/desk/migrate.cjs" "$out/desk/"
  build_server_agent "$out/agent/dist"
  build_geoip "$out/geoip"
  # o ai-runner é um serviço de utilizador opcional (CLIs de IA do host); vai junto para uso manual
  [ -d "$SERVICES/server/ai-runner" ] && mkdir -p "$out/ai-runner" && cp "$SERVICES/server/ai-runner/kaxafirme-ai-runner.mjs" "$out/ai-runner/"
  return 0
}

version() { local v; v=$(tr -d ' \r\n' < "$REPO_ROOT/VERSION"); echo "${v#v}"; }
