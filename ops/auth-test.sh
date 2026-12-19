#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
umask 077
mkdir -p .local
if [[ ! -e .local/auth-test.env ]]; then
  printf 'POSTGRES_PASSWORD=%s\nTEST_SIGNING_KEY=%s\nRUNTIME_PASSWORD=%s\n' \
    "$(openssl rand -hex 28)" "$(openssl rand -hex 36)" "$(openssl rand -hex 28)" > .local/auth-test.env
fi
stack=(docker compose -p revisit-auth-test -f ops/compose/auth-test.yaml --env-file .local/auth-test.env)
"${stack[@]}" up -d --wait db inbox
"${stack[@]}" exec -T db psql -U supabase_admin -d postgres -v ON_ERROR_STOP=1 <<'SQL'
\getenv authpw POSTGRES_PASSWORD
ALTER ROLE supabase_auth_admin PASSWORD :'authpw';
SQL
"${stack[@]}" up -d auth
for _ in {1..45}; do
  if curl --silent --fail -o /dev/null http://127.0.0.1:55442/health; then exit 0; fi
  sleep 1
done
echo "Test Auth service did not start." >&2
exit 1
