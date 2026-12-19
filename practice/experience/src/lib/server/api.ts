import { error, redirect, type Cookies } from "@sveltejs/kit";
import createClient from "openapi-fetch";
import type { components, paths } from "./schema";
import { env } from "node:process";
import { building } from "$app/env";
import { publicJSON, publicRead } from "./public-reads";

export const supabase = env.AUTH_MODE === "supabase";
const test = supabase && env.APP_ORIGIN === "http://127.0.0.1:5175";

function gatewayURL() {
  // Vercel injects this private binding at invocation, never during the build.
  // The request's Host and forwarded headers must never select the gateway.
  if (env.REVISIT_GATEWAY_URL) {
    const url = new URL(env.REVISIT_GATEWAY_URL);
    if (
      !["https:", "http:"].includes(url.protocol) ||
      url.username ||
      url.password ||
      url.search ||
      url.hash
    )
      throw new Error("Invalid Revisit service binding");
    return url.href.replace(/\/+$/, "");
  }
  if (!building && env.VERCEL === "1")
    throw new Error("Missing private gateway binding");
  return "http://127.0.0.1:" + (test ? "8191" : supabase ? "8190" : "8189");
}

export const baseUrl = gatewayURL();
if (
  !building &&
  env.VERCEL === "1" &&
  (!supabase ||
    !env.APP_ORIGIN?.startsWith("https://") ||
    new URL(env.APP_ORIGIN).origin !== env.APP_ORIGIN)
)
  throw new Error("Configure Supabase and a canonical HTTPS APP_ORIGIN");

export function gatewayFetch(input: Request | string, init?: RequestInit) {
  return fetch(input, {
    ...init,
    redirect: "error",
    signal: AbortSignal.timeout(16000),
  });
}
export const preview =
  test || (supabase && env.APP_ORIGIN === "http://127.0.0.1:5174");
export const local =
  env.AUTH_MODE === "local" && env.APP_ORIGIN === "http://127.0.0.1:5173";
export const cookie = test
  ? "revisit_test"
  : local
    ? "revisit_dev"
    : preview
      ? "revisit_preview"
      : "__Host-revisit";
export const cookieOptions = {
  httpOnly: true,
  sameSite: "lax",
  secure: !local && !preview,
  path: "/",
} as const;
export const loginCookie = test
  ? "revisit_test_login"
  : preview
    ? "revisit_login"
    : "__Host-login";
export function destination(path: string | null | undefined) {
  if (
    !path ||
    path.length > 1200 ||
    !/^\/(?:sheets|today|account|reviews|history|explore|practice\/[\da-f-]+)(?:\?[^\\#\r\n]*)?$/.test(
      path,
    )
  )
    return "/sheets";
  return path;
}
export const guestCookie = cookie + "_guest";

// A new visitor can read the catalog and default plan without provisioning a
// learner. A guest session is allocated only when the first change is saved.
export function practiceClient(cookies: Cookies, url: URL) {
  let starting: Promise<string> | undefined;
  async function begin() {
    if (local) return login(cookies, {});
    const res = await gatewayFetch(baseUrl + "/guest-session", {
      method: "POST",
    });
    if (!res.ok)
      error(503, "Could not start a guest session. Please try again.");
    const { token } = await res.json();
    cookies.set(guestCookie, token, { ...cookieOptions, maxAge: 90 * 86400 });
    return token as string;
  }
  return createClient<paths>({
    baseUrl,
    fetch: async (request) => {
      const account = cookies.get(cookie);
      const guest = !local && !account;
      const name = guest ? guestCookie : cookie;
      let token = cookies.get(name);
      if (publicRead(request, baseUrl, !!token)) {
        return publicJSON(request.url, gatewayFetch);
      }
      if (!token && request.method !== "GET") {
        starting ??= begin();
        token = await starting;
      }
      if (token)
        request.headers.set(
          "Authorization",
          (guest ? "Guest " : "Bearer ") + token,
        );
      const response = await gatewayFetch(request);
      if (response.status === 401 && token) {
        cookies.delete(name, cookieOptions);
        // Load a clean guest view. Never replay an expired account's write.
        if (request.method === "GET")
          redirect(303, destination(url.pathname + url.search));
      }
      return response;
    },
  });
}

export async function login(cookies: Cookies, body: Record<string, string>) {
  const guest = !local && cookies.get(guestCookie);
  const response = await gatewayFetch(baseUrl + "/session", {
    method: "POST",
    body: JSON.stringify(body),
    headers: {
      "Content-Type": "application/json",
      ...(guest && /^[a-zA-Z0-9_-]{43}$/.test(guest)
        ? { "X-Revisit-Guest": guest }
        : {}),
    },
  });
  if (!response.ok && supabase)
    redirect(
      303,
      response.status === 503
        ? "/sign-in?reason=unavailable"
        : "/sign-in?reason=link",
    );
  if (!response.ok)
    error(response.status, "Unable to start a practice session.");
  const { token } = await response.json();
  cookies.set(cookie, token, { ...cookieOptions, maxAge: 30 * 86400 });
  // The gateway consumes a valid guest session only when the merge commits.
  if (guest) cookies.delete(guestCookie, cookieOptions);
  return token as string;
}
export function read<T>(res: {
  data?: T;
  error?: components["schemas"]["Problem"];
}): NonNullable<T> {
  if (res.error)
    error(
      res.error.status,
      res.error.detail + " (" + res.error.requestId + ")",
    );
  if (!res.data) error(503, "The practice service is unavailable.");
  return res.data;
}
