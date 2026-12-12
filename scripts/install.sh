#!/usr/bin/env bash
# Install the billskills skill loader into ~/.local/bin.
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/b404dev/billskills/main/scripts/install.sh | bash
#
# Env overrides:
#   BILLSKILLS_REPO     GitHub repo that hosts the skills (default: b404dev/billskills)
#   BILLSKILLS_VERSION  Pin a release tag (default: latest release)
#   BILLSKILLS_BIN_DIR  Install directory (default: ~/.local/bin)

set -euo pipefail

REPO="${BILLSKILLS_REPO:-b404dev/billskills}"
VERSION="${BILLSKILLS_VERSION:-}"
BIN_DIR="${BILLSKILLS_BIN_DIR:-$HOME/.local/bin}"

err() { printf 'error: %s\n' "$*" >&2; }

if [[ -z "$VERSION" ]]; then
  VERSION="$(curl -fsSL "https://api.github.com/repos/$REPO/releases/latest" \
    | sed -n 's/.*"tag_name": *"\([^"]*\)".*/\1/p' || true)"
fi
if [[ -z "$VERSION" ]]; then
  err "could not determine the latest release for $REPO (set BILLSKILLS_VERSION to pin one)"
  exit 1
fi

OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
case "$OS" in
  linux|darwin) ;;
  *) err "unsupported OS '$OS' (run under Linux, macOS, or WSL)"; exit 1 ;;
esac

ARCH="$(uname -m)"
case "$ARCH" in
  x86_64|amd64) ARCH="amd64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  *) err "unsupported architecture '$ARCH'"; exit 1 ;;
esac

VER="${VERSION#v}"
FILE="billskills_${VER}_${OS}_${ARCH}.tar.gz"
URL="https://github.com/$REPO/releases/download/$VERSION/$FILE"

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

printf 'downloading %s\n' "$URL"
curl -fsSL "$URL" -o "$TMP/$FILE"

mkdir -p "$BIN_DIR"
tar -xzf "$TMP/$FILE" -C "$TMP"
install -m 0755 "$TMP/billskills" "$BIN_DIR/billskills"

printf '\ninstalled billskills to %s\n' "$BIN_DIR/billskills"

case ":$PATH:" in
  *":$BIN_DIR:"*) ;;
  *) printf 'note: %s is not on your PATH. Add it with:\n  export PATH="%s:$PATH"\n' "$BIN_DIR" "$BIN_DIR" ;;
esac

printf '\nTo load skills into a project, cd into it and run:\n  billskills\n'
