// Tailored resume for this job: built only from verified evidence, every bullet linked to its source.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Download, PenLine, Wand2 } from "lucide-react";
import { useState } from "react";
import { Link } from "react-router";
import { api, unwrap, type Job, type Tailored, type TailoredContent } from "../api/client";
import { TextArea } from "../components/Field";
import { aiHeaders, providerName, useAiSettings } from "../lib/ai";
import { WritingCheck } from "../resume/WritingCheck";
import { Button } from "../ui/Button";

export function TailorCard({ job }: { job: Job }) {
  const qc = useQueryClient();
  const [ai] = useAiSettings();
  const key = ["tailored", job.id];
  const list = useQuery({ queryKey: key, queryFn: () => unwrap(api.GET("/api/jobs/{id}/tailored", { params: { path: { id: job.id } } })) });
  const evidence = useQuery({ queryKey: ["evidence", "", ""], queryFn: () => unwrap(api.GET("/api/evidence", {})) });
  const make = useMutation({
    mutationFn: () => unwrap(api.POST("/api/jobs/{id}/tailor", { params: { path: { id: job.id } }, headers: aiHeaders(ai) })),
    onSuccess: () => qc.invalidateQueries({ queryKey: key }),
  });
  const latest = list.data?.[0];
  const verified = (evidence.data ?? []).filter((e) => e.verified).length;
  const needsKey = ai.provider !== "builtin" && ai.provider !== "off" && !ai.key;

  return (
    <section aria-labelledby="tailor-h" className="card p-5">
      <h2 id="tailor-h" className="mb-1 flex items-center gap-2 text-lg font-extrabold">
        <Wand2 size={18} className="text-brand-text" aria-hidden="true" /> Tailored resume
      </h2>
      {latest ? (
        <Draft key={latest.id + latest.updated_at} t={latest} titles={new Map((evidence.data ?? []).map((e) => [e.id, e.title]))} />
      ) : (
        <p className="text-sm text-muted">A version of your resume for this job. Built only from evidence you've verified, rephrased to match the posting. Every bullet shows where it came from.</p>
      )}
      {ai.provider === "off" ? null : !job.description ? (
        <p className="mt-3 text-sm">Add the job description first.</p>
      ) : evidence.isSuccess && verified === 0 ? (
        <p className="mt-3 text-sm"><Link to="/evidence" className="link font-semibold">Verify some evidence</Link> first. That's what the resume is built from.</p>
      ) : needsKey ? (
        <p className="mt-3 text-sm">Add your API key in <Link to="/settings" className="link font-semibold">Settings</Link>, or switch to Offerbase free AI.</p>
      ) : (
        <>
          <p className="mt-3 rounded-xl bg-sunk px-3 py-2 text-xs text-muted">Sends this job description, your profile name and headline, and your {verified} verified evidence items to {providerName(ai)}.</p>
          <Button variant={latest ? "secondary" : "primary"} className="mt-3 w-full" onClick={() => make.mutate()} disabled={make.isPending}>
            {make.isPending ? "Tailoring…" : latest ? "Make a new version" : "Tailor my resume"}
          </Button>
        </>
      )}
      {make.error && (
        <p role="alert" className="mt-3 text-sm text-danger">
          {make.error.message}
        </p>
      )}
    </section>
  );
}

