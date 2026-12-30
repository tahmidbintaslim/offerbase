import { CalendarClock } from "lucide-react";
import { cn } from "../lib/cn";
import { daysUntil, dueLabel } from "../lib/stages";

/** When a next step is due. The words carry the meaning; colour only repeats it. */
export function DueBadge({ date, className }: { date: string; className?: string }) {
  const days = daysUntil(date);
  return (
    <span className={cn("inline-flex items-center gap-1 whitespace-nowrap", days < 0 ? "font-bold text-danger" : days === 0 ? "font-bold text-ink" : "text-muted", className)}>
      <CalendarClock size={13} aria-hidden="true" />
      {dueLabel(date)}
    </span>
  );
}
