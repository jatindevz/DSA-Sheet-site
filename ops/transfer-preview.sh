#!/usr/bin/env bash
# One-time, local-only bridge from the first Revisit preview. Run "catalog"
# before importing the current catalog and "learners" with the old API stopped.
set -euo pipefail
cd "$(dirname "$0")/.."
case "${1:-}" in
  catalog) tables=(exercises) ;;
  learners) tables=(accounts sessions plans practice_state attempts annotations) ;;
  *) echo 'Choose catalog or learners' >&2; exit 2 ;;
esac
old(){ docker compose --project-name recall-foundation -f ops/compose/legacy.yaml --env-file .local/dev.env exec -T postgres psql -X -q -v ON_ERROR_STOP=1 -U studio_owner -d practice "$@"; }
target(){ docker compose --project-name revisit-supabase -f ops/compose/local.yaml --env-file .local/supabase.env exec -T database psql -X -q -v ON_ERROR_STOP=1 -U supabase_admin -d postgres "$@"; }
{
 echo 'BEGIN;'
 for t in "${tables[@]}"; do
   cols=$(old -Atc "SELECT string_agg(quote_ident(column_name),',' ORDER BY ordinal_position) FROM information_schema.columns WHERE table_schema='public' AND table_name='$t'")
   test -n "$cols" || exit 1
   echo "COPY revisit.$t ($cols) FROM STDIN;"
   old -c "COPY public.$t ($cols) TO STDOUT" || exit 1
   echo '\.'
 done
 echo 'COMMIT;'
} | target
echo "Transferred ${tables[*]} into the local Supabase preview."
