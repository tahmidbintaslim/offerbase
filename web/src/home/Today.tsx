import { useState } from "react";
import { Check } from "lucide-react";
import { Link } from "react-router";
import { openStep, useMove, type Row } from "../lib/data";
import { daysUntil } from "../lib/stages";
import { Button } from "../ui/Button";
import { CompanyAvatar } from "../ui/CompanyAvatar";
import { DueBadge } from "../ui/DueBadge";

/** Next steps due today or earlier, most overdue first. */
export const dueNow = (rows: Row[]) =>
  rows
    .flatMap((row) => {
      const s = openStep(row);
      return s?.due && daysUntil(s.due) <= 0 ? [{ row, text: s.text, due: s.due }] : [];
    })
    .sort((a, b) => a.due.localeCompare(b.due));

/** The next few steps that aren't due yet, soonest first. */
const comingUp = (rows: Row[]) =>
  rows
    .flatMap((row) => {
      const s = openStep(row);
      return s?.due && daysUntil(s.due) > 0 ? [{ row, text: s.text, due: s.due }] : [];
    })
    .sort((a, b) => a.due.localeCompare(b.due))
    .slice(0, 3);

export function ComingUp({ rows }: { rows: Row[] }) {
  const soon = comingUp(rows);
  if (soon.length === 0) return null;
  return (
    <section aria-labelledby="soon-h" className="card p-5">
      <h2 id="soon-h" className="mb-2 text-lg font-extrabold">Coming up</h2>
      <ul className="divide-y divide-line">
        {soon.map((d) => (
          <li key={d.row.job.id} className="flex items-start gap-3 py-3">
            <CompanyAvatar name={d.row.job.company} />
            <div className="min-w-0 flex-1">
              <p className="break-words font-bold">{d.text}</p>
              <p className="break-words text-sm text-muted">
                <Link to={`/jobs/${d.row.job.id}`} className="link">{d.row.job.title}</Link> · {d.row.job.company}
              </p>
            </div>
            <DueBadge date={d.due} className="text-sm" />
          </li>
        ))}
      </ul>
    </section>
  );
}

export function Today({ rows }: { rows: Row[] }) {
  const move = useMove();
  const [last, setLast] = useState<ReturnType<typeof dueNow>[number] | null>(null);
  const due = dueNow(rows);
  if (due.length === 0 && !last) return null;
  return (
    <section aria-labelledby="today-h" className="card p-5">
      <h2 id="today-h" className="mb-2 text-lg font-extrabold">Today</h2>
      <ul className="divide-y divide-line">
        {due.map((d) => (
          <li key={d.row.job.id} className="flex items-start gap-3 py-3">
            <CompanyAvatar name={d.row.job.company} />
            <div className="min-w-0 flex-1">
              <p className="break-words font-bold">{d.text}</p>
              <p className="break-words text-sm text-muted">
                <Link to={`/jobs/${d.row.job.id}`} className="link">{d.row.job.title}</Link> · {d.row.job.company}
              </p>
              <DueBadge date={d.due} className="mt-1 text-sm" />
            </div>
            <Button size="sm" aria-label={`Done: ${d.text}`} onClick={() => (setLast(d), move.mutate({ row: d.row, next_step: "" }))}>
              <Check size={15} aria-hidden="true" /> Done
            </Button>
          </li>
        ))}
      </ul>
      {move.isError ? (
        <p role="alert" className="mt-2 text-danger">{move.error.message}</p>
      ) : (
        last && (
          <p role="status" className="mt-2 flex flex-wrap items-center gap-2 text-sm text-muted">
            <span className="min-w-0 break-words">Done: {last.text}</span>
            <Button key={last.row.job.id} autoFocus size="sm" variant="ghost" onClick={() => (setLast(null), move.mutate({ row: last.row, next_step: last.text, next_step_due: last.due }))}>
              Undo
            </Button>
          </p>
        )
      )}
    </section>
  );
}
