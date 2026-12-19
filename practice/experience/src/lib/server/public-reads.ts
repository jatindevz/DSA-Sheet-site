// Small, per-instance cache for a visitor who has never saved anything.
// A guest with a session is personalized just like a signed-in learner.
const entries = new Map<string, { until: number; json: string }>();
const indiaDay = new Intl.DateTimeFormat("en-CA", { timeZone: "Asia/Kolkata" });

export function publicRead(
  request: Request,
  base: string,
  hasSession: boolean,
) {
  if (request.method !== "GET" || !request.url.startsWith(base + "/"))
    return false;
  const path = request.url.slice(base.length).split("?")[0];
  // The facet list contains only catalog topics and company names.
  if (path === "/v1/facets") return true;
  if (hasSession) return false;
  const params = new URL(request.url).searchParams;
  if (path === "/v1/exercises") {
    // Do not retain anyone's search terms.
    return (
      !params.get("q") &&
      !params.get("company") &&
      !params.get("topic") &&
      !params.get("difficulty") &&
      params.get("page") === "1"
    );
  }
  return (
    path === "/v1/me/sheets" ||
    path === "/v1/me/agenda" ||
    path === "/v1/me/history" ||
    /^\/v1\/exercises\/[a-f0-9-]{36}$/.test(path)
  );
}

export async function publicJSON(
  url: string,
  fetchURL: (url: string) => Promise<Response>,
) {
  const now = Date.now();
  // The default plan uses India time. Never carry yesterday's agenda over.
  const key = indiaDay.format(now) + url;
  const cached = entries.get(key);
  if (cached && cached.until > now) return jsonResponse(cached.json);

  // Start a fresh request with no forwarded headers, cookies or credentials.
  const response = await fetchURL(url);
  if (
    response.status !== 200 ||
    response.headers.has("set-cookie") ||
    !response.headers.get("content-type")?.startsWith("application/json")
  )
    return response;
  const json = await response.text();
  if (json.length <= 192 * 1024) {
    entries.delete(key);
    if (entries.size >= 48) entries.delete(entries.keys().next().value!);
    entries.set(key, { until: now + 60_000, json });
  }
  return jsonResponse(json);
}

function jsonResponse(json: string) {
  return new Response(json, {
    headers: { "content-type": "application/json" },
  });
}
