import { useEffect, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, KINDS, unwrap, type Evidence, type EvidenceKind } from "../api/client";
import { Field, Select } from "../components/Field";
import { StateView } from "../components/StateView";
import { EvidenceForm, type EvidenceInput } from "./EvidenceForm";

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

  return (
    <>
      <h1>Evidence</h1>
      <p className="muted">Your career facts. Only verified items will ever be used in AI-written applications.</p>
      <section aria-labelledby="add-evidence" className="card">
        <h2 id="add-evidence">Add evidence</h2>
        {/* key resets the form after each successful add */}
        <EvidenceForm
          key={create.data?.id ?? "new"}
          submitLabel="Add evidence"
          busy={create.isPending}
          error={create.error?.message}
          onSubmit={(v) => create.mutate(v)}
        />
      </section>
      <h2>Your evidence</h2>
      <div className="row">
        <Select label="Filter by kind" value={kind} onChange={(e) => setKind(e.target.value as EvidenceKind | "")}>
          <option value="">All kinds</option>
          {KINDS.map((k) => (
            <option key={k} value={k}>
              {k}
            </option>
          ))}
        </Select>
        <Field label="Search evidence" type="search" value={search} onChange={(e) => setSearch(e.target.value)} />
      </div>
      <StateView
        query={list}
        isEmpty={(d) => d.length === 0}
        empty={filtered ? "No matching evidence." : "No evidence yet. Add a role, achievement or project."}
      >
        {(items) => (
          <ul className="list">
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
    mutationFn: (body: { title?: string; body?: string; verified?: boolean }) =>
      unwrap(api.PATCH("/api/evidence/{id}", { params: { path: { id: item.id } }, body })),
    onSuccess: () => (setEditing(false), done()),
  });
  const remove = useMutation({
    mutationFn: () => unwrap(api.DELETE("/api/evidence/{id}", { params: { path: { id: item.id } } })),
    onSuccess: done,
  });

  if (editing)
    return (
      <li className="card">
        <EvidenceForm
          initial={item}
          submitLabel="Save"
          busy={update.isPending}
          error={update.error?.message}
          onSubmit={({ title, body }) => update.mutate({ title, body })}
          onCancel={() => setEditing(false)}
        />
      </li>
    );

  return (
    <li className="card">
      <h3>{item.title}</h3>
      <p>
        <span className="badge">{item.kind}</span>{" "}
        {item.verified ? <span className="badge verified">Verified</span> : <span className="badge">Unverified</span>}
      </p>
      {item.body && <p className="description">{item.body}</p>}
      {(update.error || remove.error) && (
        <p role="alert" className="error">
          {(update.error ?? remove.error)?.message}
        </p>
      )}
      <div className="actions">
        <button type="button" onClick={() => update.mutate({ verified: !item.verified })} disabled={update.isPending}>
          {item.verified ? "Mark unverified" : "Mark verified"}
        </button>
        <button type="button" onClick={() => setEditing(true)}>
          Edit
        </button>
        <button
          type="button"
          className="danger"
          disabled={remove.isPending}
          onClick={() => confirm(`Delete "${item.title}"?`) && remove.mutate()}
        >
          Delete
        </button>
      </div>
    </li>
  );
}
