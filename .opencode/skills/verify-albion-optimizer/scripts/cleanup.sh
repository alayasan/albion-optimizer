#!/usr/bin/env bash
# Stop the instance this skill started and remove scratch state.
# Kills only the PID recorded by launch.sh - never a process name, never a
# port's occupant. Proof artifacts under artifacts/ are left untouched.
#
# Usage: bash scripts/cleanup.sh
set -euo pipefail

SKILL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
RUN_DIR="$SKILL_DIR/.run"
ARTIFACTS="$SKILL_DIR/artifacts"

if [ -f "$RUN_DIR/pid" ]; then
  PID="$(cat "$RUN_DIR/pid")"
  if ps -p "$PID" >/dev/null 2>&1; then
    kill "$PID" 2>/dev/null || true
    for _ in $(seq 1 20); do
      ps -p "$PID" >/dev/null 2>&1 || break
      sleep 0.25
    done
    if ps -p "$PID" >/dev/null 2>&1; then
      taskkill //F //PID "$PID" >/dev/null 2>&1 || true
    fi
    echo "cleanup: stopped pid ${PID}"
  else
    echo "cleanup: pid ${PID} was already dead"
  fi
else
  echo "cleanup: no recorded instance"
fi

rm -rf "$RUN_DIR"

if [ -d "$ARTIFACTS" ]; then
  echo "cleanup: artifacts kept:"
  find "$ARTIFACTS" -type f | sed 's|^|  |'
else
  echo "cleanup: no artifacts captured"
fi
