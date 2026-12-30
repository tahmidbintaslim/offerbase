import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft, ExternalLink, Pencil, Star, Trash2 } from "lucide-react";
import { Link, useNavigate, useParams, useSearchParams } from "react-router";
import { api, STATUSES, unwrap, type Job, type Status } from "../api/client";
import { Field, Select, TextArea } from "../components/Field";
import { StateView } from "../components/StateView";
import { cn } from "../lib/cn";
import { useApps, useMove } from "../lib/data";
import { statusLabel } from "../lib/stages";
import { useTitle } from "../lib/title";
import { Button } from "../ui/Button";
import { CompanyAvatar } from "../ui/CompanyAvatar";
import { StageChip } from "../ui/StageChip";
import { AtsCard } from "./AtsCard";
import { MatchCard } from "./MatchCard";
import { PrepCard } from "./PrepCard";
import { TailorCard } from "./TailorCard";
import { NextStep } from "./NextStep";
import { Notes } from "./Notes";

const PREVIEW = 600;

export function JobDetail() {
  const { id = "" } = useParams();
  const job = useQuery({ queryKey: ["jobs", id], queryFn: () => unwrap(api.GET("/api/jobs/{id}", { params: { path: { id } } })) });
  return (
    <>
      <Link to="/tracker" className="mb-4 inline-flex min-h-8 items-center gap-1 text-sm font-semibold text-muted no-underline hover:text-ink">
        <ArrowLeft size={16} aria-hidden="true" />
        Tracker
      </Link>
      <StateView query={job}>{(j) => <JobView job={j} />}</StateView>
    </>
  );
}

type JobPatch = Partial<Pick<Job, "title" | "company" | "description" | "location" | "url" | "salary_min" | "salary_max" | "salary_currency" | "deadline" | "excitement" | "notes">>;

