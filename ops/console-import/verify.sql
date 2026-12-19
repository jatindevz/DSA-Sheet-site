-- Read-only reconciliation at import and before traffic switches.
-- Run under the maintenance role in UTC. Report counts only, never identities or notes.
with raw as (
  select 'dsa_progress' as source_table,id as source_id,user_id,problem_title as title,
         status,notes,revision_stage as stage,solved_at as first_at,solved_at as last_at,
         next_revision_date as due_at,updated_at,sha256(convert_to(to_jsonb(d)::text,'UTF8')) as fp
  from public.dsa_progress d
  union all
  select 'user_progress',id,user_id,null,status,notes,revision_stage,first_solved_at,last_solved_at,
         next_revision_date,updated_at,sha256(convert_to(to_jsonb(u)::text,'UTF8'))
  from public.user_progress u
), cohort as (
  select user_id, case when bool_or((due_at at time zone 'UTC')::time = time '14:00')
                      then 'Etc/GMT-10' else 'Asia/Kolkata' end as zone
  from raw group by user_id
  union all
  -- Keep learners visible even if the old app deleted all of their source rows.
  select distinct a.supabase_user_id, null::text
  from revisit.console_import_sources i join revisit.accounts a on a.id=i.owner_id
  where not exists (select from raw r where r.user_id=a.supabase_user_id)
), members as (
  select c.*, a.id as owner_id, a.subject=u.id::text and a.issuer=current_setting('revisit.console_issuer')
         and p.zone=c.zone and u.deleted_at is null and u.email_confirmed_at is not null as linked
  from cohort c left join auth.users u on u.id=c.user_id
  left join revisit.accounts a on a.supabase_user_id=c.user_id
  left join revisit.plans p on p.owner_id=a.id
), records as (
  select m.owner_id,r.*,i.item, e.source_key, (r.due_at at time zone m.zone)::date as due_day,
         (r.first_at at time zone m.zone)::date as solve_day,
         i.last_solved_at as imported_last,
         r.fp is distinct from i.source_fingerprint
          or i.source_status is distinct from r.status or i.revision_stage is distinct from r.stage
          or i.first_solved_at is distinct from r.first_at or i.last_solved_at is distinct from r.last_at
          or i.original_due is distinct from r.due_at
          or i.local_due is distinct from (r.due_at at time zone m.zone)::date as snapshot_changed,
         i.source_id is null or i.owner_id is distinct from m.owner_id
          or (i.item is not null and e.active is not true)
          or (i.item is null and (r.title is distinct from 'undefined' or i.unresolved_title is distinct from 'undefined'
            or r.status<>'solved' or r.due_at is null or r.first_at is null or nullif(r.notes,'') is not null)) as invalid,
         regexp_replace(regexp_replace(r.title,'^(Arrays|Searching & Sorting)-',''), ' \[V[^]]*IMP\]$','') as label
  from raw r join members m on m.user_id=r.user_id
  left join revisit.console_import_sources i using(source_table,source_id)
  left join revisit.exercises e on e.id=i.item
), original as (
  select * from records where source_table='dsa_progress' and item is not null
), matching as (
  select r.user_id, r.source_id from records r
  where r.item is not null and case when r.source_table='user_progress' then
    not exists (select from original d where d.user_id=r.user_id and d.item=r.item
      and d.status=r.status and d.stage=r.stage and d.due_at is not distinct from r.due_at
      and nullif(d.notes,'') is not distinct from nullif(r.notes,'')
      -- A changed last solve must itself be corroborated. An older matching
      -- first solve alone cannot establish that a new attempt was imported.
      and (d.first_at is not distinct from r.last_at or
           (r.last_at is not distinct from r.imported_last and d.first_at is not distinct from r.first_at)))
  else not (
    (r.label like 'lc-%' and r.source_key='leetcode:'||substr(r.label,4))
    or (r.label='gfg-m-coloring-problem-' and exists (select from revisit.placements where item=r.item and label='M Coloring Problem'))
    or (r.label='Find pivot element in a sorted array' and r.source_key='leetcode:find-minimum-in-rotated-sorted-array')
    or exists (select from revisit.placements where item=r.item and label=r.label)
    or exists (select from revisit.exercises where id=r.item and title=r.label)
  ) end
), chosen as (
  select distinct on (owner_id,item) owner_id,item, due_day,solve_day, greatest(stage-1,0) as streak
  from original where status='solved'
  order by owner_id,item,first_at desc,stage desc,updated_at desc nulls last,due_day,source_id
), times as (
  select distinct owner_id,item,first_at from original where status='solved'
), expected_notes as (
  select distinct owner_id,item,notes from records where nullif(notes,'') is not null
), checks as (
 select m.user_id, m.linked is true as linked,
  (select count(*) from records r where r.user_id=m.user_id) as inputs,
  (select count(*) from records r where r.user_id=m.user_id and (r.invalid or r.snapshot_changed)) as invalid_sources,
  (select count(*) from records r where r.user_id=m.user_id and r.invalid) as invalid_mappings,
  (select count(*) from revisit.console_import_sources i where i.owner_id=m.owner_id
    and not exists (select from raw r where r.user_id=m.user_id
      and r.source_table=i.source_table and r.source_id=i.source_id)) as missing_sources,
  (select count(*) from matching r where r.user_id=m.user_id) as invalid_links,
  (select count(*) from records r where r.user_id=m.user_id and r.item is null) as held,
  (select count(*) from chosen x where x.owner_id=m.owner_id) as solves,
  (select count(*) from revisit.practice_state s where s.owner_id=m.owner_id) as live_states,
  (select count(*) from chosen x join revisit.practice_state s using(owner_id,item)
     where x.owner_id=m.owner_id and s.solved) as matched_solves,
  (select count(*) from chosen x join revisit.practice_state s using(owner_id,item)
     where x.owner_id=m.owner_id and s.due=x.due_day and s.streak=x.streak and s.last_day=x.solve_day) as matched_dates,
  (select count(*) from expected_notes n where n.owner_id=m.owner_id) as notes,
  (select count(*) from revisit.annotations n where n.owner_id=m.owner_id) as live_notes,
  (select count(*) from expected_notes n join revisit.annotations a using(owner_id,item)
     where n.owner_id=m.owner_id and convert_to(n.notes,'UTF8')=convert_to(a.body,'UTF8')) as identical_notes,
  (select count(*) from times t where t.owner_id=m.owner_id) as events,
  (select count(*) from revisit.attempts a where a.owner_id=m.owner_id) as live_events,
  (select count(*) from times t where t.owner_id=m.owner_id and exists
     (select from revisit.attempts a where a.owner_id=t.owner_id and a.item=t.item and a.outcome='solved'
       and a.at_time=t.first_at and a.day=(t.first_at at time zone m.zone)::date and a.rule=0)) as matched_events
 from members m
), results as (
 select checks.*,
   linked and invalid_mappings=0 and missing_sources=0 and invalid_links=0
   and solves=live_states and solves=matched_solves and solves=matched_dates
   and notes=live_notes and notes=identical_notes
   and events=live_events and events=matched_events as progress_matches
 from checks
)
select row_number() over(order by user_id) as learner, inputs,solves,matched_solves,notes,identical_notes,
       matched_dates,events,held,invalid_sources,invalid_links,
       missing_sources,invalid_mappings,progress_matches,
       progress_matches and invalid_sources=0 as passed
from results order by learner;
