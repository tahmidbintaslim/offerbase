import { StrictMode, type ReactNode } from "react";
import { createRoot } from "react-dom/client";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { BrowserRouter } from "react-router";
import { api } from "./api/client";
import { AuthProvider } from "./auth/AuthProvider";
import { ErrorBoundary } from "./components/ErrorBoundary";
import { AppRoutes } from "./App";
import { ThemeProvider } from "./lib/theme";
import "./styles/app.css";

// Static demo build only: replace the API with in-memory sample data.
if (import.meta.env.VITE_DEMO === "1") await import("./demo/fakeApi");

// Hosted servers report a Clerk key; self-hosted ones use local accounts and never load Clerk.
async function authRoot(): Promise<(app: ReactNode) => ReactNode> {
  const key = import.meta.env.VITE_DEMO === "1" ? "" : ((await api.GET("/api/config").catch(() => null))?.data?.clerk_publishable_key ?? "");
  if (!key) return (app) => <AuthProvider>{app}</AuthProvider>;
  const { ClerkRoot } = await import("./auth/ClerkAuthProvider");
  return (app) => <ClerkRoot publishableKey={key}>{app}</ClerkRoot>;
}
const withAuth = await authRoot();

const queryClient = new QueryClient({ defaultOptions: { queries: { retry: 1, refetchOnWindowFocus: false } } });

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
