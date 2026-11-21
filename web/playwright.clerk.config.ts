import { defineConfig } from "@playwright/test";

const port = 18091;

// Live test against the real Clerk development instance (needs internet). Run: npm run e2e:clerk
export default defineConfig({
  testDir: "e2e",
  testMatch: "clerk.spec.ts",
  timeout: 90_000,
  use: { baseURL: `http://localhost:${port}`, trace: "off" },
  webServer: {
    command: "npm run build && cd .. && go run ./cmd/offerbase",
    url: `http://localhost:${port}/healthz`,
    timeout: 120_000,
    reuseExistingServer: false,
    env: {
      DATABASE_URL: process.env.E2E_DATABASE_URL ?? "postgres://offerbase:offerbase@localhost:5432/postgres?sslmode=disable",
      OFFERBASE_ADDR: `:${port}`,
      // Publishable keys are public by design; this one is the Offerbase development instance.
      OFFERBASE_CLERK_PUBLISHABLE_KEY: process.env.CLERK_E2E_PUBLISHABLE_KEY ?? "pk_test_d2lyZWQtbW90aC00NTQzLmNsZXJrLmFjY291bnRzLmRldiQ",
      OFFERBASE_CLERK_AUTHORIZED_PARTIES: `http://localhost:${port}`,
    },
  },
});
