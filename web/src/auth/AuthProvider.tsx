import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { Navigate, Outlet, useNavigate } from "react-router";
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
export function RequireAuth() {
  const { user, expired, error } = useAuth();
  if (user === undefined) return <p className="p-6 text-muted">Loading…</p>;
  if (user === null) return <Navigate to={expired || error ? "/sign-in" : "/welcome"} replace />;
  return <Outlet />;
}
