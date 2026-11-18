import { lazy, Suspense, useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { Download, LogOut, UserRound } from "lucide-react";
import { Link } from "react-router";
import { api, unwrap } from "../api/client";
import { useAuth } from "../auth/AuthProvider";
import { Field } from "../components/Field";
import { AiSettings } from "./AiSettings";
import { PageHead } from "../components/Layout";
import { ThemeToggle } from "../components/ThemeToggle";
import { Button, buttonClass } from "../ui/Button";

const ClerkUserProfile = lazy(() => import("../auth/ClerkAuthProvider").then((m) => ({ default: m.ClerkUserProfile })));

export function SettingsPage() {
  const { mode, user, forget, signOut } = useAuth();
  const [typed, setTyped] = useState("");
  const email = user?.email ?? "";
  const remove = useMutation({
    mutationFn: () => unwrap(api.DELETE("/api/account", {})),
    onSuccess: forget, // RequireAuth then redirects to sign-in
  });

  const [exporting, setExporting] = useState(false);
  // Fetched through the API client so hosted (Bearer token) and cookie sessions both work.
  const download = async () => {
    setExporting(true);
    try {
      const data = await unwrap(api.GET("/api/export"));
      const a = document.createElement("a");
      a.href = URL.createObjectURL(new Blob([JSON.stringify(data, null, 2)], { type: "application/json" }));
      a.download = `offerbase-export-${new Date().toISOString().slice(0, 10)}.json`;
      a.click();
      URL.revokeObjectURL(a.href);
    } finally {
      setExporting(false);
    }
  };

  return (
    <>
      <PageHead title="Settings" sub="Your account and your data.">
        <Link to="/profile" className={buttonClass("secondary")}>
          <UserRound size={17} aria-hidden="true" /> Edit profile
        </Link>
      </PageHead>
      <div className="flex max-w-2xl flex-col gap-5">
        <section className="card flex flex-col gap-3 p-5" aria-labelledby="look">
          <h2 id="look" className="text-lg font-extrabold">Appearance</h2>
          <div className="flex items-center justify-between gap-3">
            <p className="text-muted">Light, dark, or match your device.</p>
            <ThemeToggle />
          </div>
        </section>
        <AiSettings />
        {mode === "clerk" && (
          <section className="flex flex-col gap-3" aria-labelledby="security">
            <h2 id="security" className="text-lg font-extrabold">Sign-in and security</h2>
            <p className="text-muted">Password, two-step verification (authenticator app and backup codes), linked Google account and active devices.</p>
            <div className="min-w-0">
              <Suspense fallback={<p className="text-muted">Loading…</p>}>
                <ClerkUserProfile />
              </Suspense>
            </div>
          </section>
        )}
        <section className="card flex flex-col gap-3 p-5" aria-labelledby="account">
          <h2 id="account" className="text-lg font-extrabold">Account</h2>
          <p className="break-all text-muted">Signed in as {email}</p>
          <Button className="self-start" onClick={() => signOut()}>
            <LogOut size={17} aria-hidden="true" />
            Sign out
          </Button>
        </section>
        <section className="card flex flex-col gap-3 p-5" aria-labelledby="data">
          <h2 id="data" className="text-lg font-extrabold">Your data</h2>
          <p className="text-muted">Everything Offerbase stores about you, as one JSON file.</p>
          <Button className="self-start" onClick={download} disabled={exporting}>
            <Download size={17} aria-hidden="true" />
            Download my data (JSON)
          </Button>
        </section>
        <section className="card flex flex-col gap-3 border-rejected-soft p-5" aria-labelledby="danger">
          <h2 id="danger" className="text-lg font-extrabold">Delete account</h2>
          <p className="text-muted">This permanently deletes your account, profile, evidence, jobs, contacts and notes. It cannot be undone.</p>
          <Field label={`Type ${email} to confirm`} autoComplete="off" value={typed} onChange={(e) => setTyped(e.target.value)} />
          {remove.isError && <p role="alert" className="text-danger">{remove.error.message}</p>}
          <Button variant="danger" className="self-start border-danger" disabled={typed !== email || remove.isPending} onClick={() => remove.mutate()}>
            Delete my account
          </Button>
        </section>
      </div>
    </>
  );
}
