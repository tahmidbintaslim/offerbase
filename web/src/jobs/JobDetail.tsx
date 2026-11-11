import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, useNavigate, useParams } from "react-router";
import { api, unwrap, type Job } from "../api/client";
import { StateView } from "../components/StateView";
import { ApplicationPanel } from "../tracker/ApplicationPanel";

const PREVIEW = 600;

export function JobDetail() {
  const { id = "" } = useParams();
  const job = useQuery({
    queryKey: ["jobs", id],
    queryFn: () => unwrap(api.GET("/api/jobs/{id}", { params: { path: { id } } })),
  });
  return (
    <>
      <p>
        <Link to="/jobs">← All jobs</Link>
      </p>
      <StateView query={job}>{(j) => <JobView job={j} />}</StateView>
    </>
  );
}

function JobView({ job }: { job: Job }) {
  const qc = useQueryClient();
  const navigate = useNavigate();
  const [expanded, setExpanded] = useState(false);
  const remove = useMutation({
    mutationFn: () => unwrap(api.DELETE("/api/jobs/{id}", { params: { path: { id: job.id } } })),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["jobs"] });
      qc.invalidateQueries({ queryKey: ["applications"] });
      navigate("/jobs");
    },
  });
  const long = job.description.length > PREVIEW;
  const shown = long && !expanded ? job.description.slice(0, PREVIEW) + "…" : job.description;

  return (
    <article className="stack">
      <header>
        <h1 className="description">{job.title}</h1>
        <p className="muted">
          {job.company}
          {job.location && ` · ${job.location}`}
          {job.url && (
            <>
              {" · "}
              <a href={job.url} target="_blank" rel="noopener noreferrer">
                Original posting
              </a>
            </>
          )}
        </p>
      </header>
      <ApplicationPanel jobId={job.id} />
      <section aria-labelledby="desc">
        <h2 id="desc">Description</h2>
        {job.description ? (
          <>
            <p className="description" data-testid="description">
              {shown}
            </p>
            {long && (
              <button type="button" aria-expanded={expanded} onClick={() => setExpanded(!expanded)}>
                {expanded ? "Show less" : "Show more"}
              </button>
            )}
          </>
        ) : (
          <p className="muted">No description saved.</p>
        )}
      </section>
      {remove.isError && (
        <p role="alert" className="error">
          {remove.error.message}
        </p>
      )}
      <div>
        <button
          type="button"
          className="danger"
          disabled={remove.isPending}
          onClick={() => confirm(`Delete "${job.title}" and its application?`) && remove.mutate()}
        >
          Delete job
        </button>
      </div>
    </article>
  );
}
