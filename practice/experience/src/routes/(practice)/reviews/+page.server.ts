import { redirect } from "@sveltejs/kit";
import type { PageServerLoad } from "./$types";

// Keep bookmarked review pages and old sign-in return URLs usable.
export const load: PageServerLoad = ({ url }) => {
  const page = Number(url.searchParams.get("page"));
  redirect(
    307,
    Number.isInteger(page) && page > 1 && page <= 10000
      ? "/today?page=" + page
      : "/today",
  );
};
