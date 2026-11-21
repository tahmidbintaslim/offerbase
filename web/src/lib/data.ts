import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, unwrap, type Application, type Job, type Status } from "../api/client";

export type Row = { job: Job; app?: Application; status: Status };

export const useJobs = () => useQuery({ queryKey: ["jobs"], queryFn: () => unwrap(api.GET("/api/jobs")) });
export const useApps = () => useQuery({ queryKey: ["applications"], queryFn: () => unwrap(api.GET("/api/applications")) });

/** Every saved job with its stage. A job with no application yet counts as "saved". */
export function useRows() {
  const jobs = useJobs();
  const apps = useApps();
  const byJob = new Map((apps.data ?? []).map((a) => [a.job_id, a]));
  const rows: Row[] = (jobs.data ?? []).map((job) => ({ job, app: byJob.get(job.id), status: byJob.get(job.id)?.status ?? "saved" }));
  return { rows, isPending: jobs.isPending || apps.isPending, error: jobs.error ?? apps.error, refetch: () => (jobs.refetch(), apps.refetch()) };
}

/** Moves a job to a stage, creating its application record on first move. */
export function useMove() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ row, status }: { row: Row; status: Status }) =>
      row.app
        ? unwrap(api.PATCH("/api/applications/{id}", { params: { path: { id: row.app.id } }, body: { status } }))
        : unwrap(api.POST("/api/applications", { body: { job_id: row.job.id, status } })),
    // Optimistic: the card lands in its new column immediately.
    onMutate: async ({ row, status }) => {
      await qc.cancelQueries({ queryKey: ["applications"] });
      const prev = qc.getQueryData<Application[]>(["applications"]);
      if (prev && row.app) qc.setQueryData(["applications"], prev.map((a) => (a.id === row.app!.id ? { ...a, status } : a)));
      return { prev };
    },
    onError: (_e, _v, ctx) => ctx?.prev && qc.setQueryData(["applications"], ctx.prev),
    onSettled: () => qc.invalidateQueries({ queryKey: ["applications"] }),
  });
}
