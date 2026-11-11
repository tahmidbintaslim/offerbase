import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import type { Evidence } from "../api/client";
import { ME, mockApi, renderApp, type Call } from "../test/render";

function item(id: string, over: Partial<Evidence> = {}): Evidence {
  return { id, parent_id: null, kind: "achievement", title: `Item ${id}`, body: "", details: {}, source: "manual",
    verified: false, created_at: "2026-01-01T00:00:00Z", updated_at: "2026-01-01T00:00:00Z", ...over };
}

/** In-memory evidence API. */
function fakeEvidence(items: Evidence[]) {
  return mockApi(({ method, path, body }: Call) => {
    if (path === "/api/me") return [200, ME];
    if (path === "/api/evidence" && method === "GET") return [200, items];
    if (path === "/api/evidence" && method === "POST") {
      const it = item(String(items.length + 1), body as Partial<Evidence>);
      items.unshift(it);
      return [201, it];
    }
    const id = path.split("/").pop()!;
    const i = items.findIndex((x) => x.id === id);
    if (method === "PATCH") return (items[i] = { ...items[i], ...(body as object) }), [200, items[i]];
    if (method === "DELETE") return items.splice(i, 1), [204];
  });
}

describe("evidence library", () => {
  it("shows the empty state", async () => {
    fakeEvidence([]);
    renderApp("/evidence");
    expect(await screen.findByText("No evidence yet. Add a role, achievement or project.")).toBeTruthy();
  });

  it("filters by kind and searches (debounced)", async () => {
    const calls = fakeEvidence([item("1")]);
    renderApp("/evidence");
    await screen.findByText("Item 1");
    fireEvent.change(screen.getByLabelText("Filter by kind"), { target: { value: "skill" } });
    await waitFor(() => expect(calls.some((c) => c.search.includes("kind=skill"))).toBe(true));
    fireEvent.change(screen.getByLabelText("Search evidence"), { target: { value: "lat" } });
    fireEvent.change(screen.getByLabelText("Search evidence"), { target: { value: "latency" } });
    await waitFor(() => expect(calls.some((c) => c.search.includes("q=latency"))).toBe(true));
    expect(calls.some((c) => c.search.includes("q=lat&") || c.search.endsWith("q=lat"))).toBe(false);
  });

  it("creates, verifies, edits and deletes an item", async () => {
    vi.stubGlobal("confirm", () => true);
    const calls = fakeEvidence([]);
    renderApp("/evidence");
    await screen.findByText("No evidence yet. Add a role, achievement or project.");

    fireEvent.change(screen.getByLabelText("Kind"), { target: { value: "achievement" } });
    fireEvent.change(screen.getByLabelText("Title"), { target: { value: "Cut p95 latency 40%" } });
    fireEvent.click(screen.getByRole("button", { name: "Add evidence" }));
    const card = (await screen.findByRole("heading", { name: "Cut p95 latency 40%" })).closest("li")!;
    expect(calls.find((c) => c.method === "POST")?.body).toMatchObject({ kind: "achievement", title: "Cut p95 latency 40%", verified: false });

    fireEvent.click(within(card).getByRole("button", { name: "Mark verified" }));
    await within(card).findByText("Verified");
    expect(calls.find((c) => c.method === "PATCH")?.body).toEqual({ verified: true });

    fireEvent.click(within(card).getByRole("button", { name: "Edit" }));
    fireEvent.change(within(card).getByLabelText("Title"), { target: { value: "Cut p95 latency 45%" } });
    fireEvent.click(within(card).getByRole("button", { name: "Save" }));
    await screen.findByRole("heading", { name: "Cut p95 latency 45%" });

    fireEvent.click(within(screen.getByRole("heading", { name: "Cut p95 latency 45%" }).closest("li")!).getByRole("button", { name: "Delete" }));
    await screen.findByText("No evidence yet. Add a role, achievement or project.");
  });
});
