import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import type { Application, Contact, Evidence, Job } from "../api/client";
import { computeInsights } from "../insights/InsightsPage";
import { lastTalked } from "../contacts/ContactsPage";
import { saveAiSettings } from "../lib/ai";
import { resetFirstLoadGuess } from "../auth/AuthProvider";
import { dueLabel } from "../lib/stages";
import * as monitoring from "../lib/monitoring";
import { ErrorBoundary } from "../components/ErrorBoundary";
import { render } from "@testing-library/react";
import { ME, mockApi, renderApp, type Call } from "./render";

const T = new Date(Date.now() - 10 * 86_400_000).toISOString();
const job = (id: string, over: Partial<Job> = {}): Job => ({ id, url: "", company: "Acme", title: `Engineer ${id}`, location: "", description: "", source: "manual", salary_min: null, salary_max: null, salary_currency: "", deadline: null, excitement: null, notes: {}, created_at: T, updated_at: T, ...over });
const app = (id: string, job_id: string, status: Application["status"], over: Partial<Application> = {}): Application => ({ id, job_id, status, notes: "", applied_at: null, next_step: "", next_step_due: null, created_at: T, updated_at: T, ...over });
/** The date n days from today as the reader's calendar writes it. */
const inDays = (n: number) => { const d = new Date(); d.setDate(d.getDate() + n); return [d.getFullYear(), d.getMonth() + 1, d.getDate()].map((x) => String(x).padStart(2, "0")).join("-"); };

/** In-memory API covering what the screens call. */
function fake(state: { jobs?: Job[]; apps?: Application[]; evidence?: Evidence[]; contacts?: Contact[]; signedIn?: boolean; matchFails?: boolean }) {
  const resumes: { id: string; name: string; source: string; created_at: string }[] = [];
  const jobs = state.jobs ?? [], apps = state.apps ?? [], evidence = state.evidence ?? [], contacts = state.contacts ?? [];
  let signedIn = state.signedIn ?? true;
  return mockApi(({ method, path, body }: Call) => {
    const b = body as Record<string, never>;
    if (path === "/api/auth/login") return b.password === "wrong-password!" ? [401, { error: "invalid email or password" }] : ((signedIn = true), [200, ME]);
    if (path === "/api/auth/signup") return [201, ME];
    if (path === "/api/me") return signedIn ? [200, ME] : [401, { error: "authentication required" }];
    if (path === "/api/profile") return [200, { full_name: "Ada Lovelace", headline: "", location: "", summary: "", links: [], updated_at: T }];
    if (path === "/api/evidence") return [200, evidence];
    if (path.startsWith("/api/evidence/") && method === "PATCH") {
      const e = evidence.find((x) => x.id === path.split("/").pop())!;
      return Object.assign(e, b), [200, e];
    }
    if (path === "/api/ai/status") return [200, { builtin_available: true, builtin_model: "m", daily_limit: 20, used_today: 3, custom_base_url_allowed: false }];
    if (path.endsWith("/match") && method === "POST") {
      if (state.matchFails) return [502, { error: "The AI couldn't finish checking this match. Please try again." }];
      return [200, { score: 50, summary: "Evidence links checked for 1 of 2 job requirements.", provider: "builtin", model: "llama", requirements: [
        { text: "Production Go", must_have: true, evidence_ids: [evidence[0]?.id] },
        { text: "Kubernetes", must_have: false, evidence_ids: [] },
        { text: "Self-starter", must_have: true, soft: true, evidence_ids: [] },
      ] }];
    }
    if (path === "/api/resumes" && method === "GET") return [200, resumes];
    if (path === "/api/resumes" && method === "POST") {
      const r = { id: "r" + (resumes.length + 1), name: b.name, source: "text", created_at: T };
      return resumes.unshift(r), [201, { ...r, text: b.text }];
    }
    if (path.endsWith("/check")) return [200, { checked_lines: 4, suggestions: [{ kind: "verb", original: "Was responsible for APIs", suggestion: "Owned the payments APIs", reason: "Active verb." }] }];
    if (path.endsWith("/ats")) return [200, { score: 81, keywords: { matched: ["go"], missing: ["kubernetes"] }, checks: [
      { id: "keywords", label: "Keywords from the posting", passed: false, points: 30, max_points: 45, detail: "1 of 2.", fix: "Use the posting's wording for: kubernetes." },
      { id: "sections", label: "Standard sections", passed: true, points: 15, max_points: 15, detail: "All found.", fix: "" } ] }];
    if (path.endsWith("/extract")) return [200, { created: [{ id: "e9", parent_id: null, kind: "skill", title: "Go", body: "", details: {}, source: "resume_import", verified: false, created_at: T, updated_at: T }], skipped: 2 }];
    if (path === "/api/export") return [200, { jobs, applications: apps, contacts }];
    if (path === "/api/contacts" && method === "GET") return [200, contacts];
    if (path === "/api/contacts" && method === "POST") {
      const c = { id: "c" + (contacts.length + 1), job_id: null, company: "", role: "", email: "", link: "", notes: "", last_contacted: null, ...b, created_at: T, updated_at: T } as Contact;
      return contacts.unshift(c), [201, c];
    }
    if (path.startsWith("/api/contacts/") && method === "PATCH") {
      const c = contacts.find((x) => x.id === path.split("/").pop())!;
      return Object.assign(c, b), [200, c];
    }
    if (path === "/api/account" && method === "DELETE") return (signedIn = false), [204];
    if (path === "/api/jobs/import") {
      if (/linkedin/.test(b.url)) return [422, { error: "This site doesn't allow automated reading. We kept the link: add the title and company, and paste the description if you can." }];
      const j = job(String(jobs.length + 1), { title: "Imported Engineer", company: "Globex", url: b.url, description: "From the posting." });
      return jobs.unshift(j), [201, j];
    }
    if (path === "/api/jobs" && method === "GET") return [200, jobs];
    if (path === "/api/jobs" && method === "POST") {
      const dup = b.url && jobs.find((j) => j.url === b.url);
      if (dup) return [200, dup];
      const j = job(String(jobs.length + 1), b);
      return jobs.unshift(j), [201, j];
    }
    if (path.startsWith("/api/jobs/")) {
      const j = jobs.find((x) => x.id === path.split("/").pop());
      if (!j) return [404, { error: "not found" }];
      if (method === "PATCH") Object.assign(j, b);
      if (method === "DELETE") return jobs.splice(jobs.indexOf(j), 1), [204];
      return [200, j];
    }
    if (path === "/api/applications" && method === "GET") return [200, apps];
    if (path === "/api/applications" && method === "POST") {
      const a = app("a" + (apps.length + 1), b.job_id, b.status ?? "saved");
      return apps.push(a), [201, a];
    }
    if (path.startsWith("/api/applications/")) {
      const a = apps.find((x) => x.id === path.split("/").pop());
      if (!a) return [404, { error: "not found" }];
      if (method === "PATCH") Object.assign(a, b);
      return [200, { ...a, events: [{ from_status: null, to_status: "saved", at: T }, { from_status: "saved", to_status: a.status, at: T }] }];
    }
  });
}