function JobView({ job }: { job: Job }) {
  const [writing, setWriting] = useState(0); // each press of "Add description" opens the editor again
  const qc = useQueryClient();
  const navigate = useNavigate();
  const [params] = useSearchParams();
  const apps = useApps();
  const app = apps.data?.find((a) => a.job_id === job.id);
  const status: Status = app?.status ?? "saved";
  const move = useMove();
  useTitle(`${job.title} at ${job.company}`);
  const patch = useMutation({
    mutationFn: (body: JobPatch) => unwrap(api.PATCH("/api/jobs/{id}", { params: { path: { id: job.id } }, body })),
    onSuccess: (j) => {
      qc.setQueryData(["jobs", job.id], j);
      qc.invalidateQueries({ queryKey: ["jobs"], exact: true });
    },
  });
  const history = useQuery({
    queryKey: ["applications", app?.id],
    enabled: !!app?.id,
    queryFn: () => unwrap(api.GET("/api/applications/{id}", { params: { path: { id: app!.id } } })),
  });
  const remove = useMutation({
    mutationFn: () => unwrap(api.DELETE("/api/jobs/{id}", { params: { path: { id: job.id } } })),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["jobs"] });
      qc.invalidateQueries({ queryKey: ["applications"] });
      navigate("/tracker");
    },
  });
  return (
    <article className="flex flex-col gap-5">
      {params.has("already") && <p className="rounded-xl border border-line bg-sunk px-4 py-2 text-sm">You already saved this job. Here it is.</p>}
      <header className="flex flex-wrap items-start gap-4">
        <CompanyAvatar name={job.company} size="lg" />
        <div className="min-w-0 flex-1">
          <h1 className="break-words text-2xl font-extrabold md:text-3xl">{job.title}</h1>
          <p className="mt-1 break-words text-muted">
            {job.company}
            {job.location && ` · ${job.location}`}
            {job.url && (
              <>
                {" · "}
                <a href={job.url} target="_blank" rel="noopener noreferrer" className="link inline-flex items-center gap-1">
                  Original posting
                  <ExternalLink size={13} aria-hidden="true" />
                  <span className="sr-only">(opens in a new tab)</span>
                </a>
              </>
            )}
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Select
            hideLabel
            label="Stage"
            value={status}
            onChange={(e) => move.mutate({ row: { job, app, status }, status: e.target.value as Status })}
            className="min-h-9 w-auto py-1"
          >
            {STATUSES.map((s) => (
              <option key={s} value={s}>
                {statusLabel(s)}
              </option>
            ))}
          </Select>
        </div>
      </header>

      {status !== "rejected" && status !== "withdrawn" && <NextStep row={{ job, app, status }} />}

      <div className="grid gap-5 lg:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]">
        <div className="flex min-w-0 flex-col gap-5">
          <section aria-labelledby="notes-h" className="card p-5">
            <h2 id="notes-h" className="mb-3 text-lg font-extrabold">Notes</h2>
            <Notes initial={job.notes as never} onSave={(doc) => patch.mutateAsync({ notes: doc as never })} />
          </section>

          <Description key={writing} start={writing > 0} text={job.description} saving={patch.isPending} onSave={(description) => patch.mutateAsync({ description })} />
        </div>

        <div className="flex min-w-0 flex-col gap-5">
          {job.description ? (
            <>
              <MatchCard job={job} />
              <AtsCard job={job} />
              <TailorCard job={job} />
              <PrepCard job={job} />
            </>
          ) : (
            <section aria-labelledby="help-h" className="card p-5">
              <h2 id="help-h" className="mb-3 text-lg font-extrabold">Match, resume and interview help</h2>
              <Button onClick={() => setWriting((n) => n + 1)}>Add description</Button>
            </section>
          )}
          <Details job={job} saving={patch.isPending} error={patch.error?.message} onSave={(b) => patch.mutate(b)} />
          <section aria-labelledby="hist-h" className="card p-5">
            <h2 id="hist-h" className="mb-3 text-lg font-extrabold">History</h2>
            {!app ? (
              <p className="text-muted">Saved {new Date(job.created_at).toLocaleDateString("en", { day: "numeric", month: "short", year: "numeric" })}. Move it to Applied when you apply.</p>
            ) : (
              <ol className="flex flex-col gap-3">
                {(history.data?.events ?? []).map((ev, i) => (
                  <li key={i} className="flex items-center justify-between gap-3">
                    <StageChip status={ev.to_status} />
                    <time className="text-sm text-muted" dateTime={ev.at}>
                      {new Date(ev.at).toLocaleDateString("en", { day: "numeric", month: "short", year: "numeric" })}
                    </time>
                  </li>
                ))}
              </ol>
            )}
          </section>
          {remove.isError && <p role="alert" className="text-danger">{remove.error.message}</p>}
          <Button variant="danger" className="self-start" disabled={remove.isPending} onClick={() => confirm(`Delete "${job.title}" and its history?`) && remove.mutate()}>
            <Trash2 size={17} aria-hidden="true" />
            Delete job
          </Button>
        </div>
      </div>
    </article>
  );
}

