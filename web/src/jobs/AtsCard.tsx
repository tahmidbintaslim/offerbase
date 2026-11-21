// Rule-based ATS score for one resume against this job. No AI: every point has a reason and a fix.
import { useQuery } from "@tanstack/react-query";
import { CircleCheck, CircleX, Gauge } from "lucide-react";
import { useState } from "react";
import { Link } from "react-router";
import { api, unwrap, type Job } from "../api/client";
import { Select } from "../components/Field";
import { cn } from "../lib/cn";
import { Button } from "../ui/Button";

export function AtsCard({ job }: { job: Job }) {
  const resumes = useQuery({ queryKey: ["resumes"], queryFn: () => unwrap(api.GET("/api/resumes")) });
  const [picked, setPicked] = useState("");
  const [run, setRun] = useState("");
  const resumeId = picked || resumes.data?.[0]?.id || "";
  const ats = useQuery({
    queryKey: ["ats", job.id, run],
    queryFn: () => unwrap(api.GET("/api/jobs/{id}/ats", { params: { path: { id: job.id }, query: { resume_id: run } } })),
    enabled: !!run,
    retry: false,
  });
  const s = ats.data;

  return (
    <section aria-labelledby="ats-h" className="card p-5">
      <h2 id="ats-h" className="mb-1 flex items-center gap-2 text-lg font-extrabold">
        <Gauge size={18} className="text-brand-text" aria-hidden="true" /> ATS score
      </h2>
      {resumes.isSuccess && resumes.data.length === 0 ? (
        <p className="text-sm">
          <Link to="/resume" className="link font-semibold">Add your resume</Link> to see how an applicant tracking system would read it for this job.
        </p>
      ) : (
        <>
          <p className="text-sm text-muted">How well a resume reads to applicant tracking systems for this posting. Plain rules, no AI, nothing sent anywhere.</p>
          {(resumes.data?.length ?? 0) > 1 && (
            <Select label="Resume" className="mt-3" value={resumeId} onChange={(e) => (setPicked(e.target.value), setRun(""))}>
              {resumes.data!.map((r) => (
                <option key={r.id} value={r.id}>
                  {r.name}
                </option>
              ))}
            </Select>
          )}
          {!s && (
            <Button variant="primary" className="mt-3 w-full" disabled={!resumeId || ats.isFetching} onClick={() => setRun(resumeId)}>
              {ats.isFetching ? "Scoring…" : "Score my resume"}
            </Button>
          )}
        </>
      )}
      {ats.error && (
        <p role="alert" className="mt-3 text-sm text-danger">
          {ats.error.message}
        </p>
      )}
      {s && (
        <div aria-live="polite">
          <p className="mt-3 flex items-baseline gap-2">
            <span className="text-4xl font-extrabold">{s.score}</span>
            <span className="text-sm text-muted">out of 100</span>
          </p>
          <ul className="mt-3 flex flex-col gap-3">
            {s.checks.map((c) => (
              <li key={c.id} className="flex gap-2.5 text-sm">
                {c.passed ? <CircleCheck size={18} className="mt-0.5 shrink-0 text-offer" aria-label="Passed" /> : <CircleX size={18} className="mt-0.5 shrink-0 text-danger" aria-label="Needs work" />}
                <div className="min-w-0">
                  <p className="font-semibold">
                    {c.label} <span className="font-normal text-muted">· {c.points}/{c.max_points}</span>
                  </p>
                  <p className="break-words text-muted">{c.detail}</p>
                  {c.fix && <p className="mt-0.5 break-words">{c.fix}</p>}
                </div>
              </li>
            ))}
          </ul>
          {(s.keywords.matched.length > 0 || s.keywords.missing.length > 0) && (
            <div className="mt-4">
              <h3 className="text-sm font-extrabold">Keywords from the posting</h3>
              <ul className="mt-2 flex flex-wrap gap-1.5" aria-label="Keywords">
                {s.keywords.matched.map((k) => <Chip key={"m" + k} hit text={k} />)}
                {s.keywords.missing.map((k) => <Chip key={"x" + k} text={k} />)}
              </ul>
              <p className="mt-2 text-xs text-muted">Green: in your resume. Grey: missing. Only add the ones that are true for you.</p>
            </div>
          )}
          <Button size="sm" className="mt-3" onClick={() => setRun("")}>
            Score again
          </Button>
        </div>
      )}
    </section>
  );
}

function Chip({ text, hit }: { text: string; hit?: boolean }) {
  return (
    <li className={cn("rounded-full px-2.5 py-0.5 text-xs font-semibold", hit ? "bg-offer-soft text-offer" : "bg-sunk text-muted")}>
      <span className="sr-only">{hit ? "Matched: " : "Missing: "}</span>
      {text}
    </li>
  );
}
