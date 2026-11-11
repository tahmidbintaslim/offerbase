import { fireEvent, screen, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import type { Job } from "../api/client";
import { ME, mockApi, renderApp } from "../test/render";

function job(id: string, over: Partial<Job> = {}): Job {
  return { id, url: "", company: "Acme", title: `Engineer ${id}`, location: "", description: "", source: "manual",
    created_at: "2026-01-01T00:00:00Z", updated_at: "2026-01-01T00:00:00Z", ...over };
}

function fakeJobs(jobs: Job[]) {
  return mockApi(({ method, path, body }) => {
    if (path === "/api/me") return [200, ME];
    if (path === "/api/jobs" && method === "GET") return [200, jobs];
    if (path === "/api/jobs" && method === "POST") {
      const b = body as Partial<Job>;
      const existing = b.url ? jobs.find((j) => j.url === b.url) : undefined;
      if (existing) return [200, existing];
      const j = job(String(jobs.length + 1), b);
      jobs.unshift(j);
      return [201, j];
    }
    if (path === "/api/applications") return [200, []];
    const id = path.split("/").pop()!;
    const i = jobs.findIndex((j) => j.id === id);
    if (i < 0) return [404, { error: "not found" }];
    if (method === "GET") return [200, jobs[i]];
    if (method === "DELETE") return jobs.splice(i, 1), [204];
  });
}

function capture(fields: Record<string, string>) {
  for (const [label, value] of Object.entries(fields)) fireEvent.change(screen.getByLabelText(label), { target: { value } });
  fireEvent.click(screen.getByRole("button", { name: "Save job" }));
}

describe("jobs", () => {
  it("captures a job and lists it", async () => {
    const calls = fakeJobs([]);
    renderApp("/jobs");
    await screen.findByText("No jobs yet. Save one from any careers page or paste a link.");
    capture({ "Job title": "Backend Engineer", Company: "Acme", "Posting URL (optional)": "https://boards.greenhouse.io/acme/jobs/1" });
    expect(await screen.findByRole("link", { name: "Backend Engineer" })).toHaveProperty("href", expect.stringContaining("/jobs/1"));
    expect(calls.find((c) => c.method === "POST")?.body).toMatchObject({ title: "Backend Engineer", company: "Acme", url: "https://boards.greenhouse.io/acme/jobs/1" });
  });

  it("tells the user when the URL is already saved", async () => {
    fakeJobs([job("7", { url: "https://x.com/j/7", title: "Data Engineer" })]);
    renderApp("/jobs");
    await screen.findByRole("link", { name: "Data Engineer" });
    capture({ "Job title": "Data Engineer", Company: "Acme", "Posting URL (optional)": "https://x.com/j/7" });
    expect(await screen.findByText(/Already saved/)).toBeTruthy();
    expect(screen.getAllByRole("link", { name: "Data Engineer" }).length).toBeGreaterThan(0);
  });

  it("collapses long descriptions on the detail page", async () => {
    const long = "Responsibilities. ".repeat(60); // ~1080 chars
    fakeJobs([job("1", { description: long, title: "x".repeat(300) })]);
    renderApp("/jobs/1");
    const more = await screen.findByRole("button", { name: "Show more" });
    expect(more.getAttribute("aria-expanded")).toBe("false");
    expect(screen.getByTestId("description").textContent!.length).toBeLessThan(700);
    fireEvent.click(more);
    expect(screen.getByTestId("description").textContent).toBe(long);
    expect(screen.getByRole("button", { name: "Show less" }).getAttribute("aria-expanded")).toBe("true");
  });

  it("deletes a job after confirmation", async () => {
    const confirm = vi.fn(() => true);
    vi.stubGlobal("confirm", confirm);
    const jobs = [job("1")];
    fakeJobs(jobs);
    renderApp("/jobs/1");
    fireEvent.click(await screen.findByRole("button", { name: "Delete job" }));
    await screen.findByRole("heading", { name: "Jobs" });
    expect(confirm).toHaveBeenCalled();
    await waitFor(() => expect(jobs).toHaveLength(0));
  });

  it("shows not found for an unknown job", async () => {
    fakeJobs([]);
    renderApp("/jobs/nope");
    expect((await screen.findByRole("alert")).textContent).toContain("not found");
  });
});