/** One saved job; every write to an application fails. */
function mockFailingSave() {
  return mockApi(({ method, path }: Call) => {
    if (path === "/api/me") return [200, ME];
    if (path === "/api/jobs/1") return [200, job("1")];
    if (path === "/api/jobs") return [200, [job("1")]];
    if (path === "/api/applications" && method === "GET") return [200, [app("a1", "1", "saved")]];
    if (path === "/api/applications/a1" && method === "GET") return [200, { ...app("a1", "1", "saved"), events: [] }];
    if (path.startsWith("/api/applications")) return [500, { error: "The database is resting." }];
    return [200, []];
  });
}

describe("auth", () => {
  it("sends signed-out visitors to the landing page, without an expiry notice", async () => {
    fake({ signedIn: false });
    renderApp("/tracker");
    expect(await screen.findByRole("heading", { name: /Your whole job search/ })).toBeTruthy();
    expect(screen.queryByText(/session expired/)).toBeNull();
  });

  it("signs in, and shows the API message on failure", async () => {
    fake({ signedIn: false });
    renderApp("/sign-in");
    const go = (pw: string) => {
      fireEvent.change(screen.getByLabelText("Email"), { target: { value: "ada@example.com" } });
      fireEvent.change(screen.getByLabelText("Password"), { target: { value: pw } });
      fireEvent.click(screen.getByRole("button", { name: "Sign in" }));
    };
    await screen.findByRole("heading", { name: "Sign in" });
    go("wrong-password!");
    expect((await screen.findByRole("alert")).textContent).toBe("invalid email or password");
    go("twelve-chars-ok");
    expect(await screen.findByRole("heading", { name: "Hi Ada" })).toBeTruthy();
  });

  it("returns to sign-in with a notice when the session expires mid-use", async () => {
    mockApi(({ path }) => (path === "/api/me" ? [200, ME] : [401, { error: "authentication required" }]));
    renderApp("/tracker");
    expect(await screen.findByText("Your session expired. Please sign in again.")).toBeTruthy();
  });
});

describe("home", () => {
  it("shows the pipeline, what needs attention and unverified evidence", async () => {
    fake({
      jobs: [job("1", { title: "Backend Engineer" }), job("2", { title: "Data Engineer" })],
      apps: [app("a1", "1", "applied")],
      evidence: [{ id: "e", parent_id: null, kind: "skill", title: "Go", body: "", details: {}, source: "manual", verified: false, created_at: T, updated_at: T }],
    });
    renderApp("/");
    expect(await screen.findByRole("link", { name: "Applied: 1" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "Saved: 1" })).toBeTruthy();
    const needs = screen.getByRole("region", { name: "Needs you" });
    expect(within(needs).getByText(/No reply in 10 days/)).toBeTruthy();
    expect(within(needs).getByText(/Saved 10 days ago/)).toBeTruthy();
    expect(await screen.findByRole("link", { name: "1 fact waiting for verification" })).toBeTruthy();
  });

  it("welcomes a new user", async () => {
    fake({});
    renderApp("/");
    expect(await screen.findByText(/Start by saving a job/)).toBeTruthy();
    const steps = await screen.findByRole("list", { name: "First steps" });
    expect(within(steps).getAllByRole("listitem")).toHaveLength(4);
    expect(within(steps).getByRole("link", { name: "Add your resume" }).getAttribute("href")).toBe("/resume");
    fireEvent.click(within(steps).getByRole("button", { name: "Save your first job" }));
    expect(await screen.findByLabelText("Job title")).toBeTruthy();
  });

  it("ticks off first steps and lets you hide them for good", async () => {
    localStorage.removeItem("offerbase-steps-hidden");
    fake({ jobs: [job("1")] });
    const view = renderApp("/");
    const steps = await screen.findByRole("list", { name: "First steps" });
    expect(within(steps).getByText("Save your first job").closest("li")!.textContent).toContain("Done");
    fireEvent.click(screen.getByRole("button", { name: "Hide first steps" }));
    expect(screen.queryByRole("list", { name: "First steps" })).toBeNull();
    view.unmount();
    renderApp("/");
    await screen.findByRole("link", { name: "Saved: 1" });
    expect(screen.queryByRole("list", { name: "First steps" })).toBeNull();
    localStorage.removeItem("offerbase-steps-hidden");
  });
});

