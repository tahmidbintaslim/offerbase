// People you meet during the search: recruiters, interviewers, referrals. Optionally tied to a job.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Mail, MessageCircleMore, Pencil, Plus, Trash2 } from "lucide-react";
import { useState, type FormEvent } from "react";
import { Link } from "react-router";
import { api, unwrap, type Contact } from "../api/client";
import { Field, Select, TextArea } from "../components/Field";
import { PageHead } from "../components/Layout";
import { StateView } from "../components/StateView";
import { useJobs } from "../lib/data";
import { daysSince } from "../lib/stages";
import { Button } from "../ui/Button";
import { CompanyAvatar } from "../ui/CompanyAvatar";

type Input = Pick<Contact, "name" | "role" | "company" | "email" | "link" | "notes" | "job_id" | "last_contacted">;
const EMPTY: Input = { name: "", role: "", company: "", email: "", link: "", notes: "", job_id: null, last_contacted: null };
const today = () => new Date().toLocaleDateString("en-CA"); // YYYY-MM-DD in local time

export function lastTalked(date: string | null) {
  if (!date) return "Not contacted yet";
  const d = daysSince(`${date}T00:00:00`);
  return d <= 0 ? "Talked today" : d === 1 ? "Talked yesterday" : `Talked ${d} days ago`;
}

export function ContactsPage() {
  const qc = useQueryClient();
  const contacts = useQuery({ queryKey: ["contacts"], queryFn: () => unwrap(api.GET("/api/contacts")) });
  const jobs = useJobs();
  const [editing, setEditing] = useState<Contact | "new" | null>(null);
  const [q, setQ] = useState("");
  const done = () => (qc.invalidateQueries({ queryKey: ["contacts"] }), setEditing(null));

  const save = useMutation({
    mutationFn: (v: Input) =>
      editing && editing !== "new"
        ? unwrap(api.PATCH("/api/contacts/{id}", { params: { path: { id: editing.id } }, body: v }))
        : unwrap(api.POST("/api/contacts", { body: v })),
    onSuccess: done,
  });
  const touch = useMutation({
    mutationFn: (c: Contact) => unwrap(api.PATCH("/api/contacts/{id}", { params: { path: { id: c.id } }, body: { last_contacted: today() } })),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["contacts"] }),
  });
  const remove = useMutation({
    mutationFn: (c: Contact) => unwrap(api.DELETE("/api/contacts/{id}", { params: { path: { id: c.id } } })),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["contacts"] }),
  });

  if (contacts.isPending || contacts.isError) return <StateView query={contacts}>{() => null}</StateView>;
  const jobById = new Map((jobs.data ?? []).map((j) => [j.id, j]));
  const needle = q.trim().toLowerCase();
  const list = contacts.data.filter((c) => !needle || `${c.name} ${c.company} ${c.role}`.toLowerCase().includes(needle));

  return (
    <>
      <PageHead title="Contacts" sub="Recruiters, interviewers and referrals, with when you last talked.">
        {editing === null && (
          <Button variant="primary" onClick={() => (save.reset(), setEditing("new"))}>
            <Plus size={18} aria-hidden="true" /> Add contact
          </Button>
        )}
      </PageHead>

      {editing !== null && (
        <section className="card mb-6 p-5" aria-label={editing === "new" ? "New contact" : `Edit ${editing.name}`}>
          <h2 className="mb-4 text-lg font-extrabold">{editing === "new" ? "New contact" : `Edit ${editing.name}`}</h2>
          <ContactForm
            initial={editing === "new" ? EMPTY : editing}
            jobs={(jobs.data ?? []).map((j) => [j.id, `${j.title} at ${j.company}`])}
            busy={save.isPending}
            error={save.error?.message}
            onSubmit={(v) => save.mutate(v)}
            onCancel={() => setEditing(null)}
          />
        </section>
      )}

      {contacts.data.length === 0 ? (
        editing === null && (
          <div className="card p-8 text-center">
            <p className="text-lg font-bold">No contacts yet</p>
            <p className="mt-1 text-muted">Add the recruiter from your last call, or the friend who referred you. You'll see who's due a follow-up.</p>
          </div>
        )
      ) : (
        <>
          <Field label="Search contacts" hideLabel placeholder="Search by name, company or role" value={q} onChange={(e) => setQ(e.target.value)} className="mb-4 max-w-sm" />
          {list.length === 0 && <p className="text-muted">No contacts match “{q}”.</p>}
          <ul className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
            {list.map((c) => {
              const job = c.job_id ? jobById.get(c.job_id) : undefined;
              const stale = !c.last_contacted || daysSince(`${c.last_contacted}T00:00:00`) >= 7;
              return (
                <li key={c.id} className="card flex min-w-0 flex-col p-4">
                  <div className="flex items-start gap-3">
                    <CompanyAvatar name={c.name} />
                    <div className="min-w-0 flex-1">
                      <h2 className="truncate font-extrabold">{c.name}</h2>
                      <p className="truncate text-sm text-muted">{[c.role, c.company].filter(Boolean).join(" · ") || "No role or company"}</p>
                    </div>
                  </div>
                  {job && (
                    <Link to={`/jobs/${job.id}`} className="link mt-3 block truncate text-sm font-semibold">
                      {job.title} at {job.company}
                    </Link>
                  )}
                  {c.notes && <p className="mt-2 line-clamp-3 break-words text-sm">{c.notes}</p>}
                  <p className={stale ? "mt-3 text-sm font-semibold text-brand-text" : "mt-3 text-sm text-muted"}>{lastTalked(c.last_contacted)}</p>
                  <div className="mt-auto flex flex-wrap gap-1 pt-3">
                    <Button size="sm" variant="secondary" onClick={() => touch.mutate(c)} disabled={touch.isPending}>
                      <MessageCircleMore size={15} aria-hidden="true" /> Talked today
                    </Button>
                    {c.email && (
                      <a href={`mailto:${c.email}`} className="inline-flex min-h-8 items-center gap-1.5 rounded-xl px-3 text-sm font-semibold no-underline hover:bg-sunk" aria-label={`Email ${c.name}`}>
                        <Mail size={15} aria-hidden="true" />
                      </a>
                    )}
                    <Button size="sm" variant="ghost" aria-label={`Edit ${c.name}`} onClick={() => (save.reset(), setEditing(c))}>
                      <Pencil size={15} aria-hidden="true" />
                    </Button>
                    <Button size="sm" variant="ghost" aria-label={`Delete ${c.name}`} onClick={() => confirm(`Delete ${c.name}?`) && remove.mutate(c)}>
                      <Trash2 size={15} aria-hidden="true" />
                    </Button>
                  </div>
                </li>
              );
            })}
          </ul>
        </>
      )}
    </>
  );
}

