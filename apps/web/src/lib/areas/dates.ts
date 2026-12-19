// Formatters are independent of the learner. Only the fixed display formats
// used in the UI are stored here, never a date or a learner's settings.
const formats = new Map<string, Intl.DateTimeFormat>();

export function calendar(
  day: string,
  options: Intl.DateTimeFormatOptions = { month: "short", day: "numeric" },
) {
  if (!day) return "";
  const key = JSON.stringify(options);
  let formatter = formats.get(key);
  if (!formatter) {
    formatter = new Intl.DateTimeFormat("en-US", {
      ...options,
      timeZone: "UTC",
    });
    formats.set(key, formatter);
  }
  return formatter.format(new Date(day + "T12:00:00Z"));
}
export function shift(day: string, offset: number) {
  const d = new Date(day + "T12:00:00Z");
  d.setUTCDate(d.getUTCDate() + offset);
  return d.toISOString().slice(0, 10);
}
export const tracks = {
  mixed: "Coding & system design",
  coding: "Coding only",
  design: "System design only",
};
