import { useState, type FormEvent } from "react";
import { KINDS, type Evidence, type EvidenceKind } from "../api/client";
import { Field, Select, TextArea } from "../components/Field";
import { Button } from "../ui/Button";

export type EvidenceInput = { kind: EvidenceKind; title: string; body: string; verified: boolean };
export const kindLabel = (k: string) => k[0].toUpperCase() + k.slice(1);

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
  const [v, setV] = useState<EvidenceInput>({ kind: initial?.kind ?? "achievement", title: initial?.title ?? "", body: initial?.body ?? "", verified: initial?.verified ?? false });
  const submit = (e: FormEvent) => (e.preventDefault(), onSubmit(v));
  return (
    <form onSubmit={submit} className="flex flex-col gap-4">
      <div className="grid gap-4 sm:grid-cols-[12rem_1fr]">
        {!initial && (
          <Select label="Kind" value={v.kind} onChange={(e) => setV({ ...v, kind: e.target.value as EvidenceKind })}>
            {KINDS.map((k) => (
              <option key={k} value={k}>
                {kindLabel(k)}
              </option>
            ))}
          </Select>
        )}
        <Field label="Title" required maxLength={200} value={v.title} onChange={(e) => setV({ ...v, title: e.target.value })} className={initial ? "sm:col-span-2" : undefined} />
      </div>
      <TextArea label="Details" maxLength={10000} value={v.body} onChange={(e) => setV({ ...v, body: e.target.value })} hint="Facts only: what you did, how big it was, and what changed. Numbers help." />
      {!initial && (
        <label className="inline-flex min-h-6 items-center gap-2 font-medium">
          <input type="checkbox" className="size-5 accent-(--color-brand)" checked={v.verified} onChange={(e) => setV({ ...v, verified: e.target.checked })} />
          I confirm this is accurate (verified)
        </label>
      )}
      {error && (
        <p role="alert" className="text-danger">
          {error}
        </p>
      )}
      <div className="flex gap-2">
        <Button type="submit" variant="primary" disabled={busy}>
          {submitLabel}
        </Button>
        {onCancel && <Button onClick={onCancel}>Cancel</Button>}
      </div>
    </form>
  );
}
