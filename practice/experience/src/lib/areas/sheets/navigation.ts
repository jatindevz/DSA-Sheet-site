export const sheetNames: Record<string, string> = {
  revision: "Revision 50",
  striver: "Striver’s SDE Sheet",
  babbar: "Love Babbar 450",
  patterns: "DSA Patterns",
};
export function sheetURL(
  sheet: string,
  topic = "",
  status = "",
  q = "",
  page = 1,
) {
  const params = new URLSearchParams({ sheet });
  if (topic) params.set("topic", topic);
  if (status) params.set("status", status);
  if (q) params.set("q", q);
  if (page > 1) params.set("page", String(page));
  return "/sheets?" + params.toString();
}
export function exerciseURL(id: string, from: string) {
  return "/practice/" + id + "?from=" + encodeURIComponent(from);
}
