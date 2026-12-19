import { isRedirect } from "@sveltejs/kit";
import { cookie, guestCookie } from "#lib/server/api.ts";
import { reviews } from "#lib/server/reviews.ts";
import type { LayoutServerLoad } from "./$types";

export const load: LayoutServerLoad = async ({ locals, cookies, url }) => {
  const base = { local: locals.local, member: locals.member };
  // No session needed to browse. An untouched browser has no reviews.
  if (
    ["/", "/reviews", "/sign-in"].includes(url.pathname) ||
    (!cookies.get(cookie) && !cookies.get(guestCookie))
  )
    return { ...base, reviewQueue: null };
  try {
    const { due, total, items } = await reviews(locals);
    return { ...base, reviewQueue: { due, total, first: items[0] ?? null } };
  } catch (e) {
    if (isRedirect(e)) throw e;
    // A badge failure must not block access to the rest of the tracker.
    return { ...base, reviewQueue: null };
  }
};
