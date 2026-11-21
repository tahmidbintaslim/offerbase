import { lazy, Suspense, useState, type FormEvent, type ReactNode } from "react";
import { Link, Navigate, useNavigate } from "react-router";
import { Field } from "../components/Field";
import { ThemeToggle } from "../components/ThemeToggle";
import { Button } from "../ui/Button";
import { Logo } from "../ui/Logo";
import { useAuth } from "./AuthProvider";

const ClerkSignIn = lazy(() => import("./ClerkAuthProvider").then((m) => ({ default: m.ClerkSignIn })));

export function SignIn({ initialMode = "signin" }: { initialMode?: "signin" | "signup" }) {
  const { mode: authMode, user, expired, error: authError, signIn, signUp } = useAuth();
  const navigate = useNavigate();
  const [mode, setMode] = useState(initialMode);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  if (user) return <Navigate to="/" replace />;
  const isSignUp = mode === "signup";
  if (authMode === "clerk") {
    return (
      <Shell>
        {expired && <p className="mb-4 rounded-xl border border-line bg-sunk px-4 py-2">Your session expired. Please sign in again.</p>}
        {authError && (
          <p role="alert" className="mb-4 rounded-xl border border-line bg-sunk px-4 py-2 text-danger">
            {authError}
          </p>
        )}
        <Suspense fallback={<p className="text-muted">Loading sign-in…</p>}>
          <ClerkSignIn signUp={isSignUp} />
        </Suspense>
      </Shell>
    );
  }

  async function submit(e: FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError("");
    try {
      await (isSignUp ? signUp : signIn)(email, password);
      navigate("/");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Something went wrong");
    } finally {
      setBusy(false);
    }
  }

  return (
    <Shell>
        <h1 className="mb-1 text-3xl font-extrabold">{isSignUp ? "Create account" : "Sign in"}</h1>
        <p className="mb-6 text-muted">{isSignUp ? "Free, and your data stays yours." : "Welcome back."}</p>
        {expired && <p className="mb-4 rounded-xl border border-line bg-sunk px-4 py-2">Your session expired. Please sign in again.</p>}
        <form onSubmit={submit} className="flex flex-col gap-4">
          <Field label="Email" type="email" autoComplete="email" required value={email} onChange={(e) => setEmail(e.target.value)} />
          <Field
            label="Password"
            type="password"
            autoComplete={isSignUp ? "new-password" : "current-password"}
            minLength={isSignUp ? 12 : undefined}
            required
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            hint={isSignUp ? "At least 12 characters. A short phrase works well." : undefined}
          />
          {error && (
            <p role="alert" className="text-danger">
              {error}
            </p>
          )}
          <Button type="submit" variant="primary" disabled={busy}>
            {isSignUp ? "Create account" : "Sign in"}
          </Button>
        </form>
        <button type="button" className="link mt-4 self-start font-semibold" onClick={() => (setMode(isSignUp ? "signin" : "signup"), setError(""))}>
          {isSignUp ? "I already have an account" : "Create an account instead"}
        </button>
    </Shell>
  );
}

function Shell({ children }: { children: ReactNode }) {
  return (
    <div className="flex min-h-dvh flex-col">
      <header className="flex items-center justify-between px-5 py-4">
        <Link to="/welcome" aria-label="Offerbase home" className="no-underline">
          <Logo />
        </Link>
        <ThemeToggle />
      </header>
      <main className="mx-auto flex w-full max-w-md flex-1 flex-col items-stretch justify-center px-5 pb-16">{children}</main>
    </div>
  );
}
