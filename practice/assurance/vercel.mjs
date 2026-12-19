// Exercise the actual packaged function, including the binding prefix and
// negative routing cases. No hosted credentials or remote database needed.
import assert from "node:assert/strict";
import { createServer } from "node:http";
import { cpSync, mkdtempSync, readFileSync, realpathSync, rmSync } from "node:fs";
import { once } from "node:events";
import { tmpdir } from "node:os";
import { resolve } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

// Running inside the checkout lets Node silently resolve missing dependencies
// from experience/node_modules. Only the function's own files ship to Vercel.
const packaged = fileURLToPath(new URL("../experience/.vercel/output/functions/index.func/", import.meta.url));
const root = mkdtempSync(resolve(tmpdir(), "dsaconsole-function-"));
process.on("exit", () => rmSync(root, { recursive: true, force: true }));
cpSync(realpathSync(packaged), root, { recursive: true, dereference: true });
const meta = JSON.parse(readFileSync(resolve(root, ".vc-config.json")));
assert.equal(meta.runtime, "nodejs24.x");
const origin = "https://release-check.example";
const paths = [];
const detailAuth = [];
const problem = "11111111-1111-4111-8111-111111111111";
const chapter = "22222222-2222-4222-8222-222222222222";
const server = createServer((req, res) => {
  paths.push([req.method, req.url]);
  if (req.url === "/binding/v1/exercises/" + problem || req.url === "/binding/v1/exercises/" + chapter) {
    const design = req.url.endsWith(chapter);
    detailAuth.push(req.headers.authorization);
    res.writeHead(200, { "content-type": "application/json" });
    res.end(JSON.stringify({
      item: {
        id: design ? chapter : problem, kind: design ? "design" : "coding",
        title: design ? "Scaling a service" : "Two Sum", chapter: design ? 1 : 0,
        difficulty: design ? "" : "Easy", topics: [], due: "", solved: false,
      },
      url: design ? "" : "https://leetcode.com/problems/two-sum/",
      body: design ? "## Load balancing\n\n**Example**<script>unsafeExample()</script>" : "",
      recommendations: [], importedNotes: [],
      note: req.headers.authorization ? "private fixture" : "", noteVersion: 0,
      progress: { version: 0, solved: false, streak: 0, due: "", last: "" },
      today: "2026-12-19",
    }));
    return;
  }
  if (req.url === "/binding/v1/figures/" + "a".repeat(64)) {
    res.writeHead(200, { "content-type": "image/png" });
    res.end(Buffer.from([137, 80, 78, 71]));
    return;
  }
  res.writeHead(404);
  res.end();
});
server.listen(0, "127.0.0.1");
await once(server, "listening");
try {
  Object.assign(process.env, {
    VERCEL: "1", AUTH_MODE: "supabase", APP_ORIGIN: origin,
    REVISIT_GATEWAY_URL: "http://127.0.0.1:" + server.address().port + "/binding/",
  });
  const { default: app } = await import(pathToFileURL(resolve(root, meta.handler)));
  const get = (path) => app.fetch(new Request(origin + path));
  const first = await get("/");
  assert.equal(first.status, 307);
  assert.equal(new URL(first.headers.get("location"), origin).pathname, "/sheets");
  const login = await get("/sign-in");
  assert.equal(login.status, 200);
  const html = await login.text();
  assert.match(html, /Sign in to Dsaconsole/);
  assert.match(html, /<title>Sign in · Dsaconsole<\/title>/);
  assert.match(login.headers.get("cache-control"), /no-store/);
  assert.match(login.headers.get("content-security-policy"), /frame-ancestors 'none'/);
  assert.equal(login.headers.get("set-cookie"), null);
  assert.equal((await get("/v1/facets")).status, 404);
  const image = await get("/figures/" + "a".repeat(64));
  assert.equal(image.status, 200);
  assert.equal((await image.arrayBuffer()).byteLength, 4);
  const coding = await get("/practice/" + problem);
  assert.equal(coding.status, 200);
  assert.match(await coding.text(), /Open on LeetCode/);
  const design = await get("/practice/" + chapter);
  assert.equal(design.status, 200);
  const reading = await design.text();
  assert.match(reading, /<h2>Load balancing<\/h2>/);
  assert.match(reading, /<strong>Example<\/strong>/);
  assert.doesNotMatch(reading, /unsafeExample/);
  assert.deepEqual(paths, [
    ["GET", "/binding/v1/figures/" + "a".repeat(64)],
    ["GET", "/binding/v1/exercises/" + problem],
    ["GET", "/binding/v1/exercises/" + chapter],
  ]);
  // An anonymous cache hit must never replace a personalized read, and a
  // personalized response must never enter the anonymous cache.
  for (const cookie of ["__Host-revisit_guest=visitor", "__Host-revisit=member"]) {
    const page = await app.fetch(new Request(origin + "/practice/" + problem, { headers: { cookie } }));
    assert.equal(page.status, 200);
    assert.match(await page.text(), /private fixture/);
  }
  const publicPage = await get("/practice/" + problem);
  assert.equal(publicPage.status, 200);
  assert.doesNotMatch(await publicPage.text(), /private fixture/);
  assert.deepEqual(detailAuth, [undefined, undefined, "Guest visitor", "Bearer member"]);
  console.log("Verified Vercel function, public routes, both detail pages, sanitized reading, private binding and security headers.");
} finally {
  server.close();
}