function Draft({ t, titles }: { t: Tailored; titles: Map<string, string> }) {
  const qc = useQueryClient();
  const [editing, setEditing] = useState(false);
  const [c, setC] = useState<TailoredContent>(t.content);
  const save = useMutation({
    mutationFn: () => unwrap(api.PUT("/api/tailored/{id}", { params: { path: { id: t.id } }, body: { content: c } })),
    onSuccess: () => (setEditing(false), qc.invalidateQueries({ queryKey: ["tailored", t.job_id] })),
  });
  const download = useMutation({
    mutationFn: async (format: "pdf" | "docx") => {
      const { data, response } = await api.GET("/api/tailored/{id}/export", { params: { path: { id: t.id }, query: { format } }, parseAs: "blob" });
      if (!response.ok || !data) throw new Error("Download failed");
      const name = /filename="([^"]+)"/.exec(response.headers.get("Content-Disposition") ?? "")?.[1] ?? `resume.${format}`;
      const a = document.createElement("a");
      a.href = URL.createObjectURL(data as Blob);
      a.download = name;
      a.click();
      URL.revokeObjectURL(a.href);
    },
  });
  const bullet = (gi: number, bi: number, text: string) =>
    setC({ ...c, experience: c.experience.map((g, i) => (i !== gi ? g : { ...g, bullets: g.bullets.map((b, j) => (j !== bi ? b : { ...b, text })) })) });

  return (
    <div className="mt-2 text-sm">
      {t.dropped > 0 && <p className="mb-3 rounded-xl bg-sunk px-3 py-2 text-xs text-muted">Left out {t.dropped} AI line{t.dropped === 1 ? "" : "s"} that couldn't be traced to your verified evidence.</p>}
      {editing ? (
        <TextArea label="Summary" rows={3} maxLength={600} value={c.summary} onChange={(e) => setC({ ...c, summary: e.target.value })} />
      ) : (
        c.summary && <p className="break-words">{c.summary}</p>
      )}
      {c.experience.map((g, gi) => (
        <div key={gi} className="mt-3">
          {g.role && <h3 className="break-words font-extrabold">{g.role.title}</h3>}
          <ul className="mt-1 flex flex-col gap-2">
            {g.bullets.map((b, bi) => (
              <li key={bi} className="break-words">
                {editing ? (
                  <TextArea label={`Bullet ${bi + 1}${g.role ? ` for ${g.role.title}` : ""}`} hideLabel rows={2} maxLength={300} value={b.text} onChange={(e) => bullet(gi, bi, e.target.value)} />
                ) : (
                  <>• {b.text}</>
                )}
                <span className="mt-0.5 block text-xs text-muted">Source: {b.evidence_ids.map((id) => titles.get(id) ?? "evidence").join(" · ")}</span>
              </li>
            ))}
          </ul>
        </div>
      ))}
      {c.skills.length > 0 && (
        <p className="mt-3 break-words">
          <span className="font-extrabold">Skills: </span>
          {c.skills.join(", ")}
        </p>
      )}
      {c.education.length > 0 && (
        <p className="mt-2 break-words">
          <span className="font-extrabold">Education: </span>
          {c.education.map((e) => e.title).join("; ")}
        </p>
      )}
      <div className="mt-4 flex flex-wrap gap-2">
        {editing ? (
          <>
            <Button size="sm" variant="primary" onClick={() => save.mutate()} disabled={save.isPending}>Save changes</Button>
            <Button size="sm" variant="ghost" onClick={() => (setC(t.content), setEditing(false))}>Cancel</Button>
          </>
        ) : (
          <>
            <Button size="sm" variant="primary" onClick={() => download.mutate("pdf")} disabled={download.isPending}>
              <Download size={15} aria-hidden="true" /> PDF
            </Button>
            <Button size="sm" onClick={() => download.mutate("docx")} disabled={download.isPending}>
              <Download size={15} aria-hidden="true" /> Word
            </Button>
            <Button size="sm" variant="ghost" onClick={() => setEditing(true)}>
              <PenLine size={15} aria-hidden="true" /> Edit
            </Button>
          </>
        )}
      </div>
      {(save.error || download.error) && (
        <p role="alert" className="mt-2 text-danger">
          {(save.error ?? download.error)!.message}
        </p>
      )}
      <p className="mt-3 text-xs text-muted">Drafted with {t.model}. Check every line before you send it.</p>
      {!editing && <WritingCheck what="draft" text={[c.summary, ...c.experience.flatMap((g) => [g.role?.title ?? "", ...g.bullets.map((b) => b.text)])].filter(Boolean).join("\n")} />}
    </div>
  );
}
