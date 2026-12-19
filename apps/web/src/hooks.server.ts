import { error } from "@sveltejs/kit";
import type { Handle } from "@sveltejs/kit/hooks";
import { local, preview, cookie, practiceClient } from "#lib/server/api.ts";

export const handle: Handle = async ({ event, resolve }) => {
  const { cookies, url, locals } = event;
  if ((local || preview) && !["127.0.0.1", "localhost"].includes(url.hostname))
    error(403, "Local preview only.");

  locals.local = local;
  locals.member = !local && !!cookies.get(cookie);
  locals.api = practiceClient(cookies, url);

  const response = await resolve(event);
  if (!url.pathname.startsWith("/figures/"))
    response.headers.set("Cache-Control", "private, no-store");
  response.headers.set("X-Content-Type-Options", "nosniff");
  response.headers.set("X-Frame-Options", "DENY");
  response.headers.set(
    "Referrer-Policy",
    url.pathname.startsWith("/auth/") ? "no-referrer" : "same-origin",
  );
  return response;
};
