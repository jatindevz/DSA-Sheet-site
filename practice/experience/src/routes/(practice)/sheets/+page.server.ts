import { randomUUID } from "node:crypto";
import { fail, redirect } from "@sveltejs/kit";
import { read } from "#lib/server/api.ts";
import { sheetURL } from "#lib/areas/sheets/navigation.ts";
import type { Actions, PageServerLoad } from "./$types";

export const load: PageServerLoad = async ({ locals, url }) => {
  const get = (key: string) => url.searchParams.get(key) ?? "";
  const { sheets, entries, code, plan, today } = read(
    await locals.api.GET("/v1/me/sheets", {
      params: { query: { sheet: get("sheet") } },
    }),
  );
  const sheet = sheets.find((s) => s.code === code);
  if (!sheet) return { available: false as const };
  const status = ["todo", "solved", "due"].includes(get("status"))
    ? get("status")
    : "";
  const q = get("q").trim().slice(0, 120);
  const topics = sheet.sections.map((name) => {
    const items = entries.filter((e) => e.section === name);
    return {
      name,
      total: items.length,
      solved: items.filter((e) => e.solved).length,
    };
  });
  const selected = get("topic");
  const topic =
    selected === "*" || (!selected && (q || status))
      ? "*"
      : sheet.sections.includes(selected)
        ? selected
        : plan.sheet === code && sheet.sections.includes(plan.topic)
          ? plan.topic
          : topics.find((t) => t.solved < t.total)?.name || topics[0].name;
  const scoped = entries.filter((e) => topic === "*" || e.section === topic);
  const matches = scoped.filter(
    (e) =>
      e.title.toLowerCase().includes(q.toLowerCase()) &&
      (!status ||
        (status === "due"
          ? e.due && e.due <= today
          : status === "solved"
            ? e.solved
            : !e.solved)),
  );
  const pages = Math.max(1, Math.ceil(matches.length / 20));
  const page = Math.max(
    1,
    Math.min(pages, Math.floor(Number(get("page"))) || 1),
  );
  const rows = matches
    .slice(20 * (page - 1), 20 * page)
    .map((e) => ({ ...e, request: randomUUID() }));
  const next =
    scoped.find((e) => !e.version) ?? entries.find((e) => !e.version);
  return {
    available: true as const,
    sheets,
    sheet,
    plan,
    today,
    topic,
    topics,
    status,
    q,
    rows,
    page,
    pages,
    total: matches.length,
    next: next?.id ?? "",
    from: sheetURL(code, topic, status, q, page),
    topicSolved: scoped.filter((e) => e.solved).length,
    topicTotal: scoped.length,
  };
};

export const actions: Actions = {
  follow: async ({ request, locals }) => {
    const f = await request.formData();
    const { plan } = read(
      await locals.api.GET("/v1/me/sheets", {
        params: { query: { summary: true } },
      }),
    );
    const result = await locals.api.PUT("/v1/me/plan", {
      body: {
        ...plan,
        track: "coding",
        sheet: String(f.get("sheet")),
        topic: "",
        difficulty: "",
      },
    });
    if (result.error)
      return fail(result.error.status, { message: result.error.detail });
    redirect(303, "/today");
  },
  complete: async ({ request, locals }) => {
    const f = await request.formData();
    const id = String(f.get("id"));
    const result = await locals.api.POST("/v1/me/attempts", {
      body: {
        id,
        request: String(f.get("request")),
        version: Number(f.get("version")),
        outcome: "solved",
      },
    });
    if (result.error)
      return fail(result.error.status, { message: result.error.detail });
    return { id, due: result.data.due };
  },
};
