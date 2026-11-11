import { useQuery } from "@tanstack/react-query";
import { Link } from "react-router";
import { api, STATUSES, unwrap, type Application, type Job, type Status } from "../api/client";
import { Select } from "../components/Field";
import { useStatusUpdate } from "./ApplicationPanel";
import { statusLabel } from "./status";

/** Applications grouped by status. Status changes use a select so the board is fully keyboard-operable. */
export function TrackerBoard() {
  const apps = useQuery({ queryKey: ["applications"], queryFn: () => unwrap(api.GET("/api/applications")) });
  const jobs = useQuery({ queryKey: ["jobs"], queryFn: () => unwrap(api.GET("/api/jobs")) });

  if (apps.isPending || jobs.isPending) return <p className="muted">Loading…</p>;
  const err = apps.error ?? jobs.error;
  if (err) return <p role="alert" className="error">{err.message}</p>;
  const jobById = new Map(jobs.data!.map((j) => [j.id, j]));

  return (
    <>
      <h1>Tracker</h1>
      {apps.data!.length === 0 && (
        <p className="empty">
          No applications yet. Open a <Link to="/jobs">saved job</Link> and choose “Track this job”.
        </p>
      )}
      <div className="board">
        {STATUSES.map((s) => {
          const inCol = apps.data!.filter((a) => a.status === s);
          return (
            <section key={s} className="column" aria-labelledby={`col-${s}`}>
              <h2 id={`col-${s}`}>
                {statusLabel(s)} ({inCol.length})
              </h2>
              <ul className="list">
                {inCol.map((a) => (
                  <Card key={a.id} app={a} job={jobById.get(a.job_id)} />
                ))}
              </ul>
            </section>
          );
        })}
      </div>
    </>
  );
}

function Card({ app, job }: { app: Application; job?: Job }) {
  const update = useStatusUpdate(app.id);
  const title = job?.title ?? "Unknown job";
  return (
    <li className="card">
      <h3>
        <Link to={`/jobs/${app.job_id}`}>{title}</Link>
      </h3>
      <p className="muted">{job?.company}</p>
      <Select
        label={`Status for ${title} at ${job?.company ?? "unknown company"}`}
        value={app.status}
        disabled={update.isPending}
        onChange={(e) => update.mutate(e.target.value as Status)}
      >
        {STATUSES.map((s) => (
          <option key={s} value={s}>
            {statusLabel(s)}
          </option>
        ))}
      </Select>
      {update.isError && <p role="alert" className="error">{update.error.message}</p>}
    </li>
  );
}
