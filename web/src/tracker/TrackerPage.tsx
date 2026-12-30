import { useState } from "react";
import { DndContext, DragOverlay, KeyboardSensor, PointerSensor, useDraggable, useDroppable, useSensor, useSensors, type DragEndEvent } from "@dnd-kit/core";
import { ArrowDown, ArrowUp, CalendarClock, ChevronsUpDown, GripVertical, KanbanSquare, Table2 } from "lucide-react";
import { Link, useSearchParams } from "react-router";
import { STATUSES, type Status } from "../api/client";
import { Field, Select } from "../components/Field";
import { PageHead } from "../components/Layout";
import { cn } from "../lib/cn";
import { openStep, useMove, useRows, type Row } from "../lib/data";
import { ago, money, shortDate, STAGE, statusLabel } from "../lib/stages";
import { Button } from "../ui/Button";
import { CompanyAvatar } from "../ui/CompanyAvatar";
import { DueBadge } from "../ui/DueBadge";
import { AddJob } from "./AddJob";

export function TrackerPage() {
  const [params, setParams] = useSearchParams();
  const view = params.get("view") === "table" ? "table" : "board";
  const { rows: all, isPending, error, refetch } = useRows();
  const stage = STATUSES.find((s) => s === params.get("stage"));
  const [search, setSearch] = useState("");
  const words = search.toLowerCase().split(/\s+/).filter(Boolean);
  const rows = all.filter(({ job, status }) => {
    const text = `${job.title} ${job.company} ${job.location}`.toLowerCase();
    return words.every((w) => text.includes(w)) && (view === "board" || !stage || status === stage);
  });
  const move = useMove();
  const [announce, setAnnounce] = useState("");
  const onMove = (row: Row, status: Status) => {
    if (status === row.status) return;
    // On a phone the other columns are off-screen, so follow the job to where it went.
    if (view === "board" && matchMedia("(max-width: 767px)").matches) document.getElementById(`col-${status}`)?.scrollIntoView({ inline: "center", block: "nearest" });
    move.mutate({ row, status }, { onSuccess: () => setAnnounce(`Moved ${row.job.title} to ${statusLabel(status)}`) });
  };

  return (
    <>
      <PageHead title="Tracker" sub="Every job you've saved, by stage. Drag a card, or use its stage menu.">
        <div className="flex items-center gap-2">
          <div role="tablist" aria-label="View" className="inline-flex rounded-xl border border-line bg-sunk p-0.5">
            {([["board", "Board", KanbanSquare], ["table", "Table", Table2]] as const).map(([v, label, Icon]) => (
              <button
                key={v}
                type="button"
                role="tab"
                aria-selected={view === v}
                onClick={() => setParams(v === "board" ? {} : { view: v }, { replace: true })}
                className={cn("inline-flex min-h-9 items-center gap-1.5 rounded-[10px] px-3 text-sm font-semibold text-muted", view === v && "bg-surface text-ink shadow-sm")}
              >
                <Icon size={16} aria-hidden="true" />
                {label}
              </button>
            ))}
          </div>
          <AddJob defaultOpen={params.has("new")} />
        </div>
      </PageHead>
      <p role="status" className="sr-only">
        {announce}
      </p>
      {move.isError && (
        <p role="alert" className="mb-3 text-danger">
          {move.error.message}
        </p>
      )}
      {isPending ? (
        <p className="text-muted" aria-live="polite">Loading…</p>
      ) : error ? (
        <div role="alert" className="card flex flex-wrap items-center gap-3 p-4 text-danger">
          <p>{error.message}</p>
          <Button onClick={refetch}>Try again</Button>
        </div>
      ) : all.length === 0 ? (
        <div className="rounded-(--radius-card) border border-dashed border-line-strong bg-sunk p-10 text-center">
          <p className="text-lg font-bold">Your tracker is empty</p>
          <p className="mt-1 text-muted">Add the first job you're interested in. It takes ten seconds.</p>
          <div className="mt-4"><AddJob label="Add your first job" /></div>
        </div>
      ) : (
        <>
          <div className="mb-4 flex flex-wrap gap-3">
            <div className="min-w-0 flex-1 sm:max-w-xs">
              <Field hideLabel label="Search jobs" type="search" placeholder="Search title, company or place" value={search} onChange={(e) => setSearch(e.target.value)} />
            </div>
            {view === "table" && (
              <Select hideLabel label="Show stage" className="w-auto" value={stage ?? ""} onChange={(e) => setParams(e.target.value ? { view, stage: e.target.value } : { view }, { replace: true })}>
                <option value="">All stages</option>
                {STATUSES.map((s) => (
                  <option key={s} value={s}>{statusLabel(s)}</option>
                ))}
              </Select>
            )}
          </div>
          {rows.length === 0 ? (
            <p className="rounded-(--radius-card) border border-dashed border-line-strong bg-sunk p-8 text-center text-muted" role="status">
              No jobs match{search.trim() && ` "${search.trim()}"`}{view === "table" && stage && ` in ${statusLabel(stage)}`}.
            </p>
          ) : view === "board" ? (
            <Board rows={rows} onMove={onMove} />
          ) : (
            <JobTable rows={rows} onMove={onMove} />
          )}
        </>
      )}
    </>
  );
}

