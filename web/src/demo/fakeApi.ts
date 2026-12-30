// Demo mode (VITE_DEMO=1): an in-memory stand-in for the Go API so the real UI runs as a static site.
// Sample data only; nothing leaves the browser and everything resets on reload.
import type { Application, Contact, Evidence, Job, Profile, Status, User } from "../api/client";

const day = 86_400_000;
const ago = (d: number) => new Date(Date.now() - d * day).toISOString();
const inDays = (n: number) => {
  const d = new Date();
  d.setDate(d.getDate() + n);
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
};
let seq = 100;
const id = () => `00000000-0000-4000-8000-${String(++seq).padStart(12, "0")}`;

type App = Application & { events: NonNullable<Application["events"]> };
const user: User = { id: id(), email: "demo@offerbase.app", created_at: ago(30) };
let signedIn = true;
let profile: Profile = { full_name: "Ada Lovelace", headline: "Senior backend engineer", location: "Remote (EU)", summary: "Backend engineer who likes boring, reliable systems.", links: [{ label: "GitHub", url: "https://github.com/" }], updated_at: ago(5) };
let evidence: Evidence[] = [];
let jobs: Job[] = [];
let apps: App[] = [];
let contacts: Contact[] = [];
const tailored: { id: string; job_id: string; provider: "builtin"; model: string; dropped: number; created_at: string; updated_at: string; content: unknown }[] = [];
let resumes: { id: string; name: string; source: "pdf" | "text"; text: string; created_at: string }[] = [];

function seed() {
  const fact = (kind: Evidence["kind"], title: string, body: string, verified: boolean, d: number): Evidence => ({ id: id(), parent_id: null, kind, title, body, details: {}, source: "manual", verified, created_at: ago(d), updated_at: ago(d) });
  evidence = [
    fact("achievement", "Cut p95 API latency 40% by redesigning the caching layer", "Payments API at 1.2k rps. Moved hot reads to a write-through cache; p95 went from 310 ms to 185 ms.", true, 12),
    fact("project", "Led migration of 12 services from Python to Go", "Six months, four engineers, zero downtime.", true, 11),
    fact("role", "Senior Backend Engineer, Northwind (2021–2026)", "", true, 10),
    fact("skill", "PostgreSQL performance tuning", "", false, 3),
    fact("story", "Handled a payments outage during Black Friday", "", false, 2),
  ];
  const desc = "We're hiring a backend engineer to own our payments platform.\n\nYou will design APIs, run Postgres at scale and mentor two engineers. You've shipped production Go and care about reliability.\n\nRemote within EU time zones.";
  const job = (title: string, company: string, d: number): Job => ({ id: id(), url: `https://jobs.example.com/${company.toLowerCase().replace(/\W+/g, "-")}`, company, title, location: "Remote", description: desc, source: "manual", salary_min: 120000 + (d % 5) * 10000, salary_max: 150000 + (d % 5) * 10000, salary_currency: "USD", deadline: null, excitement: (d % 3) + 3, notes: {}, created_at: ago(d), updated_at: ago(d) });
  jobs = [
    job("Backend Engineer (Payments)", "Stark Industries", 1),
    job("Data Platform Engineer", "Wayne Enterprises", 2),
    job("Site Reliability Engineer", "Umbrella", 20),
    job("Go Developer", "Hooli", 25),
    job("Senior Backend Engineer", "Acme Payments", 18),
    job("Platform Engineer", "Globex", 16),
    job("Staff Engineer, Infrastructure", "Initech", 6),
  ];
  const track = (j: Job, path: [Status, number][], next_step = "", next_step_due: string | null = null): App => {
    const events = path.map(([s, d], i) => ({ from_status: i ? path[i - 1][0] : null, to_status: s, at: ago(d) }));
    const [last, lastD] = path[path.length - 1];
    return { id: id(), job_id: j.id, status: last, notes: "", applied_at: path.find(([s]) => s === "applied") ? ago(path.find(([s]) => s === "applied")![1]) : null, next_step, next_step_due, created_at: ago(path[0][1]), updated_at: ago(lastD), events };
  };
  apps = [
    track(jobs[2], [["saved", 20], ["applied", 19], ["interviewing", 12], ["offer", 4]], "Answer Priya about the offer", inDays(0)),
    track(jobs[3], [["saved", 25], ["applied", 24], ["rejected", 14]]),
    track(jobs[4], [["saved", 18], ["applied", 17], ["interviewing", 9]], "Send Marcus the system design notes", inDays(-2)),
    track(jobs[5], [["saved", 16], ["applied", 11]], "Ask Lena who is hiring for the team", inDays(3)),
    track(jobs[6], [["saved", 6]]),
  ];
  const person = (name: string, company: string, role: string, job: Job | null, d: number | null, notes = ""): Contact => ({ id: id(), job_id: job?.id ?? null, name, company, role, email: "", link: "", notes, last_contacted: d === null ? null : ago(d).slice(0, 10), created_at: ago(20), updated_at: ago(2) });
  contacts = [
    person("Priya Raman", "Umbrella", "Recruiter", jobs[2], 4, "Sent offer details. Wants an answer by Friday."),
    person("Marcus Bell", "Acme Payments", "Engineering manager", jobs[4], 9, "Ran round 2. Asked about on-call load."),
    person("Lena Ortiz", "Globex", "Former colleague", jobs[5], 12, "Referred me. Follow up after a week of silence."),
    person("Sam Okafor", "Hooli", "Recruiter", null, null),
  ];
}
seed();

