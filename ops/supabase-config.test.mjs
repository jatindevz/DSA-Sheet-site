import { test } from "node:test";
import assert from "node:assert/strict";
import { fileURLToPath } from "node:url";
import { databaseURLs, project, site } from "./supabase-config.mjs";
const ref = "abcdefghijklmnopqrst";
const base =
  "postgresql://postgres:fake%40pass@db." + ref + ".supabase.co:5432/postgres";
test("certificate paths resolve from the repository root", () => {
  const { database } = databaseURLs(
    base, ref, "runtime", "ops/supabase-config.test.mjs",
  );
  assert.equal(
    new URL(database).searchParams.get("sslrootcert"),
    fileURLToPath(import.meta.url),
  );
});
test("only the public project URL and publishable key are selected", () => {
  const input = {
    NEXT_PUBLIC_SUPABASE_URL: "https://" + ref + ".supabase.co",
    NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY: "sb_publishable_fake",
    SUPABASE_SERVICE_ROLE_KEY: "never",
  };
  assert.deepEqual(project(input), {
    ref,
    url: input.NEXT_PUBLIC_SUPABASE_URL,
    key: "sb_publishable_fake",
  });
  assert.throws(() =>
    project({
      ...input,
      NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY: "sb_secret_fake",
    }),
  );
  assert.throws(() =>
    project({
      ...input,
      NEXT_PUBLIC_SUPABASE_URL: input.NEXT_PUBLIC_SUPABASE_URL + ".invalid",
    }),
  );
  assert.throws(() => site("http://app.example.com"));
  assert.throws(() => site("https://app.example.com/path"));
});
test("pooler and direct URIs bind to the configured project with verified TLS", () => {
  const pool =
    "postgres://postgres." +
    ref +
    ":fake@aws-0-ap-south-1.pooler.supabase.com:5432/postgres";
  for (const input of [base, pool]) {
    const { admin, database } = databaseURLs(
      input + "?sslmode=disable&host=other",
      ref,
      "runtime",
    );
    const runtime = new URL(database);
    assert.equal(runtime.password, "runtime");
    assert.equal(
      runtime.username,
      input === base ? "study_app" : "study_app." + ref,
    );
    assert.equal(new URL(admin).searchParams.get("sslmode"), "verify-full");
    assert.equal(runtime.searchParams.has("host"), false);
    assert.equal(runtime.searchParams.get("sslmode"), "verify-full");
    assert.throws(() =>
      databaseURLs(input.replace(ref, "other"), ref, "runtime"),
    );
    assert.throws(() =>
      databaseURLs(input.replace("5432", "6543"), ref, "runtime"),
    );
  }
});