describe("follow-ups", () => {
  it("says when a step is due in the reader's own calendar", () => {
    expect(dueLabel(inDays(-3))).toBe("3 days overdue");
    expect(dueLabel(inDays(-1))).toBe("1 day overdue");
    expect(dueLabel(inDays(0))).toBe("Due today");
    expect(dueLabel(inDays(1))).toBe("Due tomorrow");
    expect(dueLabel("2099-03-05")).toBe("Due Mar 5, 2099");
  });

  it("lists today's and overdue steps on Home, most overdue first, and ticks them off with an undo", async () => {
    const calls = fake({
      jobs: ["1", "2", "3", "4"].map((i) => job(i)),
      apps: [
        app("a1", "1", "applied", { next_step: "Email Sam", next_step_due: inDays(0) }),
        app("a2", "2", "interviewing", { next_step: "Send the take-home", next_step_due: inDays(-2) }),
        app("a3", "3", "applied", { next_step: "Call Lena", next_step_due: inDays(5) }),
        app("a4", "4", "rejected", { next_step: "Ask for feedback", next_step_due: inDays(-9) }),
      ],
    });
    renderApp("/");
    const today = await screen.findByRole("region", { name: "Today" });
    expect(within(today).getAllByRole("listitem").map((li) => li.textContent)).toEqual([
      expect.stringMatching(/Send the take-home.*2 days overdue/),
      expect.stringMatching(/Email Sam.*Due today/),
    ]);
    // A later step is listed apart, so "nothing is waiting" never hides a plan.
    const soon = screen.getByRole("region", { name: "Coming up" });
    expect(within(soon).getAllByRole("listitem").map((li) => li.textContent)).toEqual([expect.stringMatching(/Call Lena/)]);
    // Everything here has a plan or is closed, so Home doesn't also nag about silence.
    expect(screen.getByText("Nothing else is waiting on you.")).toBeTruthy();

    fireEvent.click(within(today).getByRole("button", { name: "Done: Email Sam" }));
    await waitFor(() => expect(within(today).getAllByRole("listitem")).toHaveLength(1));
    expect(calls.find((c) => c.method === "PATCH")).toMatchObject({ path: "/api/applications/a1", body: { next_step: "" } });
    const undo = within(today).getByRole("button", { name: "Undo" });
    expect(document.activeElement).toBe(undo);
    fireEvent.click(undo);
    await waitFor(() => expect(within(today).getAllByRole("listitem")).toHaveLength(2));
  });

  it("sets, edits and finishes a next step on the job page, creating the application when there is none", async () => {
    const calls = fake({ jobs: [job("1")] });
    renderApp("/jobs/1");
    const card = await screen.findByRole("region", { name: "Next step" });
    fireEvent.change(within(card).getByLabelText("What will you do next?"), { target: { value: "Email Sam" } });
    fireEvent.change(within(card).getByLabelText("By when"), { target: { value: inDays(1) } });
    fireEvent.click(within(card).getByRole("button", { name: "Save next step" }));
    expect(await within(card).findByText("Email Sam")).toBeTruthy();
    expect(within(card).getByText("Due tomorrow")).toBeTruthy();
    expect(calls.filter((c) => c.method !== "GET").map((c) => [c.method, c.path])).toEqual([
      ["POST", "/api/applications"],
      ["PATCH", "/api/applications/a1"],
    ]);

    fireEvent.click(within(card).getByRole("button", { name: "Edit next step" }));
    fireEvent.change(within(card).getByLabelText("By when"), { target: { value: "" } });
    fireEvent.click(within(card).getByRole("button", { name: "Save next step" }));
    await waitFor(() => expect(within(card).queryByText("Due tomorrow")).toBeNull());
    expect(calls.filter((c) => c.method === "PATCH").at(-1)).toMatchObject({ body: { next_step: "Email Sam", next_step_due: null } });

    fireEvent.click(within(card).getByRole("button", { name: "Done: Email Sam" }));
    expect((await within(card).findByLabelText("What will you do next?") as HTMLInputElement).value).toBe("");
  });

  it("keeps what you typed when saving fails", async () => {
    mockFailingSave();
    renderApp("/jobs/1");
    const card = await screen.findByRole("region", { name: "Next step" });
    fireEvent.change(within(card).getByLabelText("What will you do next?"), { target: { value: "Email Sam" } });
    fireEvent.click(within(card).getByRole("button", { name: "Save next step" }));
    expect((await within(card).findByRole("alert")).textContent).toContain("The database is resting.");
    expect((within(card).getByLabelText("What will you do next?") as HTMLInputElement).value).toBe("Email Sam");
  });

  it("shows the next step on tracker cards and in the table, but not on closed jobs", async () => {
    fake({
      jobs: [job("1"), job("2")],
      apps: [app("a1", "1", "applied", { next_step: "Email Sam", next_step_due: inDays(-1) }), app("a2", "2", "withdrawn", { next_step: "Call Lena", next_step_due: inDays(-1) })],
    });
    renderApp("/tracker");
    expect(await screen.findByText("Email Sam")).toBeTruthy();
    expect(screen.getAllByText("1 day overdue")).toHaveLength(1);
    expect(screen.queryByText("Call Lena")).toBeNull();
    fireEvent.click(screen.getByRole("tab", { name: "Table" }));
    expect(await screen.findByRole("columnheader", { name: "Next step" })).toBeTruthy();
    expect(screen.getByText("Email Sam")).toBeTruthy();
  });
});

