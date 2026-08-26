#!/bin/sh
set -eu
shield="${SHIELD_URL:-http://127.0.0.1:18332}"
origin="${ORIGIN_URL:-http://127.0.0.1:19332}"
token="${ADMIN_TOKEN:-development-token}"
curl -fsS "$shield/healthz"
curl -fsS "$shield/readyz"
first="$(curl -fsS -D - -o /dev/null "$shield/resource" | tr -d '\r' | awk -F': ' 'tolower($1)=="x-cache"{print $2}')"
second="$(curl -fsS -D - -o /dev/null "$shield/resource" | tr -d '\r' | awk -F': ' 'tolower($1)=="x-cache"{print $2}')"
[ "$first" = "MISS" ]
[ "$second" = "HIT" ]
[ "$(curl -fsS -H 'Accept-Language: en' "$shield/vary")" = "language=en" ]
[ "$(curl -fsS -H 'Accept-Language: ja' "$shield/vary")" = "language=ja" ]
curl -fsS -X POST -H "Authorization: Bearer $token" -H 'Content-Type: application/json' -d '{"surrogate_key":"resource"}' "$shield/control/v1/purge"
curl -fsS "$origin/stats"
curl -fsS "$shield/metrics" | grep origin_shield_cache_hits_total
echo "smoke checks passed"
