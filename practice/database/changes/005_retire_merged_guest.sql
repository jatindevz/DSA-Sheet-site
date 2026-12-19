-- The gateway needs identity lookup/registration before a learner is scoped.
-- Keep those privileges separate from the guest-only delete policy below.
ALTER TABLE accounts ENABLE ROW LEVEL SECURITY;
ALTER TABLE accounts FORCE ROW LEVEL SECURITY;
CREATE POLICY identity_lookup ON accounts FOR SELECT TO study_app USING (true);
CREATE POLICY identity_registration ON accounts FOR INSERT TO study_app
 WITH CHECK (issuer <> '' AND subject <> '' AND (issuer <> 'guest' OR supabase_user_id IS NULL));

-- The login transaction consumes the guest session before merging. Only that
-- guest may be retired, with a distinct destination and no remaining sessions.
-- Existing owner_id foreign keys cascade to all of the guest's practice rows.
CREATE POLICY retire_merged_guest ON accounts FOR DELETE TO study_app
 USING (issuer = 'guest' AND supabase_user_id IS NULL
        AND id = nullif(current_setting('app.merging_guest', true), '')::uuid
        AND id <> nullif(current_setting('app.owner', true), '')::uuid
        AND NOT EXISTS (SELECT 1 FROM sessions s WHERE s.owner_id = accounts.id));
GRANT DELETE ON accounts TO study_app;
