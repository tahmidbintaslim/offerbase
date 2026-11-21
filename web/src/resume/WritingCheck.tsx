// AI writing check on a resume: grammar, clarity, verbs, tense, missing numbers. Suggestions only.
import { useMutation } from "@tanstack/react-query";
import { SpellCheck } from "lucide-react";
import { Link } from "react-router";
import { api, unwrap } from "../api/client";
import { aiHeaders, providerName, useAiSettings } from "../lib/ai";
import { Button } from "../ui/Button";

const KIND: Record<string, string> = { grammar: "Grammar", spelling: "Spelling", clarity: "Clarity", verb: "Stronger verb", tense: "Tense", quantify: "Add a number", length: "Too long", pronoun: "Drop “I”" };

/** Checks a saved resume (resumeId) or any text, such as a tailored draft. */
export function WritingCheck({ resumeId, text, what = "resume" }: { resumeId?: string; text?: string; what?: string }) {
  const [ai] = useAiSettings();
  const check = useMutation({
    mutationFn: () =>
      resumeId
        ? unwrap(api.POST("/api/resumes/{id}/check", { params: { path: { id: resumeId } }, headers: aiHeaders(ai) }))
        : unwrap(api.POST("/api/check", { body: { text: text ?? "" }, headers: aiHeaders(ai) })),
  });
  if (ai.provider === "off") return null;
  const needsKey = ai.provider !== "builtin" && !ai.key;
  const list = check.data?.suggestions ?? [];

  return (
    <div className="mt-4 rounded-xl border border-line p-4">
      <h3 className="flex items-center gap-2 font-extrabold">
        <SpellCheck size={17} className="text-brand-text" aria-hidden="true" /> Check my writing
      </h3>
      {!check.data ? (
        needsKey ? (
          <p className="mt-1 text-sm">Add your API key in <Link to="/settings" className="link font-semibold">Settings</Link>, or switch to Offerbase free AI.</p>
        ) : (
          <>
            <p className="mt-1 text-sm text-muted">Grammar, spelling, weak verbs, mixed tenses, and places where a number would make a claim stronger. You decide what to change.</p>
            <p className="mt-3 rounded-xl bg-sunk px-3 py-2 text-xs text-muted">Sends this {what}'s text to {providerName(ai)}.</p>
            <Button variant="primary" className="mt-3" onClick={() => check.mutate()} disabled={check.isPending}>
              {check.isPending ? "Reading…" : "Check my writing"}
            </Button>
          </>
        )
      ) : list.length === 0 ? (
        <p className="mt-1" role="status">Nothing to fix in {check.data.checked_lines} lines. Nice.</p>
      ) : (
        <>
          <p className="mt-1 text-sm text-muted" role="status">
            {list.length} suggestion{list.length === 1 ? "" : "s"} across {check.data.checked_lines} lines. Suggestions never add facts; where a number would help, only you know it.
          </p>
          <ul className="mt-3 flex flex-col gap-3">
            {list.map((s, i) => (
              <li key={i} className="rounded-xl bg-sunk p-3 text-sm">
                <span className="rounded-md bg-surface px-1.5 py-0.5 text-xs font-bold text-muted">{KIND[s.kind] ?? s.kind}</span>
                <p className="mt-2 break-words text-muted line-through decoration-1">{s.original}</p>
                <p className="mt-1 break-words font-semibold">{s.suggestion}</p>
                <p className="mt-1 text-muted">{s.reason}</p>
              </li>
            ))}
          </ul>
        </>
      )}
      {check.error && (
        <p role="alert" className="mt-2 text-sm text-danger">
          {check.error.message}
        </p>
      )}
      {check.data && (
        <Button size="sm" className="mt-3" onClick={() => check.reset()}>
          Check again
        </Button>
      )}
    </div>
  );
}
