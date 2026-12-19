-- Only change authorization metadata. Leave the live DSA progress, Auth and
-- Revisit schemas alone. Abort instead of waiting behind a long-running job.
set local lock_timeout = '3s';
set local statement_timeout = '15s';

alter table public.backfill_unmatched enable row level security;
alter table public.schema_migrations enable row level security;
alter table public.problems_legacy_backup enable row level security;
alter table public.problem_aliases_legacy_backup enable row level security;
alter table public.sheet_topics enable row level security;

revoke all privileges on table
  public.backfill_unmatched, public.schema_migrations,
  public.problems_legacy_backup, public.problem_aliases_legacy_backup,
  public.sheet_topics
from public, anon, authenticated;

-- Only the non-personal topic directory is a public catalog. Backups, migration
-- metadata and unmatched user references have no public policies or grants.
grant select on public.sheet_topics to anon, authenticated;
create policy read_sheet_topics on public.sheet_topics
  for select to anon, authenticated using (true);

do $verify$
declare
  tbl regclass;
  actor text;
begin
  foreach tbl in array array[
    'public.backfill_unmatched'::regclass, 'public.schema_migrations'::regclass,
    'public.problems_legacy_backup'::regclass, 'public.problem_aliases_legacy_backup'::regclass,
    'public.sheet_topics'::regclass
  ] loop
    if not (select relrowsecurity from pg_class where oid = tbl) then
      raise exception 'Expected RLS on %', tbl;
    end if;
    foreach actor in array array['anon', 'authenticated'] loop
      if has_table_privilege(actor,tbl,'INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER')
        or has_any_column_privilege(actor,tbl,'INSERT,UPDATE,REFERENCES')
        or has_any_column_privilege(actor,tbl,'SELECT') <> (tbl = 'public.sheet_topics'::regclass)
      then
        raise exception 'Unexpected privilege for % on %', actor, tbl;
      end if;
    end loop;
  end loop;
end;
$verify$;
