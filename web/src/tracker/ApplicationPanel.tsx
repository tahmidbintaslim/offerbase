import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, STATUSES, unwrap, type Status } from "../api/client";
import { Select } from "../components/Field";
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
    <section aria-labelledby="application" className="card">
      <h2 id="application">Application</h2>
      <StateView query={apps}>
        {(list) => {
          const app = list.find((a) => a.job_id === jobId);
          if (app) return <Status id={app.id} />;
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

function Status({ id }: { id: string }) {
  const app = useQuery({
    queryKey: ["applications", id],
    queryFn: () => unwrap(api.GET("/api/applications/{id}", { params: { path: { id } } })),
  });
  const update = useStatusUpdate(id);
  return (
    <StateView query={app}>
      {(a) => (
        <div className="stack">
          <Select label="Application status" value={a.status} onChange={(e) => update.mutate(e.target.value as Status)} disabled={update.isPending}>
            {STATUSES.map((s) => (
              <option key={s} value={s}>
                {statusLabel(s)}
              </option>
            ))}
          </Select>
          {update.isError && <p role="alert" className="error">{update.error.message}</p>}
          <h3>History</h3>
          <ol>
            {(a.events ?? []).map((ev, i) => (
              <li key={i}>
                {ev.from_status ? `${statusLabel(ev.from_status as Status)} → ` : "Started as "}
                {statusLabel(ev.to_status)} · {new Date(ev.at).toLocaleString()}
              </li>
            ))}
          </ol>
        </div>
      )}
    </StateView>
  );
}

export function useStatusUpdate(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (status: Status) => unwrap(api.PATCH("/api/applications/{id}", { params: { path: { id } }, body: { status } })),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["applications"] }),
  });
}
