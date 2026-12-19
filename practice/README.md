# Revisit

A daily interview practice planner built with SvelteKit, strict TypeScript, Go and PostgreSQL. The working name is Revisit. This directory is self-contained. Run all commands from here.

For the live domain, follow the [Vercel release and key rotation guide](ops/VERCEL.md). Production uses two Vercel Services with a private binding. The local launchers below are for development and testing.

## Practice and review

Today shows the oldest reviews that fit the remaining daily goal, then any new practice that fits. **View remaining reviews** expands the rest in date order. For example, with 20 due and a goal of 3, the first 3 appear in the plan and 17 stay collapsed. Once the goal is met, all remaining reviews are optional. Future reviews only enter the list on their due date in the learner’s time zone. Its badge counts unique due exercises across every sheet and system design chapter. Start the oldest review from Today or Sheets. Next review continues through the backlog. After the last review, Start new practice opens the first remaining exercise in the daily plan. Due work stays available even after the daily goal is met. Earlier links to `/reviews` open Today.

The result panel suggests up to three unseen exercises. Coding suggestions favor shared topics, then the same sheet section, difficulty and catalog popularity. Design chapters favor nearby unread chapters. Scheduled exercises stay in the review queue. Opening a suggestion does not change the schedule.

The result panel shows the next saved date. The first solve schedules a review in three days. At review time, **Again** resets the recall streak and schedules tomorrow, **With help** keeps the current step and schedules three days out, and **Unaided** advances the step. Consecutive unaided recalls schedule gaps of 7, 14 and 30 days from the actual review date. After the fourth, reviews pause until restarted.

## Open the local preview