function ContactForm({ initial, jobs, busy, error, onSubmit, onCancel }: { initial: Input; jobs: [string, string][]; busy: boolean; error?: string; onSubmit(v: Input): void; onCancel(): void }) {
  const [v, setV] = useState<Input>({ ...EMPTY, ...initial });
  const set = (k: keyof Input) => (e: { target: { value: string } }) => setV({ ...v, [k]: e.target.value });
  const submit = (e: FormEvent) => {
    e.preventDefault();
    onSubmit({ name: v.name, role: v.role, company: v.company, email: v.email, link: v.link, notes: v.notes, job_id: v.job_id || null, last_contacted: v.last_contacted || null });
  };
  return (
    <form onSubmit={submit} className="flex flex-col gap-4">
      <div className="grid gap-4 sm:grid-cols-2 [&>*]:min-w-0">
        <Field label="Name" required maxLength={200} value={v.name} onChange={set("name")} />
        <Field label="Role" maxLength={200} value={v.role} onChange={set("role")} placeholder="e.g. Recruiter" />
        <Field label="Company" maxLength={200} value={v.company} onChange={set("company")} />
        <Field label="Email" type="email" maxLength={320} value={v.email} onChange={set("email")} />
        <Field label="Profile link" type="url" maxLength={2048} value={v.link} onChange={set("link")} placeholder="https://" />
        <Field label="Last contacted" type="date" value={v.last_contacted ?? ""} onChange={set("last_contacted")} />
        <Select label="Related job" value={v.job_id ?? ""} onChange={set("job_id")} className="sm:col-span-2">
          <option value="">None</option>
          {jobs.map(([id, label]) => (
            <option key={id} value={id}>
              {label}
            </option>
          ))}
        </Select>
      </div>
      <TextArea label="Notes" maxLength={10000} value={v.notes} onChange={set("notes")} />
      {error && (
        <p role="alert" className="text-danger">
          {error}
        </p>
      )}
      <div className="flex gap-2">
        <Button type="submit" variant="primary" disabled={busy}>
          Save contact
        </Button>
        <Button type="button" variant="ghost" onClick={onCancel}>
          Cancel
        </Button>
      </div>
    </form>
  );
}
