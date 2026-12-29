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
  const KEY = ["applications"];
  const cached = (jobId: string) => qc.getQueryData<Application[]>(KEY)?.find((a) => a.job_id === jobId);
  return useMutation({
    mutationKey: ["move"],
    // One at a time, so a second quick move sees the application the first one created.
    scope: { id: "move" },
    mutationFn: ({ row, status }: { row: Row; status: Status }) => {
      const id = cached(row.job.id)?.id || row.app?.id;
      return id
        ? unwrap(api.PATCH("/api/applications/{id}", { params: { path: { id } }, body: { status } }))
        : unwrap(api.POST("/api/applications", { body: { job_id: row.job.id, status } }));
    },
    // Optimistic: the card lands in its new column immediately.
    onMutate: async ({ row, status }) => {
      await qc.cancelQueries({ queryKey: KEY });
      const prev = qc.getQueryData<Application[]>(KEY);
      const now = new Date().toISOString();
      // An empty id marks an application the server hasn't created yet.
      const next = { ...(cached(row.job.id) ?? { id: "", job_id: row.job.id, notes: "", applied_at: null, created_at: now }), status, updated_at: now } as Application;
      if (prev) qc.setQueryData(KEY, [...prev.filter((a) => a.job_id !== row.job.id), next]);
      return { prev };
    },
    onSuccess: ({ id }, { row }) => qc.setQueryData<Application[]>(KEY, (all) => all?.map((a) => (a.job_id === row.job.id ? { ...a, id } : a))),
    onError: (_e, _v, ctx) => ctx?.prev && qc.setQueryData(KEY, ctx.prev),
    // Refetch only after the last queued move, or the older answer would snap the card back.
    onSettled: () => (qc.isMutating({ mutationKey: ["move"] }) === 1 ? qc.invalidateQueries({ queryKey: KEY }) : undefined),
  });
}
