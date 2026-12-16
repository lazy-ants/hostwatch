#!/usr/bin/env bash
# Starts a throwaway TCP listener and verifies hostwatch reports UP, then DOWN.
set -euo pipefail

BIN="${1:-bin/hostwatch}"
[[ -x "$BIN" ]] || { echo "binary not found: $BIN" >&2; exit 2; }

PORT=$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1]); s.close()')
python3 -c "
import socket, sys
s = socket.socket(); s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
s.bind(('127.0.0.1', $PORT)); s.listen(8)
while True:
    c, _ = s.accept(); c.close()
" &
LISTENER=$!
trap 'kill "$LISTENER" 2>/dev/null || true' EXIT
sleep 0.5

echo "-> expecting UP on 127.0.0.1:$PORT"
"$BIN" -timeout 1s "127.0.0.1:$PORT" | grep -q UP

kill "$LISTENER"; wait "$LISTENER" 2>/dev/null || true
echo "-> expecting DOWN after listener stopped"
if "$BIN" -timeout 1s "127.0.0.1:$PORT" >/dev/null; then
  echo "expected non-zero exit" >&2; exit 1
fi
echo "smoke test passed"
