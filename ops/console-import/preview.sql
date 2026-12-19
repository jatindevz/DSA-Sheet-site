with mapped as (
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
from resolved r left join revisit.exercises e on e.source_key=r.target and e.kind='coding' and e.active
), events as (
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
from ranked
), notes as (select distinct user_id,item,notes from mapped where nullif(notes,'') is not null),
cohort as (select distinct user_id from mapped)
select (select encode(sha256(convert_to(string_agg(src||':'||source_id::text||':'||encode(fingerprint,'hex')||':'||coalesce(item::text,'unmatched')||':'||zone,',' order by src,source_id),'UTF8')),'hex') from mapped) as digest,
count(*) as records, count(distinct user_id) as users,count(*) filter(where src='dsa') as dsa,count(*) filter(where src='user' and corroborated) as linked,
count(*) filter(where not corroborated) as ambiguous, count(*) filter(where item is null) as unidentified,
count(*) filter(where status='todo') as todo,
count(*) filter(where item is null and (title is distinct from 'undefined' or nullif(notes,'') is not null)) as unexpected,
(select count(*) from events) as events,(select count(*) from events where latest) as states,
(select count(*) from notes) as note_bodies,(select count(distinct (user_id,item)) from notes) as annotated,
(select count(*) from events where latest and due_day is not null and due_day>=solve_day) as valid_dates,
(select count(*) from events e where latest and not exists(select from revisit.placements p where p.item=e.item)) as outside_sheets,
(select count(*) from mapped m where status='solved' and item is not null and not exists(select 1 from events e where m.user_id=e.user_id and m.item=e.item)) as missing_solves,
(select count(*) from revisit.accounts a where a.supabase_user_id in (select user_id from cohort)) as preexisting,
(select count(*) from auth.users a where a.id in (select user_id from cohort) and a.deleted_at is null and not a.is_anonymous and a.email_confirmed_at is not null and nullif(a.email,'') is not null and (a.banned_until is null or a.banned_until<=now())) as confirmed,
(select count(*) from (select distinct user_id from events) f) as owners_with_solves, (select count(*) from (select user_id,item from mapped where src='dsa' and item is not null group by user_id,item having count(distinct due_at)>1) f) as competing_due_dates, count(*) filter(where earlier_first) as earlier_first,(select count(*) from events where due_day<solve_day) as invalid_dates,
(select count(*) from (select distinct user_id from mapped where zone='Etc/GMT-10') q) as utc10_users,
(select count(*) from (select distinct user_id from mapped where zone='Asia/Kolkata') q) as kolkata_users
from mapped;