const json = (status: number, body?: unknown) =>
  new Response(body === undefined ? null : JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });
const notFound = () => json(404, { error: "not found" });
const now = () => new Date().toISOString();
const strip = ({ events: _e, ...a }: App): Application => a;

async function handle(method: string, url: URL, body: any): Promise<Response> {
  const p = url.pathname;
  if (p === "/api/auth/login" || p === "/api/auth/signup") return (signedIn = true), json(p.endsWith("login") ? 200 : 201, user);
  if (p === "/api/auth/logout") return (signedIn = false), json(204);
  if (!signedIn) return json(401, { error: "authentication required" });
  if (p === "/api/me") return json(200, user);
  if (p === "/api/profile") return method === "PUT" ? ((profile = { ...body, updated_at: now() }), json(200, profile)) : json(200, profile);
  if (p === "/api/account" && method === "DELETE") return (evidence = []), (jobs = []), (apps = []), (contacts = []), (signedIn = false), json(204);
  if (p === "/api/export") return json(200, { exported_at: now(), user, profile, evidence, jobs, applications: apps, contacts });

  if (p === "/api/ai/status") return json(200, { builtin_available: true, builtin_model: "demo", daily_limit: 20, used_today: 0, custom_base_url_allowed: false });
  if (/^\/api\/jobs\/[^/]+\/match$/.test(p)) {
    // Demo only: a fixed reading of the sample description, matched to verified sample evidence by keyword.
    const ver = evidence.filter((e) => e.verified);
    const find = (re: RegExp) => ver.filter((e) => re.test(`${e.title} ${e.body}`)).map((e) => e.id);
    const reqs = [
      ["Production Go experience", true, find(/\bGo\b/)],
      ["Run PostgreSQL at scale", true, find(/postgres|cache|latency/i)],
      ["Design and own APIs", true, find(/API/)],
      ["Care about reliability", false, find(/latency|downtime|reliab/i)],
      ["Mentor engineers", false, find(/mentor/i)],
    ] as const;
    const requirements = reqs.map(([text, must_have, evidence_ids]) => ({ text, must_have, evidence_ids: [...evidence_ids] }));
    const score = Math.round((100 * requirements.filter((r) => r.evidence_ids.length).length) / requirements.length);
    return json(200, { score, requirements, provider: "builtin", model: "demo (no AI is called in the demo)", summary: "Strong backend and Go fit; mentoring isn't backed by verified evidence yet." });
  }
  if (p === "/api/jobs/import") {
    if (/linkedin|indeed|glassdoor/.test(body.url)) return json(422, { error: "This site doesn't allow automated reading. Save it with the Save to Offerbase browser extension, or copy the description and paste it instead." });
    // Demo: no page is fetched; a sample posting stands in for the link.
    const host = new URL(body.url).hostname.replace(/^www\./, "").split(".")[0];
    const j: Job = { id: id(), url: body.url, company: host[0].toUpperCase() + host.slice(1), title: "Senior Platform Engineer", location: "Remote", source: "ats",
      description: "We're hiring a platform engineer to run our Go services and PostgreSQL at scale.\n\n• Production Go experience\n• Design and own APIs\n• Mentor engineers", salary_min: 160000, salary_max: 190000, salary_currency: "USD", deadline: null, excitement: null, notes: {}, created_at: now(), updated_at: now() };
    return jobs.unshift(j), json(201, j);
  }
  if (p === "/api/resumes") {
    if (method === "POST") {
      // Demo: no file is read; a sample text stands in for whatever was uploaded.
      const r = { id: id(), name: body.name || "Resume", source: body.upload ? ("pdf" as const) : ("text" as const), created_at: now(),
        text: body.text || "Ada Lovelace\nSenior Backend Engineer, Northwind (2021 to 2026)\nLed the migration of 12 services from Python to Go with zero downtime.\nMentored four engineers on the payments team.\nSkills: Go, PostgreSQL, Kubernetes" };
      return resumes.unshift(r), json(201, r);
    }
    return json(200, resumes.map(({ text: _t, ...r }) => r));
  }
  if (/^\/api\/resumes\/[^/]+\/check$/.test(p)) {
    return json(200, { checked_lines: 5, suggestions: [
      { kind: "verb", original: "Mentored four engineers on the payments team.", suggestion: "Coached four engineers on the payments team through their first on-call rotations.", reason: "A more specific verb shows what you actually did." },
      { kind: "quantify", original: "Skills: Go, PostgreSQL, Kubernetes", suggestion: "Add how long you've used each, if it helps.", reason: "Years of use help recruiters compare quickly." },
    ] });
  }
  if (/^\/api\/jobs\/[^/]+\/cover-letter$/.test(p)) {
    // Demo: a fixed letter from the verified sample evidence (no AI is called).
    const ver = evidence.filter((e) => e.verified && e.kind !== "role");
    return json(200, { dropped: 0, provider: "builtin", model: "demo (no AI is called in the demo)", paragraphs: [
      { text: "I'd love to bring my backend experience to your payments team.", evidence_ids: [] },
      ...ver.slice(0, 2).map((e) => ({ text: e.title + ".", evidence_ids: [e.id] })),
      { text: "Thank you for reading. I'd be glad to talk.", evidence_ids: [] } ] });
  }
  if (/^\/api\/jobs\/[^/]+\/interview-prep$/.test(p)) {
    const ver = evidence.filter((e) => e.verified && e.kind !== "role");
    return json(200, { provider: "builtin", model: "demo", questions: [
      { question: "Tell us about a time you made a system faster.", why: "The team owns latency-sensitive APIs.", evidence_ids: ver[0] ? [ver[0].id] : [] },
      { question: "How have you led a large migration?", why: "They're moving services to Go.", evidence_ids: ver[1] ? [ver[1].id] : [] },
      { question: "How do you mentor engineers?", why: "The role mentors two engineers.", evidence_ids: [] } ] });
  }
  if (/^\/api\/jobs\/[^/]+\/tailored$/.test(p)) return json(200, tailored.filter((t) => t.job_id === p.split("/")[3]));
  if (/^\/api\/jobs\/[^/]+\/tailor$/.test(p)) {
    // Demo: a fixed draft from the verified sample evidence (no AI is called).
    const ver = evidence.filter((e) => e.verified);
    const role = ver.find((e) => e.kind === "role");
    const t = { id: id(), job_id: p.split("/")[3], provider: "builtin" as const, model: "demo (no AI is called in the demo)", dropped: 1, created_at: now(), updated_at: now(),
      content: { summary: "Backend engineer who likes boring, reliable systems.", skills: ["PostgreSQL"], education: [],
        experience: [{ role: role ? { id: role.id, title: role.title } : null, bullets: ver.filter((e) => e.kind !== "role").map((e) => ({ text: e.title, evidence_ids: [e.id] })) }] } };
    return tailored.unshift(t), json(201, t);
  }
  if (/^\/api\/tailored\/[^/]+\/export$/.test(p)) return json(400, { error: "Downloads need a real account. Sign up to export PDF and Word." });
  if (p.startsWith("/api/tailored/")) {
    const t = tailored.find((x) => x.id === p.split("/").pop());
    if (!t) return notFound();
    if (method === "PUT") Object.assign(t, { content: body.content, updated_at: now() });
    return json(200, t);
  }
  if (/^\/api\/jobs\/[^/]+\/ats$/.test(p)) {
    // Demo: a fixed sample result (the real score is computed by rules on the server).
    return json(200, { score: 72, keywords: { matched: ["go", "postgresql", "apis"], missing: ["kubernetes", "mentoring"] }, checks: [
      { id: "keywords", label: "Keywords from the posting", passed: false, points: 27, max_points: 45, detail: "3 of 5 key terms found.", fix: "Where it's true for you, use the posting's wording for: kubernetes, mentoring." },
      { id: "sections", label: "Standard sections", passed: true, points: 15, max_points: 15, detail: "Experience, education and skills found.", fix: "" },
      { id: "contact", label: "Contact details", passed: true, points: 10, max_points: 10, detail: "Email and a profile link found.", fix: "" },
      { id: "dates", label: "Readable dates", passed: true, points: 10, max_points: 10, detail: "2 date ranges found.", fix: "" },
      { id: "length", label: "Length", passed: false, points: 5, max_points: 10, detail: "180 words.", fix: "Aim for 350–1100 words." },
      { id: "bullets", label: "Strong bullets", passed: false, points: 5, max_points: 10, detail: "1 of 2 lines start with an action verb and include a number.", fix: "Start bullets with what you did and add a result." },
    ] });
  }
  if (/^\/api\/resumes\/[^/]+\/extract$/.test(p)) {
    const made = [
      { kind: "skill" as const, title: "Kubernetes", body: "" },
      { kind: "achievement" as const, title: "Mentored four engineers on the payments team", body: "" },
    ].map((e) => ({ id: id(), parent_id: null, details: {}, source: "resume_import" as const, verified: false, created_at: now(), updated_at: now(), ...e }));
    evidence.unshift(...made);
    return json(200, { created: made, skipped: 1 });
  }
  if (p.startsWith("/api/resumes/")) {
    const i = resumes.findIndex((r) => r.id === p.split("/").pop());
    if (i < 0) return notFound();
    if (method === "DELETE") return resumes.splice(i, 1), json(204);
    return json(200, resumes[i]);
  }
  if (p === "/api/contacts") {
    if (method === "POST") {
      const c: Contact = { id: id(), job_id: null, company: "", role: "", email: "", link: "", notes: "", last_contacted: null, ...body, created_at: now(), updated_at: now() };
      return contacts.unshift(c), json(201, c);
    }
    const job = url.searchParams.get("job_id");
    return json(200, contacts.filter((c) => !job || c.job_id === job));
  }
  if (p.startsWith("/api/contacts/")) {
    const i = contacts.findIndex((c) => c.id === p.split("/").pop());
    if (i < 0) return notFound();
    if (method === "PATCH") return (contacts[i] = { ...contacts[i], ...body, updated_at: now() }), json(200, contacts[i]);
    if (method === "DELETE") return contacts.splice(i, 1), json(204);
    return json(200, contacts[i]);
  }
  if (p === "/api/evidence") {
    if (method === "POST") {
      const it: Evidence = { id: id(), parent_id: null, details: {}, source: "manual", verified: false, body: "", ...body, created_at: now(), updated_at: now() };
      return evidence.unshift(it), json(201, it);
    }
    const q = url.searchParams.get("q")?.toLowerCase(), kind = url.searchParams.get("kind"), ver = url.searchParams.get("verified") === "true";
    return json(200, evidence.filter((e) => (!kind || e.kind === kind) && (!ver || e.verified) && (!q || `${e.title} ${e.body}`.toLowerCase().includes(q))));
  }
  if (p.startsWith("/api/evidence/")) {
    const i = evidence.findIndex((e) => e.id === p.split("/").pop());
    if (i < 0) return notFound();
    if (method === "PATCH") return (evidence[i] = { ...evidence[i], ...body, updated_at: now() }), json(200, evidence[i]);
    if (method === "DELETE") return evidence.splice(i, 1), json(204);
    return json(200, evidence[i]);
  }

  if (p === "/api/jobs") {
    if (method === "POST") {
      const dup = body.url && jobs.find((j) => j.url === body.url);
      if (dup) return json(200, dup);
      const j: Job = { id: id(), url: "", location: "", description: "", source: "manual", salary_min: null, salary_max: null, salary_currency: "", deadline: null, excitement: null, notes: {}, ...body, created_at: now(), updated_at: now() };
      return jobs.unshift(j), json(201, j);
    }
    return json(200, jobs);
  }
  if (p.startsWith("/api/jobs/")) {
    const jid = p.split("/").pop()!, j = jobs.find((x) => x.id === jid);
    if (!j) return notFound();
    if (method === "DELETE") return (jobs = jobs.filter((x) => x.id !== jid)), (apps = apps.filter((a) => a.job_id !== jid)), json(204);
    if (method === "PATCH") Object.assign(j, body, { updated_at: now() });
    return json(200, j);
  }

  if (p === "/api/applications") {
    if (method === "POST") {
      if (!jobs.some((j) => j.id === body.job_id)) return notFound();
      if (apps.some((a) => a.job_id === body.job_id)) return json(409, { error: "an application for this job already exists" });
      const st: Status = body.status ?? "saved";
      const a: App = { id: id(), job_id: body.job_id, status: st, notes: "", applied_at: null, next_step: "", next_step_due: null, created_at: now(), updated_at: now(), events: [{ from_status: null, to_status: st, at: now() }] };
      return apps.push(a), json(201, a);
    }
    const s = url.searchParams.get("status");
    return json(200, apps.filter((a) => !s || a.status === s).map(strip));
  }
  if (p.startsWith("/api/applications/")) {
    const a = apps.find((x) => x.id === p.split("/").pop());
    if (!a) return notFound();
    if (method === "PATCH") {
      if (body.status && body.status !== a.status) {
        a.events.push({ from_status: a.status, to_status: body.status, at: now() });
        if (body.status === "applied" && !a.applied_at) a.applied_at = now();
        a.status = body.status;
      }
      if (body.notes !== undefined) a.notes = body.notes;
      if (body.next_step !== undefined) a.next_step = body.next_step;
      if (body.next_step_due !== undefined) a.next_step_due = body.next_step_due;
      if (!a.next_step) a.next_step_due = null;
      a.updated_at = now();
    }
    return json(200, a);
  }
  return notFound();
}

const realFetch = globalThis.fetch.bind(globalThis);
globalThis.fetch = async (input: RequestInfo | URL, init?: RequestInit) => {
  const req = new Request(input, init);
  const url = new URL(req.url);
  if (!url.pathname.startsWith("/api/")) return realFetch(input, init);
  if (req.headers.get("Content-Type")?.startsWith("multipart/form-data")) {
    const file = (await req.formData()).get("file") as File | null;
    return handle(req.method, url, { name: file?.name.replace(/\.[^.]+$/, "") ?? "Resume", upload: true });
  }
  const text = await req.text();
  return handle(req.method, url, text ? JSON.parse(text) : undefined);
};
