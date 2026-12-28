#!/usr/bin/env sh
# Build clockey and install it into ~/.local/bin
# Override the destination with:  PREFIX=/usr/local ./install.sh
set -eu
cd "$(dirname "$0")"

BIN="clockey"
PREFIX="${PREFIX:-$HOME/.local}"
DEST="$PREFIX/bin"

if ! command -v go >/dev/null 2>&1; then
    echo "install.sh: Go 1.22+ is required to build clockey" >&2
    exit 1
fi

echo "→ building $BIN"
go build -trimpath -ldflags "-s -w" -o "$BIN" .

install -d "$DEST"
install -m 0755 "$BIN" "$DEST/$BIN"
echo "✓ installed $DEST/$BIN"

case ":$PATH:" in
    *":$DEST:"*) ;;
    *)
        echo
        echo "note: $DEST is not in your PATH. Add this line to your shell rc:"
        echo "      export PATH=\"$DEST:\$PATH\""
        ;;
esac
