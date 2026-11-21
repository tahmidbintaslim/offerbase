// Search insights computed in the browser from the jobs and applications the user already loaded.
import { Link } from "react-router";
import { STATUSES, type Status } from "../api/client";
import { PageHead } from "../components/Layout";
import { cn } from "../lib/cn";
import { useRows, type Row } from "../lib/data";
import { STAGE, statusLabel } from "../lib/stages";
import { Button } from "../ui/Button";

const WEEKS = 8;
const WEEK_MS = 7 * 86_400_000;

/** Pure so it can be tested: headline numbers and weekly activity. */
export function computeInsights(rows: Row[], now = Date.now()) {
  const byStage = Object.fromEntries(STATUSES.map((s) => [s, rows.filter((r) => r.status === s).length])) as Record<Status, number>;
  const sent = rows.length - byStage.saved;
  const heard = byStage.interviewing + byStage.offer + byStage.rejected;
  const interviews = byStage.interviewing + byStage.offer;
  const start = now - WEEKS * WEEK_MS;
  const bucket = (iso?: string | null) => {
    const t = iso ? Date.parse(iso) : NaN;
    return t >= start && t <= now ? Math.min(WEEKS - 1, Math.floor((t - start) / WEEK_MS)) : -1;
  };
  const weeks = Array.from({ length: WEEKS }, (_, i) => ({ start: new Date(start + i * WEEK_MS), saved: 0, applied: 0 }));
  for (const r of rows) {
    const s = bucket(r.job.created_at);
    if (s >= 0) weeks[s].saved++;
    const a = bucket(r.app?.applied_at);
    if (a >= 0) weeks[a].applied++;
  }
  const pct = (n: number, d: number) => (d ? Math.round((n / d) * 100) : null);
  return { byStage, total: rows.length, sent, responseRate: pct(heard, sent), interviewRate: pct(interviews, sent), weeks };
}

export function InsightsPage() {
  const { rows, isPending, error, refetch } = useRows();
  const head = <PageHead title="Insights" sub="How your search is going, from the jobs you track." />;
  if (isPending) return <>{head}<p className="text-muted" aria-live="polite">Loading…</p></>;
  if (error)
    return (
      <>
        {head}
        <div role="alert" className="card flex flex-wrap items-center gap-3 p-4 text-danger">
          <p>{error.message}</p>
          <Button onClick={refetch}>Try again</Button>
        </div>
      </>
    );
  const ins = computeInsights(rows);

  return (
    <>
      {head}
      {ins.total === 0 ? (
        <div className="card p-8 text-center">
          <p className="text-lg font-bold">Nothing to measure yet</p>
          <p className="mt-1 text-muted">
            Save a few jobs in the <Link to="/tracker" className="link">tracker</Link> and your numbers show up here.
          </p>
        </div>
      ) : (
        <div className="flex flex-col gap-5">
          <dl className="grid grid-cols-2 gap-3 lg:grid-cols-4">
            <Tile label="Jobs tracked" value={ins.total} />
            <Tile label="Applications sent" value={ins.sent} />
            <Tile label="Heard back" value={ins.responseRate === null ? "–" : `${ins.responseRate}%`} hint="Interviewing, offer or rejected, out of applications sent" />
            <Tile label="Reached interview" value={ins.interviewRate === null ? "–" : `${ins.interviewRate}%`} hint="Interviewing or offer, out of applications sent" />
          </dl>
          <div className="grid gap-5 lg:grid-cols-2">
            <StageBars byStage={ins.byStage} />
            <WeeklyChart weeks={ins.weeks} />
          </div>
        </div>
      )}
    </>
  );
}

function Tile({ label, value, hint }: { label: string; value: number | string; hint?: string }) {
  return (
    <div className="card flex flex-col-reverse p-4" title={hint}>
      <dt className="text-sm font-semibold text-muted">{label}</dt>
      <dd className="text-3xl font-extrabold">{value}</dd>
    </div>
  );
}

