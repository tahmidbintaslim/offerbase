// Hosted sign-in: Clerk owns the session; the API gets Clerk's short-lived token as a Bearer header.
// Loaded only when the server reports a publishable key, so self-hosted builds never fetch Clerk.
import { useCallback, useEffect, useState, type ReactNode } from "react";
import { ClerkProvider, SignIn, SignUp, UserButton, UserProfile, useAuth as useClerkAuth, useClerk } from "@clerk/react";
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
  const [error, setError] = useState("");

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
    setError("");
    // First sign-in also creates the Offerbase account on the server.
    api.GET("/api/me").then(
      ({ data, error }) => {
        if (data) return setUser(data);
        // e.g. 409: this email already has a password account. Don't leave a half-signed-in state.
        setError((error as { error?: string } | undefined)?.error ?? "Couldn't open your account");
        setUser(null);
        void clerk.signOut();
      },
      () => (setError("Couldn't reach Offerbase. Try again."), setUser(null)),
    );
  }, [isLoaded, isSignedIn, getToken, qc, clerk]);

  // Leave the signed-in pages first, so nothing renders against a session that's going away.
  const signOut = useCallback(async () => {
    navigate("/welcome");
    await clerk.signOut();
  }, [clerk, navigate]);

  useEffect(() => {
    const onExpired = () => {
      setExpired(true);
      void clerk.signOut();
    };
    window.addEventListener(UNAUTHORIZED_EVENT, onExpired);
    return () => window.removeEventListener(UNAUTHORIZED_EVENT, onExpired);
  }, [clerk]);

  // Clerk navigates after sign-in a beat before isSignedIn flips; while its session is already active,
  // report "loading" so the route guard doesn't bounce the user to the landing page.
  const shown = !isLoaded || (user == null && !error && (isSignedIn || clerk.session?.status === "active")) ? undefined : user;
  const unsupported = () => Promise.reject(new Error("Use the Clerk sign-in form"));
  return (
    <AuthContext.Provider
      value={{ mode: "clerk", user: shown, expired, error, signIn: unsupported, signUp: unsupported, signOut, forget: () => void clerk.signOut() }}
    >
      {children}
    </AuthContext.Provider>
  );
}

export function ClerkSignIn({ signUp }: { signUp?: boolean }) {
  return signUp ? <SignUp routing="hash" forceRedirectUrl="/" /> : <SignIn routing="hash" forceRedirectUrl="/" />;
}

/** Avatar menu: manage account, MFA and connected accounts, sign out. */
export function ClerkUserButton() {
  // Clerk's account widgets throw when rendered signed-out (e.g. mid sign-out), which would blank the app.
  if (!useClerkAuth().isSignedIn) return null;
  return <UserButton userProfileMode="navigation" userProfileUrl="/settings" />;
}

/** Full account panel (password, MFA, Google link, sessions) embedded in Settings. */
export function ClerkUserProfile() {
  if (!useClerkAuth().isSignedIn) return null;
  return (
    <div className="ob-clerk-profile">
      <UserProfile routing="hash" />
    </div>
  );
}
