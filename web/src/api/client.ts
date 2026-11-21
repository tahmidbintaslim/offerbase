// Typed API client generated from api/openapi.yaml (run `npm run gen:api` after changing the spec).
import createClient, { type Middleware } from "openapi-fetch";
import type { components, paths } from "./schema";

export type User = components["schemas"]["User"];
export type Profile = components["schemas"]["Profile"];
export type Evidence = components["schemas"]["Evidence"];
export type EvidenceKind = components["schemas"]["EvidenceKind"];
export type Job = components["schemas"]["Job"];
export type Application = components["schemas"]["Application"];
export type Status = components["schemas"]["Status"];
export type Contact = components["schemas"]["Contact"];
export type ResumeSummary = components["schemas"]["ResumeSummary"];
export type Tailored = components["schemas"]["Tailored"];
export type TailoredContent = components["schemas"]["TailoredContent"];

export const STATUSES: Status[] = ["saved", "applied", "interviewing", "offer", "rejected", "withdrawn"];
export const KINDS: EvidenceKind[] = ["role", "achievement", "project", "skill", "education", "story"];

/** Fired when a request gets 401 mid-session, so the app can return to sign-in.
 * Auth endpoints and the startup /api/me check are excluded: a 401 there just means "not signed in". */
export const UNAUTHORIZED_EVENT = "offerbase:unauthorized";

/** Hosted mode: returns the Clerk session token for each request (null when signed out). */
let tokenGetter: (() => Promise<string | null>) | null = null;
export function setTokenGetter(fn: typeof tokenGetter) {
  tokenGetter = fn;
}

const middleware: Middleware = {
  async onRequest({ request }) {
    const token = await tokenGetter?.();
    if (token) request.headers.set("Authorization", `Bearer ${token}`);
    if (request.method !== "GET" && request.method !== "HEAD") {
      request.headers.set("X-Offerbase-Client", "web"); // CSRF guard required by the API
    }
    return request;
  },
  onResponse({ request, response }) {
    const path = new URL(request.url).pathname;
    if (response.status === 401 && path !== "/api/me" && !path.startsWith("/api/auth/")) {
      window.dispatchEvent(new Event(UNAUTHORIZED_EVENT));
    }
    return response;
  },
};

// fetch is looked up per call (not captured at import) so tests can stub it.
export const api = createClient<paths>({ baseUrl: window.location.origin, fetch: (req) => globalThis.fetch(req) });
api.use(middleware);

export class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
  ) {
    super(message);
  }
}

/** Returns data or throws ApiError carrying the API's {"error": "..."} message. */
export async function unwrap<T>(p: Promise<{ data?: T; error?: unknown; response: Response }>): Promise<T> {
  const { data, error, response } = await p;
  if (!response.ok) {
    const msg = (error as { error?: string } | undefined)?.error ?? `Request failed (${response.status})`;
    throw new ApiError(response.status, msg);
  }
  return data as T;
}
