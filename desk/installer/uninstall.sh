#!/usr/bin/env bash
# Remove o KaxaFirme Desk. Mantém os dados (bases de dados, segredos) salvo --purge.
# (O binário kaxafirme-uninstall, instalado na raiz, faz o mesmo com escolha interativa «só app» / «tudo».)
#   sudo ./uninstall.sh [--purge]   (sistema)      ./uninstall.sh [--purge] --user   (utilizador)
set -euo pipefail
MODE=user; [ "$(id -u)" = 0 ] && MODE=system; PURGE=0
for a in "$@"; do case $a in --purge) PURGE=1 ;; --user) MODE=user ;; --system) MODE=system ;; esac; done
if [ "$MODE" = system ]; then
  ROOT=/opt/kaxafirme-desk; STATE=/var/lib/kaxafirme-desk
  systemctl disable --now kaxafirme-desk.service 2>/dev/null || true
  rm -f /etc/systemd/system/kaxafirme-desk.service /etc/polkit-1/rules.d/49-kaxafirme-desk.rules \
        /usr/share/applications/kaxafirme-desk.desktop /usr/share/icons/hicolor/scalable/apps/kaxafirme-desk.svg /usr/local/bin/kaxafirme-desk
  systemctl daemon-reload 2>/dev/null || true
else
  ROOT=$HOME/.local/opt/kaxafirme-desk; STATE=${XDG_DATA_HOME:-$HOME/.local/share}/kaxafirme-desk
  systemctl --user disable --now kaxafirme-desk.service 2>/dev/null || true
  rm -f "${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user/kaxafirme-desk.service" "${XDG_DATA_HOME:-$HOME/.local/share}/applications/kaxafirme-desk.desktop" \
        "${XDG_DATA_HOME:-$HOME/.local/share}/icons/hicolor/scalable/apps/kaxafirme-desk.svg" "$HOME/.local/bin/kaxafirme-desk"
fi
rm -rf "$ROOT"
if [ "$PURGE" = 1 ]; then rm -rf "$STATE"; echo "Dados removidos: $STATE"; else echo "Dados mantidos em $STATE (use --purge para remover; contém secrets.env e as bases de dados)."; fi
[ "$MODE" = system ] && echo "Utilizador/grupo 'kaxafirme' mantidos (userdel kaxafirme; groupdel kaxafirme para remover)."
echo "Removido."