function Description({ start, text, saving, onSave }: { start: boolean; text: string; saving: boolean; onSave(text: string): Promise<unknown> }) {
  const [expanded, setExpanded] = useState(false);
  const [draft, setDraft] = useState<string | null>(start && !text ? "" : null);
  const [error, setError] = useState("");
  const long = text.length > PREVIEW;
  const submit = (e: FormEvent) => {
    e.preventDefault();
    setError("");
    onSave(draft ?? "").then(() => setDraft(null), (err: Error) => setError(err.message));
  };
  return (
    <section aria-labelledby="desc-h" className="card p-5">
      <div className="mb-3 flex items-center justify-between gap-3">
        <h2 id="desc-h" className="text-lg font-extrabold">Description</h2>
        {text && draft === null && (
          <Button size="sm" variant="ghost" onClick={() => setDraft(text)}>
            <Pencil size={15} aria-hidden="true" /> Edit<span className="sr-only"> description</span>
          </Button>
        )}
      </div>
      {draft !== null ? (
        <form onSubmit={submit} className="flex flex-col gap-3">
          <TextArea label="Job description" rows={14} maxLength={100000} autoFocus value={draft} onChange={(e) => setDraft(e.target.value)} />
          {error && <p role="alert" className="text-danger">{error}</p>}
          <div className="flex gap-2">
            <Button type="submit" variant="primary" disabled={saving}>Save description</Button>
            <Button onClick={() => setDraft(null)}>Cancel</Button>
          </div>
        </form>
      ) : text ? (
        <>
          <p className="whitespace-pre-wrap break-words" data-testid="description">
            {long && !expanded ? text.slice(0, PREVIEW) + "…" : text}
          </p>
          {long && (
            <Button size="sm" className="mt-3" aria-expanded={expanded} onClick={() => setExpanded(!expanded)}>
              {expanded ? "Show less" : "Show more"}
            </Button>
          )}
        </>
      ) : (
        <>
          <Button onClick={() => setDraft("")}>Paste the posting</Button>
        </>
      )}
    </section>
  );
}

function Details({ job, saving, error, onSave }: { job: Job; saving: boolean; error?: string; onSave(b: JobPatch): void }) {
  const [v, setV] = useState({
    salary_min: job.salary_min?.toString() ?? "",
    salary_max: job.salary_max?.toString() ?? "",
    salary_currency: job.salary_currency ?? "",
    deadline: job.deadline ?? "",
    title: job.title,
    company: job.company,
    location: job.location,
    url: job.url,
  });
  const num = (s: string) => (s.trim() === "" ? null : Number(s));
  const submit = (e: FormEvent) => {
    e.preventDefault();
    onSave({ ...v, salary_min: num(v.salary_min), salary_max: num(v.salary_max), salary_currency: v.salary_currency.toUpperCase(), deadline: v.deadline || null });
  };
  const set = (k: keyof typeof v) => (e: { target: { value: string } }) => setV({ ...v, [k]: e.target.value });
  return (
    <section aria-labelledby="details-h" className="card p-5">
      <h2 id="details-h" className="mb-3 text-lg font-extrabold">Details</h2>
      <fieldset className="mb-4">
        <legend className="label mb-1">How excited are you?</legend>
        <div className="flex gap-1">
          {[1, 2, 3, 4, 5].map((n) => (
            <button
              key={n}
              type="button"
              aria-label={`${n} of 5`}
              aria-pressed={job.excitement === n}
              onClick={() => onSave({ excitement: job.excitement === n ? null : n })}
              className="inline-flex size-9 items-center justify-center rounded-lg hover:bg-sunk"
            >
              <Star size={20} aria-hidden="true" className={cn((job.excitement ?? 0) >= n ? "fill-sun text-sun" : "text-line-strong")} />
            </button>
          ))}
        </div>
      </fieldset>
      <form onSubmit={submit} className="flex flex-col gap-3">
        <Field label="Job title" required maxLength={200} value={v.title} onChange={set("title")} />
        <Field label="Company" required maxLength={200} value={v.company} onChange={set("company")} />
        <div className="grid grid-cols-[1fr_1fr_5rem] gap-2">
          <Field label="Pay from" type="number" min={0} inputMode="numeric" value={v.salary_min} onChange={set("salary_min")} />
          <Field label="Pay to" type="number" min={0} inputMode="numeric" value={v.salary_max} onChange={set("salary_max")} />
          <Field label="Currency" maxLength={3} placeholder="USD" value={v.salary_currency} onChange={set("salary_currency")} />
        </div>
        <Field label="Apply by" type="date" value={v.deadline} onChange={set("deadline")} />
        <Field label="Location" maxLength={200} value={v.location} onChange={set("location")} />
        <Field label="Posting link" type="url" value={v.url} onChange={set("url")} />
        {error && <p role="alert" className="text-danger">{error}</p>}
        <Button type="submit" disabled={saving} className="self-start">
          Save details
        </Button>
      </form>
    </section>
  );
}
