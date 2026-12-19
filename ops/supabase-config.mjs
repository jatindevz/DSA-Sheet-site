import { resolve } from "node:path";
import { existsSync } from "node:fs";
import { fileURLToPath } from "node:url";

const repository = fileURLToPath(new URL("../", import.meta.url));

export function project(env) {
  const url = (env.NEXT_PUBLIC_SUPABASE_URL ?? "").replace(/\/$/, "");
  const key = env.NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY ?? "";
  const ref = /^https:\/\/([a-z0-9]{20})\.supabase\.co$/.exec(url)?.[1];
  if (!ref || !/^sb_publishable_[\w-]+$/.test(key))
    throw Error(
      "Check NEXT_PUBLIC_SUPABASE_URL and NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY in the root .env.",
    );
  return { url, key, ref };
}
export function site(origin = "http://127.0.0.1:5174") {
  if (origin === "http://127.0.0.1:5174") return origin;
  if (
    URL.canParse(origin) &&
    new URL(origin).origin === origin &&
    origin.startsWith("https://")
  )
    return origin;
  throw Error(
    "REVISIT_APP_ORIGIN must be an HTTPS origin with no trailing slash.",
  );
}
export function databaseURLs(value, ref, password, ca) {
  const invalid =
    "Use the same project's direct or session pooler PostgreSQL URI on port 5432 with a URL-encoded password.";
  if (!URL.canParse(value)) throw Error(invalid);
  const u = new URL(value);
  const direct =
    u.hostname === "db." + ref + ".supabase.co" && u.username === "postgres";
  const pooler =
    /^[a-z0-9-]+\.pooler\.supabase\.com$/.test(u.hostname) &&
    u.username === "postgres." + ref;
  if (
    !["postgres:", "postgresql:"].includes(u.protocol) ||
    !u.password ||
    u.password.includes("YOUR-PASSWORD") ||
    !(pooler || direct) ||
    (u.port && u.port !== "5432") ||
    u.pathname !== "/postgres" ||
    u.hash
  )
    throw Error(invalid);
  // Drop untrusted connection overrides, including host, sslmode and options.
  u.search = "?sslmode=verify-full&connect_timeout=10";
  if (ca) {
    const file = resolve(repository, ca);
    if (!existsSync(file)) throw Error("Cannot find REVISIT_SUPABASE_CA_FILE.");
    u.searchParams.set("sslrootcert", file);
  }
  const admin = u.href;
  u.username = pooler ? "study_app." + ref : "study_app";
  u.password = password;
  u.searchParams.set("pool_max_conns", "6");
  return { admin, database: u.href };
}
