import { screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import type { Application, Evidence, Job } from "../api/client";
import { ME, mockApi, renderApp } from "../test/render";

const daysAgo = (n: number) => new Date(Date.now() - n * 86_400_000).toISOString();
const job = (id: string, title: string): Job => ({ id, url: "", company: "Acme", title, location: "", description: "", source: "manual", created_at: daysAgo(1), updated_at: daysAgo(1) });
const app = (id: string, jobId: string, status: Application["status"], updated: number): Application => ({ id, job_id: jobId, status, notes: "", applied_at: null, created_at: daysAgo(updated), updated_at: daysAgo(updated) });
const fact = (id: string, verified: boolean): Evidence => ({ id, parent_id: null, kind: "skill", title: id, body: "", details: {}, source: "manual", verified, created_at: daysAgo(1), updated_at: daysAgo(1) });

function fake(jobs: Job[], apps: Application[], evidence: Evidence[]) {
  mockApi(({ path }) => {
    if (path === "/api/me") return [200, ME];
    if (path === "/api/jobs") return [200, jobs];
    if (path === "/api/applications") return [200, apps];
    if (path === "/api/evidence") return [200, evidence];
  });
}

describe("today", () => {
  it("shows stage stamps, what needs attention, untracked jobs and evidence to verify", async () => {
    fake(
      [job("j1", "Backend Engineer"), job("j2", "Platform Engineer"), job("j3", "Data Engineer")],
      [app("a1", "j1", "applied", 10), app("a2", "j2", "interviewing", 1)],
      [fact("Go", true), fact("SQL", false), fact("K8s", false)],
    );
    renderApp("/");
    expect(await screen.findByRole("heading", { name: "Today", level: 1 })).toBeTruthy();
    expect((await screen.findByRole("link", { name: "Applied (1)" })).getAttribute("href")).toBe("/tracker");
    expect(screen.getByRole("link", { name: "Offer (0)" })).toBeTruthy();

    const needs = screen.getByRole("region", { name: "Needs you" });
    expect(within(needs).getByRole("link", { name: "Backend Engineer" })).toBeTruthy();
    expect(within(needs).getByText(/No reply in 10 days/)).toBeTruthy();
    expect(within(needs).queryByText("Platform Engineer")).toBeNull(); // updated yesterday

    const untracked = screen.getByRole("region", { name: "Saved, not tracked yet" });
    expect(within(untracked).getByRole("link", { name: "Data Engineer" })).toBeTruthy();
    expect(within(untracked).queryByText("Backend Engineer")).toBeNull();

    expect(screen.getByRole("link", { name: "2 facts waiting for verification" }).getAttribute("href")).toBe("/evidence");
    expect(screen.getByRole("link", { name: "Save a job" }).getAttribute("href")).toBe("/jobs?new=1");
  });

  it("guides a brand-new user", async () => {
    fake([], [], []);
    renderApp("/");
    expect(await screen.findByText("Start by saving a job you're interested in. Everything else builds from there.")).toBeTruthy();
    expect(await screen.findByText("Nothing is waiting on you.")).toBeTruthy();
  });
});
