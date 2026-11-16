// Test helpers: a fake API (stubbed fetch) and the full app rendered at a route.
import { render } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { MemoryRouter } from "react-router";
import { vi } from "vitest";
import { AuthProvider } from "../auth/AuthProvider";
import { AppRoutes } from "../App";
import { ThemeProvider } from "../lib/theme";

export type Call = { method: string; path: string; search: string; body: unknown };
/** Returns [status, json] for a request, or undefined for a 404. */
export type Route = (c: Call) => [number, unknown?] | undefined;

export function mockApi(route: Route): Call[] {
  const calls: Call[] = [];
  vi.stubGlobal("fetch", async (req: Request) => {
    const url = new URL(req.url);
    const text = await req.text();
    const call = { method: req.method, path: url.pathname, search: url.search, body: text ? JSON.parse(text) : undefined };
    calls.push(call);
    const [status, json] = route(call) ?? [404, { error: "not found" }];
    return new Response(json === undefined ? null : JSON.stringify(json), {
      status,
      headers: { "Content-Type": "application/json" },
    });
  });
  return calls;
}

export const ME = { id: "u1", email: "ada@example.com", created_at: "2026-01-01T00:00:00Z" };

export function renderApp(path: string) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  return render(
    <QueryClientProvider client={qc}>
      <ThemeProvider>
        <MemoryRouter initialEntries={[path]}>
          <AuthProvider>
            <AppRoutes />
          </AuthProvider>
        </MemoryRouter>
      </ThemeProvider>
    </QueryClientProvider>,
  );
}
