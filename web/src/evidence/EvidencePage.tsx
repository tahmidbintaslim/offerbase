import { useEffect, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { BadgeCheck, CircleDashed, Pencil, Plus, Trash2 } from "lucide-react";
import { api, KINDS, unwrap, type Evidence, type EvidenceKind } from "../api/client";
import { Field, Select } from "../components/Field";
import { PageHead } from "../components/Layout";
import { StateView } from "../components/StateView";
import { Button } from "../ui/Button";
import { EvidenceForm, kindLabel, type EvidenceInput } from "./EvidenceForm";

function useDebounced<T>(value: T, ms: number): T {
  const [v, setV] = useState(value);
  useEffect(() => {
    const t = setTimeout(() => setV(value), ms);
    return () => clearTimeout(t);
  }, [value, ms]);
  return v;
}

export function EvidencePage() {
  const qc = useQueryClient();
  const [kind, setKind] = useState<EvidenceKind | "">("");
  const [search, setSearch] = useState("");
  const q = useDebounced(search.trim(), 300);
  const list = useQuery({
    queryKey: ["evidence", kind, q],
    queryFn: () => unwrap(api.GET("/api/evidence", { params: { query: { kind: kind || undefined, q: q || undefined } } })),
  });
  const create = useMutation({
    mutationFn: (body: EvidenceInput) => unwrap(api.POST("/api/evidence", { body })),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["evidence"] }),
  });
  const filtered = kind !== "" || q !== "";
  const unverified = (list.data ?? []).filter((e) => !e.verified);
  const verifyAll = useMutation({
    mutationFn: async () => {
      for (const { id } of unverified) await unwrap(api.PATCH("/api/evidence/{id}", { params: { path: { id } }, body: { verified: true } }));
    },
    onSettled: () => qc.invalidateQueries({ queryKey: ["evidence"] }),
  });
  const [adding, setAdding] = useState(false);
  const formOpen = adding || (!filtered && list.data?.length === 0);

  return (
    <>
      <PageHead title="Evidence" sub="The facts of your career: roles, results, projects and skills. Only facts you verify are ever used in your applications.">
        {!formOpen && <Button variant="primary" onClick={() => setAdding(true)}><Plus size={18} aria-hidden="true" /> Add evidence</Button>}
      </PageHead>
      {formOpen && <section aria-labelledby="add-evidence" className="card mb-8 p-5">
        <h2 id="add-evidence" className="mb-4 text-lg font-extrabold">Add evidence</h2>
        {/* key resets the form after each successful add */}
        <EvidenceForm key={create.data?.id ?? "new"} submitLabel="Add evidence" busy={create.isPending} error={create.error?.message} onSubmit={(v) => create.mutate(v)} onCancel={adding ? () => setAdding(false) : undefined} />
      </section>}
      <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
        <h2 className="text-lg font-extrabold">Your evidence</h2>
        {unverified.length > 1 && (
          <Button size="sm" disabled={verifyAll.isPending} onClick={() => confirm(`Have you read these ${unverified.length} facts, and is each one accurate? Verified facts can be used in your applications.`) && verifyAll.mutate()}>
            <BadgeCheck size={15} aria-hidden="true" /> {verifyAll.isPending ? "Verifying…" : `Verify all ${unverified.length}`}
          </Button>
        )}
      </div>
      {verifyAll.isError && <p role="alert" className="mb-3 text-danger">{verifyAll.error.message}</p>}
      <div className="mb-4 grid gap-3 sm:grid-cols-[12rem_1fr]">
        <Select label="Filter by kind" value={kind} onChange={(e) => setKind(e.target.value as EvidenceKind | "")}>
          <option value="">All kinds</option>
          {KINDS.map((k) => (
            <option key={k} value={k}>
              {kindLabel(k)}
            </option>
          ))}
        </Select>
        <Field label="Search evidence" type="search" placeholder="e.g. latency, Postgres" value={search} onChange={(e) => setSearch(e.target.value)} />
      </div>
      <StateView query={list} isEmpty={(d) => d.length === 0} empty={filtered ? "No matching evidence." : "No evidence yet. Add a role, achievement or project."}>
        {(items) => (
          <ul className="card divide-y divide-line">
            {items.map((it) => (
              <EvidenceCard key={it.id} item={it} />
            ))}
          </ul>
        )}
      </StateView>
    </>
  );
}

function EvidenceCard({ item }: { item: Evidence }) {
  const qc = useQueryClient();
  const [editing, setEditing] = useState(false);
  const done = () => qc.invalidateQueries({ queryKey: ["evidence"] });
  const update = useMutation({
    mutationFn: (body: { title?: string; body?: string; verified?: boolean }) => unwrap(api.PATCH("/api/evidence/{id}", { params: { path: { id: item.id } }, body })),
    onSuccess: () => (setEditing(false), done()),
  });
  const remove = useMutation({ mutationFn: () => unwrap(api.DELETE("/api/evidence/{id}", { params: { path: { id: item.id } } })), onSuccess: done });

  if (editing)
    return (
      <li className="p-5">
        <EvidenceForm initial={item} submitLabel="Save" busy={update.isPending} error={update.error?.message} onSubmit={({ title, body }) => update.mutate({ title, body })} onCancel={() => setEditing(false)} />
      </li>
    );

  return (
    <li className="p-5">
      <div className="flex flex-wrap items-start justify-between gap-x-4 gap-y-1">
        <h3 className="min-w-0 break-words font-bold">{item.title}</h3>
        {item.verified ? (
          <span className="inline-flex items-center gap-1 rounded-full bg-offer-soft px-2.5 py-0.5 text-xs font-bold text-offer">
            <BadgeCheck size={14} aria-hidden="true" />
            Verified
          </span>
        ) : (
          <span className="inline-flex items-center gap-1 rounded-full bg-sunk px-2.5 py-0.5 text-xs font-bold text-muted">
            <CircleDashed size={14} aria-hidden="true" />
            Not verified
          </span>
        )}
      </div>
      <p className="mt-1 text-xs font-bold uppercase tracking-wide text-muted">{kindLabel(item.kind)}</p>
      {item.body && <p className="mt-2 max-w-prose whitespace-pre-wrap break-words">{item.body}</p>}
      {(update.error || remove.error) && (
        <p role="alert" className="mt-2 text-danger">
          {(update.error ?? remove.error)?.message}
        </p>
      )}
      <div className="mt-3 flex flex-wrap gap-1">
        <Button size="sm" onClick={() => update.mutate({ verified: !item.verified })} disabled={update.isPending}>
          {item.verified ? "Mark unverified" : "Mark verified"}
        </Button>
        <Button size="sm" variant="ghost" onClick={() => setEditing(true)}>
          <Pencil size={15} aria-hidden="true" />
          Edit
        </Button>
        <Button size="sm" variant="danger" disabled={remove.isPending} onClick={() => confirm(`Delete "${item.title}"?`) && remove.mutate()}>
          <Trash2 size={15} aria-hidden="true" />
          Delete
        </Button>
      </div>
    </li>
  );
}
