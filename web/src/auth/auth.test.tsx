import { fireEvent, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { ME, mockApi, renderApp } from "../test/render";

function signIn(email: string, password: string) {
  fireEvent.change(screen.getByLabelText("Email"), { target: { value: email } });
  fireEvent.change(screen.getByLabelText("Password"), { target: { value: password } });
  fireEvent.click(screen.getByRole("button", { name: "Sign in" }));
}

describe("auth", () => {
  it("does not claim the session expired on a fresh visit", async () => {
    mockApi(({ path }) => (path === "/api/me" ? [401, { error: "authentication required" }] : undefined));
    renderApp("/jobs");
    await screen.findByRole("heading", { name: "Sign in" });
    await new Promise((r) => setTimeout(r, 50));
    expect(screen.queryByText("Your session expired. Please sign in again.")).toBeNull();
  });

  it("signs in and lands on jobs", async () => {
    const calls = mockApi(({ method, path }) => {
      if (path === "/api/me") return [401, { error: "authentication required" }];
      if (method === "POST" && path === "/api/auth/login") return [200, ME];
      if (path === "/api/jobs") return [200, []];
    });
    renderApp("/");
    await screen.findByRole("heading", { name: "Sign in" });
    signIn("ada@example.com", "twelve-chars-ok");
    await screen.findByRole("heading", { name: "Today", level: 1 });
    expect(calls.find((c) => c.path === "/api/auth/login")?.body).toEqual({ email: "ada@example.com", password: "twelve-chars-ok" });
  });

  it("shows the API message for wrong credentials and rate limits", async () => {
    let status = 401;
    mockApi(({ path }) => {
      if (path === "/api/me") return [401, { error: "authentication required" }];
      if (path === "/api/auth/login")
        return status === 401 ? [401, { error: "invalid email or password" }] : [429, { error: "too many failed attempts; try again later" }];
    });
    renderApp("/sign-in");
    await screen.findByRole("heading", { name: "Sign in" });
    signIn("ada@example.com", "wrong-password!");
    expect(await screen.findByRole("alert")).toHaveProperty("textContent", "invalid email or password");
    status = 429;
    signIn("ada@example.com", "wrong-password!");
    expect(await screen.findByText("too many failed attempts; try again later")).toBeTruthy();
  });

  it("returns to sign-in when the session expires mid-use", async () => {
    mockApi(({ path }) => {
      if (path === "/api/me") return [200, ME];
      if (path === "/api/jobs") return [401, { error: "authentication required" }];
    });
    renderApp("/jobs");
    expect(await screen.findByText("Your session expired. Please sign in again.")).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Sign in" })).toBeTruthy();
  });

  it("can create the first account", async () => {
    mockApi(({ method, path }) => {
      if (path === "/api/me") return [401, { error: "authentication required" }];
      if (method === "POST" && path === "/api/auth/signup") return [201, ME];
      if (method === "POST" && path === "/api/auth/login") return [200, ME];
      if (path === "/api/jobs") return [200, []];
    });
    renderApp("/sign-in");
    fireEvent.click(await screen.findByRole("button", { name: "Create an account instead" }));
    fireEvent.change(screen.getByLabelText("Email"), { target: { value: "ada@example.com" } });
    fireEvent.change(screen.getByLabelText("Password"), { target: { value: "twelve-chars-ok" } });
    fireEvent.click(screen.getByRole("button", { name: "Create account" }));
    await screen.findByRole("heading", { name: "Today", level: 1 });
  });
});
