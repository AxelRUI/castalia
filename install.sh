#!/bin/sh
# Castalia installer.
#
#   curl -fsSL https://raw.githubusercontent.com/AxelRUI/castalia/main/install.sh | sh
#
# Options (flags or environment variables):
#   --version vX.Y.Z   CASTALIA_VERSION      version to install (default: latest)
#   --dir <path>       CASTALIA_INSTALL_DIR  where to install (default: ~/.local/bin)
#
# Downloads the release archive from GitHub, verifies its SHA-256 against
# checksums.txt and installs `castalia` and its short alias `castl`.
# It never uses sudo: if the directory is not writable it tells you what to do.
set -eu

REPO="AxelRUI/castalia"
VERSION="${CASTALIA_VERSION:-latest}"
INSTALL_DIR="${CASTALIA_INSTALL_DIR:-$HOME/.local/bin}"
# Base of the release downloads; overridable to test or use a mirror.
RELEASES_URL="${CASTALIA_RELEASES_URL:-https://github.com/$REPO/releases}"
API_URL="https://api.github.com/repos/$REPO/releases/latest"

usage() {
	cat <<'USAGE'
Installs Castalia (castalia, alias castl).

  curl -fsSL https://raw.githubusercontent.com/AxelRUI/castalia/main/install.sh | sh

Options (flags or environment variables):
  --version vX.Y.Z   CASTALIA_VERSION      version to install (default: latest)
  --dir <path>       CASTALIA_INSTALL_DIR  where to install (default: ~/.local/bin)
USAGE
}

say() { printf '%s\n' "$*"; }
warn() { printf 'warning: %s\n' "$*" >&2; }
die() {
	printf 'castalia install: %s\n' "$*" >&2
	exit 1
}

while [ $# -gt 0 ]; do
	case "$1" in
	--version) [ $# -ge 2 ] || die "--version needs a value"; VERSION="$2"; shift 2 ;;
	--version=*) VERSION="${1#*=}"; shift ;;
	--dir) [ $# -ge 2 ] || die "--dir needs a value"; INSTALL_DIR="$2"; shift 2 ;;
	--dir=*) INSTALL_DIR="${1#*=}"; shift ;;
	-h | --help) usage; exit 0 ;;
	*) die "unknown option: $1 (use --version or --dir)" ;;
	esac
done

if command -v curl >/dev/null 2>&1; then
	fetch() { curl -fsSL --proto '=https,file' --retry 3 -o "$2" "$1"; }
	fetch_stdout() { curl -fsSL --proto '=https,file' --retry 3 "$1"; }
elif command -v wget >/dev/null 2>&1; then
	fetch() { wget -q -O "$2" "$1"; }
	fetch_stdout() { wget -q -O - "$1"; }
else
	die "curl or wget is required"
fi

sha256() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1" | cut -d' ' -f1
	elif command -v shasum >/dev/null 2>&1; then
		shasum -a 256 "$1" | cut -d' ' -f1
	else
		die "sha256sum or shasum is required to verify the download"
	fi
}

case "$(uname -s)" in
Linux) os=linux ;;
Darwin) os=darwin ;;
*) die "unsupported system $(uname -s): this installer covers Linux and macOS (on Windows, download the .zip from the releases page)" ;;
esac
case "$(uname -m)" in
x86_64 | amd64) arch=amd64 ;;
aarch64 | arm64) arch=arm64 ;;
*) die "unsupported architecture $(uname -m) (amd64 and arm64 only)" ;;
esac

if [ "$VERSION" = latest ]; then
	release="$(fetch_stdout "$API_URL")" || die "could not query the latest release on GitHub (pass one with --version)"
	VERSION="$(printf '%s\n' "$release" | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1)"
	[ -n "$VERSION" ] || die "no published release found in $REPO"
fi
case "$VERSION" in
v*) tag="$VERSION" ;;
*) tag="v$VERSION" ;;
esac
case "$tag" in
v[0-9]*.[0-9]*.[0-9]*) ;;
*) die "invalid version '$VERSION': use vX.Y.Z" ;;
esac

asset="castalia_${tag#v}_${os}_${arch}.tar.gz"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT INT TERM

say "Downloading castalia $tag ($os/$arch)..."
fetch "$RELEASES_URL/download/$tag/$asset" "$tmp/$asset" ||
	die "could not download $asset; does release $tag exist?"
fetch "$RELEASES_URL/download/$tag/checksums.txt" "$tmp/checksums.txt" ||
	die "could not download checksums.txt for release $tag"

expected="$(awk -v f="$asset" '$2 == f || $2 == "*" f { print $1 }' "$tmp/checksums.txt")"
[ -n "$expected" ] || die "checksums.txt does not list $asset"
actual="$(sha256 "$tmp/$asset")"
[ "$expected" = "$actual" ] || die "SHA-256 of $asset does not match (expected $expected, got $actual); nothing was installed"

tar -xzf "$tmp/$asset" -C "$tmp" castalia castl || die "$asset is corrupt"

mkdir -p "$INSTALL_DIR" 2>/dev/null || die "could not create $INSTALL_DIR; choose another with --dir"
[ -w "$INSTALL_DIR" ] || die "no write permission in $INSTALL_DIR. Use another directory (--dir ~/.local/bin) or run the installer with sudo"
# Copy then rename, so a running binary is never left half-written.
for bin in castalia castl; do
	cp "$tmp/$bin" "$INSTALL_DIR/.$bin.new"
	chmod 0755 "$INSTALL_DIR/.$bin.new"
	mv -f "$INSTALL_DIR/.$bin.new" "$INSTALL_DIR/$bin"
done

say "Installed $("$INSTALL_DIR/castalia" version) in $INSTALL_DIR (commands: castalia, castl)"

case ":$PATH:" in
*":$INSTALL_DIR:"*) ;;
*)
	say ""
	say "$INSTALL_DIR is not in your PATH. Add it to your ~/.zshrc or ~/.bashrc:"
	say "  export PATH=\"$INSTALL_DIR:\$PATH\""
	;;
esac
if ! command -v git >/dev/null 2>&1; then
	say ""
	warn "castalia needs git installed and in your PATH."
fi
say ""
say "Start with: castalia init"
