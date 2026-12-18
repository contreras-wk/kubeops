#!/usr/bin/env bash
# Instala KubeOps desde GitHub Releases (macOS y Linux).
#
#   ./install.sh              última versión
#   ./install.sh v1.1.0       una versión concreta
#
# Variables opcionales:
#   INSTALL_DIR   dónde dejar el binario (por defecto ~/.local/bin; no requiere sudo)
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
  *":$DESTINO:"*) echo "Listo. Ejecuta: kubeops" ;;
  *)
    case "${SHELL:-}" in
      */zsh) RC="~/.zshrc" ;;
      */bash) RC="~/.bashrc" ;;
      *) RC="el archivo de configuración de tu shell" ;;
    esac
    echo
    echo "Falta un paso: $DESTINO no está en tu PATH. Agrégalo con:"
    echo "  echo 'export PATH=\"\$PATH:$DESTINO\"' >> $RC"
    echo "y abre una terminal nueva. Después ejecuta: kubeops"
    ;;
esac
