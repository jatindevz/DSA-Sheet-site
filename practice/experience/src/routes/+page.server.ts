import { redirect } from "@sveltejs/kit";
import { cookie, guestCookie } from "#lib/server/api.ts";
import type { PageServerLoad } from "./$types";

// New visitors can choose a sheet. Returning learners pick up their daily plan.
export const load: PageServerLoad = ({ cookies }) => {
  redirect(
    307,
    cookies.get(cookie) || cookies.get(guestCookie) ? "/today" : "/sheets",
  );
};
