// Hosted sign-in: Clerk owns the session; the API gets Clerk's short-lived token as a Bearer header.
// Loaded only when the server reports a publishable key, so self-hosted builds never fetch Clerk.
import { useCallback, useEffect, useState, type ReactNode } from "react";
import { ClerkProvider, SignIn, SignUp, useAuth as useClerkAuth, useClerk } from "@clerk/react";
import { useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "react-router";
import { api, setTokenGetter, UNAUTHORIZED_EVENT, type User } from "../api/client";
import { AuthContext } from "./AuthProvider";

// Clerk's widgets follow our tokens, so light/dark switches with the rest of the app.
const appearance = {
  variables: {
    colorPrimary: "var(--color-brand)",
    colorBackground: "var(--color-surface)",
    colorForeground: "var(--color-ink)",
    colorMutedForeground: "var(--color-muted)",
    colorInput: "var(--color-surface)",
    colorInputForeground: "var(--color-ink)",
    colorBorder: "var(--color-line-strong)",
    colorDanger: "var(--color-danger)",
    fontFamily: "var(--font-sans)",
    borderRadius: "0.75rem",
  },
};

export function ClerkRoot({ publishableKey, children }: { publishableKey: string; children: ReactNode }) {
  const navigate = useNavigate();
  return (
    <ClerkProvider
      publishableKey={publishableKey}
      appearance={appearance}
      routerPush={(to) => navigate(to)}
      routerReplace={(to) => navigate(to, { replace: true })}
      signInUrl="/sign-in"
      signUpUrl="/sign-up"
      afterSignOutUrl="/welcome"
    >
      <Bridge>{children}</Bridge>
    </ClerkProvider>
  );
}

function Bridge({ children }: { children: ReactNode }) {
  const { isLoaded, isSignedIn, getToken } = useClerkAuth();
  const clerk = useClerk();
  const qc = useQueryClient();
  const navigate = useNavigate();
  const [user, setUser] = useState<User | null | undefined>(undefined);
  const [expired, setExpired] = useState(false);

  useEffect(() => {
    if (!isLoaded) return;
    if (!isSignedIn) {
      setTokenGetter(null);
      setUser(null);
      qc.clear();
      return;
    }
    setTokenGetter(() => getToken());
    setExpired(false);
    // First sign-in also creates the Offerbase account on the server.
    api.GET("/api/me").then(({ data }) => setUser(data ?? null), () => setUser(null));
  }, [isLoaded, isSignedIn, getToken, qc]);

  const signOut = useCallback(async () => {
    await clerk.signOut();
    navigate("/welcome");
  }, [clerk, navigate]);

  useEffect(() => {
    const onExpired = () => {
      setExpired(true);
      void clerk.signOut();
    };
    window.addEventListener(UNAUTHORIZED_EVENT, onExpired);
    return () => window.removeEventListener(UNAUTHORIZED_EVENT, onExpired);
  }, [clerk]);

  const unsupported = () => Promise.reject(new Error("Use the Clerk sign-in form"));
  return (
    <AuthContext.Provider
      value={{ mode: "clerk", user: isLoaded ? user : undefined, expired, signIn: unsupported, signUp: unsupported, signOut, forget: () => void clerk.signOut() }}
    >
      {children}
    </AuthContext.Provider>
  );
}

export function ClerkSignIn({ signUp }: { signUp?: boolean }) {
  return signUp ? <SignUp routing="hash" forceRedirectUrl="/" /> : <SignIn routing="hash" forceRedirectUrl="/" />;
}
