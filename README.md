# Dsaconsole

[Dsaconsole](https://dsaconsole-tracker.vercel.app/) tracks coding interview practice across four DSA sheets and a system design library. Solving a shared problem updates every sheet that contains it. Today prioritizes overdue reviews before new exercises. Sign-in is optional and merges guest progress into the account.

## Repository layout

- [apps/web](apps/web) contains the SvelteKit and TypeScript app, server-side API client and Playwright suites.
- [apps/api](apps/api) contains the private Go HTTP service, scheduling rules, identity adapter and offline setup and catalog commands.
- [packages/contracts](packages/contracts) owns the OpenAPI contract and TypeScript generation.
- [database](database) holds append-only migrations and the four-sheet seed.
- [ops](ops) contains Docker Compose configurations, local launchers, deployment instructions and the historical import record.
- [scripts](scripts) contains release and catalog checks.

Run all Make targets from the **repository root**. The two Node packages have independent lockfiles. The Go module lives in `apps/api`.

## Local development

Use Node 24, npm, Go 1.26, Docker Compose v2, Make, Bash, curl and OpenSSL. With nvm, run `nvm use` first.

```sh
make setup
make dev
```

Open [the local tracker](http://127.0.0.1:5173). The web app talks to the Go service on port 8189. Local development uses a separate PostgreSQL volume on port 55439. Use `make stop` to stop that database without deleting the volume.

For a populated first install, place the [catalog inputs](docs/development.md#what-gets-imported) in `.local/catalog-source/` or pass `SOURCE=/path/to/snapshot` to `make setup`. A fresh clone without those private inputs starts with an empty catalog. An existing populated database only needs `make install` and `make dev`. Builds and production deployments never run the importer.

## Checks and deployment

- `make install` installs the dependencies for both apps and the contract tools without provisioning a database.
- `make check` runs the Go and configuration tests, Go vet and Svelte type checks.
- `make build` builds the API and the Node version of the web app.
- `make vercel-check` checks the release files, service definitions, dependency audits and packaged web function without deploying.

See [development and data setup](docs/development.md), [browser and integration tests](scripts/README.md) and the [Vercel release guide](ops/VERCEL.md). Vercel reads [vercel.json](vercel.json) from this root. Only the web service has a public route.

Keep `.env` and `.local/` private. Back up the local database credentials and the source snapshot separately from Git. Never run provisioning or historical import commands as part of a deployment.
