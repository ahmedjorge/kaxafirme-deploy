#!/usr/bin/env bash
# Instalador Linux do KaxaFirme Desk (sem Docker). Corre a partir do pacote extraído (dist/linux ou o .zip da release).
#   sudo ./installer/install.sh            instalação de sistema: /opt/kaxafirme-desk · estado /var/lib/kaxafirme-desk · serviço systemd (utilizador "kaxafirme")
#   ./installer/install.sh --user          instalação do utilizador: ~/.local/opt/kaxafirme-desk · estado ~/.local/share/kaxafirme-desk · serviço systemd --user
# Opções: --prefix DIR  (pasta de instalação) · --no-service (não instala/ativa o serviço) · --no-deps (não descarrega dependências)
#         --docker (sistema: junta o utilizador de serviço ao grupo "docker" para a monitorização opcional de containers)
set -euo pipefail
PAYLOAD=$(cd "$(dirname "$0")/.." && pwd)
MODE=user; [ "$(id -u)" = 0 ] && MODE=system
PREFIX=""; SERVICE=1; DEPS=1; DOCKER=0
while [ $# -gt 0 ]; do
  case $1 in
    --user) MODE=user ;; --system) MODE=system ;;
    --prefix) PREFIX=$2; shift ;; --no-service) SERVICE=0 ;; --no-deps) DEPS=0 ;; --docker) DOCKER=1 ;;
    -h|--help) sed -n '2,8p' "$0"; exit 0 ;;
    *) echo "opção desconhecida: $1" >&2; exit 2 ;;
  esac; shift
done
[ "$MODE" = system ] && [ "$(id -u)" != 0 ] && { echo "A instalação de sistema precisa de root (sudo)." >&2; exit 1; }
[ "$MODE" = user ] && [ "$(id -u)" = 0 ] && echo "Aviso: --user como root instala para o root."
[ -x "$PAYLOAD/kaxafirme-desk" ] || { echo "Pacote inválido: $PAYLOAD/kaxafirme-desk em falta." >&2; exit 1; }

if [ "$MODE" = system ]; then
  ROOT=${PREFIX:-/opt/kaxafirme-desk}; STATE=/var/lib/kaxafirme-desk; SVC_USER=kaxafirme
  APPS=/usr/share/applications; ICONS=/usr/share/icons/hicolor/scalable/apps; BIN=/usr/local/bin
else
  ROOT=${PREFIX:-$HOME/.local/opt/kaxafirme-desk}; STATE=${XDG_DATA_HOME:-$HOME/.local/share}/kaxafirme-desk; SVC_USER=$(id -un)
  APPS=${XDG_DATA_HOME:-$HOME/.local/share}/applications; ICONS=${XDG_DATA_HOME:-$HOME/.local/share}/icons/hicolor/scalable/apps; BIN=$HOME/.local/bin
fi
echo "Modo: $MODE · instalação: $ROOT · estado: $STATE"

# 1) utilizador/grupo do serviço (sistema)
if [ "$MODE" = system ]; then
  getent group kaxafirme >/dev/null || groupadd --system kaxafirme
  id -u kaxafirme >/dev/null 2>&1 || useradd --system --gid kaxafirme --home-dir "$STATE" --shell /usr/sbin/nologin kaxafirme
  [ "$DOCKER" = 1 ] && getent group docker >/dev/null && usermod -aG docker kaxafirme
fi

# 2) ficheiros (preserva deps/ existentes; substitui o resto)
mkdir -p "$ROOT"
for item in bin backend web desktop installer config kaxafirme-desk kaxafirme-uninstall version.json; do
  [ -e "$PAYLOAD/$item" ] || continue
  rm -rf "${ROOT:?}/$item.new"; cp -a "$PAYLOAD/$item" "$ROOT/$item.new"
  rm -rf "${ROOT:?}/$item"; mv "$ROOT/$item.new" "$ROOT/$item"
done
mkdir -p "$ROOT/config"
sed "s|\${ROOT}|$ROOT|g" "$ROOT/config/supervisor.template.json" > "$ROOT/config/supervisor.json"
echo "$MODE" > "$ROOT/config/install-mode"
[ "$MODE" = system ] && echo "$STATE" > "$ROOT/config/state-dir"

