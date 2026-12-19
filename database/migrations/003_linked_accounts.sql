-- A login email is a display label for one session. It is never an account key.
ALTER TABLE accounts ADD COLUMN supabase_user_id uuid UNIQUE;
ALTER TABLE accounts ADD CONSTRAINT verified_subject
  CHECK (supabase_user_id IS NULL OR subject = supabase_user_id::text);
ALTER TABLE sessions ADD COLUMN login_email text;

