/// <reference types="vitest/config" />
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

// Cloudflare Web Analytics (cookie-free beacon, public token) for the hosted site only:
// vercel.json sets the token in its build command, so Docker and demo builds ship no beacon.
const cfBeacon = process.env.CF_BEACON_TOKEN;

export default defineConfig({
  plugins: [
    react(),
    tailwindcss(),
    cfBeacon ? {
      name: "cf-web-analytics",
      transformIndexHtml: (html: string) =>
        html.replace(
          "</body>",
          `  <script defer src="https://static.cloudflareinsights.com/beacon.min.js" data-cf-beacon='${JSON.stringify({ token: cfBeacon })}'></script>\n  </body>`,
        ),
    } : null,
  ],
  // Our CSP has no data: fonts; keep every asset a real file.
  build: { assetsInlineLimit: 0 },
  // `npm run dev` proxies the API to a locally running `go run ./cmd/offerbase`.
  server: { proxy: { "/api": "http://localhost:8080" } },
  test: {
    environment: "jsdom",
    setupFiles: ["src/test/setup.ts"],
    include: ["src/**/*.test.tsx", "src/**/*.test.ts"],
  },
});
