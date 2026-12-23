# Offerbase handover

Updated 2026-12-23. This is the one page to read before working on Offerbase. Details live in the linked docs.

## What it is

Offerbase is a free, open-source (Apache-2.0) job-search workspace: tracker, career evidence, AI resume tailoring and matching that only uses facts the candidate verified. It's live at **https://offerbase.tahmid.space**, with a static demo at https://offerbase-demo.vercel.app.

- Product plan: [`docs/strategy/03-MVP-PLAN.md`](strategy/03-MVP-PLAN.md) (MVP scope, P0/P1, free-tier budget); market gaps: PR #26.
- Decisions: [`docs/adr/`](adr/) (0001–0009). Progress log: [`docs/project/PROGRESS.md`](project/PROGRESS.md).
- How Claude works in this repo: [`CLAUDE.md`](../CLAUDE.md) and `.claude/rules/`.

## Code

| Part              | Where                                                           | Notes                                                                                                                 |
| ----------------- | --------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------- |
| API               | `internal/<module>` (Go 1.26 modular monolith), `cmd/offerbase` | One module per domain; every query is scoped to the owner. OpenAPI contract `api/openapi.yaml` (drift test fails CI). |
| Vercel function   | `api/index.go` → `app.Serve`                                    | Same handler as the server binary.                                                                                    |
| Web app           | `web/` (React 19, Vite, Tailwind v4, TanStack Query)            | Types generated from the spec: `npm run gen:api`. Demo mode: `VITE_DEMO=1` (fake API, no sign-in).                    |
| Browser extension | `extension/` (MV3, activeTab only)                              | "Save to Offerbase"; default app URL is the live domain.                                                              |
| MCP server        | `cmd/offerbase-mcp`                                             | Read-only tools for Claude.                                                                                           |
| AI quality test   | `internal/aieval`                                               | Skipped in normal runs; see the file header for live and record/replay use.                                           |

Check before you push: `gofmt -l .` (empty), `go vet ./...`, `CI=true go test ./...` (needs Postgres), `cd web && npm run typecheck && npm test`. CI runs test, web and e2e on every PR.

## Running services (all free tiers)

| Service               | What for                                            | Where to find it                                                                                                                                                                                                 |
| --------------------- | --------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| GitHub                | Code, CI, Dependabot                                | `tahmidbintaslim/offerbase` (public)                                                                                                                                                                             |
| Vercel                | Hosting (static SPA + Go function, region `sin1`)   | Project `offerbase-app`. Git-connected: every push to `main` deploys to production; PRs get previews. Demo is the separate project `offerbase-demo`.                                                             |
| Neon                  | Postgres 17                                         | Project `offerbase` (ap-southeast-1). Migrations run on start-up.                                                                                                                                                |
| Clerk                 | Sign-in                                             | App "Offerbase", **production** instance on `offerbase.tahmid.space` (email code). Free plan: no authenticator-app 2FA; Google sign-in off until a Google OAuth client is added in the Clerk dashboard.          |
| Cloudflare Workers AI | Free built-in AI                                    | `llama-3.3-70b-instruct-fp8-fast`, 5 actions/user/day. The 10,000-neuron daily allowance is **shared** with another worker on the same account (`bangla-ai-engine`). No Gemini fallback (owner decision, PR #5). |
| Vercel DNS            | `tahmid.space`                                      | `offerbase` CNAME + Clerk records (`clerk.`, `accounts.`, `clkmail.`, DKIM, DMARC under `offerbase`). Domain renews 2027-01-08 (owner renews).                                                                   |
| Analytics / errors    | Cloudflare Web Analytics, Sentry, Microsoft Clarity | Public pages only (PRs #21, #25).                                                                                                                                                                                |

### Environment variable names (values live only in Vercel)

- Server: `DATABASE_URL`, `OFFERBASE_CLERK_PUBLISHABLE_KEY`, `OFFERBASE_CLERK_AUTHORIZED_PARTIES`, `OFFERBASE_CF_ACCOUNT_ID`, `OFFERBASE_CF_AI_TOKEN`, `OFFERBASE_AI_DAILY_LIMIT`, `OFFERBASE_AI_BUILTIN_MODEL` (optional), `OFFERBASE_SECURE_COOKIES`, `OFFERBASE_ALLOW_SIGNUP`, `OFFERBASE_AI_ALLOW_CUSTOM_BASE_URL` (self-host only).
- Web build: `VITE_CLERK_PUBLISHABLE_KEY`, `VITE_SENTRY_DSN`, `VITE_CLARITY_ID`, `VITE_CF_BEACON_TOKEN`, `VITE_APP_URL` (demo), `VITE_DEMO` (demo).

## Design

- Figma: https://www.figma.com/design/SKTdwWId5N00gScBv8lrXy
  - **Screens**: 24 captures of the current app (14 desktop, 4 dark, 6 phone), refreshed 2026-12-23 from the demo build.
  - **Components**: Button (4 variants × 2 sizes), StageChip (6 stages), CompanyAvatar (2 sizes), Field, Card. All bound to the variables and styles below.
  - **Tokens**: colour specimens. Variables: "Offerbase colors" (27, Light/Dark) and "Offerbase shape" (radius card/control/chip), each with its CSS name as code syntax. Text styles (8, Plus Jakarta Sans) and shadow styles (2).
  - **Screens · Nov 2026 (archive)**: the first captures, kept for history.
- Code side: tokens in `web/src/styles/app.css`; rules in [`.claude/rules/design-system.md`](../.claude/rules/design-system.md); brand in [`docs/design/brand-guidelines.md`](design/brand-guidelines.md) and `DESIGN.md`.
- Keep them in step: a colour or radius change goes into `app.css` and the matching Figma variable in the same PR.

## Open items

| Item                                    | Who                | Notes                                                                                                                                                                                                                      |
| --------------------------------------- | ------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Branch protection on `main` + DCO check | Owner              | Repo settings can't be changed from Claude's session. DCO workflow ready in `docs/community/proposed/dco.yml`.                                                                                                             |
| Google sign-in                          | Owner              | Create a Google OAuth client and add it in the Clerk dashboard (production).                                                                                                                                               |
| Free AI capacity                        | Owner, then Claude | Give Offerbase its own Cloudflare account (or move `bangla-ai-engine`), then run `internal/aieval` against cheaper Workers AI models (`gemma-4-26b-a4b-it`, `glm-4.7-flash`, `gpt-oss-20b`) and switch only if one passes. |
| TypeScript 7 (PR #15)                   | Owner              | Blocked: `openapi-typescript` 7.13 supports TypeScript 5 only. Close or ignore that major.                                                                                                                                 |
| Open PRs                                | Owner              | #26 market gaps (docs), #28 share image (draft), #29/#30 Dependabot.                                                                                                                                                       |
| MVP P0 work                             | Next session       | Follow-ups and reminders, onboarding, one-click capture, assisted autofill, resume templates. See the MVP plan §4.                                                                                                         |
