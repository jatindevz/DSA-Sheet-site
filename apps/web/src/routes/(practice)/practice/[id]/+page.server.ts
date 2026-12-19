import type { components } from "#lib/server/schema.d.ts";
type Failure = {
  message: string;
  draft?: string;
  conflict?: { note: string; version: number };
  retry?: components["schemas"]["Result"];
};
import { fail } from "@sveltejs/kit";
import { randomUUID } from "node:crypto";
import { read } from "#lib/server/api.ts";
import { reading } from "#lib/server/reading.ts";
import type { PageServerLoad, Actions } from "./$types";
export const load: PageServerLoad = async ({ locals, params, url }) => {
  const detail = read(
    await locals.api.GET("/v1/exercises/{id}", { params: { path: params } }),
  );
  const from = url.searchParams.get("from") || "";
  const back =
    from === "/sheets" ||
    from.startsWith("/sheets?") ||
    /^\/today\?page=\d{1,5}$/.test(from) ||
    from === "/history" ||
    from.startsWith("/history?") ||
    from === "/explore" ||
    from.startsWith("/explore?")
      ? from
      : "/today";
  return {
    ...detail,
    body: reading(detail.body),
    requestKey: randomUUID(),
    back,
  };
};
export const actions: Actions = {
  note: async ({ request, locals, params }) => {
    const f = await request.formData();
    const body = String(f.get("body") ?? "");
    const version = Number(f.get("version"));
    try {
      const result = await locals.api.PUT("/v1/me/notes/{id}", {
        params: { path: params },
        body: { version, body },
      });
      if (result.error) {
        const latest =
          result.error.status === 412
            ? (
                await locals.api.GET("/v1/exercises/{id}", {
                  params: { path: params },
                })
              ).data
            : undefined;
        return fail<Failure>(result.error.status, {
          draft: body,
          message: result.error.detail,
          conflict: latest
            ? { note: latest.note, version: latest.noteVersion }
            : undefined,
        });
      }
      return { savedNote: true };
    } catch {
      return fail<Failure>(503, {
        draft: body,
        message: "Save not confirmed. Keep this draft and try again.",
      });
    }
  },
  record: async ({ request, params, locals }) => {
    const f = await request.formData();
    const body = {
      id: params.id,
      version: Number(f.get("version")),
      request: String(f.get("request")),
      outcome: String(f.get("outcome")),
    };
    const review = ["again", "help", "unaided"].includes(body.outcome);
    try {
      const result = await locals.api.POST(
        review ? "/v1/me/reviews" : "/v1/me/attempts",
        { body },
      );
      if (result.error)
        return fail<Failure>(result.error.status, {
          message: result.error.detail,
        });
      // A successful save stands even if the follow-up plan is unavailable.
      // Only the final due item needs a handoff to new practice.
      const next =
        body.version > 0 && f.get("finishReviews") === "1"
          ? (await locals.api.GET("/v1/me/agenda").catch(() => null))?.data
          : undefined;
      return {
        saved: result.data,
        nextPractice: next?.due === 0 ? next.items[0]?.id : undefined,
      };
    } catch {
      return fail<Failure>(503, {
        message: "Save not confirmed. Retry the same result.",
        retry: body,
      });
    }
  },
};