# 3) dependências nativas (PostgreSQL 15, Redis 7, Silo/MinIO, Centrifugo 6, Node 22) com sha256 verificado
if [ "$DEPS" = 1 ]; then "$ROOT/installer/fetch-deps.sh" linux-amd64 "$ROOT/deps" "$ROOT/installer/deps.json"; fi
command -v pg_dump >/dev/null || echo "Aviso: pg_dump/psql não encontrados no PATH. Só são precisos para backups de bases PostgreSQL de destino; instale 'postgresql-client'."
command -v ssh >/dev/null || echo "Aviso: 'ssh' não encontrado. É preciso para gerir servidores remotos; instale 'openssh-client'."

# 4) estado partilhado
if [ "$MODE" = system ]; then
  mkdir -p "$STATE"/{logs,run}
  chown -R kaxafirme:kaxafirme "$STATE"; chmod 2770 "$STATE" "$STATE/logs" "$STATE/run"
  chown -R root:root "$ROOT"; chmod -R go-w "$ROOT"
  # Electron: o sandbox setuid só funciona com dono root
  [ -f "$ROOT/desktop/chrome-sandbox" ] && chown root:root "$ROOT/desktop/chrome-sandbox" && chmod 4755 "$ROOT/desktop/chrome-sandbox"
  # o utilizador que invocou o sudo passa a usar o assistente de setup (escreve setup.env no estado partilhado)
  if [ -n "${SUDO_USER:-}" ] && [ "$SUDO_USER" != root ]; then
    usermod -aG kaxafirme "$SUDO_USER" && echo "Utilizador '$SUDO_USER' adicionado ao grupo 'kaxafirme' (termine e reinicie a sessão)."
  fi
else
  mkdir -p "$STATE"/{logs,run}
fi

# 5) lançador, atalho e ícone
mkdir -p "$BIN" "$APPS" "$ICONS"
ln -sfn "$ROOT/kaxafirme-desk" "$BIN/kaxafirme-desk"
cp "$PAYLOAD/installer/kaxafirme-desk.svg" "$ICONS/kaxafirme-desk.svg"
sed "s|@ROOT@|$ROOT|g; s|@ICON@|kaxafirme-desk|g" "$PAYLOAD/installer/kaxafirme-desk.desktop" > "$APPS/kaxafirme-desk.desktop"
chmod 644 "$APPS/kaxafirme-desk.desktop"
command -v update-desktop-database >/dev/null && update-desktop-database "$APPS" 2>/dev/null || true

# 6) serviço systemd
if [ "$SERVICE" = 1 ] && command -v systemctl >/dev/null; then
  if [ "$MODE" = system ]; then
    UNIT=/etc/systemd/system/kaxafirme-desk.service
    sed "s|@ROOT@|$ROOT|g; s|@STATE@|$STATE|g; s|@MODE_COMMENT@|Instalação de sistema.|; s|@SERVICE_USER@|User=kaxafirme\nGroup=kaxafirme|; s|@WANTED_BY@|multi-user.target|; s|@HARDENING@|ProtectSystem=full\nReadWritePaths=$STATE|" \
      "$PAYLOAD/installer/kaxafirme-desk.service" > "$UNIT"
    # permite ao grupo kaxafirme (assistente de setup) reiniciar apenas esta unidade, sem pedir palavra-passe
    if [ -d /etc/polkit-1/rules.d ]; then
      cat > /etc/polkit-1/rules.d/49-kaxafirme-desk.rules <<'POLKIT'
polkit.addRule(function(action, subject) {
  if (action.id == "org.freedesktop.systemd1.manage-units" &&
      action.lookup("unit") == "kaxafirme-desk.service" &&
      subject.isInGroup("kaxafirme")) { return polkit.Result.YES; }
});
POLKIT
    fi
    systemctl daemon-reload; systemctl enable --now kaxafirme-desk.service
  else
    UNIT_DIR=${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user; mkdir -p "$UNIT_DIR"
    sed "s|@ROOT@|$ROOT|g; s|@STATE@|$STATE|g; s|@MODE_COMMENT@|Instalação de utilizador (systemd --user).|; /@SERVICE_USER@/d; s|@WANTED_BY@|default.target|; /@HARDENING@/d" \
      "$PAYLOAD/installer/kaxafirme-desk.service" > "$UNIT_DIR/kaxafirme-desk.service"
    systemctl --user daemon-reload && systemctl --user enable --now kaxafirme-desk.service \
      || echo "Aviso: não foi possível ativar o serviço de utilizador; o launcher inicia os serviços ao abrir a aplicação."
  fi
fi
echo "KaxaFirme Desk instalado. Abra «KaxaFirme Desk» no menu de aplicações ou execute: kaxafirme-desk"
