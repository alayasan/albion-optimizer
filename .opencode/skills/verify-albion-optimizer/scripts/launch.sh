#!/usr/bin/env bash
# Build and start one verification instance of the Albion Optimizer web app,
# then wait until it is actually usable (health + rendered page).
#
# Usage: bash scripts/launch.sh [port]     (default port 8091)
set -euo pipefail

SKILL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
REPO_ROOT="$(cd "$SKILL_DIR/../../.." && pwd)"
RUN_DIR="$SKILL_DIR/.run"
PORT="${1:-8091}"

# A live instance from an earlier run: report it instead of double-driving.
if [ -f "$RUN_DIR/pid" ] && [ -f "$RUN_DIR/port" ]; then
  old_pid="$(cat "$RUN_DIR/pid")"
  if ps -p "$old_pid" >/dev/null 2>&1; then
    echo "launch: already running pid=${old_pid} port=$(cat "$RUN_DIR/port") (run scripts/doctor.sh)"
    exit 0
  fi
  rm -rf "$RUN_DIR" # stale state from a crashed run
fi

# Never adopt a port someone else already owns.
if curl -sf -m 1 "http://127.0.0.1:${PORT}/healthz" >/dev/null 2>&1; then
  echo "launch: port ${PORT} already answers; pass another port" >&2
  exit 1
fi

mkdir -p "$RUN_DIR"
echo "launch: building server..."
(cd "$REPO_ROOT/web" && go build -o "$RUN_DIR/server.exe" ./cmd/server)

ADDR=":${PORT}" nohup "$RUN_DIR/server.exe" >"$RUN_DIR/server.log" 2>&1 &
PID=$!
echo "$PID" >"$RUN_DIR/pid"
echo "$PORT" >"$RUN_DIR/port"

# Ready means usable: health endpoint AND a rendered page with the app shell,
# not just a listening socket.
for _ in $(seq 1 60); do
  if [ "$(curl -sf -m 2 "http://127.0.0.1:${PORT}/healthz" 2>/dev/null || true)" = "ok" ] &&
    curl -sf -m 2 "http://127.0.0.1:${PORT}/" 2>/dev/null | grep -q '<title>Albion Optimizer</title>'; then
    echo "launch: ready http://127.0.0.1:${PORT} (pid ${PID})"
    exit 0
  fi
  if ! ps -p "$PID" >/dev/null 2>&1; then
    echo "launch: server exited during startup; log:" >&2
    tail -20 "$RUN_DIR/server.log" >&2
    rm -rf "$RUN_DIR"
    exit 1
  fi
  sleep 0.5
done

echo "launch: never became ready; log:" >&2
tail -20 "$RUN_DIR/server.log" >&2
exit 1
