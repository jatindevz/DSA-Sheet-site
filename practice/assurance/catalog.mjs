// Smoke-test the selected local content release through both application tiers.
import assert from "node:assert/strict";
const web = "http://127.0.0.1:5173";
const api = "http://127.0.0.1:8189";
async function get(url, headers = {}) {
  const response = await fetch(url, { headers, redirect: "error" });
  assert.equal(response.status, 200, url);
  return response;
}
const coding = await (await get(api + "/v1/exercises?kind=coding")).json();
const design = await (await get(api + "/v1/exercises?kind=design")).json();
assert.equal(coding.total, 3776);
assert.equal(design.items.length, 16);
const preview = await get(web + "/today");
assert.equal(preview.headers.get("set-cookie"), null, "Browsing should not create a learner");
const images = new Set();
for (const [index, item] of design.items.entries()) {
  assert.equal(item.chapter, index + 1);
  const html = await (
    await get(web + "/practice/" + item.id)
  ).text();
  const article = html.match(/<article[^>]*>([\s\S]*?)<\/article>/)?.[1];
  assert.ok(article?.includes("<h2"), item.title);
  for (const match of article.matchAll(/<img[^>]*src="([^"]+)"/g)) {
    assert.match(match[1], /^\/figures\/[a-f0-9]{64}$/);
    images.add(match[1]);
  }
}
for (const path of images) {
  const response = await get(web + path);
  assert.equal(response.headers.get("content-type"), "image/png");
  const data = new Uint8Array(await response.arrayBuffer());
  assert.deepEqual([...data.slice(0, 4)], [137, 80, 78, 71]);
}
console.log(
  "Verified",
  coding.total,
  "problems,",
  design.total,
  "chapters and",
  images.size,
  "rendered diagrams.",
);
assert.equal(images.size, 134);
