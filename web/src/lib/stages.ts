import type { Status } from "../api/client";

export const statusLabel = (s: Status) => s[0].toUpperCase() + s.slice(1);

/** Tailwind classes per stage: text + tinted background. Colour is never the only signal; the label is always shown. */
export const STAGE: Record<Status, { chip: string; dot: string; fill: string }> = {
  saved: { chip: "bg-saved-soft text-saved", dot: "bg-saved", fill: "fill-saved" },
  applied: { chip: "bg-applied-soft text-applied", dot: "bg-applied", fill: "fill-applied" },
  interviewing: { chip: "bg-interviewing-soft text-interviewing", dot: "bg-interviewing", fill: "fill-interviewing" },
  offer: { chip: "bg-offer-soft text-offer", dot: "bg-offer", fill: "fill-offer" },
  rejected: { chip: "bg-rejected-soft text-rejected", dot: "bg-rejected", fill: "fill-rejected" },
  withdrawn: { chip: "bg-withdrawn-soft text-withdrawn", dot: "bg-withdrawn", fill: "fill-withdrawn" },
};

/** Stable avatar colour from a company name. */
const AVATAR = ["bg-applied-soft text-applied", "bg-interviewing-soft text-interviewing", "bg-offer-soft text-offer", "bg-rejected-soft text-rejected", "bg-withdrawn-soft text-withdrawn", "bg-brand-soft text-brand-text"];
export const avatarClass = (name: string) => AVATAR[[...name].reduce((a, c) => a + c.charCodeAt(0), 0) % AVATAR.length];

export function money(min?: number | null, max?: number | null, currency?: string): string {
  const f = (n: number) => (n >= 1000 ? `${Math.round(n / 1000)}k` : String(n));
  const cur = currency || "";
  if (min != null && max != null) return `${cur} ${f(min)}–${f(max)}`.trim();
  if (min != null) return `${cur} ${f(min)}+`.trim();
  if (max != null) return `up to ${cur} ${f(max)}`.trim();
  return "";
}

/** A date without a time ("2027-01-05") is that day wherever the reader is, not midnight UTC. */
const localDay = (date: string) => new Date(`${date}T00:00:00`);
export const shortDate = (date: string) => localDay(date).toLocaleDateString("en", { day: "numeric", month: "short" });
/** Whole days from today to a date: 0 is today, negative is past. */
export const daysUntil = (date: string) => Math.round((localDay(date).getTime() - new Date().setHours(0, 0, 0, 0)) / 86_400_000);
export function dueLabel(date: string): string {
  const d = daysUntil(date);
  if (d < 0) return d === -1 ? "1 day overdue" : `${-d} days overdue`;
  if (d < 2) return d === 0 ? "Due today" : "Due tomorrow";
  const thisYear = localDay(date).getFullYear() === new Date().getFullYear();
  return `Due ${localDay(date).toLocaleDateString("en", { day: "numeric", month: "short", year: thisYear ? undefined : "numeric" })}`;
}

export const daysSince = (iso: string) => Math.floor((Date.now() - Date.parse(iso)) / 86_400_000);
export function ago(iso: string): string {
  const d = daysSince(iso);
  return d <= 0 ? "today" : d === 1 ? "yesterday" : d < 30 ? `${d}d ago` : `${Math.floor(d / 30)}mo ago`;
}
