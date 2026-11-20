// Cover letter and interview prep for this job, both built from verified evidence. Nothing is stored.
import { useMutation, useQuery } from "@tanstack/react-query";
import { Copy, Download, MessagesSquare } from "lucide-react";
import { useState } from "react";
import { Link } from "react-router";
import { api, unwrap, type Job } from "../api/client";
import { aiHeaders, providerName, useAiSettings } from "../lib/ai";
import { cn } from "../lib/cn";
import { Button } from "../ui/Button";

export function PrepCard({ job }: { job: Job }) {
  const [ai] = useAiSettings();
  const [tab, setTab] = useState<"letter" | "prep">("letter");
  const evidence = useQuery({ queryKey: ["evidence", "", ""], queryFn: () => unwrap(api.GET("/api/evidence", {})) });
  const opts = { params: { path: { id: job.id } }, headers: aiHeaders(ai) };
  const letter = useMutation({ mutationFn: () => unwrap(api.POST("/api/jobs/{id}/cover-letter", opts)) });
  const prep = useMutation({ mutationFn: () => unwrap(api.POST("/api/jobs/{id}/interview-prep", opts)) });
  const [copied, setCopied] = useState(false);
  if (ai.provider === "off") return null;

  const titles = new Map((evidence.data ?? []).map((e) => [e.id, e.title]));
  const verified = (evidence.data ?? []).filter((e) => e.verified).length;
  const needsKey = ai.provider !== "builtin" && !ai.key;
  const run = tab === "letter" ? letter : prep;
  const letterText = letter.data?.paragraphs.map((p) => p.text).join("\n\n") ?? "";
  const download = () => {
    const a = document.createElement("a");
    a.href = URL.createObjectURL(new Blob([letterText], { type: "text/plain" }));
    a.download = `Cover letter - ${job.company}.txt`;
    a.click();
    URL.revokeObjectURL(a.href);
  };

  return (
    <section aria-labelledby="prep-h" className="card p-5">
      <h2 id="prep-h" className="mb-3 flex items-center gap-2 text-lg font-extrabold">
        <MessagesSquare size={18} className="text-brand-text" aria-hidden="true" /> Apply and prepare
      </h2>
      <div role="tablist" aria-label="Apply and prepare" className="mb-3 inline-flex rounded-xl border border-line bg-sunk p-0.5">
        {([["letter", "Cover letter"], ["prep", "Interview prep"]] as const).map(([k, label]) => (
          <button key={k} role="tab" type="button" aria-selected={tab === k} onClick={() => setTab(k)}
            className={cn("min-h-9 rounded-[10px] px-3 text-sm font-semibold text-muted", tab === k && "bg-surface text-ink shadow-sm")}>
            {label}
          </button>
        ))}
      </div>

      {tab === "letter" && letter.data ? (
        <div className="text-sm">
          {letter.data.dropped > 0 && <p className="mb-3 rounded-xl bg-sunk px-3 py-2 text-xs text-muted">Left out {letter.data.dropped} paragraph{letter.data.dropped === 1 ? "" : "s"} that couldn't be traced to your verified evidence.</p>}
          {letter.data.paragraphs.map((p, i) => (
            <div key={i} className="mb-3">
              <p className="whitespace-pre-wrap break-words">{p.text}</p>
              {p.evidence_ids.length > 0 && <p className="mt-0.5 text-xs text-muted">From: {p.evidence_ids.map((id) => titles.get(id) ?? "evidence").join(" · ")}</p>}
            </div>
          ))}
          <div className="flex flex-wrap gap-2">
            <Button size="sm" variant="primary" onClick={() => navigator.clipboard?.writeText(letterText).then(() => setCopied(true))}>
              <Copy size={15} aria-hidden="true" /> {copied ? "Copied" : "Copy"}
            </Button>
            <Button size="sm" onClick={download}>
              <Download size={15} aria-hidden="true" /> Download
            </Button>
            <Button size="sm" variant="ghost" onClick={() => (letter.reset(), setCopied(false))}>New draft</Button>
          </div>
          <p className="mt-3 text-xs text-muted">Drafted with {letter.data.model}. Read it and make it yours before you send it.</p>
        </div>
      ) : tab === "prep" && prep.data ? (
        <div className="text-sm">
          <ol className="flex list-decimal flex-col gap-3 pl-5">
            {prep.data.questions.map((q, i) => (
              <li key={i} className="break-words">
                <p className="font-semibold">{q.question}</p>
                <p className="text-muted">{q.why}</p>
                <p className={cn("mt-0.5 text-xs", q.evidence_ids.length ? "text-offer" : "text-brand-text")}>
                  {q.evidence_ids.length ? `Answer with: ${q.evidence_ids.map((id) => titles.get(id) ?? "evidence").join(" · ")}` : "No story in your evidence yet. Prepare one."}
                </p>
              </li>
            ))}
          </ol>
          <Button size="sm" variant="ghost" className="mt-3" onClick={() => prep.reset()}>New questions</Button>
        </div>
      ) : !job.description ? (
        <p className="text-sm">Add the job description first.</p>
      ) : evidence.isSuccess && verified === 0 ? (
        <p className="text-sm"><Link to="/evidence" className="link font-semibold">Verify some evidence</Link> first.</p>
      ) : needsKey ? (
        <p className="text-sm">Add your API key in <Link to="/settings" className="link font-semibold">Settings</Link>, or switch to Offerbase free AI.</p>
      ) : (
        <>
          <p className="text-sm text-muted">
            {tab === "letter"
              ? "A short, plain letter built from your verified evidence. Paragraphs that can't be traced are left out."
              : "Questions this employer is likely to ask, and which of your stories answers each one."}
          </p>
          <p className="mt-3 rounded-xl bg-sunk px-3 py-2 text-xs text-muted">Sends this job description, your name and headline, and your {verified} verified evidence items to {providerName(ai)}.</p>
          <Button variant="primary" className="mt-3 w-full" onClick={() => run.mutate()} disabled={run.isPending}>
            {run.isPending ? "Working…" : tab === "letter" ? "Draft a cover letter" : "Prepare me"}
          </Button>
        </>
      )}
      {run.error && (
        <p role="alert" className="mt-3 text-sm text-danger">
          {run.error.message}
        </p>
      )}
    </section>
  );
}
