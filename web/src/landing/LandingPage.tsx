import { ArrowRight, Check } from "lucide-react";
import { Link } from "react-router";
import type { Status } from "../api/client";
import { ThemeToggle } from "../components/ThemeToggle";
import { cn } from "../lib/cn";
import { STAGE, statusLabel } from "../lib/stages";
import { buttonClass } from "../ui/Button";
import { CompanyAvatar } from "../ui/CompanyAvatar";
import { Logo } from "../ui/Logo";

/** Example board for the hero. Company names are fictional. */
const SAMPLE: [Status, [string, string, string][]][] = [
  ["saved", [["Staff Engineer", "Initech", "USD 180–210k"], ["Data Engineer", "Wayne Ent.", "Remote"]]],
  ["applied", [["Platform Engineer", "Globex", "Applied 3d ago"]]],
  ["interviewing", [["Senior Backend Engineer", "Acme Pay", "Round 2 on Thursday"]]],
  ["offer", [["Site Reliability Engineer", "Umbrella", "Decide by Friday"]]],
];

const POINTS = [
  ["Track without limits", "Save every job and move it through stages on a board or a table. No cap on how many, and no paywall on the basics."],
  ["Notes where the job is", "Recruiter names, questions to ask, prep checklists: a real notes editor on every job, not a tiny text box."],
  ["Your facts, verified", "Keep the roles, results and projects of your career in one library, and mark what's confirmed. That's what your applications will be built from."],
  ["Yours to take with you", "Export everything as one file or delete your account in a click. Open source, so you can also run it yourself."],
];

export function LandingPage() {
  return (
    <div className="min-h-dvh overflow-x-clip">
      <header className="mx-auto flex max-w-6xl items-center justify-between px-5 py-4">
        <Logo />
        <div className="flex items-center gap-2">
          <ThemeToggle />
          <Link to="/sign-in" className={buttonClass("secondary")}>
            Sign in
          </Link>
        </div>
      </header>

      <main>
        <section className="mx-auto max-w-6xl px-5 pb-10 pt-10 md:pt-16">
          <h1 className="max-w-3xl text-4xl font-extrabold leading-[1.05] md:text-6xl">
            Your whole job search, <span className="text-brand-text">finally in one place.</span>
          </h1>
          <p className="mt-5 max-w-xl text-lg text-muted">
            Offerbase is a free, open-source tracker for every job you save, apply to and interview for. With notes that live on the job, and your data always yours.
          </p>
          <div className="mt-7 flex flex-wrap items-center gap-3">
            <Link to="/sign-in" className={cn(buttonClass("primary"), "min-h-12 px-6 text-base")}>
              Start tracking free <ArrowRight size={18} aria-hidden="true" />
            </Link>
            <span className="text-sm text-muted">No card. No job limit.</span>
          </div>

          <div aria-label="Example tracker board" role="img" className="card mt-12 -rotate-1 p-3 md:p-5">
            <div className="flex gap-3 overflow-hidden">
              {SAMPLE.map(([status, cards]) => (
                <div key={status} className="w-56 shrink-0 md:flex-1">
                  <div className={cn("mb-2 flex justify-between rounded-xl px-3 py-2 text-sm font-extrabold", STAGE[status].chip)}>
                    <span>{statusLabel(status)}</span>
                    <span>{cards.length}</span>
                  </div>
                  <div className="flex flex-col gap-2">
                    {cards.map(([title, company, meta]) => (
                      <div key={title} className="rounded-xl border border-line bg-surface p-3">
                        <div className="flex items-center gap-2.5">
                          <CompanyAvatar name={company} />
                          <div className="min-w-0">
                            <p className="truncate font-bold">{title}</p>
                            <p className="truncate text-sm text-muted">{company}</p>
                          </div>
                        </div>
                        <p className="mt-2 text-xs text-muted">{meta}</p>
                      </div>
                    ))}
                  </div>
                </div>
              ))}
            </div>
          </div>
        </section>

        <section className="mx-auto grid max-w-6xl gap-x-12 gap-y-8 px-5 py-14 md:grid-cols-2">
          {POINTS.map(([title, body]) => (
            <div key={title} className="flex gap-4">
              <span className="mt-1 inline-flex size-7 shrink-0 items-center justify-center rounded-full bg-offer-soft text-offer">
                <Check size={16} aria-hidden="true" strokeWidth={3} />
              </span>
              <div>
                <h2 className="text-xl font-extrabold">{title}</h2>
                <p className="mt-1 max-w-prose text-muted">{body}</p>
              </div>
            </div>
          ))}
        </section>

        <section className="bg-brand-soft">
          <div className="mx-auto max-w-6xl px-5 py-14">
            <h2 className="max-w-2xl text-3xl font-extrabold md:text-4xl">Coming next: AI that works from your real experience.</h2>
            <p className="mt-3 max-w-2xl text-lg text-muted">
              Resume tailoring and match scores built only from the facts you've verified, using your own AI key or Claude. No invented bullet points, and no AI subscription from us.
            </p>
            <Link to="/sign-in" className={cn(buttonClass("primary"), "mt-6 min-h-12 px-6 text-base")}>
              Create your free account
            </Link>
          </div>
        </section>
      </main>

      <footer className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-3 px-5 py-8 text-sm text-muted">
        <Logo size={24} />
        <span>Open source under Apache-2.0.</span>
      </footer>
    </div>
  );
}
