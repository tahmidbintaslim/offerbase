import type { Status } from "../api/client";
import { statusLabel } from "../tracker/status";

// Each stage has its own stamp anatomy, like entry stamps from different border posts.
const SHAPE: Record<Status, string> = {
  saved: "rect",
  applied: "rounded tilt-1",
  interviewing: "oval tilt-2",
  offer: "heavy tilt-3",
  rejected: "rect tilt-1",
  withdrawn: "dashed tilt-2",
};

/** A status rendered as a dated ink stamp — the app's signature mark. `fresh` plays the press-in once. */
export function Stamp({
  status,
  date,
  count,
  small,
  fresh,
}: {
  status: Status;
  date?: string;
  count?: number;
  small?: boolean;
  fresh?: boolean;
}) {
  const cls = ["stamp", status, SHAPE[status], small && "small", fresh && "fresh"].filter(Boolean).join(" ");
  const label = statusLabel(status);
  // One plain text node is the accessible name; flex layout would otherwise drop the spaces between parts.
  const spoken = [label, count !== undefined && `(${count})`, date && stampDate(date)].filter(Boolean).join(" ");
  return (
    <span className={cls}>
      <span className="visually-hidden">{spoken}</span>
      <span className="stamp-face" aria-hidden="true">
        <span className="stamp-label">{label}</span>
        {count !== undefined && <span className="stamp-count">{count}</span>}
        {date && <span className="stamp-sub">{stampDate(date)}</span>}
      </span>
    </span>
  );
}

/** "12 NOV 2026", the way a border stamp prints a date. */
export function stampDate(iso: string): string {
  const d = new Date(iso);
  return `${String(d.getDate()).padStart(2, "0")} ${d.toLocaleString("en", { month: "short" }).toUpperCase()} ${d.getFullYear()}`;
}
