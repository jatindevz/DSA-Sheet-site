-- Read-only. Run immediately before changing traffic, then again after draining
-- the old app. Any nonzero change count requires per-owner reconciliation.
begin isolation level repeatable read read only;
set local timezone to 'UTC';
with current_rows as (
  select 'dsa_progress' as source_table, id as source_id,
    sha256(convert_to(to_jsonb(d)::text,'UTF8')) as fingerprint
  from public.dsa_progress d
  union all
  select 'user_progress', id, sha256(convert_to(to_jsonb(u)::text,'UTF8'))
  from public.user_progress u
), compared as (
  select coalesce(c.source_table, i.source_table) as source,
    count(c.source_id) as current_count, count(i.source_id) as imported_count,
    count(*) filter (where i.source_id is null) as added,
    count(*) filter (where c.fingerprint <> i.source_fingerprint) as changed,
    count(*) filter (where c.source_id is null) as removed
  from current_rows c full join revisit.console_import_sources i
    using (source_table, source_id)
  group by 1
)
select * from compared
union all
select 'user_design_progress', count(*), 0, count(*), 0, 0
from public.user_design_progress
order by 1;
rollback;
