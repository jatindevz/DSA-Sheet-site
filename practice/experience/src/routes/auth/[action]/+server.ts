import { error, redirect, type RequestHandler } from "@sveltejs/kit";
import {
  baseUrl,
  gatewayFetch,
  cookie,
  cookieOptions,
  local,
  login,
  loginCookie,
  supabase,
  destination,
} from "#lib/server/api.ts";
export const GET: RequestHandler = async ({ params, cookies, url }) => {
  if (params.action === "expired") {
    cookies.delete(cookie, cookieOptions);
    redirect(303, "/sheets");
  }
  if (local) redirect(303, "/today");
  if (params.action === "start") {
    if (supabase)
      redirect(
        303,
        "/sign-in?next=" +
          encodeURIComponent(destination(url.searchParams.get("next"))),
      );
    const res = await gatewayFetch(baseUrl + "/authorize");
    if (!res.ok) error(503, "Sign-in is unavailable.");
    const data = await res.json();
    cookies.set(loginCookie, data.secret, { ...cookieOptions, maxAge: 600 });
    redirect(303, data.url);
  }
  if (params.action !== "callback") error(404);
  const secret = cookies.get(loginCookie) ?? "";
  if (supabase) {
    const code = url.searchParams.get("code");
    if (!code || !secret) redirect(303, "/sign-in?reason=link");
    const next = destination(cookies.get(loginCookie + "_next"));
    await login(cookies, { code, secret });
    cookies.delete(loginCookie, cookieOptions);
    cookies.delete(loginCookie + "_next", cookieOptions);
    redirect(303, next);
  }
  cookies.delete(loginCookie, cookieOptions);
  await login(cookies, {
    code: url.searchParams.get("code") ?? "",
    state: url.searchParams.get("state") ?? "",
    secret,
  });
  redirect(303, "/today");
};
