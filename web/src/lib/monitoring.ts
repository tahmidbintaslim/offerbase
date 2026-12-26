// Hosted site only: error reports to Sentry and, on the public pages, Microsoft Clarity and
// cookie-free Cloudflare Web Analytics. All read build-time env vars that only the hosted build sets (vercel.json), so self-hosted,
// Docker and demo builds ship neither and send nothing anywhere.

const dsn: string = import.meta.env.VITE_SENTRY_DSN ?? "";
const clarityId: string = import.meta.env.VITE_CLARITY_ID ?? "";
const cfBeacon: string = import.meta.env.VITE_CF_BEACON_TOKEN ?? "";
const hosted = import.meta.env.PROD && import.meta.env.VITE_DEMO !== "1";

// Public marketing pages; nothing inside the signed-in app (resumes, notes, evidence) is recorded.
export const PUBLIC_PAGES = [
  "/welcome",
  "/pricing",
  "/faq",
  "/privacy",
  "/terms",
];

type Sentry = typeof import("@sentry/react");
let sentry: Promise<Sentry | null> = Promise.resolve(null);

export function startMonitoring() {
  if (!hosted) return;
  if (dsn) {
    // Loaded on demand so the SDK never sits on the first paint.
    sentry = import("@sentry/react").then((S) => {
      S.init({
        dsn,
        environment: "production",
        // Errors only: no tracing, no replay, no logs.
        tracesSampleRate: 0,
        // SDK v11 collects everything unless told otherwise. Candidate data must never leave, so
        // turn every category off: no user, cookies, headers, bodies, query strings or local variables.
        dataCollection: {
          userInfo: false,
          cookies: false,
          httpHeaders: false,
          httpBodies: [],
          urlQueryParams: false,
          genAI: { inputs: false, outputs: false },
          databaseQueryData: false,
          graphQL: { document: false, variables: false },
          stackFrameVariables: false,
        },
        // Console lines can echo resume or job text.
        beforeBreadcrumb: (crumb) =>
          crumb.category === "console" ? null : crumb,
      });
      return S;
    });
  }
  // A restored /welcome entry with the router's guess flag redirects a signed-in user into the app;
  // GuessedSignedOut starts analytics there once the visitor is known to be signed out.
  if (PUBLIC_PAGES.includes(location.pathname) && !history.state?.usr?.guess) startPublicAnalytics();
}

let analyticsStarted = false;
/** Clarity and cookie-free Cloudflare Web Analytics, for a visit known to be on a public page. Runs once. */
export function startPublicAnalytics() {
  if (analyticsStarted) return;
  analyticsStarted = true;
  if (hosted && clarityId) {
    const s = document.createElement("script");
    s.async = true;
    s.src = `https://www.clarity.ms/tag/${encodeURIComponent(clarityId)}`;
    document.head.appendChild(s);
  }
  // SPA tracking off: only the public page the visit starts on is counted.
  if (cfBeacon && import.meta.env.VITE_DEMO !== "1") {
    const s = document.createElement("script");
    s.defer = true;
    s.src = "https://static.cloudflareinsights.com/beacon.min.js";
    s.dataset.cfBeacon = JSON.stringify({ token: cfBeacon, spa: false });
    document.head.appendChild(s);
  }
}

export function reportError(error: unknown) {
  void sentry.then((S) => S?.captureException(error));
}
