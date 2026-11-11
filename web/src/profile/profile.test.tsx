import { fireEvent, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { ME, mockApi, renderApp } from "../test/render";

const EMPTY = { full_name: "", headline: "", location: "", summary: "", links: [], updated_at: "2026-01-01T00:00:00Z" };

describe("profile", () => {
  it("saves the profile", async () => {
    const calls = mockApi(({ method, path, body }) => {
      if (path === "/api/me") return [200, ME];
      if (path === "/api/profile") return method === "PUT" ? [200, body] : [200, EMPTY];
    });
    renderApp("/profile");
    fireEvent.change(await screen.findByLabelText("Full name"), { target: { value: "Ada Lovelace" } });
    fireEvent.change(screen.getByLabelText("Headline"), { target: { value: "Backend engineer" } });
    fireEvent.click(screen.getByRole("button", { name: "Add link" }));
    fireEvent.change(screen.getByLabelText("Link 1 label"), { target: { value: "GitHub" } });
    fireEvent.change(screen.getByLabelText("Link 1 URL"), { target: { value: "https://github.com/ada" } });
    fireEvent.click(screen.getByRole("button", { name: "Save profile" }));
    expect(await screen.findByText("Saved")).toBeTruthy();
    const put = calls.find((c) => c.method === "PUT");
    expect(put?.body).toMatchObject({ full_name: "Ada Lovelace", headline: "Backend engineer", links: [{ label: "GitHub", url: "https://github.com/ada" }] });
  });

  it("shows server validation errors and keeps the input", async () => {
    mockApi(({ method, path }) => {
      if (path === "/api/me") return [200, ME];
      if (path === "/api/profile")
        return method === "PUT" ? [400, { error: "links need a label under 100 characters and an http(s) URL" }] : [200, EMPTY];
    });
    renderApp("/profile");
    fireEvent.change(await screen.findByLabelText("Full name"), { target: { value: "Ada" } });
    fireEvent.click(screen.getByRole("button", { name: "Save profile" }));
    expect((await screen.findByRole("alert")).textContent).toBe("links need a label under 100 characters and an http(s) URL");
    expect((screen.getByLabelText("Full name") as HTMLInputElement).value).toBe("Ada");
  });
});
