-- Apply exactly once, as a single statement, outside normal app setup.
-- Supply the verified project issuer and reviewed dry-run digest as transaction
-- settings. An error anywhere (including verification) rolls the import back.
do $console_import$
declare
  issuer_url text := current_setting('revisit.console_issuer');
  approved text := current_setting('revisit.console_digest');
  batch_hash text;
begin
  perform set_config('TimeZone','UTC',true);
  perform set_config('search_path','pg_catalog,pg_temp',true);
  perform set_config('lock_timeout','3s',true);
  if issuer_url !~ '^https://[a-z0-9]{20}[.]supabase[.]co/auth/v1$'
     or approved !~ '^[0-9a-f]{64}$' then
    raise exception 'Missing approved source or auth issuer';
  end if;
  if not pg_try_advisory_xact_lock(hashtext('revisit.dsa_console_v1')) then
    raise exception 'Another import is in progress';
  end if;
  if to_regclass('revisit.console_import_sources') is not null then
    raise exception 'DSA Console migration already applied. Verify instead of replaying.';
  end if;

  create temp table mapped on commit drop as
-- Only the hosted DSA Console snapshot. Both sources are read-only.
-- Resolve original, case-sensitive sheet labels before considering legacy aliases.
with src as (
  select 'dsa' as src,d.id as source_id,d.user_id,d.problem_title as title,d.status,d.revision_stage as stage,d.next_revision_date as due_at,
    d.solved_at as first_at,d.solved_at as last_at,d.notes,d.updated_at as modified,l.problem_id as problem_id, null::text as slug,
    sha256(convert_to(to_jsonb(d)::text,'UTF8')) as fingerprint
  from public.dsa_progress d left join public.legacy_problem_titles l on l.problem_title=d.problem_title
  union all
  select 'user',u.id,u.user_id,p.title,u.status,u.revision_stage,u.next_revision_date,
    u.first_solved_at,u.last_solved_at,u.notes,u.updated_at,p.id,p.lc_slug,
    sha256(convert_to(to_jsonb(u)::text,'UTF8'))
  from public.user_progress u join public.problems p on p.id=u.problem_id
), names as (
 select s.*, regexp_replace(regexp_replace(title,'^(Arrays|Searching & Sorting)-',''), ' \[V[^]]*IMP\]$','') as label from src s
), labels as (
 select x.label,(array_agg(distinct e.source_key))[1] as k
 from revisit.placements x join revisit.exercises e on x.item=e.id and e.active
 group by x.label having count(distinct e.source_key)=1
), exact as (
 select title,(array_agg(distinct source_key))[1] as k
 from revisit.exercises where active group by title having count(*)=1
), base as (
 select n.*, case
   when n.label like 'lc-%' then 'leetcode:'||substr(n.label,4)
   when n.label='gfg-m-coloring-problem-' then 'source:01eb3e60b242140c68676496'
   when n.label='Find pivot element in a sorted array' then 'leetcode:find-minimum-in-rotated-sorted-array'
   else coalesce(l.k,e.k) end as k
 from names n left join labels l using(label) left join exact e on e.title=n.label
), candidates as (
 -- user_progress is a previously consolidated copy. Some aliases there are
 -- incorrect. Only accept matches for the same owner with the same status,
 -- stage, due instant, exact note and corroborating solve time.
 select u.source_id as uid,d.source_id as did,d.k,
 u.first_at is not distinct from d.first_at as first_match, u.last_at is not distinct from d.last_at as last_match,
 (u.due_at is not distinct from d.due_at and u.stage=d.stage and coalesce(u.notes,'')=coalesce(d.notes,'')) as schedule_match
 from base u join base d on u.user_id=d.user_id and d.src='dsa' and u.src='user'
 and d.status=u.status and d.k is not null
 and (d.k=u.k or d.problem_id=u.problem_id or d.k='leetcode:'||u.slug)
), links as (
 select uid, bool_or(first_match) and bool_or(last_match) as times_covered,
   -- Some first_solved_at values precede the only matching solved_at.
   -- Require an exact, unambiguous last-solve match (including note, date
   -- and stage) before accepting those earlier timestamps as metadata.
   bool_or(first_match) as has_first,
   count(distinct k) filter (where first_match and schedule_match) as n_first,
   count(distinct k) filter (where last_match and schedule_match) as n_last,
   -- If a legacy row combines two different solves, retain both originals.
   -- Prefer its first timestamp for the reference, then its last timestamp.
   coalesce(min(k) filter (where first_match and schedule_match),
            min(k) filter (where last_match and schedule_match)) as matched_key
 from candidates group by uid
), resolved as (
 select b.*, case when src='user' then l.matched_key else b.k end as target,
    case when src='user' then coalesce(
      (l.times_covered and (l.n_first=1 or (l.n_first=0 and l.n_last=1)))
      or (not l.has_first and l.n_first=0 and l.n_last=1 and b.status='solved'
          and b.first_at < b.last_at and b.last_at <= b.due_at),false)
      else true end as corroborated,
    (src='user' and not l.has_first and l.n_first=0 and l.n_last=1) as earlier_first,
    -- DSA Console stored local midnight as an instant. 14:00 UTC is
    -- midnight at +10. The other cohort used +05:30, Revisit's default.
    case when bool_or((b.due_at at time zone 'UTC')::time = time '14:00')
        over (partition by b.user_id) then 'Etc/GMT-10' else 'Asia/Kolkata' end as zone
 from base b left join links l on b.src='user' and b.source_id=l.uid
)
select r.src, r.source_id, r.user_id, r.title, r.status, r.stage, r.first_at, r.last_at,
       r.due_at, r.notes, r.modified, r.fingerprint, r.zone, r.corroborated, r.earlier_first, e.id as item,
       (r.due_at at time zone r.zone)::date as due_day,
       (r.first_at at time zone r.zone)::date as solve_day
