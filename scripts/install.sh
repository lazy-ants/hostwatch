#!/usr/bin/env bash
# Builds hostwatch from source and installs it to $PREFIX/bin (default: /usr/local).
set -euo pipefail

PREFIX="${PREFIX:-/usr/local}"
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

command -v go >/dev/null 2>&1 || { echo "error: Go 1.22+ is required" >&2; exit 1; }

echo "building..."
(cd "$ROOT" && go build -trimpath -ldflags "-s -w" -o bin/hostwatch ./cmd/hostwatch)

dest="$PREFIX/bin"
mkdir -p "$dest"
install -m 0755 "$ROOT/bin/hostwatch" "$dest/hostwatch"
echo "installed to $dest/hostwatch"