describe("tracker", () => {
  it("shows six stage columns and moves a job with its stage menu, creating the application on first move", async () => {
    const calls = fake({ jobs: [job("1", { title: "Backend Engineer" })] });
    renderApp("/tracker");
    const select = (await screen.findByLabelText("Stage for Backend Engineer at Acme")) as HTMLSelectElement;
    expect(screen.getAllByRole("heading", { level: 2 }).map((h) => h.textContent)).toEqual(["Saved1", "Applied0", "Interviewing0", "Offer0", "Rejected0", "Withdrawn0"]);
    fireEvent.change(select, { target: { value: "applied" } });
    expect(await screen.findByText("Moved Backend Engineer to Applied")).toBeTruthy();
    expect(calls.find((c) => c.method === "POST" && c.path === "/api/applications")?.body).toEqual({ job_id: "1", status: "applied" });
    await waitFor(() => expect(within(screen.getByRole("region", { name: /Applied/ })).getByRole("link", { name: "Backend Engineer" })).toBeTruthy());
  });

  it("has a table view with pay", async () => {
    fake({ jobs: [job("1", { title: "Backend Engineer", salary_min: 150000, salary_max: 180000, salary_currency: "USD" })] });
    renderApp("/tracker?view=table");
    const row = (await screen.findByRole("rowheader", { name: /Backend Engineer/ })).closest("tr")!;
    expect(within(row).getByText("USD 150k–180k")).toBeTruthy();
    expect(screen.getByRole("tab", { name: "Table" }).getAttribute("aria-selected")).toBe("true");
  });

  it("adds a job from the dialog, and opens the existing job when the link is already saved", async () => {
    const calls = fake({ jobs: [job("7", { title: "Data Engineer", url: "https://x.com/j/7" })] });
    renderApp("/tracker");
    const add = async (title: string, url: string) => {
      fireEvent.click(await screen.findByRole("button", { name: "Add job" }));
      fireEvent.change(await screen.findByLabelText("Job title"), { target: { value: title } });
      fireEvent.change(screen.getByLabelText("Company"), { target: { value: "Acme" } });
      fireEvent.change(screen.getByLabelText("Posting link"), { target: { value: url } });
      fireEvent.click(screen.getByRole("button", { name: "Save job" }));
    };
    await add("Platform Engineer", "https://x.com/j/8");
    expect(await screen.findByRole("link", { name: "Platform Engineer" })).toBeTruthy();
    expect(calls.filter((c) => c.method === "POST" && c.path === "/api/jobs")[0].body).toMatchObject({ title: "Platform Engineer", company: "Acme" });
    await add("Data Engineer", "https://x.com/j/7");
    expect(await screen.findByText("You already saved this job. Here it is.")).toBeTruthy();
  });

  it("searches jobs, filters by stage from Home's tiles, and sorts the table", async () => {
    fake({
      jobs: [job("1", { title: "Backend Engineer", salary_max: 90000 }), job("2", { title: "Data Engineer", company: "Globex", salary_max: 150000 }), job("3", { title: "Designer", company: "Globex" })],
      apps: [app("a1", "1", "applied"), app("a2", "2", "applied")],
    });
    renderApp("/");
    fireEvent.click(await screen.findByRole("link", { name: "Applied: 2" }));
    const titles = () => screen.getAllByRole("rowheader").map((h) => within(h).getByRole("link").textContent);
    await screen.findByRole("rowheader", { name: /Backend Engineer/ });
    expect(titles()).toEqual(["Backend Engineer", "Data Engineer"]);
    fireEvent.click(screen.getByRole("button", { name: "Pay" }));
    expect(titles()).toEqual(["Data Engineer", "Backend Engineer"]);
    expect(screen.getByRole("columnheader", { name: "Pay" }).getAttribute("aria-sort")).toBe("descending");
    fireEvent.change(screen.getByLabelText("Show stage"), { target: { value: "" } });
    fireEvent.change(screen.getByLabelText("Search jobs"), { target: { value: "globex des" } });
    expect(titles()).toEqual(["Designer"]);
    fireEvent.change(screen.getByLabelText("Search jobs"), { target: { value: "zzz" } });
    expect(screen.getByText(/No jobs match/)).toBeTruthy();
  });

  it("moves a never-applied job at once, before the server answers, and survives a second quick move", async () => {
    const calls = fake({ jobs: [job("1", { title: "Backend Engineer" })] });
    const real = globalThis.fetch;
    let release = () => {};
    const held = new Promise<void>((r) => (release = r));
    vi.stubGlobal("fetch", async (req: Request) => {
      if (req.method === "POST") await held;
      return real(req);
    });
    renderApp("/tracker");
    const to = (v: string) => fireEvent.change(screen.getByLabelText("Stage for Backend Engineer at Acme"), { target: { value: v } });
    await screen.findByLabelText("Stage for Backend Engineer at Acme");
    to("applied");
    await waitFor(() => expect(within(screen.getByRole("region", { name: /Applied/ })).getByRole("link", { name: "Backend Engineer" })).toBeTruthy());
    to("interviewing");
    release();
    await waitFor(() => expect(calls.find((c) => c.method === "PATCH")).toMatchObject({ path: "/api/applications/a1", body: { status: "interviewing" } }));
    expect(calls.filter((c) => c.method === "POST")).toHaveLength(1);
  });

  it("shows the empty state", async () => {
    fake({});
    renderApp("/tracker");
    expect(await screen.findByText("Your tracker is empty")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Add your first job" }));
    expect(await screen.findByLabelText("Paste a job link")).toBeTruthy();
  });
});

describe("job page", () => {
  it("saves details, sets excitement, changes stage and collapses a long description", async () => {
    const calls = fake({ jobs: [job("1", { title: "Backend Engineer", description: "Responsibilities. ".repeat(60) })], apps: [app("a1", "1", "applied")] });
    renderApp("/jobs/1");
    await screen.findByRole("heading", { name: "Backend Engineer" });
    expect(screen.getByTestId("description").textContent!.length).toBeLessThan(700);
    fireEvent.click(screen.getByRole("button", { name: "Show more" }));
    expect(screen.getByTestId("description").textContent!.length).toBeGreaterThan(1000);

    fireEvent.change(screen.getByLabelText("Pay from"), { target: { value: "120000" } });
    fireEvent.change(screen.getByLabelText("Currency"), { target: { value: "eur" } });
    fireEvent.click(screen.getByRole("button", { name: "Save details" }));
    await waitFor(() => expect(calls.find((c) => c.method === "PATCH" && c.path === "/api/jobs/1")?.body).toMatchObject({ salary_min: 120000, salary_max: null, salary_currency: "EUR", deadline: null }));

    fireEvent.click(screen.getByRole("button", { name: "4 of 5" }));
    await waitFor(() => expect(calls.some((c) => c.method === "PATCH" && (c.body as { excitement?: number }).excitement === 4)).toBe(true));

    fireEvent.change(screen.getByLabelText("Stage"), { target: { value: "interviewing" } });
    await waitFor(() => expect(calls.find((c) => c.path === "/api/applications/a1" && c.method === "PATCH")?.body).toEqual({ status: "interviewing" }));
    expect(screen.getByRole("textbox", { name: "Notes" })).toBeTruthy();
  });

  it("corrects the title and company, and adds a missing description", async () => {
    const calls = fake({ jobs: [job("1", { title: "Enginer" })] });
    renderApp("/jobs/1");
    await screen.findByRole("heading", { name: "Enginer" });
    expect(document.title).toBe("Enginer at Acme · Offerbase");
    fireEvent.change(screen.getByLabelText("Job title"), { target: { value: "Engineer" } });
    fireEvent.click(screen.getByRole("button", { name: "Save details" }));
    expect(await screen.findByRole("heading", { level: 1, name: "Engineer" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Add description" }));
    fireEvent.change(screen.getByLabelText("Job description"), { target: { value: "Build APIs in Go." } });
    fireEvent.click(screen.getByRole("button", { name: "Save description" }));
    await waitFor(() => expect(screen.getByTestId("description").textContent).toBe("Build APIs in Go."));
    expect(calls.filter((c) => c.method === "PATCH").at(-1)?.body).toEqual({ description: "Build APIs in Go." });
  });

  it("deletes after confirmation and reports an unknown job", async () => {
    vi.stubGlobal("confirm", () => true);
    const jobs = [job("1")];
    fake({ jobs });
    const view = renderApp("/jobs/1");
    fireEvent.click(await screen.findByRole("button", { name: "Delete job" }));
    await screen.findByRole("heading", { name: "Tracker" });
    expect(jobs).toHaveLength(0);
    view.unmount();
    renderApp("/jobs/nope");
    expect((await screen.findByRole("alert")).textContent).toContain("not found");
  });
});

describe("settings and theme", () => {
  it("switches theme and deletes the account only after typing the email", async () => {
    const calls = fake({});
    renderApp("/settings");
    await screen.findByRole("heading", { name: "Settings" });
    fireEvent.click(screen.getAllByRole("radio", { name: "Dark theme" })[0]);
    expect(document.documentElement.dataset.theme).toBe("dark");
    fireEvent.click(screen.getAllByRole("radio", { name: "Light theme" })[0]);
    expect(document.documentElement.dataset.theme).toBe("light");

    URL.createObjectURL = vi.fn(() => "blob:x");
    URL.revokeObjectURL = vi.fn();
    fireEvent.click(screen.getByRole("button", { name: "Download my data (JSON)" }));
    await waitFor(() => expect(URL.createObjectURL).toHaveBeenCalled());
    expect(calls.some((c) => c.path === "/api/export")).toBe(true);
    const del = screen.getByRole("button", { name: "Delete my account" }) as HTMLButtonElement;
    expect(del.disabled).toBe(true);
    fireEvent.change(screen.getByLabelText(`Type ${ME.email} to confirm`), { target: { value: ME.email } });
    fireEvent.click(del);
    await screen.findByRole("heading", { name: /Your whole job search/ });
    expect(calls.filter((c) => c.method === "DELETE" && c.path === "/api/account")).toHaveLength(1);
  });
});

describe("contacts", () => {
  it("adds a contact linked to a job and marks it contacted today", async () => {
    const calls = fake({ jobs: [job("1", { title: "Platform Engineer", company: "Globex" })] });
    renderApp("/contacts");
    await screen.findByText("No contacts yet");
    fireEvent.click(screen.getByRole("button", { name: "Add contact" }));
    fireEvent.change(screen.getByLabelText("Name"), { target: { value: "Lena Ortiz" } });
    fireEvent.change(screen.getByLabelText("Role"), { target: { value: "Recruiter" } });
    await screen.findByRole("option", { name: "Platform Engineer at Globex" });
    fireEvent.change(screen.getByLabelText("Related job"), { target: { value: "1" } });
    fireEvent.click(screen.getByRole("button", { name: "Save contact" }));
    expect(await screen.findByRole("heading", { name: "Lena Ortiz" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "Platform Engineer at Globex" }).getAttribute("href")).toBe("/jobs/1");
    const post = calls.find((c) => c.method === "POST" && c.path === "/api/contacts")!;
    expect(post.body).toMatchObject({ name: "Lena Ortiz", role: "Recruiter", job_id: "1", last_contacted: null });
    fireEvent.click(screen.getByRole("button", { name: /Talked today/ }));
    expect(await screen.findByText("Talked today", { selector: "p" })).toBeTruthy();
  });

  it("describes when you last talked", () => {
    expect(lastTalked(null)).toBe("Not contacted yet");
    expect(lastTalked(new Date(Date.now() - 3 * 86_400_000).toLocaleDateString("en-CA"))).toBe("Talked 3 days ago");
  });
});

describe("insights", () => {
  it("computes rates and weekly activity from rows", () => {
    const now = Date.parse("2026-11-17T12:00:00Z");
    const at = (d: number) => new Date(now - d * 86_400_000).toISOString();
    const rows = [
      { job: job("1", { created_at: at(1) }), status: "saved" as const },
      { job: job("2", { created_at: at(20) }), app: { ...app("a2", "2", "applied"), applied_at: at(15) }, status: "applied" as const },
      { job: job("3", { created_at: at(30) }), app: { ...app("a3", "3", "interviewing"), applied_at: at(29) }, status: "interviewing" as const },
      { job: job("4", { created_at: at(100) }), app: app("a4", "4", "rejected"), status: "rejected" as const },
    ];
    const ins = computeInsights(rows, now);
    expect(ins.total).toBe(4);
    expect(ins.sent).toBe(3);
    expect(ins.responseRate).toBe(67);
    expect(ins.interviewRate).toBe(33);
    expect(ins.weeks.reduce((n, w) => n + w.saved, 0)).toBe(3); // the 100-day-old job is outside 8 weeks
    expect(ins.weeks[7].saved).toBe(1);
    expect(ins.weeks.reduce((n, w) => n + w.applied, 0)).toBe(2);
  });

  it("shows an empty state with no jobs", async () => {
    fake({});
    renderApp("/insights");
    expect(await screen.findByText("Nothing to measure yet")).toBeTruthy();
  });
});

describe("evidence", () => {
  const ev = (id: string, verified: boolean): Evidence => ({ id, parent_id: null, kind: "skill", title: `Fact ${id}`, body: "", details: {}, source: "resume_import", verified, created_at: T, updated_at: T });

  it("keeps the form out of the way once there is evidence, and verifies the unverified ones together", async () => {
    vi.stubGlobal("confirm", () => true);
    const calls = fake({ evidence: [ev("1", false), ev("2", true), ev("3", false)] });
    renderApp("/evidence");
    await screen.findByRole("heading", { name: "Fact 1" });
    expect(screen.queryByLabelText("Title")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Verify all 2" }));
    await waitFor(() => expect(calls.filter((c) => c.method === "PATCH").map((c) => [c.path, c.body])).toEqual([["/api/evidence/1", { verified: true }], ["/api/evidence/3", { verified: true }]]));
    fireEvent.click(screen.getByRole("button", { name: "Add evidence" }));
    expect(screen.getByLabelText("Title")).toBeTruthy();
  });
});

describe("page not found", () => {
  it.each([true, false])("offers a way back (signed in: %s)", async (signedIn) => {
    fake({ signedIn });
    renderApp("/no/such/page");
    expect(await screen.findByRole("heading", { level: 1, name: "Page not found" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "Go to Offerbase" }).getAttribute("href")).toBe("/");
    expect(document.title).toBe("Page not found · Offerbase");
  });
});

describe("public site", () => {
  it("lets visitors play with the demo board", async () => {
    fake({ signedIn: false });
    renderApp("/welcome");
    const select = await screen.findByLabelText("Stage for Staff Engineer at Initech");
    fireEvent.change(select, { target: { value: "offer" } });
    const offer = screen.getByRole("region", { name: /Offer/ });
    expect(within(offer).getByText("Staff Engineer")).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Job title"), { target: { value: "iOS Engineer" } });
    fireEvent.change(screen.getByLabelText("Company"), { target: { value: "Stark" } });
    fireEvent.click(screen.getByRole("button", { name: "Save job" }));
    expect(within(screen.getByRole("region", { name: /Saved/ })).getByText("iOS Engineer")).toBeTruthy();
  });

  it.each([
    ["/pricing", /Free for the whole search/],
    ["/faq", /Questions, answered plainly/],
    ["/privacy", "Privacy"],
    ["/terms", "Terms of use"],
  ])("renders %s", async (path, heading) => {
    fake({ signedIn: false });
    renderApp(path);
    expect(await screen.findByRole("heading", { level: 1, name: heading })).toBeTruthy();
  });
});

describe("AI match", () => {
  const ev = (id: string, title: string, verified: boolean): Evidence => ({ id, parent_id: null, kind: "achievement", title, body: "", details: {}, source: "manual", verified, created_at: T, updated_at: T });

  it("discloses the provider, then shows score, backing evidence and gaps", async () => {
    saveAiSettings({ provider: "builtin", key: "", baseUrl: "https://api.openai.com/v1", model: "" });
    const calls = fake({ jobs: [job("1", { description: "We need Go." })], evidence: [ev("e1", "Led Go migration", true)] });
    renderApp("/jobs/1");
    const card = within(await screen.findByRole("region", { name: "Your match" }));
    expect(await card.findByText(/to Offerbase free AI/)).toBeTruthy();
    expect(await card.findByText(/17 of 20 free AI actions left today/)).toBeTruthy();
    fireEvent.click(card.getByRole("button", { name: "Check my match" }));
    expect(await screen.findByText("50%")).toBeTruthy();
    expect(screen.getByText("From: Led Go migration")).toBeTruthy();
    expect(screen.getByText(/No checked evidence link/)).toBeTruthy();
    expect(screen.getByText("Show these in your interviews")).toBeTruthy();
    expect(screen.getByText("Self-starter")).toBeTruthy();
    const post = calls.find((c) => c.path === "/api/jobs/1/match")!;
    expect(post.method).toBe("POST");
  });

  it("shows retry guidance and no score when evidence checks are incomplete", async () => {
    saveAiSettings({ provider: "builtin", key: "", baseUrl: "https://api.openai.com/v1", model: "" });
    fake({ jobs: [job("1", { description: "We need Go." })], evidence: [ev("e1", "Led Go migration", true)], matchFails: true });
    renderApp("/jobs/1");
    const card = within(await screen.findByRole("region", { name: "Your match" }));
    expect(await card.findByText(/to Offerbase free AI/)).toBeTruthy();
    fireEvent.click(card.getByRole("button", { name: "Check my match" }));
    expect((await card.findByRole("alert")).textContent).toContain("Please try again.");
    expect(card.queryByText("weighted evidence match")).toBeNull();
    expect((card.getByRole("button", { name: "Check my match" }) as HTMLButtonElement).disabled).toBe(false);
  });

  it("asks for verified evidence or a key before calling the AI", async () => {
    saveAiSettings({ provider: "builtin", key: "", baseUrl: "https://api.openai.com/v1", model: "" });
    fake({ jobs: [job("1", { description: "We need Go." })], evidence: [ev("e1", "Unconfirmed", false)] });
    const view = renderApp("/jobs/1");
    expect(await within(await screen.findByRole("region", { name: "Your match" })).findByRole("link", { name: "Verify some evidence" })).toBeTruthy();
    view.unmount();

    saveAiSettings({ provider: "anthropic", key: "", baseUrl: "https://api.openai.com/v1", model: "" });
    fake({ jobs: [job("1", { description: "We need Go." })], evidence: [ev("e1", "Led Go migration", true)] });
    renderApp("/jobs/1");
    expect(await within(await screen.findByRole("region", { name: "Your match" })).findByText(/Add your API key in/)).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Check my match" })).toBeNull();
  });

  it("lets anyone switch to their own key, kept in this browser", async () => {
    saveAiSettings({ provider: "builtin", key: "", baseUrl: "https://api.openai.com/v1", model: "" });
    fake({});
    renderApp("/settings");
    expect(await screen.findByText(/Used 3 of 20 today/)).toBeTruthy();
    fireEvent.click(screen.getByLabelText(/Your OpenAI-compatible key/));
    fireEvent.change(screen.getByLabelText("Service"), { target: { value: "https://openrouter.ai/api/v1" } });
    fireEvent.change(screen.getByLabelText("API key"), { target: { value: " sk-test " } });
    expect(JSON.parse(localStorage.getItem("offerbase-ai")!)).toMatchObject({ provider: "openai", key: "sk-test", baseUrl: "https://openrouter.ai/api/v1" });
    saveAiSettings({ provider: "builtin", key: "", baseUrl: "https://api.openai.com/v1", model: "" });
  });
});

describe("resume", () => {
  it("saves pasted text, then turns it into unconfirmed evidence with a disclosure", async () => {
    saveAiSettings({ provider: "builtin", key: "", baseUrl: "https://api.openai.com/v1", model: "" });
    const calls = fake({});
    renderApp("/resume");
    fireEvent.click(await screen.findByRole("tab", { name: "Paste text" }));
    fireEvent.change(screen.getByLabelText("Name"), { target: { value: "Backend resume" } });
    fireEvent.change(screen.getByLabelText("Resume text"), { target: { value: "Senior engineer. Go, PostgreSQL." } });
    fireEvent.click(screen.getByRole("button", { name: "Save resume" }));
    expect(await screen.findByRole("heading", { name: "Backend resume" })).toBeTruthy();
    expect(calls.find((c) => c.method === "POST" && c.path === "/api/resumes")!.body).toEqual({ name: "Backend resume", text: "Senior engineer. Go, PostgreSQL." });
    expect(screen.getAllByText(/Sends this resume's text to Offerbase free AI/)).toHaveLength(2);
    fireEvent.click(screen.getByRole("button", { name: "Turn into evidence" }));
    expect(await screen.findByText(/Added 1 item to your evidence as unconfirmed, and left out 2/)).toBeTruthy();
    expect(screen.getByRole("link", { name: "Review and confirm them" }).getAttribute("href")).toBe("/evidence");
  });
});

describe("job link import", () => {
  it("imports a pasted link and opens the job; explains refused sites", async () => {
    const calls = fake({});
    renderApp("/tracker");
    fireEvent.click(await screen.findByRole("button", { name: "Add job" }));
    fireEvent.change(screen.getByLabelText("Paste a job link"), { target: { value: "https://www.linkedin.com/jobs/view/1" } });
    fireEvent.click(screen.getByRole("button", { name: "Get job details" }));
    expect(await screen.findByText(/doesn't allow automated reading/)).toBeTruthy();
    // The link isn't lost: it moves to the form, ready to be typed in by hand.
    expect((screen.getByLabelText("Posting link") as HTMLInputElement).value).toBe("https://www.linkedin.com/jobs/view/1");
    await waitFor(() => expect(document.activeElement).toBe(screen.getByLabelText("Job title")));
    fireEvent.change(screen.getByLabelText("Paste a job link"), { target: { value: "https://boards.greenhouse.io/globex/jobs/1" } });
    fireEvent.click(screen.getByRole("button", { name: "Get job details" }));
    expect(await screen.findByRole("heading", { name: "Imported Engineer" })).toBeTruthy();
    expect(calls.filter((c) => c.path === "/api/jobs/import").map((c) => (c.body as { url: string }).url)).toEqual(["https://www.linkedin.com/jobs/view/1", "https://boards.greenhouse.io/globex/jobs/1"]);
  });
});

describe("a job saved by hand", () => {
  it("asks for the description once instead of showing four locked cards", async () => {
    fake({ jobs: [job("1")] });
    renderApp("/jobs/1");
    expect(await screen.findByRole("heading", { name: "Engineer 1" })).toBeTruthy();
    for (const name of ["Your match", "Tailored resume"]) expect(screen.queryByRole("heading", { name })).toBeNull();
    expect(screen.queryByText("Add the job description first.")).toBeNull();
    fireEvent.click(within(screen.getByRole("region", { name: "Match, resume and interview help" })).getByRole("button", { name: "Add description" }));
    expect(document.activeElement).toBe(screen.getByLabelText("Job description"));
  });
});

describe("ATS and writing check", () => {
  it("scores the user's resume against a job with reasons, fixes and keywords", async () => {
    fake({ jobs: [job("1", { description: "We need Go." })] });
    renderApp("/resume");
    fireEvent.click(await screen.findByRole("tab", { name: "Paste text" }));
    fireEvent.change(screen.getByLabelText("Resume text"), { target: { value: "Go engineer." } });
    fireEvent.click(screen.getByRole("button", { name: "Save resume" }));
    await screen.findByRole("heading", { name: "Pasted resume" });
    fireEvent.click(screen.getByRole("button", { name: "Check my writing" }));
    expect(await screen.findByText("Owned the payments APIs")).toBeTruthy();
    expect(screen.getByText("Was responsible for APIs")).toBeTruthy();
  });

  it("shows the ATS breakdown on the job page", async () => {
    const calls = mockAts();
    renderApp("/jobs/1");
    const btn = (await screen.findByRole("button", { name: "Score my resume" })) as HTMLButtonElement;
    await waitFor(() => expect(btn.disabled).toBe(false));
    fireEvent.click(btn);
    expect(await screen.findByText("81")).toBeTruthy();
    expect(screen.getByText("Use the posting's wording for: kubernetes.")).toBeTruthy();
    expect(screen.getByText("Missing:", { exact: false })).toBeTruthy();
    expect(calls.find((c) => c.path === "/api/jobs/1/ats")!.search).toBe("?resume_id=r1");
  });
});

function mockAts() {
  return mockApi(({ path }) => {
    if (path === "/api/me") return [200, ME];
    if (path === "/api/jobs/1") return [200, job("1", { description: "We need Go." })];
    if (path === "/api/applications" || path === "/api/evidence" || path === "/api/jobs") return [200, []];
    if (path === "/api/resumes") return [200, [{ id: "r1", name: "Main", source: "pdf", created_at: T }]];
    if (path === "/api/ai/status") return [200, { builtin_available: true, builtin_model: "m", daily_limit: 20, used_today: 0, custom_base_url_allowed: false }];
    if (path === "/api/jobs/1/ats") return [200, { score: 81, keywords: { matched: ["go"], missing: ["kubernetes"] }, checks: [
      { id: "keywords", label: "Keywords from the posting", passed: false, points: 30, max_points: 45, detail: "1 of 2.", fix: "Use the posting's wording for: kubernetes." } ] }];
  });
}

describe("error screen", () => {
  it("shows a recovery screen instead of a blank page when a page crashes", () => {
    const Boom = () => {
      throw new Error("boom");
    };
    const spy = vi.spyOn(console, "error").mockImplementation(() => {});
    render(
      <ErrorBoundary>
        <Boom />
      </ErrorBoundary>,
    );
    expect(screen.getByRole("heading", { name: "Something went wrong" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Reload" })).toBeTruthy();
    spy.mockRestore();
  });
});

describe("first paint", () => {
  it("shows the landing page at / without waiting for the session check, then the app if signed in", async () => {
    localStorage.clear();
    resetFirstLoadGuess();
    mockApi(({ path }) => (path === "/api/me" ? [200, ME] : path === "/api/jobs" || path === "/api/applications" ? [200, []] : undefined));
    // Hold the session check back, like a cold server.
    const real = globalThis.fetch;
    let release = () => {};
    const held = new Promise<void>((r) => (release = r));
    vi.stubGlobal("fetch", async (req: Request) => {
      if (new URL(req.url).pathname === "/api/me") await held;
      return real(req);
    });
    renderApp("/");
    expect(await screen.findByRole("heading", { level: 1 })).toBeTruthy();
    expect(screen.queryByText("Loading…")).toBeNull();
    const landing = screen.getByRole("heading", { level: 1 }).textContent;
    release();
    await waitFor(() => expect(screen.getByRole("heading", { level: 1 }).textContent).not.toBe(landing));
  });

  it("starts public analytics for a signed-out visit to /, never for a signed-in one", async () => {
    const start = vi.spyOn(monitoring, "startPublicAnalytics").mockImplementation(() => {});
    localStorage.clear();
    resetFirstLoadGuess();
    mockApi(({ path }) => (path === "/api/me" ? [200, ME] : path === "/api/jobs" || path === "/api/applications" ? [200, []] : undefined));
    const first = renderApp("/");
    const landing = (await screen.findByRole("heading", { level: 1 })).textContent;
    await waitFor(() => expect(screen.getByRole("heading", { level: 1 }).textContent).not.toBe(landing));
    expect(start).not.toHaveBeenCalled();
    first.unmount();

    localStorage.clear();
    resetFirstLoadGuess();
    mockApi(({ path }) => (path === "/api/me" ? [401, { error: "authentication required" }] : undefined));
    renderApp("/");
    await waitFor(() => expect(start).toHaveBeenCalledTimes(1));
    start.mockRestore();
  });
});
