import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import type { Application, Job } from "../api/client";
import { ME, mockApi, renderApp } from "../test/render";

const T = "2026-01-01T00:00:00Z";
const JOB: Job = { id: "j1", url: "", company: "Acme", title: "Backend Engineer", location: "", description: "", source: "manual", created_at: T, updated_at: T };

/** In-memory tracker API with one job. */
function fakeTracker(apps: Application[]) {
  return mockApi(({ method, path, body }) => {
    if (path === "/api/me") return [200, ME];
    if (path === "/api/jobs") return [200, [JOB]];
    if (path === "/api/jobs/j1") return [200, JOB];
    if (path === "/api/applications" && method === "GET") return [200, apps.map(({ events: _e, ...a }) => a)];
    if (path === "/api/applications" && method === "POST") {
      const a: Application = { id: "a1", job_id: (body as { job_id: string }).job_id, status: "saved", notes: "", applied_at: null,
        created_at: T, updated_at: T, events: [{ from_status: null, to_status: "saved", at: T }] };
      apps.push(a);
      return [201, a];
    }
    const a = apps.find((x) => x.id === path.split("/").pop());
    if (!a) return [404, { error: "not found" }];
    if (method === "PATCH") {
      const s = (body as { status: Application["status"] }).status;
      a.events = [...(a.events ?? []), { from_status: a.status, to_status: s, at: T }];
      a.status = s;
    }
    return [200, a];
  });
}

describe("tracker", () => {
  it("tracks a job from its detail page and shows history", async () => {
    const apps: Application[] = [];
    const calls = fakeTracker(apps);
    renderApp("/jobs/j1");
    fireEvent.click(await screen.findByRole("button", { name: "Track this job" }));
    const status = (await screen.findByLabelText("Application status")) as HTMLSelectElement;
    expect(status.value).toBe("saved");
    expect(calls.find((c) => c.method === "POST")?.body).toEqual({ job_id: "j1" });
    fireEvent.change(status, { target: { value: "applied" } });
    expect(calls.some((c) => c.method === "PATCH")).toBe(false); // changing the select alone saves nothing
    fireEvent.click(screen.getByRole("button", { name: "Update status" }));
    expect(await screen.findByText(/Saved → Applied/)).toBeTruthy();
    await waitFor(() => expect(document.activeElement).toBe(screen.getByLabelText("Application status")));
  });

  it("renders six columns in order and moves a card by status select", async () => {
    const apps: Application[] = [{ id: "a1", job_id: "j1", status: "saved", notes: "", applied_at: null, created_at: T, updated_at: T, events: [] }];
    const calls = fakeTracker(apps);
    renderApp("/tracker");
    const names = ["Saved (1)", "Applied (0)", "Interviewing (0)", "Offer (0)", "Rejected (0)", "Withdrawn (0)"];
    await screen.findByRole("heading", { name: names[0] });
    const cols = names.map((name) => screen.getByRole("heading", { name, level: 2 }));
    cols.slice(1).forEach((el, i) => expect(cols[i].compareDocumentPosition(el) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy());
    fireEvent.change(screen.getByLabelText("Status for Backend Engineer at Acme"), { target: { value: "applied" } });
    fireEvent.change(screen.getByLabelText("Status for Backend Engineer at Acme"), { target: { value: "interviewing" } });
    expect(calls.some((c) => c.method === "PATCH")).toBe(false);
    fireEvent.click(screen.getByRole("button", { name: "Move Backend Engineer" }));
    await waitFor(() => expect(screen.getByRole("heading", { name: "Interviewing (1)" })).toBeTruthy());
    expect(await screen.findByText("Moved Backend Engineer to Interviewing")).toBeTruthy();
    await waitFor(() => expect(document.activeElement).toBe(screen.getByLabelText("Status for Backend Engineer at Acme")));
    const col = screen.getByRole("heading", { name: "Interviewing (1)" }).closest("section")!;
    expect(within(col).getByRole("link", { name: "Backend Engineer" })).toBeTruthy();
    expect(calls.find((c) => c.method === "PATCH")?.body).toEqual({ status: "interviewing" });
  });

  it("shows the empty state", async () => {
    fakeTracker([]);
    renderApp("/tracker");
    expect(await screen.findByText(/No applications yet/)).toBeTruthy();
  });
});

describe("settings", () => {
  it("offers the export and deletes the account only after typing the email", async () => {
    vi.stubGlobal("confirm", () => true);
    const calls = mockApi(({ method, path }) => {
      if (path === "/api/me") return calls.some((c) => c.method === "DELETE") ? [401, { error: "authentication required" }] : [200, ME];
      if (method === "DELETE" && path === "/api/account") return [204];
    });
    renderApp("/settings");
    const download = await screen.findByRole("link", { name: "Download my data (JSON)" });
    expect(download.getAttribute("href")).toBe("/api/export");
    const del = screen.getByRole("button", { name: "Delete my account" }) as HTMLButtonElement;
    expect(del.disabled).toBe(true);
    fireEvent.change(screen.getByLabelText(`Type ${ME.email} to confirm`), { target: { value: "wrong@example.com" } });
    expect(del.disabled).toBe(true);
    fireEvent.change(screen.getByLabelText(`Type ${ME.email} to confirm`), { target: { value: ME.email } });
    fireEvent.click(del);
    await screen.findByRole("heading", { name: "Sign in" });
    expect(calls.filter((c) => c.method === "DELETE" && c.path === "/api/account")).toHaveLength(1);
  });
});
