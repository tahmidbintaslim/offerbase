import { useEffect, useRef, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Link } from "react-router";
import { api, STATUSES, unwrap, type Application, type Job, type Status } from "../api/client";
import { Select } from "../components/Field";
import { Stamp } from "../components/Stamp";
import { useStatusUpdate } from "./ApplicationPanel";
import { statusLabel } from "./status";

/** Applications grouped by status. Moving a card is select + Move button (keyboard-operable);
 * focus follows the moved card and the move is announced. */
export function TrackerBoard() {
  const [moved, setMoved] = useState<{ id: string; message: string }>();
  const apps = useQuery({ queryKey: ["applications"], queryFn: () => unwrap(api.GET("/api/applications")) });
  const jobs = useQuery({ queryKey: ["jobs"], queryFn: () => unwrap(api.GET("/api/jobs")) });

  if (apps.isPending || jobs.isPending) return <p className="muted">Loading…</p>;
  const err = apps.error ?? jobs.error;
  if (err) return <p role="alert" className="error">{err.message}</p>;
  const jobById = new Map(jobs.data!.map((j) => [j.id, j]));

  return (
    <>
      <div className="page-head">
        <div>
          <h1>Tracker</h1>
          <p className="muted">Every application by stage. Choose a new stage on a card, then Move. Scroll sideways for later stages.</p>
        </div>
      </div>
      {apps.data!.length === 0 && (
        <p className="empty">
          No applications yet. Open a <Link to="/jobs">saved job</Link> and choose “Track this job”.
        </p>
      )}
      <p role="status" className="visually-hidden">
        {moved?.message}
      </p>
      <div className="board">
        {STATUSES.map((s) => {
          const inCol = apps.data!.filter((a) => a.status === s);
          return (
            <section key={s} className="column" aria-labelledby={`col-${s}`}>
              <h2 id={`col-${s}`}>
                <Stamp status={s} count={inCol.length} small />
              </h2>
              <ul className="entries">
                {inCol.map((a) => (
                  <Card
                    key={a.id}
                    app={a}
                    job={jobById.get(a.job_id)}
                    focus={moved?.id === a.id}
                    onMoved={(message) => setMoved({ id: a.id, message })}
                  />
                ))}
              </ul>
            </section>
          );
        })}
      </div>
    </>
  );
}

function Card({ app, job, focus, onMoved }: { app: Application; job?: Job; focus: boolean; onMoved(message: string): void }) {
  const title = job?.title ?? "Unknown job";
  const [next, setNext] = useState<Status>(app.status);
  const update = useStatusUpdate(app.id, () => onMoved(`Moved ${title} to ${statusLabel(next)}`));
  const select = useRef<HTMLSelectElement>(null);
  // The card remounts in its new column; put keyboard focus back on it.
  useEffect(() => {
    if (focus) select.current?.focus();
  }, [focus]);
  return (
    <li>
      <div className="entry-head">
        <span className="entry-title">
          <Link to={`/jobs/${app.job_id}`}>{title}</Link>
        </span>
        {focus && <Stamp status={app.status} small fresh />}
      </div>
      <p className="entry-meta">{job?.company}</p>
      <div className="move">
        <Select
          ref={select}
          hideLabel
          label={`Status for ${title} at ${job?.company ?? "unknown company"}`}
          value={next}
          onChange={(e) => setNext(e.target.value as Status)}
        >
          {STATUSES.map((s) => (
            <option key={s} value={s}>
              {statusLabel(s)}
            </option>
          ))}
        </Select>
        <button
          type="button"
          aria-label={`Move ${title}`}
          aria-disabled={next === app.status}
          onClick={() => next !== app.status && !update.isPending && update.mutate(next)}
        >
          Move
        </button>
      </div>
      {update.isError && <p role="alert" className="error">{update.error.message}</p>}
    </li>
  );
}
