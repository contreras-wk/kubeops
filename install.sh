#!/usr/bin/env bash
# Instala KubeOps desde GitHub Releases (macOS y Linux).
#
#   ./install.sh              última versión
#   ./install.sh v1.1.0       una versión concreta
#
# Variables opcionales:
#   INSTALL_DIR     dónde dejar el binario (por defecto ~/.local/bin; no requiere sudo)
#   NO_MODIFY_PATH  si está definida, no toca la configuración del shell (solo muestra la línea)
set -euo pipefail

REPO="contreras-wk/kubeops"
VERSION="${1:-latest}"

case "$(uname -s)" in
  Darwin) OS=darwin ;;
  Linux)  OS=linux ;;
  *) echo "Sistema no soportado: $(uname -s). En Windows descarga el .zip de Releases." >&2; exit 1 ;;
esac
case "$(uname -m)" in
  arm64|aarch64) ARCH=arm64 ;;
  x86_64|amd64)  ARCH=amd64 ;;
  *) echo "Arquitectura no soportada: $(uname -m)" >&2; exit 1 ;;
esac

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

# Descarga con gh si está disponible y con sesión (sirve para repos privados);
# si no, con curl (repos públicos)
descargar() {
  if command -v gh >/dev/null 2>&1 && gh auth status >/dev/null 2>&1; then
    local tag=""; [ "$VERSION" != "latest" ] && tag="$VERSION"
    gh release download $tag --repo "$REPO" --pattern "kubeops_*_${OS}_${ARCH}.tar.gz" --dir "$TMP"
  else
    local base="https://github.com/$REPO/releases"
    if [ "$VERSION" = "latest" ]; then
      VERSION="$(curl -fsSLI -o /dev/null -w '%{url_effective}' "$base/latest" | sed 's#.*/##')"
    fi
    local archivo="kubeops_${VERSION#v}_${OS}_${ARCH}.tar.gz"
    curl -fSL "$base/download/$VERSION/$archivo" -o "$TMP/$archivo"
  fi
}

echo "Descargando KubeOps ($OS/$ARCH)..."
descargar

tar -xzf "$TMP"/kubeops_*.tar.gz -C "$TMP" kubeops

if [ "$OS" = darwin ]; then
  # Sin esto macOS puede terminar el binario ("killed") por venir de internet
  xattr -cr "$TMP/kubeops" 2>/dev/null || true
  codesign --force --sign - "$TMP/kubeops" 2>/dev/null || true
fi

DESTINO="${INSTALL_DIR:-$HOME/.local/bin}"
mkdir -p "$DESTINO"
install -m 0755 "$TMP/kubeops" "$DESTINO/kubeops"
echo "Instalado en $DESTINO/kubeops"

case ":$PATH:" in
  *":$DESTINO:"*)
    echo "Listo. Ejecuta: kubeops"
    exit 0
    ;;
esac

# $DESTINO no está en el PATH: se agrega al archivo de configuración del shell
LINEA="export PATH=\"\$PATH:$DESTINO\""
case "${SHELL:-}" in
  */zsh)  RC="$HOME/.zshrc" ;;
  */bash) if [ "$OS" = darwin ]; then RC="$HOME/.bash_profile"; else RC="$HOME/.bashrc"; fi ;;
  *)      RC="" ;;
esac

echo
if [ -n "$RC" ] && [ -z "${NO_MODIFY_PATH:-}" ]; then
  if ! grep -qsF "$LINEA" "$RC"; then
    printf '\n# KubeOps\n%s\n' "$LINEA" >> "$RC"
    echo "Se agregó $DESTINO al PATH en ${RC/#$HOME/~}"
  fi
  echo "Abre una terminal nueva (o ejecuta: source ${RC/#$HOME/~}) y luego: kubeops"
else
  echo "$DESTINO no está en tu PATH. Agrega esta línea a la configuración de tu shell:"
  echo "  $LINEA"
  echo "y abre una terminal nueva. Después ejecuta: kubeops"
fi
