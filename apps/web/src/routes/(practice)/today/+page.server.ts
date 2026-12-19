import { redirect } from "@sveltejs/kit";
import { cookie, guestCookie, read } from "#lib/server/api.ts";
import { reviews } from "#lib/server/reviews.ts";
import type { PageServerLoad } from "./$types";

export const load: PageServerLoad = async ({ locals, cookies, url }) => {
  const page = Number(url.searchParams.get("page") ?? 1);
  if (!Number.isInteger(page) || page < 1 || page > 10000)
    redirect(307, "/today");
  const hasLearner = cookies.get(cookie) || cookies.get(guestCookie);
  // The agenda already prioritizes the oldest reviews and subtracts work
  // completed today. Only the optional backlog needs the paginated schedule.
  const [agenda, schedule] = await Promise.all([
    locals.api.GET("/v1/me/agenda").then(read),
    hasLearner ? reviews(locals, page) : null,
  ]);
  const { items, ...day } = agenda;
  const planned = items.filter((item) => item.due);
  const plannedIds = new Set(planned.map((item) => item.id));
  const extra = (schedule?.items ?? []).filter(
    (item) => item.due <= day.today && !plannedIds.has(item.id),
  );
  if (page > 1 && !extra.length) redirect(307, "/today");
  return {
    ...day,
    page,
    // Explicit page links (including Previous to page 1) open the backlog.
    expanded: url.searchParams.has("page"),
    planned,
    extra,
    fresh: items.filter((item) => !item.due),
  };
};
