-- Run on the restricted study_app connection in a READ ONLY transaction.
-- The only state change is app.owner, local to this transaction.
do $visibility$
declare
  learner record;
  total int := 0;
  states int := 0;
  events int := 0;
  notes int := 0;
  due_now int := 0;
  located int := 0;
  got int;
begin
  perform set_config('app.owner','',true);
  if current_user <> 'study_app' or current_setting('transaction_read_only')<>'on'
    or not row_security_active('revisit.practice_state'::regclass)
    or not row_security_active('revisit.attempts'::regclass)
    or not row_security_active('revisit.annotations'::regclass)
    or not row_security_active('revisit.plans'::regclass)
    or has_table_privilege(current_user,'revisit.console_import_sources','SELECT')
    or exists(select from revisit.practice_state)
    or exists(select from revisit.annotations)
    or exists(select from revisit.attempts)
    or exists(select from revisit.plans)
  then raise exception 'Public visibility check failed'; end if;

  for learner in select id from revisit.accounts where supabase_user_id is not null
  loop
    perform set_config('app.owner',learner.id::text,true);
    if exists(select from revisit.practice_state where owner_id<>learner.id)
      or exists(select from revisit.annotations where owner_id<>learner.id)
      or exists(select from revisit.attempts where owner_id<>learner.id)
      or exists(select from revisit.plans where owner_id<>learner.id)
      or (select count(*) from revisit.plans)<>1
    then raise exception 'Incorrect visibility for a migrated owner'; end if;
    select count(*) into got from revisit.practice_state p join revisit.exercises e on e.id=p.item where p.solved and e.active;
    if got=0 then raise exception 'Missing visible solves'; end if;
    states:=states+got;
    events:=events+(select count(*) from revisit.attempts where outcome='solved' and rule=0);
    notes:=notes+(select count(*) from revisit.annotations where body<>'');
    located:=located+(select count(*) from revisit.practice_state s where s.solved and exists (select from revisit.placements x where x.item=s.item));
    due_now:=due_now+(select count(*) from revisit.practice_state p join revisit.exercises e on e.id=p.item
          where e.active and p.due<=(now() at time zone (select zone from revisit.plans))::date);
    total:=total+1;
  end loop;
  if total<>11 or states<>186 or notes<>36 or events<>191 or located<>184 or due_now<>186
  then raise exception 'Visibility totals do not match the migration: % learners, % solves, % notes, % events, % on sheets, % due',total,states,notes,events,located,due_now; end if;
  perform set_config('app.owner','',true);
end;
$visibility$;
