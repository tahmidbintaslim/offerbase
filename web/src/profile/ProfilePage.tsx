import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, unwrap, type Profile } from "../api/client";
import { Field, TextArea } from "../components/Field";
import { StateView } from "../components/StateView";

export function ProfilePage() {
  const profile = useQuery({ queryKey: ["profile"], queryFn: () => unwrap(api.GET("/api/profile")) });
  return (
    <>
      <div className="page-head">
        <div>
          <h1>Profile</h1>
          <p className="muted">How you introduce yourself across Offerbase.</p>
        </div>
      </div>
      <StateView query={profile}>{(p) => <ProfileForm initial={p} />}</StateView>
    </>
  );
}

function ProfileForm({ initial }: { initial: Profile }) {
  const qc = useQueryClient();
  const [p, setP] = useState<Profile>(initial);
  const links = p.links;
  const save = useMutation({
    mutationFn: (body: Profile) => unwrap(api.PUT("/api/profile", { body })),
    onSuccess: (saved) => qc.setQueryData(["profile"], saved),
  });
  const set = (k: keyof Profile) => (e: { target: { value: string } }) => setP({ ...p, [k]: e.target.value });
  const setLink = (i: number, k: "label" | "url", v: string) =>
    setP({ ...p, links: links.map((l, j) => (j === i ? { ...l, [k]: v } : l)) });

  function submit(e: FormEvent) {
    e.preventDefault();
    save.mutate(p); // the server ignores updated_at on input
  }

  return (
    <form onSubmit={submit} className="stack panel">
      <div className="row">
        <Field label="Full name" maxLength={200} value={p.full_name} onChange={set("full_name")} />
        <Field label="Headline" maxLength={200} value={p.headline} onChange={set("headline")} />
        <Field label="Location" maxLength={200} value={p.location} onChange={set("location")} />
      </div>
      <TextArea label="Summary" maxLength={5000} value={p.summary} onChange={set("summary")} />
      <fieldset className="stack">
        <legend>Links</legend>
        {links.map((l, i) => (
          <div className="row" key={i}>
            <Field label={`Link ${i + 1} label`} value={l.label ?? ""} onChange={(e) => setLink(i, "label", e.target.value)} />
            <Field label={`Link ${i + 1} URL`} type="url" value={l.url ?? ""} onChange={(e) => setLink(i, "url", e.target.value)} />
            <button type="button" onClick={() => setP({ ...p, links: links.filter((_, j) => j !== i) })}>
              Remove link {i + 1}
            </button>
          </div>
        ))}
        <div>
          <button type="button" onClick={() => setP({ ...p, links: [...links, { label: "", url: "" }] })} disabled={links.length >= 20}>
            Add link
          </button>
        </div>
      </fieldset>
      {save.isError && (
        <p role="alert" className="error">
          {save.error.message}
        </p>
      )}
      <div className="row">
        <button type="submit" className="primary" disabled={save.isPending}>
          Save profile
        </button>
        {save.isSuccess && (
          <span role="status" className="muted">
            Saved
          </span>
        )}
      </div>
    </form>
  );
}
