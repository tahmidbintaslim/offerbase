import { useEffect, useId, useRef, useState, type FormEvent } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Link2, Plus, X } from "lucide-react";
import { useNavigate } from "react-router";
import { api, ApiError, type Job } from "../api/client";
import { Field, TextArea } from "../components/Field";
import { Button } from "../ui/Button";

const BLANK = { title: "", company: "", url: "", location: "", description: "" };

// The page can render more than one "Add job" button; only the first one to mount takes the import.
let importClaimed = false;

/** A job captured by the browser extension, if one is waiting (see main.tsx). Read once. */
function takeImport(): typeof BLANK | null {
  try {
    const raw = sessionStorage.getItem("offerbase-import");
    if (!raw) return null;
    sessionStorage.removeItem("offerbase-import");
    const j = JSON.parse(raw) as Partial<Record<keyof typeof BLANK, unknown>>;
    const str = (x: unknown, n: number) => (typeof x === "string" ? x.slice(0, n) : "");
    return { title: str(j.title, 200), company: str(j.company, 200), url: str(j.url, 2000), location: str(j.location, 200), description: str(j.description, 100000) };
  } catch {
    return null;
  }
}

/** "Add job" button + dialog. A URL that is already saved opens the existing job instead of duplicating it. */
export function AddJob({ defaultOpen = false, label = "Add job" }: { defaultOpen?: boolean; label?: string }) {
  const titleId = useId();
  const qc = useQueryClient();
  const navigate = useNavigate();
  const [open, setOpen] = useState(defaultOpen);
  const [v, setV] = useState(BLANK);
  useEffect(() => {
    if (importClaimed) return;
    const job = takeImport();
    if (!job) return;
    importClaimed = true;
    setV(job);
    setOpen(true);
  }, []);
  const ref = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    const d = ref.current;
    if (!d) return;
    if (open && !d.open) d.showModal?.() ?? d.setAttribute("open", ""); // jsdom has no showModal
    if (!open && d.open) d.close?.() ?? d.removeAttribute("open");
  }, [open]);
  const save = useMutation({
    mutationFn: async (body: typeof BLANK) => {
      const { data, error, response } = await api.POST("/api/jobs", { body });
      if (!data) throw new ApiError(response.status, (error as { error?: string })?.error ?? "Could not save job");
      return { job: data as Job, created: response.status === 201 };
    },
    onSuccess: ({ job, created }) => {
      qc.invalidateQueries({ queryKey: ["jobs"] });
      setOpen(false);
      setV(BLANK);
      if (!created) navigate(`/jobs/${job.id}?already=1`);
    },
  });
  // Paste a link → the server fetches the posting and saves the job, then we open it.
  const [link, setLink] = useState("");
  const titleRef = useRef<HTMLDivElement>(null);
  const importJob = useMutation({
    mutationFn: async (url: string) => {
      const { data, error, response } = await api.POST("/api/jobs/import", { body: { url } });
      if (!data) throw new ApiError(response.status, (error as { error?: string })?.error ?? "Could not import that link");
      return data as Job;
    },
    onSuccess: (job) => {
      qc.invalidateQueries({ queryKey: ["jobs"] });
      setOpen(false);
      setLink("");
      navigate(`/jobs/${job.id}`);
    },
    // We couldn't read it, but the link is still worth keeping: carry on by hand from there.
    onError: (_err, url) => {
      setV((cur) => ({ ...cur, url }));
      titleRef.current?.querySelector("input")?.focus();
    },
  });
  const set = (k: keyof typeof BLANK) => (e: { target: { value: string } }) => setV({ ...v, [k]: e.target.value });
  const submit = (e: FormEvent) => (e.preventDefault(), save.mutate(v));

  return (
    <>
      <Button variant="primary" onClick={() => setOpen(true)}>
        <Plus size={18} aria-hidden="true" />
        {label}
      </Button>
      {/* Native <dialog>: focus trap, Esc and backdrop come from the browser, with no injected styles (CSP). */}
      <dialog
        ref={ref}
        aria-labelledby={titleId}
        onClose={() => setOpen(false)}
        onClick={(e) => e.target === ref.current && setOpen(false)}
        className="card m-auto w-[calc(100vw-1.5rem)] max-w-xl p-0 text-ink shadow-(--shadow-pop) backdrop:bg-ink/40"
      >
        {open && <div className="p-5 md:p-6">
          <div className="mb-4 flex items-center justify-between">
            <h2 id={titleId} className="text-xl font-extrabold">
              Add a job
            </h2>
            <Button variant="ghost" size="icon" aria-label="Close" onClick={() => setOpen(false)}>
              <X size={18} aria-hidden="true" />
            </Button>
          </div>
          <form onSubmit={(e) => (e.preventDefault(), importJob.mutate(link.trim()))} className="mb-5 flex flex-col gap-2 rounded-(--radius-card) bg-brand-soft p-4">
            <Field
              label="Paste a job link"
              type="url"
              required
              placeholder="https://boards.greenhouse.io/…"
              value={link}
              onChange={(e) => setLink(e.target.value)}
              hint="We read the posting and fill in the title, company, pay and description. Works with Greenhouse, Lever, Ashby and most company career pages. English postings only."
              autoFocus
            />
            {importJob.isError && (
              <p role="alert" className="text-sm text-danger">
                {importJob.error.message}
              </p>
            )}
            <Button type="submit" variant="primary" className="self-start" disabled={importJob.isPending}>
              <Link2 size={17} aria-hidden="true" /> {importJob.isPending ? "Reading the posting…" : "Get job details"}
            </Button>
          </form>
          <p className="mb-3 text-sm font-semibold text-muted">Or type it in</p>
          <form onSubmit={submit} className="flex flex-col gap-4">
            <div ref={titleRef} className="grid gap-4 sm:grid-cols-2">
              <Field label="Job title" required maxLength={200} value={v.title} onChange={set("title")} />
              <Field label="Company" required maxLength={200} value={v.company} onChange={set("company")} />
            </div>
            <div className="grid gap-4 sm:grid-cols-2">
              <Field label="Posting link" type="url" placeholder="https://" value={v.url} onChange={set("url")} />
              <Field label="Location" maxLength={200} placeholder="Remote, Berlin…" value={v.location} onChange={set("location")} />
            </div>
            <TextArea label="Description" maxLength={100000} value={v.description} onChange={set("description")} hint="Paste the full posting so you keep it after the listing closes." />
            {save.isError && (
              <p role="alert" className="text-danger">
                {save.error.message}
              </p>
            )}
            <div className="sticky bottom-0 -mx-5 -mb-5 flex justify-end gap-2 border-t border-line bg-surface px-5 py-3 md:-mx-6 md:-mb-6 md:px-6">
              <Button onClick={() => setOpen(false)}>Cancel</Button>
              <Button type="submit" variant="primary" disabled={save.isPending}>
                Save job
              </Button>
            </div>
          </form>
        </div>}
      </dialog>
    </>
  );
}
