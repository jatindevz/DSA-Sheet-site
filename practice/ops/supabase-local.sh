#!/usr/bin/env bash
set -euo pipefail
umask 077
mkdir -p .local
if [[ ! -f .local/supabase.env ]]; then
  password=$(openssl rand -hex 28)
  runtime=$(openssl rand -hex 28)
  cat > .local/supabase.env <<ENV
POSTGRES_PASSWORD=$password
RUNTIME_PASSWORD=$runtime
ADMIN_DATABASE_URL=postgres://supabase_admin:$password@127.0.0.1:55439/postgres?sslmode=disable
DATABASE_URL=postgres://study_app:$runtime@127.0.0.1:55439/postgres?sslmode=disable
REVISIT_SCHEMA=revisit
AUTH_MODE=local
APP_ORIGIN=http://127.0.0.1:5173
ENV
fi
