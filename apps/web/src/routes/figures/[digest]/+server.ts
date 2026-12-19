import { error, type RequestHandler } from "@sveltejs/kit";
import { baseUrl, gatewayFetch } from "#lib/server/api.ts";
export const GET: RequestHandler = async ({ params }) => {
  if (!/^[a-f0-9]{64}$/.test(params.digest ?? "")) error(404);
  const r = await gatewayFetch(baseUrl + "/v1/figures/" + params.digest);
  if (!r.ok) error(404);
  return new Response(r.body, {
    headers: {
      "Content-Type": "image/png",
      "Cache-Control": "public, max-age=300",
    },
  });
};