function StageSelect({ row, onMove, className }: { row: Row; onMove(row: Row, s: Status): void; className?: string }) {
  return (
    <select
      aria-label={`Stage for ${row.job.title} at ${row.job.company}`}
      value={row.status}
      onChange={(e) => onMove(row, e.target.value as Status)}
      className={cn("min-h-8 rounded-full border-0 px-3 py-1 text-xs font-bold", STAGE[row.status].chip, className)}
    >
      {STATUSES.map((s) => (
        <option key={s} value={s}>
          {statusLabel(s)}
        </option>
      ))}
    </select>
  );
}

function Board({ rows, onMove }: { rows: Row[]; onMove(row: Row, s: Status): void }) {
  const sensors = useSensors(useSensor(PointerSensor, { activationConstraint: { distance: 6 } }), useSensor(KeyboardSensor));
  const [dragging, setDragging] = useState<Row | null>(null);
  const onDragEnd = (e: DragEndEvent) => {
    setDragging(null);
    const row = rows.find((r) => r.job.id === e.active.id);
    if (row && e.over) onMove(row, e.over.id as Status);
  };
  return (
    <DndContext sensors={sensors} onDragStart={(e) => setDragging(rows.find((r) => r.job.id === e.active.id) ?? null)} onDragEnd={onDragEnd} onDragCancel={() => setDragging(null)}>
      <div className="relative -mx-4 flex snap-x snap-mandatory gap-3 overflow-x-auto px-4 pb-4 md:mx-0 md:snap-none md:px-0">
        {STATUSES.map((s) => (
          <Column key={s} status={s} rows={rows.filter((r) => r.status === s)} onMove={onMove} />
        ))}
      </div>
      <DragOverlay>{dragging && <JobCard row={dragging} onMove={() => {}} overlay />}</DragOverlay>
    </DndContext>
  );
}

function Column({ status, rows, onMove }: { status: Status; rows: Row[]; onMove(row: Row, s: Status): void }) {
  const { setNodeRef, isOver } = useDroppable({ id: status });
  return (
    <section ref={setNodeRef} aria-labelledby={`col-${status}`} className="flex w-[82vw] max-w-xs shrink-0 snap-center flex-col md:min-h-[60vh] md:w-64 md:max-w-none md:grow">
      <h2 id={`col-${status}`} className={cn("mb-2 flex items-center justify-between rounded-xl px-3 py-2 text-sm font-extrabold", STAGE[status].chip)}>
        <span>{statusLabel(status)}</span>
        <span aria-label={`${rows.length} jobs`}>{rows.length}</span>
      </h2>
      <ul className={cn("flex min-h-28 grow flex-col gap-2 rounded-xl p-1 transition-colors", isOver && "bg-brand-soft")}>
        {rows.map((r) => (
          <JobCard key={r.job.id} row={r} onMove={onMove} />
        ))}
      </ul>
    </section>
  );
}

function JobCard({ row, onMove, overlay }: { row: Row; onMove(row: Row, s: Status): void; overlay?: boolean }) {
  const { job } = row;
  const { attributes, listeners, setNodeRef, isDragging } = useDraggable({ id: job.id });
  const pay = money(job.salary_min, job.salary_max, job.salary_currency);
  const step = openStep(row);
  return (
    <li ref={overlay ? undefined : setNodeRef} className={cn("card list-none p-3", isDragging && !overlay && "opacity-40", overlay && "rotate-2 shadow-(--shadow-pop)")}>
      <div className="flex items-start gap-2.5">
        <CompanyAvatar name={job.company} />
        <div className="min-w-0 flex-1">
          <Link to={`/jobs/${job.id}`} className="line-clamp-2 break-words font-bold leading-snug text-ink no-underline hover:underline">
            {job.title}
          </Link>
          <p className="truncate text-sm text-muted">{job.company}</p>
        </div>
        {!overlay && (
          <button type="button" {...listeners} {...attributes} aria-label={`Drag ${job.title}`} className="hidden touch-none rounded-lg p-1 text-muted hover:bg-sunk md:block">
            <GripVertical size={16} aria-hidden="true" />
          </button>
        )}
      </div>
      {step && (
        <p className="mt-2.5 text-sm">
          <span className="sr-only">Next step: </span>
          <span className="line-clamp-2 break-words">{step.text}</span>
          {step.due && <DueBadge date={step.due} className="text-xs" />}
        </p>
      )}
      <div className="mt-2.5 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted">
        {pay && <span className="font-semibold text-ink">{pay}</span>}
        {job.deadline && (
          <span className="inline-flex items-center gap-1">
            <CalendarClock size={13} aria-hidden="true" />
            Apply by {shortDate(job.deadline)}
          </span>
        )}
        <span>Saved {ago(job.created_at)}</span>
        {!overlay && <StageSelect row={row} onMove={onMove} className="ml-auto" />}
      </div>
    </li>
  );
}

