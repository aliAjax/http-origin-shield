#!/bin/sh
set -eu
trap 'kill "$origin_pid" "$shield_pid" 2>/dev/null || true' EXIT INT TERM
go run ./cmd/origin-simulator -listen :19332 >origin.log 2>&1 & origin_pid=$!
go run ./cmd/server -config configs/config.yaml >shield.log 2>&1 & shield_pid=$!
i=0
until curl -fsS http://127.0.0.1:18332/readyz >/dev/null; do
  i=$((i+1)); [ "$i" -lt 50 ] || { echo "startup timeout"; exit 1; }; sleep 0.1
done
scripts/smoke.sh

