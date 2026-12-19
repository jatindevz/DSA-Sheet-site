#!/usr/bin/env bash
set -euo pipefail
umask 077
mkdir -p .local
if [[ ! -f .local/dev.env ]]; then
  password=$(openssl rand -hex 24)
  runtime=$(openssl rand -hex 24)
  cat > .local/dev.env <<ENV
POSTGRES_PASSWORD=$password
RUNTIME_PASSWORD=$runtime
ADMIN_DATABASE_URL=postgres://studio_owner:$password@127.0.0.1:55438/practice?sslmode=disable
DATABASE_URL=postgres://study_app:$runtime@127.0.0.1:55438/practice?sslmode=disable
AUTH_MODE=local
APP_ORIGIN=http://127.0.0.1:5173
ENV
fi
