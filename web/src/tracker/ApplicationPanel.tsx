import { useRef, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, STATUSES, unwrap, type Application, type Status } from "../api/client";
import { Select } from "../components/Field";
import { Stamp } from "../components/Stamp";
import { StateView } from "../components/StateView";
import { statusLabel } from "./status";

/** Track/untracked state and status history for one job. */
export function ApplicationPanel({ jobId }: { jobId: string }) {
  const qc = useQueryClient();
  const apps = useQuery({ queryKey: ["applications"], queryFn: () => unwrap(api.GET("/api/applications")) });
  const track = useMutation({
    mutationFn: () => unwrap(api.POST("/api/applications", { body: { job_id: jobId } })),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["applications"] }),
  });
  return (
    <section aria-labelledby="application" className="panel">
      <h2 id="application">Application</h2>
      <StateView query={apps}>
        {(list) => {
          const app = list.find((a) => a.job_id === jobId);
          if (app) return <StatusEditor id={app.id} />;
          return (
            <>
              <p className="muted">Not tracked yet.</p>
              {track.isError && <p role="alert" className="error">{track.error.message}</p>}
              <button type="button" className="primary" onClick={() => track.mutate()} disabled={track.isPending}>
                Track this job
              </button>
            </>
          );
        }}
      </StateView>
    </section>
  );
}

function StatusEditor({ id }: { id: string }) {
  const app = useQuery({
    queryKey: ["applications", id],
    queryFn: () => unwrap(api.GET("/api/applications/{id}", { params: { path: { id } } })),
  });
  return <StateView query={app}>{(a) => <StatusForm app={a} />}</StateView>;
}

function StatusForm({ app }: { app: Application }) {
  const [next, setNext] = useState<Status>(app.status);
  const [pressed, setPressed] = useState(false); // play the stamp press only for a change made here
  const select = useRef<HTMLSelectElement>(null);
  const update = useStatusUpdate(app.id, () => {
    setPressed(true);
    select.current?.focus(); // keep keyboard focus after saving
  });
  const events = app.events ?? [];
  return (
    <div className="stack">
      <div className="row">
        <Select ref={select} label="Application status" value={next} onChange={(e) => setNext(e.target.value as Status)}>
          {STATUSES.map((s) => (
            <option key={s} value={s}>
              {statusLabel(s)}
            </option>
          ))}
        </Select>
        <button
          type="button"
          className="primary"
          onClick={() => next !== app.status && !update.isPending && update.mutate(next)}
          aria-disabled={next === app.status}
        >
          Update status
        </button>
      </div>
      {update.isError && <p role="alert" className="error">{update.error.message}</p>}
      <h3>History</h3>
      <ol className="visa-page visa-history">
        {events.map((ev, i) => (
          <li key={i}>
            <Stamp status={ev.to_status} date={ev.at} fresh={pressed && i === events.length - 1} />
            <span className="status-line">
              {ev.from_status ? `${statusLabel(ev.from_status as Status)} → ${statusLabel(ev.to_status)}` : `Started as ${statusLabel(ev.to_status)}`}
            </span>
          </li>
        ))}
      </ol>
    </div>
  );
}

/** PATCHes the status; onSaved runs after the refreshed data is back. */
export function useStatusUpdate(id: string, onSaved?: () => void) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (status: Status) => unwrap(api.PATCH("/api/applications/{id}", { params: { path: { id } }, body: { status } })),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["applications"] });
      onSaved?.();
    },
  });
}
