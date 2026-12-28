#!/usr/bin/env bash
# Read-only check: is the instance this skill started worth driving?
# Exits 0 only when every check passes.
#
# Usage: bash scripts/doctor.sh
set -euo pipefail

SKILL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
RUN_DIR="$SKILL_DIR/.run"
fail=0

check() { # check <label> <command...>
  local label="$1"
  shift
  if "$@" >/dev/null 2>&1; then
    echo "ok   ${label}"
  else
    echo "FAIL ${label}"
    fail=1
  fi
}

if [ ! -f "$RUN_DIR/pid" ] || [ ! -f "$RUN_DIR/port" ]; then
  echo "FAIL no instance state under ${RUN_DIR} (run scripts/launch.sh first)"
  exit 1
fi

PID="$(cat "$RUN_DIR/pid")"
PORT="$(cat "$RUN_DIR/port")"

alive() { ps -p "$PID" >/dev/null 2>&1; }
health() { [ "$(curl -sf -m 2 "http://127.0.0.1:${PORT}/healthz" 2>/dev/null || true)" = "ok" ]; }
page() {
  curl -sf -m 5 "http://127.0.0.1:${PORT}/" 2>/dev/null |
    grep -q '<title>Albion Optimizer</title>'
}
form() {
  curl -sf -m 5 "http://127.0.0.1:${PORT}/" 2>/dev/null |
    grep -q 'id="crafting-form"'
}

check "recorded process pid ${PID} is alive" alive
check "port ${PORT} answers /healthz with ok" health
check "GET / renders the Albion Optimizer page" page
check "GET / contains the crafting form" form

if [ "$fail" -ne 0 ]; then
  echo "doctor: this instance is not worth driving"
  [ -f "$RUN_DIR/server.log" ] && tail -5 "$RUN_DIR/server.log"
  exit 1
fi
echo "doctor: instance healthy on http://127.0.0.1:${PORT}"
