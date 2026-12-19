import { error, fail, redirect } from "@sveltejs/kit";
import type { Actions, PageServerLoad } from "./$types";
import {
  baseUrl,
  gatewayFetch,
  cookieOptions,
  destination,
  loginCookie,
  supabase,
} from "#lib/server/api.ts";

export const load: PageServerLoad = ({ locals, url }) => {
  if (!supabase) redirect(303, "/auth/start");
  const next = destination(url.searchParams.get("next"));
  if (locals.member) redirect(303, next);
  const reason = url.searchParams.get("reason");
  const notice =
    reason === "link"
      ? "This link has expired or was opened in a different browser. Request a new link here."
      : reason === "expired"
        ? "Your session expired. Sign in again to continue."
        : reason === "unavailable"
          ? "Sign-in is temporarily unavailable. Your guest progress is safe. Request a new link in a moment."
          : "";
  return { notice, next };
};

export const actions: Actions = {
  default: async ({ request, cookies, url, locals }) => {
    if (!supabase || locals.member) error(403);
    const email = String((await request.formData()).get("email") ?? "").trim();
    if (email.length > 254 || !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email))
      return fail(422, { message: "Enter a valid email address." });
    const res = await gatewayFetch(baseUrl + "/auth/link", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ email }),
    }).catch(() => null);
    if (!res?.ok) {
      if (res?.status === 429)
        return fail(429, {
          message: "Please wait a minute before requesting another link.",
        });
      if (res?.status === 422)
        return fail(422, { message: "Enter a valid email address." });
      return fail(503, {
        message:
          "We couldn’t send a sign-in link. Please try again in a moment.",
      });
    }
    const { secret } = await res.json();
    const opts = { ...cookieOptions, maxAge: 3600 };
    cookies.set(loginCookie, secret, opts);
    cookies.set(
      loginCookie + "_next",
      destination(url.searchParams.get("next")),
      opts,
    );
    return { email };
  },
};
