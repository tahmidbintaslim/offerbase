import { ArrowRight, BadgeCheck, Bot, Download, FileText, KanbanSquare, NotebookPen, ShieldCheck, Sparkles, Target } from "lucide-react";
import { AuthLink } from "../site/AuthLink";
import { Link } from "react-router";
import { cn } from "../lib/cn";
import { SiteLayout } from "../site/SiteLayout";
import { buttonClass } from "../ui/Button";
import { DemoBoard } from "./DemoBoard";
import { FAQS } from "../site/faqs";

const STEPS = [
  ["Save", "Paste a link or type the role. Pay, deadline and how excited you are sit right on the card.", "bg-applied-soft text-applied"],
  ["Track", "Drag it from Saved to Offer. Every move is timestamped, so you always know what happened when.", "bg-interviewing-soft text-interviewing"],
  ["Prepare", "Notes, recruiter names and prep checklists live on the job, next to your verified career facts.", "bg-offer-soft text-offer"],
] as const;

const FEATURES = [
  [KanbanSquare, "Board and table", "Six clear stages, drag and drop on desktop, a quick stage picker on your phone, and a sortable table when you want density."],
  [NotebookPen, "Notes on every job", "Headings, checklists and quotes in a real editor. Saved as you type."],
  [BadgeCheck, "Verified evidence", "Your roles, wins and projects in one library. Mark what's confirmed; that's all AI will ever use."],
  [Target, "Nudges, not nagging", "Home shows what's gone quiet: jobs saved but not applied, applications waiting a week, offers to answer."],
  [Download, "Export any time", "One click downloads everything as JSON. Delete your account and it's gone, everywhere."],
  [ShieldCheck, "Private by design", "No ads, no tracking cookies, no recruiter access. Your search is nobody else's business."],
] as const;

const COMPARE: [string, string, string, string][] = [
  ["Unlimited jobs on the free plan", "Yes", "Yes", "Often capped"],
  ["Board, table and stage history", "Yes", "Build it yourself", "Yes"],
  ["Notes on each job", "Rich editor", "A cell", "Usually"],
  ["AI that only uses your verified facts", "Yes", "No", "Rarely says"],
  ["Free AI, or bring your own key", "Yes", "No", "Paid add-on"],
  ["Export everything, self-host", "Yes", "Yes", "No"],
];