function StageBars({ byStage }: { byStage: Record<Status, number> }) {
  const max = Math.max(1, ...Object.values(byStage));
  return (
    <section className="card p-5" aria-labelledby="by-stage">
      <h2 id="by-stage" className="mb-4 text-lg font-extrabold">
        Jobs by stage
      </h2>
      <ul className="flex flex-col gap-2.5">
        {STATUSES.map((s) => (
          <li key={s} className="grid grid-cols-[6.5rem_minmax(0,1fr)_2rem] items-center gap-3 text-sm">
            <span className="flex items-center gap-2 font-semibold">
              <span className={cn("size-2.5 rounded-full", STAGE[s].dot)} aria-hidden="true" />
              {statusLabel(s)}
            </span>
            {/* SVG width attributes, not inline styles, keep the strict CSP happy. */}
            <svg viewBox="0 0 100 10" preserveAspectRatio="none" className="h-3 w-full" aria-hidden="true">
              <rect width="100" height="10" rx="2" className="fill-sunk" />
              {byStage[s] > 0 && (
                <rect width={(byStage[s] / max) * 100} height="10" rx="2" className={STAGE[s].fill}>
                  <title>{`${statusLabel(s)}: ${byStage[s]}`}</title>
                </rect>
              )}
            </svg>
            <span className="text-right font-bold">{byStage[s]}</span>
          </li>
        ))}
      </ul>
    </section>
  );
}

function WeeklyChart({ weeks }: { weeks: { start: Date; saved: number; applied: number }[] }) {
  const max = Math.max(1, ...weeks.flatMap((w) => [w.saved, w.applied]));
  const fmt = (d: Date) => d.toLocaleDateString(undefined, { month: "short", day: "numeric" });
  const H = 100;
  return (
    <section className="card p-5" aria-labelledby="weekly">
      <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
        <h2 id="weekly" className="text-lg font-extrabold">
          Last 8 weeks
        </h2>
        <ul className="flex gap-4 text-sm" aria-label="Legend">
          <li className="flex items-center gap-1.5">
            <span className="size-2.5 rounded-sm bg-brand" aria-hidden="true" />
            Saved
          </li>
          <li className="flex items-center gap-1.5">
            <span className="size-2.5 rounded-sm bg-applied" aria-hidden="true" />
            Applied
          </li>
        </ul>
      </div>
      <svg viewBox={`0 0 ${weeks.length * 20} ${H + 14}`} className="h-44 w-full" role="img" aria-label="Jobs saved and applied per week; see the table below">
        <line x1="0" x2={weeks.length * 20} y1={H} y2={H} className="stroke-line" strokeWidth="0.5" />
        {weeks.map((w, i) => {
          const hs = (w.saved / max) * (H - 4);
          const ha = (w.applied / max) * (H - 4);
          return (
            <g key={i}>
              <rect x={i * 20 + 3} y={H - hs} width="6.5" height={hs} rx="1" className="fill-brand">
                <title>{`Week of ${fmt(w.start)}: ${w.saved} saved`}</title>
              </rect>
              <rect x={i * 20 + 10.5} y={H - ha} width="6.5" height={ha} rx="1" className="fill-applied">
                <title>{`Week of ${fmt(w.start)}: ${w.applied} applied`}</title>
              </rect>
              {i % 2 === 0 && (
                <text x={i * 20 + 10} y={H + 10} textAnchor="middle" className="fill-muted text-[5px]">
                  {fmt(w.start)}
                </text>
              )}
            </g>
          );
        })}
      </svg>
      <details className="mt-3 text-sm">
        <summary className="font-semibold text-muted">Show as table</summary>
        <table className="mt-2 w-full text-left">
          <thead>
            <tr className="border-b border-line">
              <th scope="col" className="py-1">Week of</th>
              <th scope="col" className="py-1 text-right">Saved</th>
              <th scope="col" className="py-1 text-right">Applied</th>
            </tr>
          </thead>
          <tbody>
            {weeks.map((w) => (
              <tr key={w.start.toISOString()} className="border-b border-line last:border-0">
                <td className="py-1">{fmt(w.start)}</td>
                <td className="py-1 text-right">{w.saved}</td>
                <td className="py-1 text-right">{w.applied}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </details>
    </section>
  );
}
