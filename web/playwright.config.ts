import { defineConfig } from "@playwright/test";

const port = 18090;

// Runs the real Go server (with the freshly built, embedded UI) against E2E_DATABASE_URL.
export default defineConfig({
  testDir: "e2e",
  testIgnore: "clerk.spec.ts",
  use: { baseURL: `http://localhost:${port}`, trace: "off" },
  webServer: {
    command: "npm run build && cd .. && go run ./cmd/offerbase",
    url: `http://localhost:${port}/healthz`,
    timeout: 120_000,
    reuseExistingServer: false,
    env: {
      DATABASE_URL: process.env.E2E_DATABASE_URL ?? "postgres://offerbase:offerbase@localhost:5432/postgres?sslmode=disable",
      OFFERBASE_ADDR: `:${port}`,
      OFFERBASE_ALLOW_SIGNUP: "true",
      // Lets e2e point "your own key" at a local fake AI (self-hosted servers allow custom base URLs).
      OFFERBASE_AI_ALLOW_CUSTOM_BASE_URL: "true",
    },
  },
});
