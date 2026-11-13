import { useQuery } from "@tanstack/react-query";
import { Link } from "react-router";
import { api, STATUSES, unwrap, type Application, type Job, type Status } from "../api/client";
import { Icon } from "../components/Icon";
import { Stamp } from "../components/Stamp";

const DAY = 86_400_000;

/** How long each stage may sit untouched before Today asks about it, and what to suggest. */
const NUDGE: Partial<Record<Status, { after: number; say: (d: number) => string }>> = {
  saved: { after: 3, say: (d) => `Saved ${d} days ago. Apply, or withdraw it to clear your list.` },
  applied: { after: 7, say: (d) => `No reply in ${d} days. A short follow-up is reasonable now.` },
  interviewing: { after: 7, say: (d) => `No update in ${d} days. Ask about next steps.` },
  offer: { after: 3, say: (d) => `Offer open for ${d} days. Decide, or ask for more time.` },
};

export function TodayPage() {
  const apps = useQuery({ queryKey: ["applications"], queryFn: () => unwrap(api.GET("/api/applications")) });
  const jobs = useQuery({ queryKey: ["jobs"], queryFn: () => unwrap(api.GET("/api/jobs")) });
  const evidence = useQuery({ queryKey: ["evidence", "", ""], queryFn: () => unwrap(api.GET("/api/evidence", {})) });

  const head = (
    <div className="page-head">
      <div>
        <h1>Today</h1>
        <p className="mrz">{new Date().toLocaleDateString("en", { weekday: "long", day: "numeric", month: "long" })}</p>
      </div>
      <Link to="/jobs?new=1" className="button primary">
        <Icon name="add" size={18} />
        Save a job
      </Link>
    </div>
  );

  if (apps.isPending || jobs.isPending || evidence.isPending)
    return (
      <>
        {head}
        <p className="muted" aria-live="polite">Loading…</p>
      </>
    );
  const err = apps.error ?? jobs.error ?? evidence.error;
  if (err)
    return (
      <>
        {head}
        <div role="alert" className="notice error">
          <p>{err.message}</p>
          <button type="button" onClick={() => (apps.refetch(), jobs.refetch(), evidence.refetch())}>
            Try again
          </button>
        </div>
      </>
    );

  const jobById = new Map(jobs.data!.map((j) => [j.id, j]));
  const tracked = new Set(apps.data!.map((a) => a.job_id));
  const untracked = jobs.data!.filter((j) => !tracked.has(j.id)).slice(0, 6);
  const unverified = evidence.data!.filter((e) => !e.verified).length;
  const needs = needsYou(apps.data!, jobById);

  return (
    <>
      {head}
      {jobs.data!.length === 0 && (
        <p className="notice">Start by saving a job you're interested in. Everything else builds from there.</p>
      )}
      <section aria-labelledby="stages">
        <h2 id="stages" className="visually-hidden">
          Applications by stage
        </h2>
        <div className="visa-page">
          {STATUSES.map((s) => (
            <Link key={s} to="/tracker">
              <Stamp status={s} count={apps.data!.filter((a) => a.status === s).length} />
            </Link>
          ))}
        </div>
      </section>

      <div className="today-grid">
        <section aria-labelledby="needs" className="panel">
          <h2 id="needs">Needs you</h2>
          {needs.length === 0 ? (
            <p className="muted">Nothing is waiting on you.</p>
          ) : (
            <ul className="entries flat">
              {needs.map(({ app, job, say }) => (
                <li key={app.id}>
                  <div className="entry-head">
                    <span className="entry-title">
                      <Link to={`/jobs/${app.job_id}`}>{job?.title ?? "Unknown job"}</Link>
                    </span>
                    <Stamp status={app.status} small />
                  </div>
                  <p className="entry-meta">
                    {job?.company} · {say}
                  </p>
                </li>
              ))}
            </ul>
          )}
        </section>

        <div className="stack">
          <section aria-labelledby="untracked" className="panel">
            <h2 id="untracked">Saved, not tracked yet</h2>
            {untracked.length === 0 ? (
              <p className="muted">Every saved job is being tracked.</p>
            ) : (
              <ul className="entries flat">
                {untracked.map((j) => (
                  <li key={j.id}>
                    <span className="entry-title">
                      <Link to={`/jobs/${j.id}`}>{j.title}</Link>
                    </span>
                    <p className="entry-meta">{j.company}</p>
                  </li>
                ))}
              </ul>
            )}
          </section>
          {unverified > 0 && (
            <p className="notice">
              <Link to="/evidence">
                {unverified} {unverified === 1 ? "fact" : "facts"} waiting for verification
              </Link>
              <span className="muted"> · Only verified evidence is ever used in your applications.</span>
            </p>
          )}
        </div>
      </div>
    </>
  );
}

function needsYou(apps: Application[], jobById: Map<string, Job>) {
  const now = Date.now();
  return apps
    .map((app) => ({ app, job: jobById.get(app.job_id), days: Math.floor((now - Date.parse(app.updated_at)) / DAY) }))
    .filter(({ app, days }) => NUDGE[app.status] && days >= NUDGE[app.status]!.after)
    .sort((a, b) => b.days - a.days)
    .map((x) => ({ ...x, say: NUDGE[x.app.status]!.say(x.days) }));
}
