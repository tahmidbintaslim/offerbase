import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Plus, X } from "lucide-react";
import { api, unwrap, type Profile } from "../api/client";
import { Field, TextArea } from "../components/Field";
import { PageHead } from "../components/Layout";
import { StateView } from "../components/StateView";
import { Button } from "../ui/Button";

export function ProfilePage() {
  const profile = useQuery({ queryKey: ["profile"], queryFn: () => unwrap(api.GET("/api/profile")) });
  return (
    <>
      <PageHead title="Profile" sub="How you introduce yourself across Offerbase." />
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
  const setLink = (i: number, k: "label" | "url", v: string) => setP({ ...p, links: links.map((l, j) => (j === i ? { ...l, [k]: v } : l)) });
  const submit = (e: FormEvent) => (e.preventDefault(), save.mutate(p)); // the server ignores updated_at on input

  return (
    <form onSubmit={submit} className="card flex max-w-3xl flex-col gap-4 p-5">
      <div className="grid gap-4 sm:grid-cols-2">
        <Field label="Full name" maxLength={200} autoComplete="name" value={p.full_name} onChange={set("full_name")} />
        <Field label="Location" maxLength={200} value={p.location} onChange={set("location")} />
      </div>
      <Field label="Headline" maxLength={200} placeholder="Senior backend engineer" value={p.headline} onChange={set("headline")} />
      <TextArea label="Summary" maxLength={5000} value={p.summary} onChange={set("summary")} />
      <fieldset className="flex flex-col gap-3">
        <legend className="label mb-2">Links</legend>
        {links.map((l, i) => (
          <div className="grid grid-cols-[1fr_2fr_auto] items-end gap-2" key={i}>
            <Field label={`Link ${i + 1} label`} placeholder="GitHub" value={l.label ?? ""} onChange={(e) => setLink(i, "label", e.target.value)} />
            <Field label={`Link ${i + 1} URL`} type="url" placeholder="https://" value={l.url ?? ""} onChange={(e) => setLink(i, "url", e.target.value)} />
            <Button variant="ghost" size="icon" aria-label={`Remove link ${i + 1}`} onClick={() => setP({ ...p, links: links.filter((_, j) => j !== i) })}>
              <X size={17} aria-hidden="true" />
            </Button>
          </div>
        ))}
        <Button size="sm" className="self-start" onClick={() => setP({ ...p, links: [...links, { label: "", url: "" }] })} disabled={links.length >= 20}>
          <Plus size={15} aria-hidden="true" />
          Add link
        </Button>
      </fieldset>
      {save.isError && (
        <p role="alert" className="text-danger">
          {save.error.message}
        </p>
      )}
      <div className="flex items-center gap-3">
        <Button type="submit" variant="primary" disabled={save.isPending}>
          Save profile
        </Button>
        {save.isSuccess && (
          <span role="status" className="text-sm text-muted">
            Saved
          </span>
        )}
      </div>
    </form>
  );
}