from resolved r left join revisit.exercises e on e.source_key=r.target and e.kind='coding' and e.active;
  create temp table events on commit drop as
-- A duplicate from the second table is never an additional attempt.
-- Keep genuinely distinct solve instants. Where an alias was updated after
-- a review of the very same solve, preserve the most advanced schedule.
with ranked as (
  select distinct on (user_id,item,first_at) user_id,item,first_at,solve_day,zone,stage,due_day,source_id
  from mapped
  where src='dsa' and status='solved' and item is not null
  order by user_id,item,first_at,stage desc,modified desc nulls last,due_day,source_id
)
select ranked.*,
       row_number() over (partition by user_id,item order by first_at)::int as version,
       lead(first_at) over (partition by user_id,item order by first_at) is null as latest,
       greatest(stage-1,0) as streak
from ranked;

  select encode(sha256(convert_to(string_agg(src||':'||source_id::text||':'||encode(fingerprint,'hex')||':'||coalesce(item::text,'unmatched')||':'||zone,',' order by src,source_id),'UTF8')),'hex')
    into batch_hash from mapped;
  if batch_hash is distinct from approved
    or (select count(*) from mapped where src='dsa') <> 197
    or (select count(*) from mapped where src='user') <> 188
    or (select count(*) from mapped where earlier_first) <> 34
    or (select count(*) from public.dsa_progress) <> 197
    or (select count(*) from public.user_progress) <> 188
    or (select count(distinct user_id) from mapped) <> 11
    or (select count(distinct user_id) from events) <> 11
    or (select count(*) from events) <> 191
    or (select count(*) from events where latest) <> 186
    or (select count(*) from mapped where item is null) <> 1
    or exists(select from mapped where not corroborated
        or status not in ('solved','todo')
        or (item is null and (title is distinct from 'undefined' or src<>'dsa'
             or status<>'solved' or nullif(notes,'') is not null))
        or (status='solved' and (first_at is null or due_day is null or stage not between 0 and 4))
        or (status='todo' and (due_at is not null or first_at is not null))
        or length(notes)>8000)
    or exists(select from events where due_day < solve_day)
  then raise exception 'Snapshot changed, unresolved, or incompatible. Reconcile before applying.'; end if;

  -- Do not overwrite any member or touch guest state. A concurrent login
  -- violates the account uniqueness constraint and rolls this batch back.
  create temp table owners on commit drop as
  select gen_random_uuid() as owner_id, cohort.user_id, cohort.zone
    from (select distinct user_id,zone from mapped) cohort
    join auth.users au on au.id=cohort.user_id
    where au.deleted_at is null and not au.is_anonymous
      and au.email_confirmed_at is not null and nullif(au.email,'') is not null
      and (au.banned_until is null or au.banned_until <= now());
  if (select count(*) from owners) <> 11
    or exists(select from owners o join revisit.accounts a
       on a.supabase_user_id=o.user_id or (a.issuer=issuer_url and a.subject=o.user_id::text))
  then raise exception 'Unverified identity or target already in use'; end if;

  -- No new Auth identities, sessions, or copies of emails are created.
  insert into revisit.accounts(id,issuer,subject,supabase_user_id)
    select owner_id,issuer_url,user_id::text,user_id from owners;
  insert into revisit.plans(owner_id,zone)
    select owner_id,zone from owners;

  -- Admin-only provenance. Preserve every date (including superseded dates)
  -- and the unidentifiable solve, without publishing a fake exercise.
  create table revisit.console_import_sources (
    source_table text not null check(source_table in ('dsa_progress','user_progress')),
    source_id uuid not null,
    owner_id uuid not null references revisit.accounts(id) on delete cascade,
    item uuid references revisit.exercises(id),
    source_status text not null,
    first_solved_at timestamptz,
    last_solved_at timestamptz,
    revision_stage integer,
    original_due timestamptz,
    local_due date,
    source_fingerprint bytea not null,
    unresolved_title text,
    imported_at timestamptz not null default now(),
    primary key(source_table,source_id),
    check ((item is null) = (unresolved_title is not null))
  );
  create index console_import_sources_owner on revisit.console_import_sources(owner_id,item);
  alter table revisit.console_import_sources enable row level security;
  alter table revisit.console_import_sources force row level security;
  revoke all on table revisit.console_import_sources from public, anon, authenticated, service_role, study_app;
  insert into revisit.console_import_sources
    (source_table,source_id,owner_id,item,source_status,first_solved_at,last_solved_at,
     revision_stage,original_due,local_due,source_fingerprint,unresolved_title)
  select m.src||'_progress',m.source_id,o.owner_id,m.item,m.status,m.first_at,m.last_at,
         m.stage,m.due_at,m.due_day,m.fingerprint,case when m.item is null then m.title end
  from mapped m join owners o using(user_id);

  -- Only real solve instants create history. Todo is the default in Revisit.
  -- Rule 0 identifies imported solves, with one receipt per event. No
  -- synthetic review actions or changes to the daily practice target.
  insert into revisit.attempts
    (owner_id,item,request_id,version,outcome,at_time,day,zone,next_due,rule)
  select o.owner_id,e.item,e.source_id,e.version,'solved',e.first_at,
         e.solve_day,e.zone,e.due_day,0
    from events e join owners o using(user_id);
  insert into revisit.practice_state(owner_id,item,version,solved,streak,due,last_day)
  select o.owner_id,e.item,e.version,true,e.streak,e.due_day,e.solve_day
    from events e join owners o using(user_id) where e.latest;

  -- Byte-identical mirrors collapse. Any distinct versions of a note for
  -- the same target fail the primary key guard instead of overwriting text.
  insert into revisit.annotations(owner_id,item,body)
  select distinct o.owner_id,m.item,m.notes from mapped m join owners o using(user_id)
    where nullif(m.notes,'') is not null;

  -- Check row ownership, schedules, solve instants, note equality and audit
  -- coverage inside the same transaction, before anything is visible.
  if (select count(*) from revisit.console_import_sources) <> 385
    or (select count(*) from revisit.practice_state join owners using(owner_id)) <> 186
    or (select count(*) from revisit.attempts join owners using(owner_id)) <> 191
    or (select count(*) from revisit.annotations join owners using(owner_id)) <> 36
    or exists(select from owners o
        left join revisit.accounts a on a.id=o.owner_id
        left join revisit.plans p on p.owner_id=o.owner_id
        where a.issuer is distinct from issuer_url or a.subject is distinct from o.user_id::text
           or a.supabase_user_id is distinct from o.user_id or p.zone is distinct from o.zone)
    or exists(select from mapped m join owners o using(user_id)
        left join revisit.console_import_sources r on r.source_table=m.src||'_progress' and r.source_id=m.source_id
        left join revisit.practice_state s on s.owner_id=o.owner_id and s.item=m.item
        left join revisit.annotations n on n.owner_id=o.owner_id and n.item=m.item
        where r.owner_id is distinct from o.owner_id or r.item is distinct from m.item
           or r.source_fingerprint is distinct from m.fingerprint
           or r.first_solved_at is distinct from m.first_at or r.last_solved_at is distinct from m.last_at
           or r.source_status is distinct from m.status or r.revision_stage is distinct from m.stage
           or r.original_due is distinct from m.due_at or r.local_due is distinct from m.due_day
           or (m.status='solved' and m.item is not null and s.solved is not true)
           or (nullif(m.notes,'') is not null and n.body is distinct from m.notes))
    or exists(select from events e join owners o using(user_id)
        left join revisit.attempts a on a.owner_id=o.owner_id and a.request_id=e.source_id
        left join revisit.practice_state s on s.owner_id=o.owner_id and s.item=e.item
        where a.item is distinct from e.item or a.at_time is distinct from e.first_at
           or a.version is distinct from e.version or a.next_due is distinct from e.due_day
           or a.day is distinct from e.solve_day or a.outcome is distinct from 'solved'
           or (e.latest and (s.due is distinct from e.due_day or s.streak is distinct from e.streak
               or s.version is distinct from e.version or s.last_day is distinct from e.solve_day)))
  then raise exception 'Imported records failed verification'; end if;
  -- Re-read source rows at the end of the transaction. Never change
  -- DSA Console to "fix" an inconsistency or to mark a row as migrated.
  if exists (
    with current_rows as (
      select 'dsa' as src,id as source_id,sha256(convert_to(to_jsonb(d)::text,'UTF8')) as fp
      from public.dsa_progress d
      union all
      select 'user',id,sha256(convert_to(to_jsonb(u)::text,'UTF8')) from public.user_progress u
    )
    select from current_rows c full join mapped m using(src,source_id)
    where c.fp is distinct from m.fingerprint
  ) then raise exception 'The original data changed while importing'; end if;
end;
$console_import$;
