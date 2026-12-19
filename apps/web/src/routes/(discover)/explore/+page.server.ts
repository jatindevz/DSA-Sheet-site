import { read } from "#lib/server/api.ts";
import type { PageServerLoad } from "./$types";
export const load: PageServerLoad = async ({ url, locals }) => {
  const get = (name: string) => url.searchParams.get(name) ?? "";
  const query = {
    q: get("q"),
    kind: get("kind"),
    topic: get("topic"),
    company: get("company"),
    difficulty: get("difficulty"),
    page: Number(get("page") || 1),
  };
  const [catalog, facets] = await Promise.all([
    locals.api.GET("/v1/exercises", { params: { query } }),
    locals.api.GET("/v1/facets"),
  ]);
  return { ...read(catalog), ...read(facets), query };
};
