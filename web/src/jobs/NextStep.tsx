import { useState, type FormEvent } from "react";
import { Check, Pencil } from "lucide-react";
import { Field } from "../components/Field";
import { useMove, type Row } from "../lib/data";
import { Button } from "../ui/Button";
import { DueBadge } from "../ui/DueBadge";

/** The one thing to do next for this job, with an optional date that puts it on Home's Today list. */
export function NextStep({ row }: { row: Row }) {
  const save = useMove();
  const [draft, setDraft] = useState<{ text: string; due: string } | null>(null);
  // Buttons and fields replace each other here, so focus follows once someone has used the card.
  const [used, setUsed] = useState(false);
  const step = row.app?.next_step ?? "";
  const due = row.app?.next_step_due ?? null;
  const v = draft ?? { text: "", due: "" };
  const submit = (e: FormEvent) => {
    e.preventDefault();
    setUsed(true);
    save.mutate({ row, next_step: v.text.trim(), next_step_due: v.due || null }, { onSuccess: () => setDraft(null) });
  };
  const done = () => {
    setUsed(true);
    save.mutate({ row, next_step: "" });
  };
  return (
    <section aria-labelledby="next-h" className="card p-5">
      <h2 id="next-h" className="mb-3 text-lg font-extrabold">Next step</h2>
      {step && !draft ? (
        <div className="flex flex-wrap items-center gap-x-4 gap-y-3">
          <div className="min-w-0 flex-1 basis-60">
            <p className="break-words font-semibold">{step}</p>
            {due && <DueBadge date={due} className="mt-1 text-sm" />}
          </div>
          <div className="flex gap-2">
            <Button autoFocus={used} variant="ghost" aria-label="Edit next step" onClick={() => (setUsed(true), setDraft({ text: step, due: due ?? "" }))}>
              <Pencil size={15} aria-hidden="true" /> Edit
            </Button>
            <Button aria-label={`Done: ${step}`} disabled={save.isPending} onClick={done}>
              <Check size={16} aria-hidden="true" /> Done
            </Button>
          </div>
        </div>
      ) : (
        <form onSubmit={submit} className="grid items-end gap-3 sm:grid-cols-[minmax(0,1fr)_11rem_auto]">
          <Field autoFocus={used} label="What will you do next?" required maxLength={200} placeholder="Email the recruiter" value={v.text} onChange={(e) => setDraft({ ...v, text: e.target.value })} />
          <Field label="By when" type="date" value={v.due} onChange={(e) => setDraft({ ...v, due: e.target.value })} />
          <div className="flex gap-2">
            <Button type="submit" variant="primary" aria-label="Save next step" disabled={save.isPending}>Save</Button>
            {step && <Button onClick={() => setDraft(null)}>Cancel</Button>}
          </div>
        </form>
      )}
      {save.isError && <p role="alert" className="mt-3 text-danger">{save.error.message}</p>}
    </section>
  );
}
