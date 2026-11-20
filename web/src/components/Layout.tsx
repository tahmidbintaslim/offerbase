import { BadgeCheck, ChartColumnBig, FileText, Home, KanbanSquare, LogOut, Settings, UserRound, UsersRound } from "lucide-react";
import { lazy, Suspense } from "react";
import { Link, NavLink, Outlet } from "react-router";
import { useAuth } from "../auth/AuthProvider";
import { cn } from "../lib/cn";
import { Button } from "../ui/Button";
import { Logo } from "../ui/Logo";
import { ThemeToggle } from "./ThemeToggle";

const NAV = [
  ["/", "Home", Home],
  ["/tracker", "Tracker", KanbanSquare],
  ["/resume", "Resume", FileText],
  ["/evidence", "Evidence", BadgeCheck],
  ["/contacts", "Contacts", UsersRound],
  ["/insights", "Insights", ChartColumnBig],
  ["/profile", "Profile", UserRound],
  ["/settings", "Settings", Settings],
] as const;

const ClerkUserButton = lazy(() => import("../auth/ClerkAuthProvider").then((m) => ({ default: m.ClerkUserButton })));

// Phones get the five daily destinations (Insights is linked from Home); Profile and Settings sit behind the top-bar settings icon.
const PHONE_NAV = NAV.slice(0, 5);

/** Desktop: sidebar. Phones: top bar plus a bottom tab bar within thumb reach. */
export function Layout() {
  const { mode, user, signOut } = useAuth();
  return (
    <div className="min-h-dvh md:grid md:grid-cols-[15rem_minmax(0,1fr)]">
      <a href="#main" className="sr-only-focus">
        Skip to content
      </a>

      <aside className="sticky top-0 hidden h-dvh flex-col gap-6 border-r border-line bg-surface p-4 md:flex">
        <Link to="/" aria-label="Offerbase home" className="px-2 pt-1 no-underline">
          <Logo />
        </Link>
        <nav aria-label="Main" className="flex flex-col gap-1">
          {NAV.map(([to, label, Icon]) => (
            <NavLink
              key={to}
              to={to}
              end={to === "/"}
              className={({ isActive }) =>
                cn("flex min-h-10 items-center gap-3 rounded-xl px-3 font-semibold text-muted no-underline hover:bg-sunk hover:text-ink", isActive && "bg-brand-soft text-brand-text hover:bg-brand-soft hover:text-brand-text")
              }
            >
              <Icon size={19} aria-hidden="true" />
              {label}
            </NavLink>
          ))}
        </nav>
        <div className="mt-auto flex flex-col gap-3 border-t border-line pt-4">
          <ThemeToggle className="self-start" />
          <div className="flex min-w-0 items-center gap-2 px-1">
            {mode === "clerk" && (
              <Suspense fallback={null}>
                <ClerkUserButton />
              </Suspense>
            )}
            <span className="truncate text-xs text-muted" title={user?.email}>
              {user?.email}
            </span>
          </div>
          <Button variant="ghost" className="justify-start" onClick={() => signOut()}>
            <LogOut size={17} aria-hidden="true" />
            Sign out
          </Button>
        </div>
      </aside>

      <header className="sticky top-0 z-20 flex items-center justify-between border-b border-line bg-surface/95 px-4 py-2.5 backdrop-blur md:hidden">
        <Link to="/" aria-label="Offerbase home" className="no-underline">
          <Logo size={28} />
        </Link>
        <div className="flex items-center gap-1">
          <ThemeToggle />
          <NavLink to="/settings" aria-label="Settings and profile" className={({ isActive }) => cn("inline-flex size-10 items-center justify-center rounded-xl text-muted hover:bg-sunk", isActive && "text-brand-text")}>
            <Settings size={20} aria-hidden="true" />
          </NavLink>
        </div>
      </header>

      <main id="main" tabIndex={-1} className="min-w-0 px-4 pb-28 pt-5 outline-none md:px-10 md:pb-12 md:pt-8">
        {import.meta.env.VITE_DEMO === "1" && (
          <p className="mb-5 rounded-xl border border-line bg-sunk px-4 py-2 text-sm text-muted">
            Demo with sample data. Nothing you enter leaves this browser, and a reload resets it.{" "}
            {import.meta.env.VITE_APP_URL && (
              <a href={`${import.meta.env.VITE_APP_URL}/sign-up`} className="link font-semibold">
                Create a real account
              </a>
            )}
          </p>
        )}
        <Suspense fallback={<p className="text-muted" aria-live="polite">Loading…</p>}>
          <Outlet />
        </Suspense>
      </main>

      <nav aria-label="Main" className="fixed inset-x-0 bottom-0 z-20 grid grid-cols-5 border-t border-line bg-surface pb-[env(safe-area-inset-bottom)] md:hidden">
        {PHONE_NAV.map(([to, label, Icon]) => (
          <NavLink
            key={to}
            to={to}
            end={to === "/"}
            className={({ isActive }) => cn("flex min-h-14 flex-col items-center justify-center gap-0.5 text-[11px] font-semibold text-muted no-underline", isActive && "text-brand-text")}
          >
            <Icon size={21} aria-hidden="true" />
            {label}
          </NavLink>
        ))}
      </nav>
    </div>
  );
}

export function PageHead({ title, sub, children }: { title: string; sub?: string; children?: React.ReactNode }) {
  return (
    <div className="mb-6 flex flex-wrap items-end justify-between gap-3">
      <div className="min-w-0">
        <h1 className="text-2xl font-extrabold md:text-3xl">{title}</h1>
        {sub && <p className="mt-1 max-w-prose text-pretty text-muted">{sub}</p>}
      </div>
      {children}
    </div>
  );
}
