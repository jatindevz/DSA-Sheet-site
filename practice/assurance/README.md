# Verification

Run from the practice directory. All integration and browser commands are for a local database only. They create isolated test accounts in that database.

- `make check` runs scheduling tests, static Go checks, and strict Svelte and TypeScript diagnostics.
- `make vercel-check` also checks the release files, validates the Services configuration, audits both lockfiles, builds the Vercel function and exercises its private binding against a loopback fixture. It uses Node 24 and requires network access to the registry and the Vercel configuration schema.
- `make production-check` checks the existing restricted account and hosted Auth configuration without sending email or changing data. It does not verify SMTP delivery or the callback allowlist. See [the release guide](../ops/VERCEL.md).
- `make integration` uses the restricted PostgreSQL login. It verifies missing owner context, pooled account isolation, stale note handling, replay, simultaneous reviews, a late review after a track change, time-zone validation, sign-out, all four placement counts, linked notes and solves, separate variants, one review per exercise and topic-specific queue ordering.
- `make build` builds both application tiers. Run `make start` in one terminal and `make e2e` in a second, with a Playwright Chromium installation or `CHROME_PATH` pointing to a local Chromium executable.
- Browser tests exercise the supplied snapshot, including its expected totals. Update the snapshot assertions deliberately when replacing the source. They cover the mobile plan editor, search, company filters, note persistence, stale drafts, first solve, design reading and figure rendering, history and native form submissions without JavaScript.
- After editing the API spec or library queries, run `make generate` with sqlc 1.30.0 and inspect the generated diff. Keep schema migrations append-only.

Run `node assurance/catalog.mjs` against the local preview to verify the catalog totals and every rendered diagram. The sheet browser tests also cover following a sheet, topic pagination, a shared solve, a shared note, and the daily plan on mobile.

Before public access, test a real OIDC client, rollback and restore, screen readers, cross-device expiry and production traffic limits. Public release also requires a rights and quality review of the imported snapshot.
