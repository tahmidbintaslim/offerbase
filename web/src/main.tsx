import { StrictMode, type ReactNode } from "react";
import { createRoot } from "react-dom/client";
import { MutationCache, QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { BrowserRouter } from "react-router";
import { api } from "./api/client";
import { AuthProvider } from "./auth/AuthProvider";
import { ErrorBoundary } from "./components/ErrorBoundary";
import { AppRoutes } from "./App";
import { ThemeProvider } from "./lib/theme";
import { PUBLIC_PAGES, startMonitoring } from "./lib/monitoring";
import "./styles/app.css";

// Static demo build only: replace the API with in-memory sample data.
if (import.meta.env.VITE_DEMO === "1") await import("./demo/fakeApi");

// "Save to Offerbase" browser extension: the job arrives in the #fragment (never sent to a server).
// Keep it for this tab so it survives a sign-in redirect; the Add job form picks it up.
if (location.hash.startsWith("#import=")) {
  try {
    sessionStorage.setItem("offerbase-import", decodeURIComponent(location.hash.slice("#import=".length)));
  } catch {
    // storage blocked: the form simply won't be pre-filled
  }
  history.replaceState(null, "", location.pathname + location.search);
}

// Hosted site only (VITE_CF_BEACON_TOKEN is set in vercel.json): cookie-free Cloudflare Web Analytics
// on the public pages. It loads only when a visit starts on one of them, and with SPA tracking off,
// so nothing inside the signed-in app is ever counted. Self-hosted, Docker and demo builds ship none.
const cfBeacon: string = import.meta.env.VITE_CF_BEACON_TOKEN ?? "";
if (cfBeacon && import.meta.env.VITE_DEMO !== "1" && PUBLIC_PAGES.includes(location.pathname)) {
  const s = document.createElement("script");
  s.defer = true;
  s.src = "https://static.cloudflareinsights.com/beacon.min.js";
  s.dataset.cfBeacon = JSON.stringify({ token: cfBeacon, spa: false });
  document.head.appendChild(s);
}

startMonitoring();

// Hosted servers report a Clerk key; self-hosted ones use local accounts and never load Clerk.
// A key baked in at build time (VITE_CLERK_PUBLISHABLE_KEY) skips the /api/config round trip, which
// otherwise blocks the first paint on a serverless cold start.
async function authRoot(): Promise<(app: ReactNode) => ReactNode> {
  const built: string = import.meta.env.VITE_CLERK_PUBLISHABLE_KEY ?? "";
  const key = import.meta.env.VITE_DEMO === "1" ? "" : built || ((await api.GET("/api/config").catch(() => null))?.data?.clerk_publishable_key ?? "");
  if (!key) return (app) => <AuthProvider>{app}</AuthProvider>;
  const { ClerkRoot } = await import("./auth/ClerkAuthProvider");
  return (app) => <ClerkRoot publishableKey={key}>{app}</ClerkRoot>;
}
const withAuth = await authRoot();

const queryClient: QueryClient = new QueryClient({
  defaultOptions: { queries: { retry: 1, refetchOnWindowFocus: false } },
  // Any action may have used a free AI action: keep the "left today" count fresh.
  mutationCache: new MutationCache({ onSettled: () => void queryClient.invalidateQueries({ queryKey: ["ai-status"] }) }),
});

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <ErrorBoundary>
    <QueryClientProvider client={queryClient}>
      <ThemeProvider>
        <BrowserRouter>
          {withAuth(<AppRoutes />)}
        </BrowserRouter>
      </ThemeProvider>
    </QueryClientProvider>
    </ErrorBoundary>
  </StrictMode>,
);

// Installable app + offline shell. Production only, so dev servers never serve stale files.
if (import.meta.env.PROD && "serviceWorker" in navigator) {
  window.addEventListener("load", () => navigator.serviceWorker.register("/sw.js").catch(() => {}));
}