Open [Sheets](http://127.0.0.1:5173/sheets). Choose Revision 50, Striver’s SDE Sheet, Love Babbar 450 or DSA Patterns. Select a topic or switch to all topics before searching. Choose a title to practice or check the empty square to record a solve directly. A recorded result immediately affects the daily count and next date.

**Use for Today** switches the coding source to the selected sheet in its original order, clears topic and difficulty filters, and selects coding-only practice. The daily limit and time zone stay the same. **Edit plan** supports a specific section, difficulty, mixed or design-only practice, and returning to the general bank. The default is three items, mixed practice, and Asia/Kolkata. Open [Today](http://127.0.0.1:5173/today) for the session and any overdue work.

Your first saved change creates a local learner if this browser has no learner cookie. Use the same browser profile and host to resume.

The supplied workspace has a populated local Supabase PostgreSQL volume and a built application. To start it again after stopping the preview, use `make start`. To develop against that volume, use `make dev`. Both launchers serve the web UI on loopback port 5173 and the private API on loopback port 8189. Stop the foreground process with Ctrl+C. Run `make stop` to stop PostgreSQL while retaining its local volume.

## Fresh setup

Use Go 1.26, Node 24, npm, Docker with Compose v2, Bash, Make, curl and OpenSSL. The Makefile also recognizes workspace-local Go and sqlc binaries under the ignored `.local/` directory. sqlc 1.30 is only needed to regenerate query wrappers.

```sh
make setup SOURCE=../codejeet
make dev
```

The setup command creates ignored, owner-readable local credentials, starts a dedicated Supabase PostgreSQL 17 container on 127.0.0.1:55439, applies migrations, installs dependencies from the lockfiles and imports the selected source. Preserve `.local/supabase.env` alongside the local database volume. The generated passwords match that volume. No root environment file is needed.

`make setup` without a source installs an empty application. To import a complete snapshot later, run `make import SOURCE=/path/to/snapshot` while PostgreSQL is running. Subsequent builds and application starts never read the reference directory. For a local production build, run `make build` followed by `make start`.

## What gets imported

The standalone importer reads the checked-in sheet snapshot and, from the external source directory, only `data/companies/*.csv`, `public/system-design/*/README.md` and referenced PNGs. It never executes source code, fetches remote pages or imports users, provider credentials, problem statements, answers or old progress.

- The selected snapshot contains 714 input CSVs, 33,678 observations and 3,279 unique LeetCode problem links. A URL slug provides a stable external key even when a source ID is missing. Topics are merged. The first matching title and difficulty in sorted input order are retained. Company, time window and nullable frequency stay separate from the learner record.
- New coding items are ordered by how many all-time CSV entries reference them, then title and ID. This is a reproducible starting order. It does not estimate a candidate’s interview probability. The exact company filter is available only in local mode. The snapshot has no authoritative observation date.
- All 16 system design chapters and 134 referenced figures are stored in PostgreSQL. Chapters keep their original source slugs and sequence. The web server converts Markdown to sanitized HTML and restricts images to local digest paths. The video and podcast embeds are excluded.
- An import replaces the active snapshot in one transaction. Absent items become inactive. Reimporting a source key keeps its internal UUID. The importer records a checksum and counts. Always supply a complete snapshot. The importer does not detect editorial mistakes or verify redistribution rights.

## Sheet identity and coverage

The normalized [sheet snapshot](database/seeds/sheets.csv) contains 1,061 ordered placements linked to 814 exercise identities. It was extracted from the four sheet data literals as data. The reference application and its modules are never executed. Revision 50 has 50 rows, Striver has 359, Love Babbar 450 has 449 in the supplied snapshot, and DSA Patterns has 203. Names and topic order reflect the supplied lists, which can differ from online versions.

A placement keeps its own title and topic. The user-facing count is completed placements, including repeat placements within a sheet. History and the daily limit count unique exercises. Two Sum and 2Sum Problem use one LeetCode key. Rotated array search I and II have separate keys. The database keeps one progress record, due date and versioned private note per learner and exercise. A note never marks a problem solved. Duplicate requests return the original receipt.

The sheet snapshot adds 497 exercise identities to the 3,279 coding links already in the bank. Explore also includes 16 system design chapters. Some sheet entries are guides, some have no verified difficulty and 54 exercise destinations use a labelled search link. Other external links and cross-provider equivalents still need editorial review. To correct a mapping, edit the source key and destination in the checked-in snapshot together. Never reassign existing progress on a title match alone.

## Local Supabase and hosted deployment

[Supabase’s database image](https://github.com/supabase/supabase/blob/master/docker/docker-compose.yml) is pinned in `compose.supabase.yaml`. The local stack runs its PostgreSQL service. It does not start Supabase Auth, Studio or a public Data API. The Go service uses pgx and a restricted database login in the private `revisit` schema. Anonymous and authenticated API roles have no schema access. The browser uses the Revisit session cookie.

### Hosted Supabase

On this workstation, open [Revisit sheets](http://127.0.0.1:5174/sheets) for the Supabase-backed app. The local-only preview at port 5173 uses separate browser profiles and storage. This workstation has a restricted runtime configuration. Run `make hosted-check` to verify Auth, the database login, schema and catalog. Start a stopped application with `make hosted`. If the temporary user service is already running, stop it with `systemctl --user stop revisit-hosted` before starting another copy.

The initial migrations were applied through the Supabase management connection. A temporary import role loaded the catalog and was then removed. Neither ongoing operation nor a runtime check requires the database owner’s password. Keep the generated `.local/hosted-<project-ref>.json` private. Its connection string references the [Supabase database CA](https://supabase.com/docs/guides/platform/ssl-enforcement) at `.local/prod-ca-2021.crt` using an absolute path. Keep both files in place, or update the CA path when deploying to another host.

#### Provisioning another installation

Run the following commands from `practice/`. The launcher parses the parent directory’s `.env` as data. It does not source it as a shell script. Use a project you control and a complete catalog snapshot.

- `NEXT_PUBLIC_SUPABASE_URL` and `NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY` must come from the same active project. Use the `sb_publishable_` key. The service-role key, legacy anon key, CLI token and OAuth secrets are unnecessary.
- `REVISIT_SUPABASE_DB_URL` is the administrative PostgreSQL URI from [Connect](https://supabase.com/docs/guides/database/connecting-to-postgres), with the password filled in and URL-encoded. Use the direct connection or the session pooler on port 5432. The direct endpoint may require IPv6. Keep this URI out of client environment variables.
- The launcher enforces TLS with hostname verification. If the database certificate needs a private CA, set `REVISIT_SUPABASE_CA_FILE` to the project’s downloaded CA certificate path relative to the repository root, or an absolute path.
- `REVISIT_APP_ORIGIN` defaults to `http://127.0.0.1:5174`. Set it to the exact HTTPS origin without a trailing slash for deployment. Put SvelteKit behind an HTTPS proxy to port 5174. Keep the API on loopback port 8190. A phone needs a reachable HTTPS origin to use this installation.
- Enable email sign-in and allow sign-ups if appropriate. In Supabase Authentication → URL Configuration, allow the exact callback `http://127.0.0.1:5174/auth/callback` for local testing or `https://your-host/auth/callback` on deployment. Use the standard confirmation and magic link email templates containing `{{ .ConfirmationURL }}`. Configure [custom SMTP](https://supabase.com/docs/guides/auth/auth-smtp) before inviting external users. The application never sends email itself.

```sh
make hosted-check
make hosted-setup SOURCE=../codejeet
make hosted
```

`hosted-check` checks Auth settings and database connectivity without writes. When the admin URI is absent, it uses the saved restricted runtime connection and the same readiness checks as the gateway. `hosted-setup` applies checked migrations to the private `revisit` schema, creates the restricted `study_app` login, links learners to `auth.users(id)` and imports the catalog. Re-running it refreshes the catalog and preserves existing learner rows. The setup rejects a mismatched project, transaction pooler or conflicting role on first install. It never copies preview learners or legacy user records. Removing a user from Supabase Auth cascades to that learner’s Revisit account and history.

The launcher generates a random runtime password on first setup. Keep the ignored `.local/hosted-<project-ref>.json` file private and backed up in a secret manager. Use the same file for every app instance. The Go process only receives the restricted DB connection and public Auth configuration. SvelteKit receives no Supabase credentials. Remove the administrative URI from the long-running deployment after setup. Use `make hosted` for startup without reimporting data. Losing the file requires recovering or rotating the `study_app` password.

### Optional sign-in and cross-device behavior

The home page opens Sheets on the first visit and Today for a returning guest or account. Direct links stay on their requested page. All tracker pages, the catalog, history, reviews and plan editing are open without signing in. Public reads use a default plan and have no learner context. The first change creates an isolated guest learner in the Revisit database, without creating a Supabase Auth user. An HTTP-only cookie gives that browser access for 90 days. Clearing cookies or letting the session expire removes access. Guest sessions cannot read account details. Signing in automatically merges the current browser’s guest work into the verified account. On a shared device, check that the guest work belongs to you before signing in. Signing out starts with an empty guest view.

The merge, guest cleanup and new account session commit in one transaction. Once the account has the merged data, the gateway deletes the source guest account. Foreign keys remove its plan, attempts, progress and notes. A row-level policy limits deletion to the claimed guest with no remaining sessions and a different destination owner. The gateway checks that exactly one guest was removed. A failed copy or cleanup rolls back the entire sign-in, including the guest session claim. Only a successful sign-in clears the guest cookie. A copied or expired guest token cannot replay an import.

- A shared exercise counts as one solve across sheets. History retains both sets of attempts with their original local days, timestamps and scheduled dates.
- For two active schedules, the earlier date and stronger recall streak win. Completing four unaided recalls keeps the exercise in maintenance until an explicit restart.
- A missing or empty account note takes the guest text. When both notes differ, the account note stays editable and each distinct guest note is shown in full underneath it, including when the editor already contains 8,000 characters.
- A new account inherits the guest plan. Existing account settings stay in place.

Request a one-time email link on each device. Open the newest link in the browser that requested it. A short-lived, HTTP-only PKCE verifier binds the exchange to that browser. The Go service uses the confirmed Supabase UUID for account identity. Email is only a session label. The app discards provider tokens after the exchange, keeps a hashed session handle in Postgres, and issues a separate HTTP-only cookie for each browser. Session lifetime is seven idle days or 30 days in total. Signing out revokes only this Revisit session. Supabase provider sign-out by itself does not revoke existing Revisit sessions.

All four sheets, attempts, private notes, plan settings and review dates use the same database account and row-level policies. Changes are visible on the next page load or refresh. An already open page does not receive live pushes. The existing version checks protect notes and results from stale writes. Device-local preview sessions stay separate.

Use `make auth-test` with Docker and Playwright Chromium installed for an isolated test. It starts a separate PostgreSQL volume, Supabase Auth and a Mailpit capture inbox on loopback ports 55441–55443. It uses synthetic addresses and sends no external email. Test web and API processes use ports 5175 and 8191 so the preview can stay open. Stop the test services afterward with `docker compose -p revisit-auth-test -f compose.auth-test.yaml --env-file .local/auth-test.env stop`. Never expose the test inbox or connect it to a real project.

The original local PostgreSQL volume on port 55438 is retained for rollback. `ops/transfer-preview.sh` is the one-time bridge for a pre-sheets Revisit preview. It is not part of regular startup. Transfer the catalog IDs into an empty migrated target before the first import. Stop the old API before copying learners. No CodeJeet account data is imported.

## How practice works

The queue is a query over indexed per-exercise dates, ordered from oldest to newest. There is no nightly enqueue operation. A missed review remains due even if the app is closed for several weeks.

1. The server counts distinct exercises with an acknowledged result on the learner’s local day. It fills the remaining slots with the oldest due reviews and retries first. Changing tracks or filters cannot hide a review.
2. Mixed practice rotates two coding problems and one chapter, continuing across days even for a one-item goal. Coding filters apply only to new problems. System design follows chapter order. The other track fills gaps when a track runs out.
3. **Tried** returns tomorrow. **Solved** or **Studied** schedules a first recall three calendar days later. Each note has its own version and never affects scheduling.
4. A returning learner tries from memory before revealing their note or chapter. **Again** resets progress and schedules tomorrow. **With help** keeps the current stage and schedules three days later. **Unaided** advances to 7, 14 and 30 days. The fourth unaided success pauses reviews until the learner restarts them.
5. A transaction serializes changes to a learner’s plan. The attempt log doubles as the receipt store. A repeated request ID and identical outcome return the original next date. A changed payload or stale version fails. All date arithmetic uses the plan’s IANA time zone. Existing history keeps its original local date.

## Boundaries and operations

- `experience/` holds the SvelteKit routes, server-side API adapter, design primitives and local fonts. Browser forms submit to the same origin. Session cookies are HttpOnly. Private pages use `no-store`.
- `contracts/v1.yaml` describes the practice API. `make generate` regenerates TypeScript types and sqlc accessors. The private login endpoints are internal to the two application processes.
- `service/` contains the Go HTTP gateway, identity adapter, practice rules and two offline commands. `database/changes/` holds immutable numbered migrations. Only setup and import use the database owner. The restricted API role uses forced row-level security for plans, attempts, projections and notes. Request logs include route templates, status, timings and request IDs.
- `make check`, `make integration`, `make e2e` and `node assurance/catalog.mjs` cover the [verification steps](assurance/README.md). The last two require a running local application. Test accounts live only in the local database.

## Deployment limits

Local mode binds one browser cookie to an isolated test learner. Seven days of inactivity, 30 days of session age or removal of the cookie can make that account inaccessible. Avoid storing important notes in the preview.

The Go adapter also supports `AUTH_MODE=oidc`. Configure a matching HTTPS `APP_ORIGIN` on both processes, the adapter-node `ORIGIN`, a restricted `DATABASE_URL` for Go and `OIDC_ISSUER`, `OIDC_CLIENT_ID` and `OIDC_CLIENT_SECRET` on Go only. Register the exact `/auth/callback` URL. The adapter uses code exchange with PKCE, state, nonce and verified ID tokens. The OIDC configuration is independent of the Supabase launcher.

Keep public access disabled until catalog permissions and attribution have been reviewed, an external identity provider has been tested, and operational controls are in place. Account export and deletion, history corrections, email reminders, billing, background workers, rate limits, production monitoring and backup rehearsal remain future work.
