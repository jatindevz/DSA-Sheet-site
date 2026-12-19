#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
source .local/supabase.env
export APP_ORIGIN AUTH_MODE
if [[ "$AUTH_MODE" != local || "$APP_ORIGIN" != http://127.0.0.1:5173 ]]; then
  echo 'This launcher is for loopback development only.' >&2
  exit 1
fi
if [[ ! -x .local/gateway ]]; then echo 'Run make build first.' >&2; exit 1; fi
DATABASE_URL="$DATABASE_URL" .local/gateway &
api=$!
trap 'kill "$api" 2>/dev/null || true' EXIT
for _ in {1..60}; do
  kill -0 "$api" || exit 1
  if curl --silent --fail -o /dev/null http://127.0.0.1:8189/v1/facets; then break; fi
  sleep .25
done
kill -0 "$api" || exit 1
cd experience
if [[ "$1" == dev ]]; then
  node node_modules/vite/bin/vite.js dev --host 127.0.0.1 --port 5173 --strictPort
else
  HOST=127.0.0.1 PORT=5173 ORIGIN="$APP_ORIGIN" node build
fi
