#!/bin/sh
# clockey installer — downloads the latest prebuilt Linux binary from GitHub Releases.
#
#   curl -fsSL https://raw.githubusercontent.com/MortalSyndrome/clockey/main/scripts/install.sh | sh
#
# Environment variables:
#   CLOCKEY_VERSION=v1.0.0           install a specific release tag (default: latest)
#   CLOCKEY_INSTALL_DIR=~/.local/bin where to put the binary
#   CLOCKEY_NO_VERIFY=1              skip sha256 verification (not recommended)
#
# Supported architectures: x86_64 (amd64), aarch64/arm64, armv7 (armhf), i386/i686.
set -eu

REPO="MortalSyndrome/clockey"
BIN="clockey"
VERSION="${CLOCKEY_VERSION:-latest}"
INSTALL_DIR="${CLOCKEY_INSTALL_DIR:-$HOME/.local/bin}"

say() { printf '%s\n' "$*"; }
err() { printf 'clockey-install: %s\n' "$*" >&2; exit 1; }

# --- detect platform -------------------------------------------------------
[ "$(uname -s)" = "Linux" ] || err "this installer only supports Linux (found $(uname -s))."
[ -n "${HOME:-}" ] || err "HOME is not set"

MACHINE="$(uname -m)"
case "$MACHINE" in
    x86_64|amd64)       ARCH="amd64" ;;
    aarch64|arm64)      ARCH="arm64" ;;
    armv7l|armv7|armhf) ARCH="armv7" ;;
    i386|i486|i586|i686) ARCH="386" ;;
    *) err "unsupported architecture: $MACHINE (prebuilt binaries exist for amd64, arm64, armv7 and 386; build from source instead)" ;;
esac

ASSET="${BIN}-linux-${ARCH}"
if [ "$VERSION" = "latest" ]; then
    BASE="https://github.com/${REPO}/releases/latest/download"
else
    BASE="https://github.com/${REPO}/releases/download/${VERSION}"
fi

# --- downloader ------------------------------------------------------------
if command -v curl >/dev/null 2>&1; then
    fetch() { curl -fsSL --retry 3 -o "$2" "$1"; }
elif command -v wget >/dev/null 2>&1; then
    fetch() { wget -q -O "$2" "$1"; }
else
    err "curl or wget is required to download clockey"
fi

TMP="$(mktemp -d 2>/dev/null || mktemp -d -t clockey)"
trap 'rm -rf "$TMP"' EXIT INT TERM

say "→ downloading ${ASSET} (${VERSION})…"
fetch "${BASE}/${ASSET}" "${TMP}/${ASSET}" || err "download failed: ${BASE}/${ASSET}
  If no release exists for your architecture yet, build from source:
    git clone https://github.com/${REPO}.git && cd clockey && ./install.sh"

# --- verify checksum -------------------------------------------------------
if [ "${CLOCKEY_NO_VERIFY:-0}" != "1" ]; then
    if fetch "${BASE}/${ASSET}.sha256" "${TMP}/${ASSET}.sha256" 2>/dev/null; then
        if command -v sha256sum >/dev/null 2>&1; then
            (cd "$TMP" && sha256sum -c "${ASSET}.sha256" >/dev/null 2>&1) || err "checksum verification failed for ${ASSET}"
            say "✓ checksum verified"
        elif command -v shasum >/dev/null 2>&1; then
            (cd "$TMP" && shasum -a 256 -c "${ASSET}.sha256" >/dev/null 2>&1) || err "checksum verification failed for ${ASSET}"
            say "✓ checksum verified"
        else
            say "! sha256sum/shasum not found — skipping checksum verification"
        fi
    else
        err "could not download checksum file ${ASSET}.sha256 (set CLOCKEY_NO_VERIFY=1 to skip verification)"
    fi
fi

# --- install ---------------------------------------------------------------
mkdir -p "$INSTALL_DIR"
if command -v install >/dev/null 2>&1; then
    install -m 0755 "${TMP}/${ASSET}" "${INSTALL_DIR}/${BIN}"
else
    cp "${TMP}/${ASSET}" "${INSTALL_DIR}/${BIN}"
    chmod 0755 "${INSTALL_DIR}/${BIN}"
fi

GOT=""
if [ -x "${INSTALL_DIR}/${BIN}" ]; then
    GOT="$("${INSTALL_DIR}/${BIN}" --version 2>/dev/null || true)"
fi
say "✓ installed ${INSTALL_DIR}/${BIN}${GOT:+ (${GOT})}"

case ":${PATH}:" in
    *":${INSTALL_DIR}:"*)
        say "Run it with:  clockey"
        ;;
    *)
        say ""
        say "${INSTALL_DIR} is not in your PATH yet. Add it to your shell rc:"
        say ""
        say "  # bash / zsh (add to ~/.bashrc or ~/.zshrc):"
        say "  export PATH=\"${INSTALL_DIR}:\$PATH\""
        say "  # fish (add to ~/.config/fish/config.fish):"
        say "  fish_add_path \"${INSTALL_DIR}\""
        say ""
        say "then open a new terminal and run:  clockey"
        ;;
esac
