// Exercise the actual packaged function, including the binding prefix and
// negative routing cases. No hosted credentials or remote database needed.
import assert from "node:assert/strict";
import { createServer } from "node:http";
import { readFileSync } from "node:fs";
import { once } from "node:events";
import { resolve } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

const root = fileURLToPath(new URL("../experience/.vercel/output/functions/index.func/", import.meta.url));
const meta = JSON.parse(readFileSync(resolve(root, ".vc-config.json")));
assert.equal(meta.runtime, "nodejs24.x");
const origin = "https://release-check.example";
const paths = [];
const server = createServer((req, res) => {
  paths.push([req.method, req.url]);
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
  assert.deepEqual(paths, [["GET", "/binding/v1/figures/" + "a".repeat(64)]]);
  console.log("Verified Vercel function, public routes, private binding and security headers.");
} finally {
  server.close();
}
