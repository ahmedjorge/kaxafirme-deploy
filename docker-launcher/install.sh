#!/usr/bin/env bash
# Regista no launcher do SO (por utilizador) a entrada «KaxaFirme (Docker)», distinta da «KaxaFirme Desk (nativo)»:
# nome e ícone próprios. Ao abrir, sobe a stack Docker deste checkout e abre a aplicação no navegador.
#   ./docker-launcher/install.sh              regista
#   ./docker-launcher/install.sh --uninstall  remove
set -euo pipefail
SELF=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd); ROOT=$(cd "$SELF/.." && pwd)
XDG_DATA=${XDG_DATA_HOME:-$HOME/.local/share}
APPS=$XDG_DATA/applications; ICONS=$XDG_DATA/icons/hicolor/scalable/apps
DESKTOP=$APPS/kaxafirme-docker.desktop; ICON=$ICONS/kaxafirme-docker.svg
refresh() {
  command -v update-desktop-database >/dev/null && update-desktop-database "$APPS" 2>/dev/null || true
  command -v gtk-update-icon-cache >/dev/null && gtk-update-icon-cache -f -t "$XDG_DATA/icons/hicolor" 2>/dev/null || true
}
if [ "${1:-}" = "--uninstall" ]; then rm -f "$DESKTOP" "$ICON"; refresh; echo "Entrada Docker removida."; exit 0; fi
mkdir -p "$APPS" "$ICONS"
install -m 0644 "$SELF/kaxafirme-docker.svg" "$ICON"
# O Compose não publica portas: a aplicação abre em https://kaxafirme.local.com, pelo nginx do Bindnet; o desk nativo usa 3190.
cat >"$DESKTOP" <<EOT
[Desktop Entry]
Version=1.0
Type=Application
Name=KaxaFirme (Docker)
Comment=KaxaFirme em Docker (docker compose) neste checkout
Exec="$SELF/open.sh"
Icon=kaxafirme-docker
Terminal=false
Categories=Development;
StartupNotify=true
EOT
chmod 0644 "$DESKTOP"; refresh
echo "Entrada «KaxaFirme (Docker)» registada em $DESKTOP"
