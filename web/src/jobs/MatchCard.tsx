// "How well do I match?" — requirements from the job mapped to the candidate's verified evidence.
import { useMutation, useQuery } from "@tanstack/react-query";
import { CircleCheck, CircleDashed, Sparkles } from "lucide-react";
import { Link } from "react-router";
import { api, unwrap, type Job } from "../api/client";
import { aiHeaders, providerName, useAiSettings } from "../lib/ai";
import { cn } from "../lib/cn";
import { Button } from "../ui/Button";
import { AiNote } from "../components/AiNote";

export function MatchCard({ job }: { job: Job }) {
  const [ai] = useAiSettings();
  const evidence = useQuery({ queryKey: ["evidence", "", ""], queryFn: () => unwrap(api.GET("/api/evidence", {})) });
  const match = useMutation({
    mutationFn: () => unwrap(api.POST("/api/jobs/{id}/match", { params: { path: { id: job.id } }, headers: aiHeaders(ai) })),
  });
  if (ai.provider === "off") return null;

  const titles = new Map((evidence.data ?? []).map((e) => [e.id, e.title]));
  const verified = (evidence.data ?? []).filter((e) => e.verified).length;
  const needsKey = ai.provider !== "builtin" && !ai.key;
  const m = match.data;

  return (
    <section aria-labelledby="match-h" className="card p-5">
      <h2 id="match-h" className="mb-1 flex items-center gap-2 text-lg font-extrabold">
        <Sparkles size={18} className="text-brand-text" aria-hidden="true" /> Your match
      </h2>
      {!m && (
        <>
          <p className="text-sm text-muted">
            Compares this job with your verified evidence and flags where it couldn't find a match. Review the suggested links before relying on them.
          </p>
          {!job.description ? (
            <p className="mt-3 text-sm">Add the job description first.</p>
          ) : evidence.isSuccess && verified === 0 ? (
            <p className="mt-3 text-sm">
              <Link to="/evidence" className="link font-semibold">Verify some evidence</Link> first, so there's something to match.
            </p>
          ) : needsKey ? (
            <p className="mt-3 text-sm">
              Add your API key in <Link to="/settings" className="link font-semibold">Settings</Link>, or switch to Offerbase free AI.
            </p>
          ) : (
            <>
              <AiNote>
                Sends this job description and your {verified} verified evidence item{verified === 1 ? "" : "s"} to {providerName(ai)}.
              </AiNote>
              <Button variant="primary" className="mt-3 w-full" onClick={() => match.mutate()} disabled={match.isPending}>
                {match.isPending ? "Checking…" : "Check my match"}
              </Button>
            </>
          )}
          {match.error && (
            <p role="alert" className="mt-3 text-sm text-danger">
              {match.error.message}
            </p>
          )}
        </>
      )}
      {m && (
        <div aria-live="polite">
          <p className="mt-2 flex items-baseline gap-2">
            <span className="text-4xl font-extrabold">{m.score}%</span>
            <span className="text-sm text-muted">weighted evidence match</span>
          </p>
          {m.summary && <p className="mt-2 text-sm">{m.summary}</p>}
          <ul className="mt-4 flex flex-col gap-3">
            {m.requirements.filter((r) => !r.soft).map((r) => {
              const hit = r.evidence_ids.length > 0;
              return (
                <li key={r.text} className="flex gap-2.5 text-sm">
                  {hit ? <CircleCheck size={18} className="mt-0.5 shrink-0 text-offer" aria-label="Backed" /> : <CircleDashed size={18} className="mt-0.5 shrink-0 text-muted" aria-label="Gap" />}
                  <div className="min-w-0">
                    <p className={cn("break-words", r.must_have && "font-semibold")}>
                      {r.text}
                      {r.must_have && <span className="ml-1.5 whitespace-nowrap rounded-md bg-sunk px-1.5 py-0.5 text-xs font-bold text-muted">must-have</span>}
                    </p>
                    {hit ? (
                      <p className="mt-0.5 break-words text-muted">From: {r.evidence_ids.map((id) => titles.get(id) ?? "evidence").join(" · ")}</p>
                    ) : (
                      <p className="mt-0.5 text-muted">No checked evidence link. Review the requirement and add evidence if you have it.</p>
                    )}
                  </div>
                </li>
              );
            })}
          </ul>
          {m.requirements.some((r) => r.soft) && (
            <div className="mt-4 rounded-xl bg-sunk p-3 text-sm">
              <p className="font-semibold">Show these in your interviews</p>
              <p className="text-muted">{m.requirements.filter((r) => r.soft).map((r) => r.text).join(" · ")}</p>
              <p className="mt-1 text-xs text-muted">Traits a resume can't prove, so they don't count toward the score.</p>
            </div>
          )}
          <p className="mt-4 text-xs text-muted">Checked with {m.model}. The score reflects AI-checked evidence links. Must-haves count double. This is a guide, not a hiring prediction.</p>
          <Button size="sm" className="mt-3" onClick={() => match.reset()}>
            Check again
          </Button>
        </div>
      )}
    </section>
  );
}