function StepCell({ row }: { row: Row }) {
  const step = openStep(row);
  if (!step) return <span className="text-muted">—</span>;
  return (
    <>
      <span className="block truncate" title={step.text}>{step.text}</span>
      {step.due && <DueBadge date={step.due} className="text-xs" />}
    </>
  );
}

/** What each column sorts by; `down` columns start with the biggest or newest first. Empty values always go last. */
const COLUMNS: { label: string; className?: string; down?: boolean; by(r: Row): string | number | null | undefined }[] = [
  { label: "Job", by: (r) => r.job.title.toLowerCase() },
  { label: "Stage", by: (r) => STATUSES.indexOf(r.status) },
  { label: "Next step", className: "hidden lg:table-cell", by: (r) => openStep(r)?.due },
  { label: "Pay", className: "hidden sm:table-cell", down: true, by: (r) => r.job.salary_max ?? r.job.salary_min },
  { label: "Location", className: "hidden xl:table-cell", by: (r) => r.job.location.toLowerCase() || null },
  { label: "Deadline", className: "hidden xl:table-cell", by: (r) => r.job.deadline },
  { label: "Saved", className: "hidden sm:table-cell", down: true, by: (r) => r.job.created_at },
];

function JobTable({ rows: unsorted, onMove }: { rows: Row[]; onMove(row: Row, s: Status): void }) {
  // shortcut: pay sorts by number and ignores currency, convert when people track several currencies
  const [sort, setSort] = useState<{ label: string; down: boolean }>();
  const by = COLUMNS.find((c) => c.label === sort?.label)?.by;
  const rows = !by ? unsorted : [...unsorted].sort((x, y) => {
    const a = by(x), b = by(y);
    if (a == null || b == null) return Number(a == null) - Number(b == null);
    return (a < b ? -1 : a > b ? 1 : 0) * (sort!.down ? -1 : 1);
  });
  return (
    <div className="card relative overflow-x-auto">
      <table className="w-full text-left text-sm">
        <thead className="border-b border-line text-xs uppercase tracking-wide text-muted">
          <tr>
            {COLUMNS.map(({ label, className, down = false }) => {
              const on = sort?.label === label;
              const Arrow = !on ? ChevronsUpDown : sort.down ? ArrowDown : ArrowUp;
              return (
                <th key={label} scope="col" aria-sort={on ? (sort.down ? "descending" : "ascending") : undefined} className={cn("px-2 py-1 font-bold", className)}>
                  <button type="button" onClick={() => setSort({ label, down: on ? !sort.down : down })} className="group inline-flex min-h-9 items-center gap-1 rounded-lg px-2 uppercase tracking-wide hover:text-ink">
                    {label}
                    <Arrow size={13} aria-hidden="true" className={cn(!on && "opacity-50 group-hover:opacity-100")} />
                  </button>
                </th>
              );
            })}
          </tr>
        </thead>
        <tbody>
          {rows.map((r) => (
            <tr key={r.job.id} className="border-b border-line last:border-0 hover:bg-sunk">
              <th scope="row" className="max-w-[48vw] px-4 py-3 font-normal sm:max-w-[16rem]">
                <span className="flex items-center gap-3">
                  <span className="hidden sm:block"><CompanyAvatar name={r.job.company} /></span>
                  <span className="min-w-0">
                    <Link to={`/jobs/${r.job.id}`} className="block truncate font-bold text-ink no-underline hover:underline">
                      {r.job.title}
                    </Link>
                    <span className="block truncate text-muted">{r.job.company}</span>
                  </span>
                </span>
              </th>
              <td className="px-4 py-3">
                <StageSelect row={r} onMove={onMove} />
              </td>
              <td className="hidden max-w-56 px-4 py-3 lg:table-cell"><StepCell row={r} /></td>
              <td className="hidden px-4 py-3 sm:table-cell">{money(r.job.salary_min, r.job.salary_max, r.job.salary_currency) || <span className="text-muted">—</span>}</td>
              <td className="hidden px-4 py-3 xl:table-cell">{r.job.location || <span className="text-muted">—</span>}</td>
              <td className="hidden px-4 py-3 xl:table-cell">{r.job.deadline ? shortDate(r.job.deadline) : <span className="text-muted">—</span>}</td>
              <td className="hidden px-4 py-3 text-muted sm:table-cell">{ago(r.job.created_at)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
