CREATE TABLE exercises (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 source_key text UNIQUE NOT NULL,
 kind text NOT NULL CHECK (kind IN ('coding','design')),
 title text NOT NULL, difficulty text NOT NULL DEFAULT '',
 topics text[] NOT NULL DEFAULT '{}',
 url text NOT NULL DEFAULT '', chapter int NOT NULL DEFAULT 0,
 body text NOT NULL DEFAULT '', priority int NOT NULL DEFAULT 0,
 active boolean NOT NULL DEFAULT true
);
CREATE INDEX on exercises USING gin(topics);
CREATE TABLE observations (
 company text NOT NULL, item uuid NOT NULL REFERENCES exercises,
 period text NOT NULL, frequency numeric CHECK (frequency BETWEEN 0 AND 100),
 PRIMARY KEY(company,item,period)
);
CREATE INDEX on observations(item);
CREATE TABLE figures (digest text PRIMARY KEY, png bytea NOT NULL);
CREATE TABLE imports (created timestamptz NOT NULL DEFAULT now(), checksum text NOT NULL, records int NOT NULL, exercises int NOT NULL, chapters int NOT NULL);

CREATE TABLE accounts (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), issuer text NOT NULL, subject text NOT NULL,
 UNIQUE(issuer,subject)
);
CREATE TABLE sessions (
 digest bytea PRIMARY KEY, owner_id uuid NOT NULL REFERENCES accounts ON DELETE CASCADE,
 created timestamptz NOT NULL DEFAULT now(), seen timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX on sessions(owner_id);
CREATE TABLE plans (
 owner_id uuid PRIMARY KEY REFERENCES accounts ON DELETE CASCADE,
 zone text NOT NULL DEFAULT 'Asia/Kolkata', track text NOT NULL DEFAULT 'mixed' CHECK (track IN ('mixed','coding','design')),
 daily int NOT NULL DEFAULT 3 CHECK (daily BETWEEN 1 AND 10),
 topic text NOT NULL DEFAULT '', difficulty text NOT NULL DEFAULT '' CHECK (difficulty IN ('','Easy','Medium','Hard'))
);
CREATE TABLE practice_state (
 owner_id uuid NOT NULL REFERENCES accounts ON DELETE CASCADE, item uuid NOT NULL REFERENCES exercises,
 version int NOT NULL CHECK (version > 0), solved boolean NOT NULL,
 streak int NOT NULL CHECK(streak BETWEEN 0 AND 4), due date, last_day date NOT NULL,
 PRIMARY KEY (owner_id,item)
);
CREATE INDEX on practice_state(owner_id,due,item) WHERE due IS NOT NULL;
CREATE TABLE attempts (
 owner_id uuid NOT NULL REFERENCES accounts ON DELETE CASCADE, item uuid NOT NULL REFERENCES exercises,
 request_id uuid NOT NULL, version int NOT NULL, outcome text NOT NULL CHECK(outcome IN ('tried','solved','again','help','unaided','restart')),
 at_time timestamptz NOT NULL DEFAULT now(), day date NOT NULL, zone text NOT NULL,
 prior_due date, next_due date, rule int NOT NULL DEFAULT 1,
 PRIMARY KEY(owner_id,request_id), UNIQUE(owner_id,item,version)
);
CREATE INDEX on attempts(owner_id,at_time DESC);
CREATE INDEX on attempts(owner_id,day);
CREATE TABLE annotations (
 owner_id uuid NOT NULL REFERENCES accounts ON DELETE CASCADE, item uuid NOT NULL REFERENCES exercises,
 version int NOT NULL DEFAULT 1, body text NOT NULL CHECK(char_length(body)<=8000),
 PRIMARY KEY(owner_id,item)
);
GRANT SELECT ON exercises,observations,figures TO study_app;
GRANT SELECT,INSERT ON accounts, attempts TO study_app;
GRANT SELECT,INSERT,UPDATE,DELETE ON sessions TO study_app;
GRANT SELECT,INSERT,UPDATE ON plans,practice_state,annotations TO study_app;
DO $policies$
DECLARE t text;
BEGIN
 FOREACH t IN ARRAY ARRAY['plans','practice_state','attempts','annotations'] LOOP
 EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY',t);
 EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY',t);
 EXECUTE format('CREATE POLICY personal ON %I USING (owner_id = nullif(current_setting(''app.owner'',true),'''')::uuid)',t);
 END LOOP;
END $policies$;
