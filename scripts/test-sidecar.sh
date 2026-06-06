#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
BINARY="${ROOT_DIR}/cinematic-tui"

echo "==> Building cinematic-tui sidecar..."
cd "$ROOT_DIR"
go build -o "$BINARY" .

echo "==> Sidecar binary built: ${BINARY}"

# If a payload file is given as argument, pipe it directly
if [ $# -ge 1 ] && [ -f "$1" ]; then
    PAYLOAD_FILE="$1"
    echo "==> Testing with payload: ${PAYLOAD_FILE}"
    echo ""
    cat "$PAYLOAD_FILE" | timeout 5 "$BINARY" --sidecar 2>/dev/null || true
    echo ""
    echo "==> Done."
    exit 0
fi

# Otherwise, run the showcase tests
echo ""
echo "==> Showcase: dashboard"
echo ""
go run ./cmd/showcase/ dashboard

echo ""
echo "==> Showcase: mixed"
echo ""
go run ./cmd/showcase/ mixed

echo ""
echo "==> Showcase: idle"
echo ""
go run ./cmd/showcase/ idle

echo ""
echo "==> All showcase scenarios rendered."
echo ""
echo "To pipe a specific payload file:"
echo "  $0 test/payloads/dashboard.json"
