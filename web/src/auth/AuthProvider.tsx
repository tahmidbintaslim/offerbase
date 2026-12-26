import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { Navigate, Outlet, useLocation, useNavigate } from "react-router";
import { startPublicAnalytics } from "../lib/monitoring";
import { api, unwrap, UNAUTHORIZED_EVENT, type User } from "../api/client";

export type Auth = {
  /** "clerk" in hosted mode (Clerk renders sign-in); "local" for self-hosted password accounts. */
  mode: "local" | "clerk";
  /** undefined while the session check is in flight, null when signed out. */
  user: User | null | undefined;
  /** Why the last hosted sign-in couldn't open an account (shown on the sign-in page). */
  error?: string;
  /** True after the server rejected our session; cleared on the next sign-in. */
  expired: boolean;
  signIn(email: string, password: string): Promise<void>;
  signUp(email: string, password: string): Promise<void>;
  signOut(): Promise<void>;
  /** Clears local state after the server already ended the session (e.g. account deleted). */
  forget(): void;
};

export const AuthContext = createContext<Auth | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null | undefined>(undefined);
  const [expired, setExpired] = useState(false);
  const qc = useQueryClient();
  const navigate = useNavigate();

  useEffect(() => {
    api.GET("/api/me").then(({ data }) => setUser(data ?? null), () => setUser(null));
  }, []);

  const forget = useCallback(() => {
    setUser(null);
    qc.clear();
  }, [qc]);

  useEffect(() => {
    // RequireAuth redirects to /sign-in once the user is cleared.
    const onExpired = () => {
      setExpired(true);
      forget();
    };
    window.addEventListener(UNAUTHORIZED_EVENT, onExpired);
    return () => window.removeEventListener(UNAUTHORIZED_EVENT, onExpired);
  }, [forget]);

  const signIn = async (email: string, password: string) => {
    setUser(await unwrap(api.POST("/api/auth/login", { body: { email, password } })));
    setExpired(false);
  };
  const signUp = async (email: string, password: string) => {
    await unwrap(api.POST("/api/auth/signup", { body: { email, password } }));
    await signIn(email, password);
  };
  const signOut = async () => {
    await api.POST("/api/auth/logout", {});
    navigate("/welcome");
    forget();
  };

  return <AuthContext.Provider value={{ mode: "local", user, expired, signIn, signUp, signOut, forget }}>{children}</AuthContext.Provider>;
}

export function useAuth(): Auth {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth outside AuthProvider");
  return ctx;
}

/** Route guard: renders child routes only for a signed-in user. */
// Remembers (per browser) that someone was signed in, so a first-time visitor sees the landing page
// at once instead of "Loading…" while the session check (and Clerk's script) is still in flight.
const HINT = "offerbase-signed-in";
function hinted() {
  try {
    return localStorage.getItem(HINT) === "1";
  } catch {
    return false;
  }
}
// Only the first check of a page load may guess; later "loading" states (e.g. mid sign-in) must wait.
let guessing = !hinted();
/** Tests only: behave like a fresh page load. */
export function resetFirstLoadGuess() {
  guessing = !hinted();
}

export function RequireAuth() {
  const { user, expired, error } = useAuth();
  const atRoot = useLocation().pathname === "/";
  useEffect(() => {
    if (user === undefined) return;
    guessing = false;
    try {
      if (user) localStorage.setItem(HINT, "1");
      else localStorage.removeItem(HINT);
    } catch {
      // storage blocked: visitors just see "Loading…" as before
    }
  }, [user]);
  if (user === undefined) {
    // Only the bare address guesses; deep links (e.g. /tracker from the extension) wait for the answer.
    if (guessing && atRoot) return <Navigate to="/welcome" replace state={{ guess: true }} />;
    return <p className="p-6 text-muted">Loading…</p>;
  }
  if (user === null) return <Navigate to={expired || error ? "/sign-in" : "/welcome"} replace />;
  return <Outlet />;
}

/** Sends a signed-in user back to the app if RequireAuth guessed "signed out" too early. */
export function GuessedSignedOut({ children }: { children: ReactNode }) {
  const { user } = useAuth();
  const guess = (useLocation().state as { guess?: boolean } | null)?.guess;
  useEffect(() => {
    if (user !== undefined) guessing = false;
    // A visit that began at the bare address and turned out signed out is a public-page visit.
    if (user === null && guess) startPublicAnalytics();
  }, [user, guess]);
  if (user && guess) return <Navigate to="/" replace />;
  return children;
}
