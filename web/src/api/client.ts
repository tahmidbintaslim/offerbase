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

export const STATUSES: Status[] = ["saved", "applied", "interviewing", "offer", "rejected", "withdrawn"];
export const KINDS: EvidenceKind[] = ["role", "achievement", "project", "skill", "education", "story"];

/** Fired when any non-auth request gets 401, so the app can return to sign-in. */
export const UNAUTHORIZED_EVENT = "offerbase:unauthorized";

const middleware: Middleware = {
  onRequest({ request }) {
    if (request.method !== "GET" && request.method !== "HEAD") {
      request.headers.set("X-Offerbase-Client", "web"); // CSRF guard required by the API
    }
    return request;
  },
  onResponse({ request, response }) {
    if (response.status === 401 && !new URL(request.url).pathname.startsWith("/api/auth/")) {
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
