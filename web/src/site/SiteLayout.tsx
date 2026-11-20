// Shared header and footer for the public pages (landing, pricing, FAQ, legal).
import { Menu } from "lucide-react";
import type { ReactNode } from "react";
import { AuthLink } from "./AuthLink";
import { Link, NavLink } from "react-router";
import { ThemeToggle } from "../components/ThemeToggle";
import { cn } from "../lib/cn";
import { buttonClass } from "../ui/Button";
import { Logo } from "../ui/Logo";

const LINKS = [
  ["/welcome#demo", "Demo"],
  ["/welcome#features", "Features"],
  ["/pricing", "Pricing"],
  ["/faq", "FAQ"],
] as const;

const navClass = "rounded-lg px-3 py-2 font-semibold text-muted no-underline hover:bg-sunk hover:text-ink";

export function SiteLayout({ children }: { children: ReactNode }) {
  return (
    <div className="flex min-h-dvh flex-col overflow-x-clip">
      <a href="#main" className="sr-only-focus">
        Skip to content
      </a>
      <header className="sticky top-0 z-30 border-b border-line bg-bg/90 backdrop-blur">
        <div className="mx-auto flex max-w-6xl items-center justify-between gap-3 px-5 py-3">
          <Link to="/welcome" aria-label="Offerbase home" className="no-underline">
            <Logo />
          </Link>
          <nav aria-label="Site" className="hidden items-center gap-1 md:flex">
            {LINKS.map(([to, label]) => (
              <Link key={to} to={to} className={navClass}>
                {label}
              </Link>
            ))}
          </nav>
          <div className="flex items-center gap-2">
            <ThemeToggle className="hidden sm:flex" />
            <AuthLink to="/sign-in" className={cn(buttonClass("ghost"), "hidden sm:inline-flex")}>
              Sign in
            </AuthLink>
            <AuthLink to="/sign-up" className={buttonClass("primary")}>
              Get started
            </AuthLink>
            {/* Phones: the same links in a disclosure, no script needed. */}
            <details className="relative md:hidden">
              <summary aria-label="Menu" className={cn(buttonClass("secondary"), "list-none px-2.5 [&::-webkit-details-marker]:hidden")}>
                <Menu size={20} aria-hidden="true" />
              </summary>
              <div
                className="card absolute right-0 top-12 flex w-56 flex-col p-2"
                onClick={(e) => (e.target as HTMLElement).closest("a") && e.currentTarget.parentElement?.removeAttribute("open")}
              >
                {LINKS.map(([to, label]) => (
                  <Link key={to} to={to} className={navClass}>
                    {label}
                  </Link>
                ))}
                <AuthLink to="/sign-in" className={navClass}>
                  Sign in
                </AuthLink>
                <ThemeToggle className="m-2 self-start" />
              </div>
            </details>
          </div>
        </div>
      </header>

      <main id="main" className="flex-1">
        {children}
      </main>

      <footer className="border-t border-line bg-surface">
        <div className="mx-auto grid max-w-6xl gap-8 px-5 py-10 sm:grid-cols-2 md:grid-cols-4">
          <div>
            <Logo size={26} />
            <p className="mt-3 max-w-xs text-sm text-muted">The open-source, candidate-owned home for your job search.</p>
          </div>
          <FooterCol title="Product" links={[["/welcome#features", "Features"], ["/pricing", "Pricing"], ["/faq", "FAQ"], ["/sign-up", "Create account"]]} />
          <FooterCol title="Legal" links={[["/privacy", "Privacy"], ["/terms", "Terms"]]} />
          <div>
            <h2 className="text-sm font-extrabold">Open source</h2>
            <p className="mt-2 text-sm text-muted">Apache-2.0. Run it yourself with one command, or use ours.</p>
          </div>
        </div>
        <p className="mx-auto max-w-6xl px-5 pb-8 text-xs text-muted">© 2026 Offerbase contributors.</p>
      </footer>
    </div>
  );
}

function FooterCol({ title, links }: { title: string; links: [string, string][] }) {
  return (
    <div>
      <h2 className="text-sm font-extrabold">{title}</h2>
      <ul className="mt-2 flex flex-col gap-1.5">
        {links.map(([to, label]) => (
          <li key={to}>
            {to === "/sign-up" ? (
              <AuthLink to="/sign-up" className="text-sm text-muted no-underline hover:text-ink hover:underline">
                {label}
              </AuthLink>
            ) : (
              <NavLink to={to} className="text-sm text-muted no-underline hover:text-ink hover:underline">
                {label}
              </NavLink>
            )}
          </li>
        ))}
      </ul>
    </div>
  );
}

/** Page title block for the simple public pages. */
export function SiteHero({ eyebrow, title, children }: { eyebrow?: string; title: string; children?: ReactNode }) {
  return (
    <section className="mx-auto max-w-6xl px-5 pb-6 pt-12 md:pt-16">
      {eyebrow && <p className="mb-2 text-sm font-extrabold uppercase tracking-wider text-brand-text">{eyebrow}</p>}
      <h1 className="max-w-3xl text-4xl font-extrabold leading-tight md:text-5xl">{title}</h1>
      {children && <div className="mt-4 max-w-2xl text-lg text-muted">{children}</div>}
    </section>
  );
}