export function LandingPage() {
  return (
    <SiteLayout>
      {/* Hero */}
      <section className="mx-auto max-w-6xl px-5 pb-12 pt-12 md:pt-20">
        <p className="mb-4 inline-flex items-center gap-2 rounded-full bg-sun/30 px-3 py-1 text-sm font-bold">
          <Sparkles size={15} aria-hidden="true" /> Free and open source
        </p>
        <h1 className="max-w-3xl text-4xl font-extrabold leading-[1.05] md:text-6xl">
          Your whole job search, <span className="text-brand-text">finally in one place.</span>
        </h1>
        <p className="mt-5 max-w-xl text-lg text-muted">
          Offerbase is a free, open-source tracker for every job you save, apply to and interview for. With notes that live on the job, and your data always yours.
        </p>
        <div className="mt-7 flex flex-wrap items-center gap-3">
          <AuthLink to="/sign-up" className={cn(buttonClass("primary"), "min-h-12 px-6 text-base")}>
            Start tracking free <ArrowRight size={18} aria-hidden="true" />
          </AuthLink>
          <a href="#demo" className={cn(buttonClass("secondary"), "min-h-12 px-6 text-base")}>
            Try the demo
          </a>
        </div>
        <p className="mt-3 text-sm text-muted">No card. No job limit. Works on your phone.</p>
      </section>

      {/* Interactive demo */}
      <section id="demo" className="scroll-mt-20 bg-sunk">
        <div className="mx-auto max-w-6xl px-5 py-14">
          <h2 className="text-3xl font-extrabold md:text-4xl">Try it right here</h2>
          <p className="mb-6 mt-2 max-w-2xl text-muted">Save a job, then move cards between stages and watch your numbers change. It all runs in your browser; nothing is saved.</p>
          <DemoBoard />
        </div>
      </section>

      {/* How it works */}
      <section className="mx-auto max-w-6xl px-5 py-16">
        <h2 className="text-3xl font-extrabold md:text-4xl">How it works</h2>
        <ol className="mt-8 grid gap-5 md:grid-cols-3">
          {STEPS.map(([title, body, tone], i) => (
            <li key={title} className="card p-6">
              <span className={cn("inline-flex size-10 items-center justify-center rounded-full text-lg font-extrabold", tone)}>{i + 1}</span>
              <h3 className="mt-4 text-xl font-extrabold">{title}</h3>
              <p className="mt-1 text-muted">{body}</p>
            </li>
          ))}
        </ol>
      </section>

      {/* Features */}
      <section id="features" className="scroll-mt-20 mx-auto max-w-6xl px-5 pb-16">
        <h2 className="text-3xl font-extrabold md:text-4xl">Everything the search needs, nothing it doesn't</h2>
        <div className="mt-8 grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
          {FEATURES.map(([Icon, title, body]) => (
            <div key={title} className="rounded-(--radius-card) border border-line p-6">
              <span className="inline-flex size-11 items-center justify-center rounded-xl bg-brand-soft text-brand-text">
                <Icon size={22} aria-hidden="true" />
              </span>
              <h3 className="mt-4 text-lg font-extrabold">{title}</h3>
              <p className="mt-1 text-muted">{body}</p>
            </div>
          ))}
        </div>
      </section>

      {/* AI + Claude */}
      <section className="bg-interviewing-soft">
        <div className="mx-auto grid max-w-6xl items-center gap-10 px-5 py-16 md:grid-cols-2">
          <div>
            <p className="mb-3 inline-flex items-center gap-2 text-sm font-extrabold uppercase tracking-wider text-interviewing">
              <Bot size={16} aria-hidden="true" /> Free AI, or bring your own
            </p>
            <h2 className="text-3xl font-extrabold md:text-4xl">AI that works from your real experience</h2>
            <p className="mt-4 text-lg text-muted">
              Use our free built-in AI, or your own Claude or OpenAI-compatible key. Offerbase gives it the job description and only the facts you've verified, then shows which requirements you can back up and where the gaps are. No invented bullet points.
            </p>
            <ul className="mt-5 flex flex-col gap-2 font-semibold">
              <li>• Works today: match check on every job, with a score you can explain</li>
              <li>• Works today: ask Claude about your pipeline through the Offerbase MCP server</li>
              <li>• Works today: tailored resumes and cover letters, built only from your evidence</li>
            </ul>
          </div>
          <figure className="card p-5 text-sm">
            <figcaption className="mb-3 flex items-center gap-2 text-xs font-bold uppercase tracking-wider text-muted">
              <FileText size={14} aria-hidden="true" /> In Claude, with Offerbase connected
            </figcaption>
            <p className="text-xs font-bold text-muted">You</p>
            <p className="mb-4 rounded-xl bg-sunk p-3">Which applications haven't moved in a week?</p>
            <p className="text-xs font-bold text-interviewing">Claude</p>
            <p>Two: Platform Engineer at Globex (applied 9 days ago) and Product Designer at Hooli (8 days). Want a short follow-up note for each?</p>
          </figure>
        </div>
      </section>

      {/* Comparison */}
      <section className="mx-auto max-w-6xl px-5 py-16">
        <h2 className="text-3xl font-extrabold md:text-4xl">Why not a spreadsheet?</h2>
        <p className="mt-2 max-w-2xl text-muted">Spreadsheets are free but blank. Most trackers are polished but cap you or keep your data. We think you shouldn't have to choose.</p>
        <div className="card mt-6 overflow-x-auto">
          <table className="w-full min-w-[36rem] text-left">
            <caption className="sr-only">Offerbase compared with a spreadsheet and a typical paid tracker</caption>
            <thead className="border-b border-line text-sm">
              <tr>
                <th scope="col" className="p-4 font-extrabold">
                  <span className="sr-only">Feature</span>
                </th>
                <th scope="col" className="p-4 font-extrabold text-brand-text">Offerbase</th>
                <th scope="col" className="p-4 font-extrabold">Spreadsheet</th>
                <th scope="col" className="p-4 font-extrabold">Typical paid tracker</th>
              </tr>
            </thead>
            <tbody>
              {COMPARE.map(([feature, ours, sheet, typical]) => (
                <tr key={feature} className="border-b border-line last:border-0">
                  <th scope="row" className="p-4 font-semibold">
                    {feature}
                  </th>
                  <td className="p-4 font-bold text-offer">{ours}</td>
                  <td className="p-4 text-muted">{sheet}</td>
                  <td className="p-4 text-muted">{typical}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>

      {/* Open source band */}
      <section className="bg-brand-soft">
        <div className="mx-auto grid max-w-6xl gap-8 px-5 py-14 md:grid-cols-[1.4fr_1fr] md:items-center">
          <div>
            <h2 className="text-3xl font-extrabold md:text-4xl">Open source, so you never get locked in</h2>
            <p className="mt-3 max-w-2xl text-lg text-muted">
              The whole app is Apache-2.0. Use our hosted version, or run your own with one command and keep every byte on your machine.
            </p>
          </div>
          <pre className="overflow-x-auto rounded-(--radius-card) bg-ink p-5 text-sm text-bg">
            <code>{"git clone …/offerbase\ndocker compose up -d\n# open http://localhost:8080"}</code>
          </pre>
        </div>
      </section>

      {/* FAQ teaser */}
      <section className="mx-auto max-w-3xl px-5 py-16">
        <h2 className="text-3xl font-extrabold md:text-4xl">Questions</h2>
        <div className="mt-6 flex flex-col gap-3">
          {FAQS.slice(0, 4).map(([q, a]) => (
            <details key={q} className="card group p-5">
              <summary className="font-bold">{q}</summary>
              <p className="mt-2 text-muted">{a}</p>
            </details>
          ))}
        </div>
        <Link to="/faq" className="link mt-5 inline-block font-semibold">
          All questions
        </Link>
      </section>

      {/* Final CTA */}
      <section className="mx-auto max-w-6xl px-5 pb-20">
        <div className="rounded-[28px] bg-brand px-6 py-12 text-center text-on-brand md:px-12">
          <h2 className="text-3xl font-extrabold md:text-4xl">Your next offer starts with one saved job.</h2>
          <AuthLink to="/sign-up" className={cn(buttonClass("secondary"), "mt-6 min-h-12 px-6 text-base")}>
            Create your free account <ArrowRight size={18} aria-hidden="true" />
          </AuthLink>
        </div>
      </section>
    </SiteLayout>
  );
}
