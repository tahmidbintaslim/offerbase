import { useState, type FormEvent } from "react";
import { Navigate, useNavigate } from "react-router";
import { BrandMark } from "../components/BrandMark";
import { Field } from "../components/Field";
import { useAuth } from "./AuthProvider";

export function SignIn() {
  const { user, expired, signIn, signUp } = useAuth();
  const navigate = useNavigate();
  const [mode, setMode] = useState<"signin" | "signup">("signin");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  if (user) return <Navigate to="/" replace />;
  const isSignUp = mode === "signup";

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
    <div className="cover-page">
      <div className="cover">
        <BrandMark size={72} />
        <span className="brand-name">Offerbase</span>
        <p>Your job search in one place you own: jobs, applications and the verified facts behind them.</p>
      </div>
    <main className="auth">
      <h1>{isSignUp ? "Create account" : "Sign in"}</h1>
      {expired && <p className="notice">Your session expired. Please sign in again.</p>}
      <form onSubmit={submit} className="stack">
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
          <p role="alert" className="error">
            {error}
          </p>
        )}
        <button type="submit" className="primary" disabled={busy}>
          {isSignUp ? "Create account" : "Sign in"}
        </button>
      </form>
      <button type="button" className="link" onClick={() => (setMode(isSignUp ? "signin" : "signup"), setError(""))}>
        {isSignUp ? "I already have an account" : "Create an account instead"}
      </button>
    </main>
    </div>
  );
}
