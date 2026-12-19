import type { components } from "#lib/server/schema.d.ts";
type Failure = { message: string; plan?: components["schemas"]["Plan"] };
import { fail, redirect, error } from "@sveltejs/kit";
import {
  read,
  cookie,
  cookieOptions,
  baseUrl,
  gatewayFetch,
  supabase,
} from "#lib/server/api.ts";
import type { Actions, PageServerLoad } from "./$types";

export const load: PageServerLoad = async ({ locals, url, cookies }) => {
  const [library, facets, session] = await Promise.all([
    locals.api.GET("/v1/me/sheets", { params: { query: { summary: true } } }),
    locals.api.GET("/v1/facets"),
    supabase && locals.member
      ? gatewayFetch(baseUrl + "/session", {
          headers: { Authorization: "Bearer " + cookies.get(cookie) },
        })
      : null,
  ]);
  const { sheets, plan } = read(library);
  if (session && !session.ok) error(503, "Unable to load your account.");
  const email: string = session ? (await session.json()).email : "";
  const requested = url.searchParams.get("sheet");
  if (
    requested &&
    sheets.some((s) => s.code === requested) &&
    requested !== plan.sheet
  ) {
    plan.sheet = requested;
    plan.topic = "";
    plan.difficulty = "";
    plan.track = "coding";
  }
  return {
    plan,
    email,
    sheets,
    topics: read(facets).topics,
    zones: Array.from(
      new Set(["UTC", plan.zone, ...Intl.supportedValuesOf("timeZone")]),
    ).sort(),
  };
};
export const actions: Actions = {
  save: async ({ request, locals }) => {
    const form = await request.formData();
    const track = String(form.get("track"));
    if (track !== "coding" && track !== "design" && track !== "mixed")
      return fail<Failure>(422, { message: "Select a practice track." });
    const body = {
      track,
      sheet: String(form.get("sheet") ?? ""),
      zone: String(form.get("zone")),
      topic: String(form.get("topic") ?? ""),
      daily: Number(form.get("daily")),
      difficulty: String(form.get("difficulty") ?? ""),
    } as const;
    const result = await locals.api.PUT("/v1/me/plan", { body });
    if (result.error)
      return fail<Failure>(result.error.status, {
        message: result.error.detail,
        plan: body,
      });
    redirect(303, "/today");
  },
  logout: async ({ cookies, locals }) => {
    if (!locals.member) redirect(303, "/sheets");
    const res = await gatewayFetch(baseUrl + "/session", {
      method: "DELETE",
      headers: { Authorization: "Bearer " + cookies.get(cookie) },
    });
    if (!res.ok && res.status !== 401)
      return fail<Failure>(503, { message: "Sign-out failed. Try again." });
    cookies.delete(cookie, cookieOptions);
    redirect(303, "/");
  },
};
