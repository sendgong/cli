#!/bin/sh
# Installs the sendgong CLI from its GitHub releases, checking the archive
# against the release's SHA256SUMS before anything is installed.
#   curl -fsSL https://raw.githubusercontent.com/sendgong/cli/main/install.sh | sh
# SENDGONG_VERSION=v0.1.0 picks a release (default: the latest);
# SENDGONG_INSTALL_DIR the directory (default: ~/.local/bin).
set -eu

REPO="sendgong/cli"
VERSION="${SENDGONG_VERSION:-latest}"
DIR="${SENDGONG_INSTALL_DIR:-$HOME/.local/bin}"

fail() { echo "sendgong install: $*" >&2; exit 1; }

case "$(uname -s)" in
  Darwin) os=darwin ;;
  Linux) os=linux ;;
  *) fail "this script is for macOS and Linux; on Windows download the zip from https://github.com/$REPO/releases" ;;
esac
case "$(uname -m)" in
  x86_64 | amd64) arch=amd64 ;;
  arm64 | aarch64) arch=arm64 ;;
  *) fail "no release for $(uname -m)" ;;
esac
command -v curl >/dev/null 2>&1 || fail "curl is needed"
if command -v sha256sum >/dev/null 2>&1; then sum() { sha256sum "$1" | cut -d' ' -f1; }
elif command -v shasum >/dev/null 2>&1; then sum() { shasum -a 256 "$1" | cut -d' ' -f1; }
else fail "sha256sum or shasum is needed to check the download"; fi

case "$VERSION" in
  latest) base="https://github.com/$REPO/releases/latest/download" ;;
  v*) base="https://github.com/$REPO/releases/download/$VERSION" ;;
  *) fail "SENDGONG_VERSION is a tag such as v0.1.0" ;;
esac
file="sendgong_${os}_${arch}.tar.gz"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

echo "Downloading $file ($VERSION)..."
curl -fsSL --proto '=https' --tlsv1.2 -o "$tmp/$file" "$base/$file" || fail "download failed: $base/$file"
curl -fsSL --proto '=https' --tlsv1.2 -o "$tmp/SHA256SUMS" "$base/SHA256SUMS" || fail "could not download SHA256SUMS"
want="$(grep " $file\$" "$tmp/SHA256SUMS" | cut -d' ' -f1)"
[ -n "$want" ] || fail "$file is not in SHA256SUMS"
[ "$(sum "$tmp/$file")" = "$want" ] || fail "checksum mismatch for $file: not installing"

tar -xzf "$tmp/$file" -C "$tmp" sendgong
mkdir -p "$DIR"
install -m 0755 "$tmp/sendgong" "$DIR/sendgong" 2>/dev/null || { cp "$tmp/sendgong" "$DIR/sendgong" && chmod 0755 "$DIR/sendgong"; }
echo "Installed $("$DIR/sendgong" version) in $DIR"
case ":$PATH:" in
  *":$DIR:"*) ;;
  *) echo "Add $DIR to your PATH, e.g.: echo 'export PATH=\"$DIR:\$PATH\"' >> ~/.profile" ;;
esac
echo "Next: sendgong login"
