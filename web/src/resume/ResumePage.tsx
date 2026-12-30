// Resume import: upload PDF / Word / LinkedIn PDF or paste text, then turn it into evidence to confirm.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { FileText, Sparkles, Trash2, Upload } from "lucide-react";
import { useRef, useState, type DragEvent, type FormEvent } from "react";
import { Link } from "react-router";
import { api, unwrap, type ResumeSummary } from "../api/client";
import { Field, TextArea } from "../components/Field";
import { PageHead } from "../components/Layout";
import { StateView } from "../components/StateView";
import { aiHeaders, providerName, useAiSettings } from "../lib/ai";
import { cn } from "../lib/cn";
import { ago } from "../lib/stages";
import { Button } from "../ui/Button";
import { WritingCheck } from "./WritingCheck";
import { AiNote } from "../components/AiNote";

const SOURCE: Record<ResumeSummary["source"], string> = { pdf: "PDF", docx: "Word", linkedin_pdf: "LinkedIn PDF", text: "Pasted text" };
const MAX = 5 * 1024 * 1024;

export function ResumePage() {
  const qc = useQueryClient();
  const resumes = useQuery({ queryKey: ["resumes"], queryFn: () => unwrap(api.GET("/api/resumes")) });
  const [adding, setAdding] = useState(false);
  const added = () => (qc.invalidateQueries({ queryKey: ["resumes"] }), setAdding(false));

  return (
    <>
      <PageHead title="Resume" sub="Add your resume once. We turn it into evidence you confirm, then tailor it to each job.">
        {!adding && resumes.data && resumes.data.length > 0 && (
          <Button variant="primary" onClick={() => setAdding(true)}>
            <Upload size={17} aria-hidden="true" /> Add another
          </Button>
        )}
      </PageHead>
      <StateView query={resumes}>
        {(list) => (
          <div className="flex max-w-3xl flex-col gap-5">
            {(adding || list.length === 0) && <AddResume onDone={added} onCancel={list.length ? () => setAdding(false) : undefined} />}
            {list.map((r) => (
              <ResumeCard key={r.id} resume={r} />
            ))}
          </div>
        )}
      </StateView>
    </>
  );
}

function AddResume({ onDone, onCancel }: { onDone(): void; onCancel?(): void }) {
  const [tab, setTab] = useState<"file" | "text">("file");
  const [name, setName] = useState("");
  const [text, setText] = useState("");
  const [over, setOver] = useState(false);
  const [tooBig, setTooBig] = useState(false);
  const input = useRef<HTMLInputElement>(null);
  const upload = useMutation({
    mutationFn: (body: FormData | { name: string; text: string }) =>
      body instanceof FormData
        ? unwrap(api.POST("/api/resumes", { body: body as never, bodySerializer: (b) => b as unknown as FormData }))
        : unwrap(api.POST("/api/resumes", { body })),
    onSuccess: onDone,
  });
  const send = (file?: File) => {
    if (!file) return;
    setTooBig(file.size > MAX);
    if (file.size > MAX) return upload.reset();
    const fd = new FormData();
    fd.append("file", file);
    upload.mutate(fd);
  };
  const drop = (e: DragEvent) => (e.preventDefault(), setOver(false), send(e.dataTransfer.files[0]));
  const paste = (e: FormEvent) => (e.preventDefault(), upload.mutate({ name: name.trim() || "Pasted resume", text }));

  return (
    <section className="card p-5" aria-labelledby="add-resume-h">
      <h2 id="add-resume-h" className="mb-3 text-lg font-extrabold">
        Add your resume
      </h2>
      <div role="tablist" aria-label="How to add" className="mb-4 inline-flex rounded-xl border border-line bg-sunk p-0.5">
        {(["file", "text"] as const).map((t) => (
          <button key={t} role="tab" type="button" aria-selected={tab === t} onClick={() => (setTab(t), setTooBig(false), upload.reset())}
            className={cn("min-h-9 rounded-[10px] px-4 text-sm font-semibold text-muted", tab === t && "bg-surface text-ink shadow-sm")}>
            {t === "file" ? "Upload a file" : "Paste text"}
          </button>
        ))}
      </div>
      {tab === "file" ? (
        <div
          onDragOver={(e) => (e.preventDefault(), setOver(true))}
          onDragLeave={() => setOver(false)}
          onDrop={drop}
          className={cn("flex flex-col items-center gap-3 rounded-(--radius-card) border-2 border-dashed border-line-strong p-8 text-center", over && "border-brand bg-brand-soft")}
        >
          <FileText size={32} className="text-brand-text" aria-hidden="true" />
          <p className="font-semibold">Drop your resume here</p>
          <p className="text-sm text-muted">PDF, Word (.docx), or LinkedIn's "Save to PDF". Up to 5 MB, English only. We keep the text, not the file.</p>
          <input ref={input} type="file" accept=".pdf,.docx,application/pdf,application/vnd.openxmlformats-officedocument.wordprocessingml.document" className="sr-only" aria-label="Choose resume file" onChange={(e) => send(e.target.files?.[0])} />
          <Button variant="primary" onClick={() => input.current?.click()} disabled={upload.isPending}>
            <Upload size={17} aria-hidden="true" /> {upload.isPending ? "Reading…" : "Choose file"}
          </Button>
        </div>
      ) : (
        <form onSubmit={paste} className="flex flex-col gap-4">
          <Field label="Name" placeholder="e.g. Backend resume 2026" maxLength={200} value={name} onChange={(e) => setName(e.target.value)} />
          <TextArea label="Resume text" required rows={12} maxLength={100000} value={text} onChange={(e) => setText(e.target.value)} />
          <Button type="submit" variant="primary" className="self-start" disabled={upload.isPending || !text.trim()}>
            {upload.isPending ? "Saving…" : "Save resume"}
          </Button>
        </form>
      )}
      {(tooBig || upload.error) && (
        <p role="alert" className="mt-3 text-danger">
          {tooBig ? "That file is over 5 MB. Save a smaller copy, or paste the text." : upload.error?.message}
        </p>
      )}
      {onCancel && (
        <Button variant="ghost" className="mt-3" onClick={onCancel}>
          Cancel
        </Button>
      )}
    </section>
  );
}

