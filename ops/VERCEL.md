# Dsaconsole production release

This repository targets [jatindevz/DSA-Sheet-site](https://github.com/jatindevz/DSA-Sheet-site) and [the dsaconsole-tracker Vercel project](https://vercel.com/jatins-projects-1438306f/dsaconsole-tracker). The canonical origin is [dsaconsole-tracker.vercel.app](https://dsaconsole-tracker.vercel.app/). Production data already exists. A release must never run the catalog importer, setup migrations, or the one-time DSA import.

The old `love-babber-dsa-sheet-site.vercel.app` address has a reversible 307 redirect that keeps paths and query parameters. A redirect cannot transfer local storage, cookies or a pending sign-in verifier to another domain. Existing users should request fresh links on the canonical domain after launch. Preserve any unsynced browser data at the old origin. If access to that data is needed, plan a controlled recovery on the original hostname before retiring it.

## Credential handling

Dsaconsole uses the project's publishable key and a restricted database login. Keep privileged server keys, JWT signing secrets and database owner credentials out of deployment variables and source control. Keep incident records private. Revoke any leaked credentials at the provider and review access logs.

When migrating a legacy integration, inventory browser clients, server jobs and webhooks. Updating a Vercel variable only affects subsequent deployments. Test replacements before retiring old credentials, or plan a maintenance window. See the [Supabase transition guide](https://supabase.com/docs/guides/getting-started/migrating-to-new-api-keys).

## Production configuration

In the existing Vercel project, confirm the connected Git repository and production branch `main`. Use the repository root, the **Services** preset and Node 24. Remove any project-level Next.js install, output or build overrides. Enable Vercel system environment variables. Keep automatic production promotion under manual control until preview, authentication and data checks pass.

The root [vercel.json](../vercel.json) routes all public paths to `web` in `apps/web`. The private `gateway` builds from `apps/api`. Keep the dashboard Root Directory at the repository root. Only the SvelteKit server can call the Go service through the [private service binding](https://vercel.com/docs/services/bindings). Vercel supplies `REVISIT_GATEWAY_URL` and `PORT`. Do not set them manually or route public requests to the gateway. Both services are part of the same deployment.

From the repository root, use Node 24 and Go 1.26. Run `make production-check` on the trusted workstation with the existing restricted runtime file. This reads Auth settings and checks the hosted role and schema. To prepare a private import file when one does not exist, use `node ops/vercel-env.mjs --export`. It refuses to overwrite an existing export. Protect the file like a password. Never commit or paste it into chat.

Import only `.local/vercel-production.env` into **Production** using Vercel's environment variable import. It contains the following settings.

- `APP_ORIGIN` is `https://dsaconsole-tracker.vercel.app` without a trailing slash.
- `AUTH_MODE` is `supabase`. `SUPABASE_URL` and `SUPABASE_PUBLISHABLE_KEY` identify the existing project.
- `REVISIT_DATABASE_URL` must be a sensitive variable. It connects as `study_app` on port 5432. `REVISIT_DB_CA_BASE64` holds the public Supabase root CA for verified TLS. Runtime code caps each gateway instance at three database connections.

Never import the repository's root `.env`. Vercel Services share project variables. Restrict production access to trusted deployments. Give previews separate Supabase credentials and a stable preview origin with its own exact Auth callback. Keep production credentials out of pull request builds.

## Email authentication

- In [Auth URL configuration](https://supabase.com/dashboard/project/_/auth/url-configuration), confirm the Site URL is the production origin and allow exactly `https://dsaconsole-tracker.vercel.app/auth/callback`. Preserve other redirects still needed by the live application. Avoid production wildcards.
- Keep the email provider enabled. Use the Supabase confirmation and magic-link templates with `{{ .ConfirmationURL }}`. Enable [custom SMTP](https://supabase.com/docs/guides/auth/auth-smtp) or a verified Send Email hook for external addresses. Disable email link tracking. Apply sign-in and guest-write rate limits at the public edge.
- Test a real delivered link in the same browser that requested it. Use an authorized test address, no production learner impersonation. Test a second device, guest merge, sign-out and a note edit. Local Mailpit verifies application behavior only.

## Cutover and rollback

1. Run `make install`, then `make vercel-check`. This checks the repository, types, Go tests, dependency audits, deployment schema and generated Vercel function with a local test binding. It does not deploy. Run the [local suites](../scripts/README.md) with test databases.
2. Confirm a restorable database backup. Verify content rights, the signed-in preview and the option to pause legacy writes. Record the current production deployment and its runtime requirements. Do not restore a deployment that still requires a compromised credential.
3. Run [check-changes.sql](console-import/check-changes.sql) through the maintenance connection. Pause old writes and repeat before switching traffic. Any added, changed or removed rows require targeted reconciliation. Never replay the original import. See [the import record](console-import/README.md).
4. After release authorization, confirm the canonical domain, public browsing, all four sheets, Today, email sign-in and a second-device read. Recheck for late legacy writes. Monitor database connection usage, sign-in failures and gateway errors.
5. If the new deployment fails, stop writes, preserve both datasets and roll traffic back to a verified safe deployment or maintenance page. Resolve any new Dsaconsole activity before allowing the old app to accept writes. Application rollback does not roll back the database. Keep the security migration in place.
