import { useQuery } from "@tanstack/react-query";
import { ArrowRight, BadgeCheck, PartyPopper } from "lucide-react";
import { Link } from "react-router";
import { api, STATUSES, unwrap, type Status } from "../api/client";
import { PageHead } from "../components/Layout";
import { cn } from "../lib/cn";
import { openStep, useRows, type Row } from "../lib/data";
import { daysSince, STAGE, statusLabel } from "../lib/stages";
import { Button } from "../ui/Button";
import { CompanyAvatar } from "../ui/CompanyAvatar";
import { StageChip } from "../ui/StageChip";
import { AddJob } from "../tracker/AddJob";
import { FirstSteps } from "./FirstSteps";
import { dueNow, ComingUp, Today } from "./Today";

/** How long each stage may sit untouched before Home asks about it, and what to suggest. */
const NUDGE: Partial<Record<Status, { after: number; say: (d: number) => string }>> = {
  saved: { after: 3, say: (d) => `Saved ${d} days ago. Apply, or withdraw it to clear your list.` },
  applied: { after: 7, say: (d) => `No reply in ${d} days. A short follow-up is reasonable now.` },
  interviewing: { after: 7, say: (d) => `No update in ${d} days. Ask about next steps.` },
  offer: { after: 3, say: (d) => `Offer open for ${d} days. Decide, or ask for more time.` },
};

function needsYou(rows: Row[]) {
  return rows
    .filter((r) => !openStep(r)?.due) // a dated step is already a plan
    .map((r) => ({ r, days: daysSince(r.app?.updated_at ?? r.job.created_at) }))
    .filter(({ r, days }) => NUDGE[r.status] && days >= NUDGE[r.status]!.after)
    .sort((a, b) => b.days - a.days)
    .slice(0, 6)
    .map(({ r, days }) => ({ r, say: NUDGE[r.status]!.say(days) }));
}

export function HomePage() {
  const { rows, isPending, error, refetch } = useRows();
  const evidence = useQuery({ queryKey: ["evidence", "", ""], queryFn: () => unwrap(api.GET("/api/evidence", {})) });
  const profile = useQuery({ queryKey: ["profile"], queryFn: () => unwrap(api.GET("/api/profile")) });
  const name = profile.data?.full_name?.split(" ")[0];
  const head = (
    <PageHead title={name ? `Hi ${name}` : "Home"} sub={new Date().toLocaleDateString("en", { weekday: "long", day: "numeric", month: "long" })}>
      <AddJob />
    </PageHead>
  );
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

  const needs = needsYou(rows);
  const unverified = (evidence.data ?? []).filter((e) => !e.verified).length;
  const offers = rows.filter((r) => r.status === "offer").length;
  // A row of zeros and two empty cards tell a new person nothing.
  if (rows.length === 0)
    return (
      <>
        {head}
        <FirstSteps rows={rows} evidence={evidence.data} />
        <p className="text-muted">Your stages, follow-ups and recent jobs show up here once you save one.</p>
      </>
    );

  return (
    <>
      {head}
      {offers > 0 && (
        <p className="mb-6 flex items-center gap-2 rounded-(--radius-card) bg-offer-soft px-4 py-3 font-bold text-offer">
          <PartyPopper size={20} aria-hidden="true" />
          You have {offers === 1 ? "an offer" : `${offers} offers`} on the table. Nice work.
        </p>
      )}

      <section aria-labelledby="pipeline-h">
        <h2 id="pipeline-h" className="sr-only">Your pipeline</h2>
        <ul className="grid grid-cols-3 gap-2 md:grid-cols-6 md:gap-3">
          {STATUSES.map((s) => {
            const n = rows.filter((r) => r.status === s).length;
            return (
              <li key={s}>
                <Link to={`/tracker?view=table&stage=${s}`} aria-label={`${statusLabel(s)}: ${n}`} className={cn("flex flex-col rounded-(--radius-card) p-3 no-underline transition-transform hover:-translate-y-0.5 md:p-4", STAGE[s].chip)}>
                  <span className="text-2xl font-extrabold md:text-3xl">{n}</span>
                  <span className="truncate text-xs font-bold md:text-sm">{statusLabel(s)}</span>
                </Link>
              </li>
            );
          })}
        </ul>
        <Link to="/insights" className="link mt-2 inline-block text-sm font-semibold">
          See insights
        </Link>
      </section>

      <div className="mt-6 grid grid-cols-1 items-start gap-5 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
        <div className="flex min-w-0 flex-col gap-5">
          <Today rows={rows} />
          <ComingUp rows={rows} />
          <section aria-labelledby="needs-h" className="card p-5">
            <h2 id="needs-h" className="mb-2 text-lg font-extrabold">Needs you</h2>
            {needs.length === 0 ? (
              <p className="text-muted">Nothing {dueNow(rows).length > 0 && "else "}is waiting on you.</p>
            ) : (
              <ul className="divide-y divide-line">
                {needs.map(({ r, say }) => (
                  <li key={r.job.id} className="flex items-start gap-3 py-3">
                    <CompanyAvatar name={r.job.company} />
                    <div className="min-w-0 flex-1">
                      <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                        <Link to={`/jobs/${r.job.id}`} className="truncate font-bold text-ink no-underline hover:underline">
                          {r.job.title}
                        </Link>
                        <StageChip status={r.status} />
                      </div>
                      <p className="text-sm text-muted">
                        {r.job.company} · {say}
                      </p>
                    </div>
                  </li>
                ))}
              </ul>
            )}
          </section>
        </div>

        <div className="flex flex-col gap-5">
          <section aria-labelledby="recent-h" className="card p-5">
            <h2 id="recent-h" className="mb-2 text-lg font-extrabold">Recently saved</h2>
            <ul className="divide-y divide-line">
              {rows.slice(0, 4).map((r) => (
                <li key={r.job.id} className="flex items-center gap-3 py-2.5">
                  <CompanyAvatar name={r.job.company} />
                  <div className="min-w-0">
                    <Link to={`/jobs/${r.job.id}`} className="block truncate font-bold text-ink no-underline hover:underline">
                      {r.job.title}
                    </Link>
                    <p className="truncate text-sm text-muted">{r.job.company}</p>
                  </div>
                </li>
              ))}
            </ul>
            <Link to="/tracker" className="link mt-3 inline-flex items-center gap-1 text-sm font-semibold">
              Open tracker <ArrowRight size={14} aria-hidden="true" />
            </Link>
          </section>
          {unverified > 0 && (
            <p className="card flex items-start gap-3 p-4">
              <BadgeCheck size={20} aria-hidden="true" className="mt-0.5 shrink-0 text-brand-text" />
              <span>
                <Link to="/evidence" className="link font-semibold">
                  {unverified} {unverified === 1 ? "fact" : "facts"} waiting for verification
                </Link>
                <span className="block text-sm text-muted">Only verified evidence is ever used in your applications.</span>
              </span>
            </p>
          )}
        </div>
      </div>
      <div className="mt-6"><FirstSteps rows={rows} evidence={evidence.data} /></div>
    </>
  );
}
