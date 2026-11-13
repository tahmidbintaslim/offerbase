import { useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { api, unwrap } from "../api/client";
import { useAuth } from "../auth/AuthProvider";
import { Field } from "../components/Field";
import { Icon } from "../components/Icon";

export function SettingsPage() {
  const { user, forget } = useAuth();
  const [typed, setTyped] = useState("");
  const email = user?.email ?? "";
  const remove = useMutation({
    mutationFn: () => unwrap(api.DELETE("/api/account", {})),
    onSuccess: forget, // RequireAuth then redirects to sign-in
  });

  return (
    <>
      <div className="page-head">
        <div>
          <h1>Settings</h1>
          <p className="muted">Your account and your data.</p>
        </div>
      </div>
      <section className="panel stack" aria-labelledby="data">
        <h2 id="data">Your data</h2>
        <p>Everything Offerbase stores about you, as one JSON file.</p>
        <p>
          <a href="/api/export" download className="button">
            <Icon name="download" size={18} />
            Download my data (JSON)
          </a>
        </p>
      </section>
      <section className="panel stack" aria-labelledby="danger">
        <h2 id="danger">Delete account</h2>
        <p>This permanently deletes your account, profile, evidence, jobs and applications. It cannot be undone.</p>
        <Field label={`Type ${email} to confirm`} autoComplete="off" value={typed} onChange={(e) => setTyped(e.target.value)} />
        {remove.isError && <p role="alert" className="error">{remove.error.message}</p>}
        <div>
          <button type="button" className="danger" disabled={typed !== email || remove.isPending} onClick={() => remove.mutate()}>
            Delete my account
          </button>
        </div>
      </section>
    </>
  );
}
