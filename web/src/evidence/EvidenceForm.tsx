import { useState, type FormEvent } from "react";
import { KINDS, type Evidence, type EvidenceKind } from "../api/client";
import { Field, Select, TextArea } from "../components/Field";

export type EvidenceInput = { kind: EvidenceKind; title: string; body: string; verified: boolean };

/** Create form (with kind) or edit form (kind is fixed after creation). */
export function EvidenceForm({
  initial,
  submitLabel,
  busy,
  error,
  onSubmit,
  onCancel,
}: {
  initial?: Evidence;
  submitLabel: string;
  busy: boolean;
  error?: string;
  onSubmit(v: EvidenceInput): void;
  onCancel?(): void;
}) {
  const [v, setV] = useState<EvidenceInput>({
    kind: initial?.kind ?? "achievement",
    title: initial?.title ?? "",
    body: initial?.body ?? "",
    verified: initial?.verified ?? false,
  });

  function submit(e: FormEvent) {
    e.preventDefault();
    onSubmit(v);
  }

  return (
    <form onSubmit={submit} className="stack">
      <div className="row">
        {!initial && (
          <Select label="Kind" value={v.kind} onChange={(e) => setV({ ...v, kind: e.target.value as EvidenceKind })}>
            {KINDS.map((k) => (
              <option key={k} value={k}>
                {k[0].toUpperCase() + k.slice(1)}
              </option>
            ))}
          </Select>
        )}
        <Field label="Title" required maxLength={200} value={v.title} onChange={(e) => setV({ ...v, title: e.target.value })} />
      </div>
      <TextArea
        label="Details"
        maxLength={10000}
        value={v.body}
        onChange={(e) => setV({ ...v, body: e.target.value })}
        hint="Facts only: what you did, how big it was, and what changed. Numbers help."
      />
      {!initial && (
        <label className="check">
          <input type="checkbox" checked={v.verified} onChange={(e) => setV({ ...v, verified: e.target.checked })} />
          I confirm this is accurate (verified)
        </label>
      )}
      {error && (
        <p role="alert" className="error">
          {error}
        </p>
      )}
      <div className="row">
        <button type="submit" className="primary" disabled={busy}>
          {submitLabel}
        </button>
        {onCancel && (
          <button type="button" onClick={onCancel}>
            Cancel
          </button>
        )}
      </div>
    </form>
  );
}
