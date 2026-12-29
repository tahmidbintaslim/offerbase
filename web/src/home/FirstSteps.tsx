import { useQuery } from "@tanstack/react-query";
import { Check, X } from "lucide-react";
import { useState } from "react";
import { Link } from "react-router";
import { api, unwrap, type Evidence } from "../api/client";
import type { Row } from "../lib/data";
import { AddJob } from "../tracker/AddJob";
import { Button, buttonClass } from "../ui/Button";

const HIDDEN = "offerbase-steps-hidden";
function wasHidden() {
  try {
    return localStorage.getItem(HIDDEN) === "1";
  } catch {
    return false;
  }
}

/** The path from an empty account to a first application. Progress comes from the data, so nothing extra is stored. */
export function FirstSteps({ rows, evidence }: { rows: Row[]; evidence: Evidence[] | undefined }) {
  const [hidden, setHidden] = useState(wasHidden);
  const resumes = useQuery({ queryKey: ["resumes"], queryFn: () => unwrap(api.GET("/api/resumes")), enabled: !hidden });
  if (hidden || !evidence || resumes.isPending) return null;

  const steps = [
    { title: "Save your first job", why: "Paste a link and we fill in the rest.", done: rows.length > 0 },
    { title: "Add your resume", why: "We turn it into a list of facts about your work.", done: evidence.length > 0 || !!resumes.data?.length, to: "/resume" },
    { title: "Verify your facts", why: "AI only ever uses the ones you confirm.", done: evidence.some((e) => e.verified), to: "/evidence" },
    { title: "Apply, and move the job along", why: "Open a job to tailor your resume, then set it to Applied.", done: rows.some((r) => r.status !== "saved"), to: "/tracker" },
  ];
  const next = steps.findIndex((s) => !s.done);
  if (next === -1) return null;

  return (
    <section aria-labelledby="steps-h" className="card mb-6 p-5 md:p-6">
      <div className="flex items-start justify-between gap-3">
        <div>
          <h2 id="steps-h" className="text-lg font-extrabold">Welcome to Offerbase</h2>
          <p className="mt-1 text-muted">{rows.length === 0 ? "Start by saving a job you're interested in. " : ""}{steps.filter((s) => s.done).length} of {steps.length} steps done.</p>
        </div>
        <Button
          variant="ghost"
          size="icon"
          aria-label="Hide first steps"
          onClick={() => {
            setHidden(true);
            try {
              localStorage.setItem(HIDDEN, "1");
            } catch {
              // storage blocked: hidden until the next load
            }
          }}
        >
          <X size={18} aria-hidden="true" />
        </Button>
      </div>
      <ol aria-label="First steps" className="mt-4 grid gap-3 lg:grid-cols-2">
        {steps.map((s, i) => (
          <li key={s.title} className={`flex items-start gap-3 rounded-xl border p-4 ${i === next ? "border-brand bg-brand-soft" : "border-line"}`}>
            <span className={`inline-flex size-7 shrink-0 items-center justify-center rounded-full text-sm font-extrabold ${s.done ? "bg-offer-soft text-offer" : "bg-sunk"}`}>
              {s.done ? <Check size={16} aria-hidden="true" /> : i + 1}
            </span>
            <div className="flex min-w-0 flex-col items-start gap-1">
              {s.done ? (
                <p className="font-bold">{s.title}<span className="sr-only">: Done</span></p>
              ) : i === 0 ? (
                <AddJob label={s.title} />
              ) : (
                <Link to={s.to!} className={i === next ? buttonClass("primary") : "link font-bold"}>{s.title}</Link>
              )}
              <p className="text-sm text-muted">{s.why}</p>
            </div>
          </li>
        ))}
      </ol>
    </section>
  );
}