function ResumeCard({ resume }: { resume: ResumeSummary }) {
  const qc = useQueryClient();
  const [ai] = useAiSettings();
  const [open, setOpen] = useState(false);
  const full = useQuery({ queryKey: ["resumes", resume.id], queryFn: () => unwrap(api.GET("/api/resumes/{id}", { params: { path: { id: resume.id } } })), enabled: open });
  const extract = useMutation({
    mutationFn: () => unwrap(api.POST("/api/resumes/{id}/extract", { params: { path: { id: resume.id } }, headers: aiHeaders(ai) })),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["evidence"] }),
  });
  const remove = useMutation({
    mutationFn: () => unwrap(api.DELETE("/api/resumes/{id}", { params: { path: { id: resume.id } } })),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["resumes"] }),
  });
  const needsKey = ai.provider !== "builtin" && ai.provider !== "off" && !ai.key;

  return (
    <article className="card p-5" aria-label={resume.name}>
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="min-w-0">
          <h2 className="break-words text-lg font-extrabold">{resume.name}</h2>
          <p className="text-sm text-muted">
            {SOURCE[resume.source]} · added {ago(resume.created_at)}
          </p>
        </div>
        <Button size="sm" variant="ghost" aria-label={`Delete ${resume.name}`} onClick={() => confirm(`Delete "${resume.name}"? Evidence you already created stays.`) && remove.mutate()}>
          <Trash2 size={16} aria-hidden="true" />
        </Button>
      </div>

      <details className="mt-3" onToggle={(e) => setOpen((e.target as HTMLDetailsElement).open)}>
        <summary className="text-sm font-semibold text-muted">Show the text we read</summary>
        <pre className="mt-2 max-h-80 overflow-auto whitespace-pre-wrap break-words rounded-xl bg-sunk p-3 font-sans text-sm">{full.data?.text ?? "Loading…"}</pre>
      </details>

      <div className="mt-4 rounded-xl border border-line p-4">
        <h3 className="flex items-center gap-2 font-extrabold">
          <Sparkles size={17} className="text-brand-text" aria-hidden="true" /> Turn into evidence
        </h3>
        {extract.data ? (
          <p className="mt-1" role="status">
            Added {extract.data.created.length} item{extract.data.created.length === 1 ? "" : "s"} to your evidence as unconfirmed
            {extract.data.skipped > 0 && `, and left out ${extract.data.skipped} the AI couldn't back up with your resume text`}.{" "}
            <Link to="/evidence" className="link font-semibold">Review and confirm them</Link>
          </p>
        ) : ai.provider === "off" ? (
          <p className="mt-1 text-sm text-muted">AI is off. Turn it on in <Link to="/settings" className="link">Settings</Link>, or add evidence by hand.</p>
        ) : needsKey ? (
          <p className="mt-1 text-sm">Add your API key in <Link to="/settings" className="link font-semibold">Settings</Link>, or switch to Offerbase free AI.</p>
        ) : (
          <>
            <p className="mt-1 text-sm text-muted">
              AI pulls out your roles, achievements, projects, skills and education, using only what this resume says. You confirm each one before it's used.
            </p>
            <AiNote>Sends this resume's text to {providerName(ai)}.</AiNote>
            <Button variant="primary" className="mt-3" onClick={() => extract.mutate()} disabled={extract.isPending}>
              {extract.isPending ? "Reading your resume…" : "Turn into evidence"}
            </Button>
          </>
        )}
        {extract.error && (
          <p role="alert" className="mt-2 text-sm text-danger">
            {extract.error.message}
          </p>
        )}
      </div>
      <WritingCheck resumeId={resume.id} />
    </article>
  );
}
