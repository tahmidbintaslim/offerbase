import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, useSearchParams } from "react-router";
import { api, ApiError, unwrap, type Job } from "../api/client";
import { Field, TextArea } from "../components/Field";
import { StateView } from "../components/StateView";

const BLANK = { title: "", company: "", url: "", location: "", description: "" };

export function JobsPage() {
  const jobs = useQuery({ queryKey: ["jobs"], queryFn: () => unwrap(api.GET("/api/jobs")) });
  return (
    <>
      <div className="page-head">
        <div>
          <h1>Jobs</h1>
          <p className="muted">Every posting you've saved, newest first. Saving keeps the description after the listing closes.</p>
        </div>
      </div>
      <CaptureJob />
      <h2>Saved jobs</h2>
      <StateView query={jobs} isEmpty={(d) => d.length === 0} empty="No jobs yet. Save one from any careers page or paste a link.">
        {(list) => (
          <ul className="entries">
            {list.map((j) => (
              <li key={j.id}>
                <div className="entry-head">
                  <span className="entry-title">
                    <Link to={`/jobs/${j.id}`}>{j.title}</Link>
                  </span>
                  <span className="mrz">Saved {new Date(j.created_at).toLocaleDateString("en", { day: "numeric", month: "short" })}</span>
                </div>
                <p className="entry-meta">
                  {j.company}
                  {j.location && ` · ${j.location}`}
                </p>
              </li>
            ))}
          </ul>
        )}
      </StateView>
    </>
  );
}

function CaptureJob() {
  const qc = useQueryClient();
  const [params] = useSearchParams();
  const [v, setV] = useState(BLANK);
  const save = useMutation({
    // 201 = new job, 200 = this URL was already saved.
    mutationFn: async (body: typeof BLANK) => {
      const { data, error, response } = await api.POST("/api/jobs", { body });
      if (!data) throw new ApiError(response.status, (error as { error?: string })?.error ?? "Could not save job");
      return { job: data as Job, created: response.status === 201 };
    },
    onSuccess: ({ created }) => {
      if (created) setV(BLANK);
      qc.invalidateQueries({ queryKey: ["jobs"] });
    },
  });
  const set = (k: keyof typeof BLANK) => (e: { target: { value: string } }) => setV({ ...v, [k]: e.target.value });

  function submit(e: FormEvent) {
    e.preventDefault();
    save.mutate(v);
  }

  return (
    <section aria-labelledby="capture" className="panel">
      <h2 id="capture">Save a job</h2>
      <form onSubmit={submit} className="stack">
        <div className="row">
          <Field label="Job title" required maxLength={200} value={v.title} onChange={set("title")} autoFocus={params.has("new")} />
          <Field label="Company" required maxLength={200} value={v.company} onChange={set("company")} />
          <Field label="Location" maxLength={200} value={v.location} onChange={set("location")} placeholder="Remote, Berlin, …" />
        </div>
        <Field label="Posting URL (optional)" type="url" value={v.url} onChange={set("url")} placeholder="https://" />
        <TextArea label="Description" maxLength={100000} value={v.description} onChange={set("description")} hint="Paste the full posting so you still have it after the listing closes." />
        {save.isError && (
          <p role="alert" className="error">
            {save.error.message}
          </p>
        )}
        <div className="row">
          <button type="submit" className="primary" disabled={save.isPending}>
            Save job
          </button>
          {save.data && (
            <span role="status" className="status-line">
              {save.data.created ? "Saved: " : "Already saved: "}
              <Link to={`/jobs/${save.data.job.id}`}>{save.data.job.title}</Link>
            </span>
          )}
        </div>
      </form>
    </section>
  );
}
