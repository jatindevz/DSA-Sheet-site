import { read } from "#lib/server/api.ts";
import type { PageServerLoad } from "./$types";
export const load: PageServerLoad = async ({ url, locals }) => {
  const page = Number(url.searchParams.get("page") || 1);
  return {
    ...read(
      await locals.api.GET("/v1/me/history", { params: { query: { page } } }),
    ),
    page,
  };
};
