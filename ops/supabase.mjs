// Only the explicitly selected settings below cross a process boundary.
import { parseEnv } from "node:util";
import { randomBytes } from "node:crypto";
import { existsSync, readFileSync, writeFileSync, mkdirSync } from "node:fs";
import { spawn, spawnSync } from "node:child_process";
import { setTimeout as delay } from "node:timers/promises";
import { resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { databaseURLs, project, site } from "./supabase-config.mjs";

process.chdir(fileURLToPath(new URL("../", import.meta.url)));
const [mode, action] = process.argv.slice(2);
const test = mode === "test";
function stop(reason) {
  console.error(reason);
  process.exit(1);
}
if (
  !["test", "hosted"].includes(mode) ||
  !["setup", "start", "check"].includes(action)
)
  stop("Use test or hosted with check, setup or start.");
const file = test ? ".local/auth-test.env" : ".env";
if (!existsSync(file)) stop("Missing " + file);
const input = parseEnv(readFileSync(file, "utf8"));
let config, origin;
try {
  config = test
    ? { url: "http://127.0.0.1:55442", key: "local-test", ref: "local" }
    : project(input);
  origin = test ? "http://127.0.0.1:5175" : site(input.REVISIT_APP_ORIGIN);
} catch (err) {
  stop(err.message);
}
const { url, key, ref } = config;
const settings = test ? url + "/settings" : url + "/auth/v1/settings";
let failed = false;
try {
  const res = await fetch(settings, {
    headers: { apikey: key },
    signal: AbortSignal.timeout(10000),
    redirect: "error",
  });
  if (!res.ok) throw new Error("http");
  const data = await res.json();
  if (!data.external?.email) {
    console.error("Enable the Supabase email provider.");
    failed = true;
  }
  if (data.disable_signup)
    console.warn("Sign-up is disabled. Only existing accounts can sign in.");
  console.log(
    "Connected to " + (test ? "isolated test" : "hosted") + " Supabase Auth.",
  );
} catch (err) {
  console.error(
    err.cause?.code === "ENOTFOUND"
      ? "The configured Supabase hostname does not resolve. Check the project status and URL."
      : "Cannot reach Supabase Auth with these settings. Check connectivity and the publishable key.",
  );
  failed = true;
}
const runtimePath = ".local/hosted-" + ref + ".json";
const runtimeCheck =
  !test &&
  action === "check" &&
  existsSync(runtimePath) &&
  !input.REVISIT_SUPABASE_DB_URL;
if (
  !test &&
  !input.REVISIT_SUPABASE_DB_URL &&
  action !== "start" &&
  !runtimeCheck
) {
  console.error(
    "Missing REVISIT_SUPABASE_DB_URL in the root .env (direct or session pooler URI).",
  );
  failed = true;
}
if (failed) process.exit(1);
console.log("Required Auth redirect URL " + origin + "/auth/callback");
mkdirSync(".local", { recursive: true, mode: 0o700 });
const common = {
  PATH: process.env.PATH,
  HOME: process.env.HOME,
  AUTH_MODE: "supabase",
  APP_ORIGIN: origin,
};
const build = {
  ...common,
  GOCACHE: process.env.GOCACHE,
  GOFLAGS: "-buildvcs=false",
  REVISIT_SCHEMA: "revisit",
};
function run(args, env) {
  const r = spawnSync("go", ["run", ...args], {
    env,
    cwd: "apps/api",
    stdio: "inherit",
  });
  if (r.status !== 0)
    stop("Database step failed. No application server was started.");
}
let runtime;
if (test)
  runtime = {
    password: input.RUNTIME_PASSWORD,
    database:
      "postgres://study_app:" +
      input.RUNTIME_PASSWORD +
      "@127.0.0.1:55441/postgres?sslmode=disable",
  };
else if (existsSync(runtimePath))
  runtime = JSON.parse(readFileSync(runtimePath, "utf8"));
if (runtimeCheck) {
  run(["./cmd/api", "-check"], {
    ...build,
    DATABASE_URL: runtime.database,
    SUPABASE_URL: url,
    SUPABASE_PUBLISHABLE_KEY: key,
  });
  process.exit(0);
}
if (action !== "start") {
  const password = runtime?.password ?? randomBytes(32).toString("hex");
  let urls;
  try {
    urls = test
      ? {
          admin:
            "postgres://supabase_admin:" +
            input.POSTGRES_PASSWORD +
            "@127.0.0.1:55441/postgres?sslmode=disable",
          database: runtime.database,
        }
      : databaseURLs(
          input.REVISIT_SUPABASE_DB_URL,
          ref,
          password,
          input.REVISIT_SUPABASE_CA_FILE,
        );
  } catch (err) {
    stop(err.message);
  }
  const admin = { ...build, ADMIN_DATABASE_URL: urls.admin };
  if (action === "check") {
    run(["./cmd/setup", "-check"], admin);
    process.exit(0);
  }
  const source = resolve(process.env.SOURCE || ".local/catalog-source");
  if (
    !existsSync(source + "/data/companies") ||
    !existsSync(source + "/public/system-design")
  )
    stop("Set SOURCE to the catalog root.");
  if (!test && !runtime) {
    runtime = { password, database: urls.database };
    writeFileSync(runtimePath, JSON.stringify(runtime), {
      flag: "wx",
      mode: 0o600,
    });
  }
  run(["./cmd/setup"], { ...admin, RUNTIME_PASSWORD: password });
  if (!test && runtime.database !== urls.database)
    writeFileSync(
      runtimePath,
      JSON.stringify({ password, database: urls.database }),
      { mode: 0o600 },
    );
  run(["./cmd/catalog", "-source", source], admin);
  console.log("Dsaconsole is ready. No browser-local learner data was copied.");
  process.exit(0);
}
if (!runtime) stop("Run make hosted-setup first.");
const children = [];
function finish(code) {
  for (const c of children) c.kill();
  process.exit(code);
}
for (const signal of ["SIGINT", "SIGTERM"]) process.on(signal, () => finish(0));
function start(cmd, args, cwd, env) {
  const c = spawn(cmd, args, { cwd, env, stdio: "inherit" });
  children.push(c);
  c.on("error", () => finish(1));
  c.on("exit", (code) => finish(code ?? 1));
}
start("./.local/gateway", [], ".", {
  ...common,
  DATABASE_URL: runtime.database,
  SUPABASE_URL: url,
  SUPABASE_PUBLISHABLE_KEY: key,
});
let ready = false;
for (let n = 0; n < 60; n++) {
  await delay(250);
  try {
    const r = await fetch(
      test
        ? "http://127.0.0.1:8191/v1/facets"
        : "http://127.0.0.1:8190/v1/facets",
      {
        signal: AbortSignal.timeout(3500),
      },
    );
    if (r.ok) {
      ready = true;
      break;
    }
  } catch {
    /* starting */
  }
}
if (!ready) finish(1);
start(process.execPath, ["build"], "apps/web", {
  ...common,
  HOST: "127.0.0.1",
  PORT: test ? "5175" : "5174",
  ORIGIN: origin,
});
