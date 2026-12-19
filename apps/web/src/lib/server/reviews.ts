import { read } from "./api";

// The navigation and the queue page share one read for this request only.
// A new request after recording a result always sees the updated schedule.
export function reviews(locals: App.Locals, page = 1) {
  const get = async () =>
    read(
      await locals.api.GET("/v1/me/reviews", {
        params: { query: { page } },
      }),
    );
  if (page !== 1) return get();
  return (locals.firstReviews ??= get());
}
