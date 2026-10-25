#!/bin/sh
# shepherd installer: curl -fsSL https://raw.githubusercontent.com/sho0pi/shepherd/master/install.sh | sh
set -eu

REPO="sho0pi/shepherd"
INSTALL_DIR="${SHEPHERD_INSTALL:-$HOME/.local/bin}"

os="$(uname -s | tr '[:upper:]' '[:lower:]')"
case "$(uname -m)" in
  x86_64) arch="amd64" ;;
  arm64 | aarch64) arch="arm64" ;;
  *) echo "install: unsupported architecture $(uname -m)" >&2; exit 1 ;;
esac
case "$os" in
  darwin | linux) ;;
  *) echo "install: unsupported OS $os" >&2; exit 1 ;;
esac

tag="$(curl -fsSL "https://api.github.com/repos/$REPO/releases/latest" | grep '"tag_name"' | head -1 | cut -d'"' -f4)"
[ -n "$tag" ] || { echo "install: could not resolve latest release" >&2; exit 1; }
version="${tag#v}"

url="https://github.com/$REPO/releases/download/$tag/shepherd_${version}_${os}_${arch}.tar.gz"
echo "installing shepherd $tag ($os/$arch) to $INSTALL_DIR"

mkdir -p "$INSTALL_DIR"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
curl -fsSL "$url" | tar -xz -C "$tmp"
install -m 0755 "$tmp/shepherd" "$INSTALL_DIR/shepherd"

case ":$PATH:" in
  *":$INSTALL_DIR:"*) ;;
  *) echo "note: $INSTALL_DIR is not on your PATH" >&2 ;;
esac
echo "done. run: shepherd new"
