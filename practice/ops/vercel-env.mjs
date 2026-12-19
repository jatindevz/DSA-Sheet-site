// Prepare only the variables the two runtime services need. Never print a
// database URL or copy the old site's admin, payment or email credentials.
import { parseEnv } from "node:util";
import { readFileSync, writeFileSync } from "node:fs";
import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";
import { project, site } from "./supabase-config.mjs";

process.chdir(fileURLToPath(new URL("../", import.meta.url)));
const flags = process.argv.slice(2);
if (flags.length > 1 || (flags.length && flags[0] !== "--export"))
  throw Error("Use node ops/vercel-env.mjs [--export]");
const origin = site("https://dsaconsole-tracker.vercel.app");
const { url, key, ref } = project(parseEnv(readFileSync("../.env", "utf8")));
const saved = JSON.parse(readFileSync(".local/hosted-" + ref + ".json", "utf8"));
if (!URL.canParse(saved.database)) throw Error("Missing restricted runtime URI");
const db = new URL(saved.database);
if (
  !(db.username === "study_app." + ref && /^[a-z0-9-]+\.pooler\.supabase\.com$/.test(db.hostname)
    || db.username === "study_app" && db.hostname === "db." + ref + ".supabase.co")
  || !db.password || db.pathname !== "/postgres" || (db.port && db.port !== "5432")
  || db.searchParams.get("sslmode") !== "verify-full" || db.hash
) throw Error("Use the project's restricted TLS session connection");
const ca = db.searchParams.get("sslrootcert");
db.search = "sslmode=verify-full";
const values = {
  AUTH_MODE: "supabase",
  APP_ORIGIN: origin,
  SUPABASE_URL: url,
  SUPABASE_PUBLISHABLE_KEY: key,
  REVISIT_DATABASE_URL: db.href,
};
if (ca) {
  const pem = readFileSync(ca, "utf8");
  if (!/^-----BEGIN CERTIFICATE-----[A-Za-z0-9+/=\r\n]+-----END CERTIFICATE-----\s*$/.test(pem))
    throw Error("Expected the public Supabase root certificate");
  values.REVISIT_DB_CA_BASE64 = Buffer.from(pem).toString("base64");
}
const auth = await fetch(url + "/auth/v1/settings", {
  headers: { apikey: key }, redirect: "error", signal: AbortSignal.timeout(10000)
});
if (!auth.ok || !(await auth.json()).external?.email)
  throw Error("Verify the publishable key and Supabase email provider");
const check = spawnSync("./.local/gateway", ["-check"], {
  env: { ...values, VERCEL: "1" }, stdio: "inherit", timeout: 25000
});
if (check.status !== 0) throw Error("Build and verify the restricted gateway first");
console.log("Hosted Auth and the Vercel database configuration passed.");
console.log("Required callback", origin + "/auth/callback");
if (flags.includes("--export")) {
  const output = ".local/vercel-production.env";
  const payload = Object.entries(values).map(([name, value]) => name + "=" + value).join("\n") + "\n";
  // Exclusive creation protects existing exports and avoids following links.
  writeFileSync(output, payload, { flag: "wx", mode: 0o600 });
  console.log("Saved private production settings in practice/" + output);
}
