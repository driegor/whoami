#!/usr/bin/env bash
set -euo pipefail

PORT="${1:-8080}"
DIR="$(cd "$(dirname "$0")" && pwd)"
LAN_IP="$(ipconfig getifaddr en0 2>/dev/null || echo '<your-ip>')"

if [ "${2:-}" = "--tunnel" ]; then
    echo "Starting HTTPS tunnel for mobile testing..."
    echo ""
    echo "  Markers (print first): http://localhost:$PORT/markers.html"
    echo ""
    echo "Starting local server + tunnel..."
    npx -y localtunnel --port "$PORT" &
    LT_PID=$!
    trap "kill $LT_PID 2>/dev/null" EXIT
    python3 -m http.server "$PORT" --directory "$DIR"
else
    echo "=== WhoAmI AR Demo ==="
    echo ""
    echo "  PC:       http://localhost:$PORT"
    echo "  Markers:  http://localhost:$PORT/markers.html"
    echo ""
    echo "=== Mobile testing ==="
    echo ""
    echo "  Option 1 (recommended): HTTPS tunnel"
    echo "    ./demo/serve.sh $PORT --tunnel"
    echo "    Then open the https:// URL on your phone."
    echo ""
    echo "  Option 2: LAN (camera won't work without HTTPS)"
    echo "    http://$LAN_IP:$PORT"
    echo "    Chrome Android: enable flag 'Insecure origins treated as secure'"
    echo "    and add http://$LAN_IP:$PORT to the list."
    echo ""
    echo "Press Ctrl+C to stop."
    echo ""
    python3 -m http.server "$PORT" --directory "$DIR"
fi
