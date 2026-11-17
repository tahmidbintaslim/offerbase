// Interactive, in-browser sample of the tracker for the landing page. Nothing is saved or sent.
import { ArrowRight, Plus, RotateCcw } from "lucide-react";
import { useState, type FormEvent } from "react";
import type { Status } from "../api/client";
import { cn } from "../lib/cn";
import { STAGE, statusLabel } from "../lib/stages";
import { Button } from "../ui/Button";
import { CompanyAvatar } from "../ui/CompanyAvatar";

const COLUMNS: Status[] = ["saved", "applied", "interviewing", "offer"];
type Card = { id: number; title: string; company: string; status: Status };

// Fictional companies.
const START: Card[] = [
  { id: 1, title: "Staff Engineer", company: "Initech", status: "saved" },
  { id: 2, title: "Data Engineer", company: "Wayne Ent.", status: "saved" },
  { id: 3, title: "Platform Engineer", company: "Globex", status: "applied" },
  { id: 4, title: "Product Designer", company: "Hooli", status: "applied" },
  { id: 5, title: "Senior Backend Engineer", company: "Acme Pay", status: "interviewing" },
  { id: 6, title: "Site Reliability Engineer", company: "Umbrella", status: "offer" },
];

export function DemoBoard() {
  const [cards, setCards] = useState(START);
  const [title, setTitle] = useState("");
  const [company, setCompany] = useState("");
  const [said, setSaid] = useState("");

  const move = (card: Card, status: Status) => {
    setCards((cs) => cs.map((c) => (c.id === card.id ? { ...c, status } : c)));
    setSaid(`Moved ${card.title} to ${statusLabel(status)}`);
  };
  const add = (e: FormEvent) => {
    e.preventDefault();
    if (!title.trim() || !company.trim()) return;
    setCards((cs) => [{ id: Date.now(), title: title.trim(), company: company.trim(), status: "saved" }, ...cs]);
    setSaid(`Saved ${title.trim()}`);
    setTitle("");
    setCompany("");
  };

  const count = (s: Status) => cards.filter((c) => c.status === s).length;
  const sent = cards.length - count("saved");
  const heard = count("interviewing") + count("offer");

  return (
    <div className="card p-3 md:p-5">
      <div className="mb-4 flex flex-wrap items-end justify-between gap-3">
        <form onSubmit={add} className="flex flex-wrap items-end gap-2" aria-label="Add a sample job">
          <label className="flex flex-col gap-1">
            <span className="label">Job title</span>
            <input className="input w-44" value={title} onChange={(e) => setTitle(e.target.value)} placeholder="e.g. iOS Engineer" maxLength={60} />
          </label>
          <label className="flex flex-col gap-1">
            <span className="label">Company</span>
            <input className="input w-36" value={company} onChange={(e) => setCompany(e.target.value)} placeholder="e.g. Stark" maxLength={40} />
          </label>
          <Button type="submit" variant="primary">
            <Plus size={17} aria-hidden="true" /> Save job
          </Button>
        </form>
        <Button variant="ghost" onClick={() => (setCards(START), setSaid("Demo reset"))}>
          <RotateCcw size={16} aria-hidden="true" /> Reset
        </Button>
      </div>

      <dl className="mb-4 grid grid-cols-3 gap-2 text-center">
        <Stat label="Jobs tracked" value={cards.length} />
        <Stat label="Applications sent" value={sent} />
        <Stat label="Response rate" value={sent ? `${Math.round((heard / sent) * 100)}%` : "–"} />
      </dl>

      <div className="-mx-1 flex snap-x gap-3 overflow-x-auto px-1 pb-2">
        {COLUMNS.map((status) => (
          <section key={status} aria-labelledby={`demo-${status}`} className="w-60 shrink-0 snap-start md:w-auto md:flex-1">
            <h3 id={`demo-${status}`} className={cn("mb-2 flex justify-between rounded-xl px-3 py-2 text-sm font-extrabold", STAGE[status].chip)}>
              <span>{statusLabel(status)}</span>
              <span>{count(status)}</span>
            </h3>
            <ul className="flex min-h-24 flex-col gap-2">
              {cards
                .filter((c) => c.status === status)
                .map((c) => {
                  const next = COLUMNS[COLUMNS.indexOf(status) + 1];
                  return (
                    <li key={c.id} className="rounded-xl border border-line bg-surface p-3">
                      <div className="flex items-center gap-2.5">
                        <CompanyAvatar name={c.company} />
                        <div className="min-w-0">
                          <p className="truncate font-bold">{c.title}</p>
                          <p className="truncate text-sm text-muted">{c.company}</p>
                        </div>
                      </div>
                      <div className="mt-2 flex items-center gap-2">
                        <select
                          aria-label={`Stage for ${c.title} at ${c.company}`}
                          className="input min-h-8 flex-1 py-1 text-sm"
                          value={c.status}
                          onChange={(e) => move(c, e.target.value as Status)}
                        >
                          {[...COLUMNS, "rejected" as Status].map((s) => (
                            <option key={s} value={s}>
                              {statusLabel(s)}
                            </option>
                          ))}
                        </select>
                        {next && (
                          <Button size="sm" variant="secondary" aria-label={`Move ${c.title} to ${statusLabel(next)}`} onClick={() => move(c, next)}>
                            <ArrowRight size={15} aria-hidden="true" />
                          </Button>
                        )}
                      </div>
                    </li>
                  );
                })}
            </ul>
          </section>
        ))}
      </div>
      {count("rejected") > 0 && <p className="mt-2 text-sm text-muted">{count("rejected")} rejected, kept out of the way but never lost.</p>}
      <p role="status" className="sr-only">
        {said}
      </p>
    </div>
  );
}

function Stat({ label, value }: { label: string; value: number | string }) {
  return (
    <div className="flex flex-col-reverse rounded-xl bg-sunk px-2 py-2.5">
      <dt className="text-xs font-semibold text-muted">{label}</dt>
      <dd className="text-2xl font-extrabold">{value}</dd>
    </div>
  );
}
