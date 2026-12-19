# DSA Console import into Revisit

The one-time import is separate from application setup and deployment. It reconciles primary progress with corroborating secondary records by learner and exercise. It never alters the legacy tables. Keep migration reports, digests and account-level findings private.

## Interpretation

Resolve aliases separately for each learner. Prefer exact, case-sensitive sheet labels over conflicting historical slugs. Secondary matches do not create extra attempts. Keep the review date from the latest solve, breaking ties by the most advanced stage and latest update. Preserve original instants and revision stages in the private receipts. Convert local-midnight timestamps using the learner's plan zone. Do not rebase overdue dates to the import day.

Hold unidentified problems in the private receipts until evidence identifies the exercise. Exclude them from the review queue until resolved.

## Reconciliation before deployment

Run both checks before switching traffic. Even a new change to an already changed row can leave the change counts unchanged.

- `check-changes.sql` compares whole source rows with the original receipts. Investigate changes, including rows held for identification.
- In `verify.sql`, `passed` requires the original snapshot to match as well as the live data. `progress_matches` checks the account link, mappings, corroborating duplicates, live solves, schedule, notes and attempt history separately. A missing receipt, deleted input or uncorroborated secondary solve fails the live check. Any drift still needs review against the current mapping in `preview.sql`.

Keep the original receipts intact. Never overwrite a newer review or a nonempty note just to obtain an exact snapshot match.

## Verification files

- `preview.sql` computes a read-only candidate manifest in UTC. The migration checks its reviewed digest and rejects a second run.
- `supabase/migrations/20261219054231_import_dsa_console_progress.sql` is the guarded one-time SQL template. The hosted execution bound the verified issuer and preview digest as literals in place of the two settings. No credentials are stored here.
- `verify.sql` checks per-owner matches under the maintenance connection in UTC. Bind `revisit.console_issuer` to the configured Supabase project URL with `/auth/v1` appended, without a trailing slash. It emits anonymous counts only.
- `visibility.sql` is the restricted-role check. Use a read-only transaction with the application's existing study_app login and roll it back afterwards.

The checks compare against the snapshot at cutover. New practice, later legacy writes, guest merges and plan changes can legitimately change the results. The import does not keep the old app and Revisit synchronized. Recheck source changes before switching production traffic and reconcile any changes separately. Never replay the entire import against active learners.
