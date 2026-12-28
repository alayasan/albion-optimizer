#!/usr/bin/env bash
# Submit the crafting form exactly the way htmx does: the complete form body,
# the HX-Request header, and the session cookie jar. The response body (the
# #app fragment) goes to stdout; response headers go to .run/last-headers.txt.
#
# The server rebuilds state from the POST alone - it never merges the cookie -
# so every field NOT given on the command line resets to its baseline below.
# Carry previously changed fields forward yourself when a recipe needs them.
#
# Usage: bash scripts/post.sh key=value [key=value ...]
#   e.g. bash scripts/post.sh item=T8_ARMOR_LEATHER_DRAGON quantity=5
set -euo pipefail

SKILL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
RUN_DIR="$SKILL_DIR/.run"

if [ ! -f "$RUN_DIR/port" ]; then
  echo "post: no instance state (run scripts/launch.sh first)" >&2
  exit 1
fi
PORT="$(cat "$RUN_DIR/port")"

# Baseline = what GET / renders for a first-time visitor with no cookie.
declare -A form=(
  [item]=T8_MAIN_ARCANESTAFF
  [quality]=2
  [demandDays]=7
  [quantity]=1
  [stationFee]=0
  [sellCity]=Bridgewatch
  [sellMode]=order
  [location]=bonus-city
  [zoneQuality]=2
  [hideoutPower]=1
  [dailyBonus]=none
)

for kv in "$@"; do
  key="${kv%%=*}"
  value="${kv#*=}"
  if [ "$key" = "$kv" ] || [ -z "$key" ]; then
    echo "post: expected key=value, got '${kv}'" >&2
    exit 1
  fi
  form["$key"]="$value"
done

body=""
sep=""
for key in "${!form[@]}"; do
  body+="${sep}${key}=${form[$key]}"
  sep="&"
done

curl -sS -D "$RUN_DIR/last-headers.txt" \
  -b "$RUN_DIR/cookies.jar" -c "$RUN_DIR/cookies.jar" \
  -H "HX-Request: true" \
  --data "$body" \
  "http://127.0.0.1:${PORT}/crafting"
