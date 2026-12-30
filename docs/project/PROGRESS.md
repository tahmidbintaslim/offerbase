# Progress

**Current milestone:** Live on offerbase.tahmid.space with Clerk production. MVP plan / PRD v1 (`docs/strategy/03-MVP-PLAN.md`) proposed, awaiting owner approval.
**Last updated:** 2026-12-29 (handover: see `docs/HANDOVER.md`)

## Done
- Usability pass (2026-12-29), from using the app end to end as a new user:
  - Job import refuses pages that aren't one posting (home pages, job lists) and reads Greenhouse jobs embedded in company sites.
  - Home shows four first steps until they are done; tracker has search, a stage filter and sortable columns, and the board no longer squashes.
  - Quick stage moves are queued, so a fast second move can't create a duplicate application or snap back.
  - Job title, company and description can be edited; evidence can be verified in one go; page titles, a page-not-found screen, robots.txt and a sitemap.
- Follow-ups (2026-12-29): each job can carry one next step with an optional due date (`0008_next_step.sql`, additive). Home lists what is due under Today, with Done and Undo; tracker cards and the table show the step and flag overdue ones. Long unbroken titles no longer widen Home, and the phone tracker no longer pans sideways.
- Customer walk-through fixes (2026-12-30): a link we can't read is kept and moves to the form; a card can be dropped anywhere in a tracker column; Home lists the next steps coming up; on phones the board follows a moved job; a job without a description shows one card instead of four locked ones.
- Claude Code setup package: CLAUDE.md, scoped rules, 10 skills, 10 subagents, hooks, permissions, `.mcp.json`, prompts.
- Pre-launch plan (`docs/strategy/00-MASTER-PLAN.md`) and ADR-0001–0005 accepted (Apache-2.0, assisted apply, self-host + MCP first).
- Name decided: **Offerbase**; interim URL offerbase.tahmid.space. `LICENSE`, `NOTICE`, `TRADEMARK.md`.
- M1 plan: `docs/superpowers/plans/2026-11-09-m1-backend-foundation.md`.
- M1 backend (all 7 plan tasks):
  - Postgres 16 + pgvector schema with embedded forward-only migrations.
  - Local accounts (argon2id), cookie sessions, CSRF header, login rate limit.
  - Profile + evidence store with full-text search; jobs (URL-deduplicated); application tracker with status history.
  - Full JSON export and account deletion; OpenAPI 3.1 contract with drift test.
  - Read-only MCP server (`offerbase-mcp`, stdio) with 5 tools.
  - Dockerfile (38 MB distroless image), `docker compose up`, GitHub Actions CI.

- M1b web app (plan `docs/superpowers/plans/2026-11-09-m1b-web-app.md`):
  - React 19 + Vite SPA embedded in the Go binary, SPA fallback + CSP headers.
  - Sign in / sign up / session expiry, profile, evidence library (filter, search, verify), job capture + detail,
    tracker board (keyboard-operable), per-job application history, data export, account deletion.
  - Typed client generated from `api/openapi.yaml`; CI fails if stale.

- Competitive research (`docs/product/competitive-research.md`) and complete plan v2; ADR-0006 proposed.
- "Passport & visas" redesign built and deployed as a demo, then rejected by the owner; to be replaced in Phase 0.

- Plan v2 approved by owner (ADR-0006 accepted): hosted-first, Clerk, Tauri desktop, Capacitor mobile, assisted batch apply.
- v2 design: coral brand, Tailwind token system, light/dark/system toggle, sidebar + phone tab bar (`docs/design/brand-guidelines.md`, `DESIGN.md`, `.claude/rules/design-system.md`).
- v2 web app: home, tracker (drag-and-drop board + table), job page with notes editor, salary/deadline/excitement, evidence, profile, settings, landing page. Backend: job fields + `PATCH /api/jobs/{id}`.

- Production auth + data (owner request 2026-11-17):
  - Clerk app "Offerbase" (dev instance `wired-moth-4543`): Google + email sign-in, `email` session claim. Go verifies Clerk JWTs against the JWKS (no new dependency), provisions users by `clerk_id`, never auto-links a password account's email. Self-hosted mode unchanged (ADR-0007).
  - Neon project `offerbase` (`quiet-thunder-20554786`, ap-southeast-1, PG17) with migrations 0001–0004 applied. Connection string lives only in the host's env.
- New pages: Contacts (backend module + page, linked to jobs, "talked today"), Insights (stage bars, rates, 8-week activity), Pricing, FAQ, Privacy, Terms (drafts, not legal advice).
- Landing page: interactive demo board, how it works, features grid, bring-your-own-AI/Claude section, comparison table, open-source band, FAQ teaser, final CTA. Public site header with phone menu and footer.
- Export now downloads through the API client so it works with Bearer tokens.

- Auth hardening (2026-11-18): two-step verification (authenticator app + backup codes) on in Clerk; Settings → Sign-in and security panel; sidebar user menu; Clerk Billing turned off. Real Clerk sign-in tested end to end (`npm run e2e:clerk`, test user `e2e+clerk_test@example.com`). Fixed a sign-in redirect race and a blank page on sign-out.
- AI (ADR-0008): free built-in AI on Cloudflare Workers AI (`@cf/meta/llama-3.3-70b-instruct-fp8-fast`, 20 calls/user/day) and bring-your-own key for everyone (Anthropic or OpenAI-compatible; key kept in the browser). First feature: match check on the job page; the model maps requirements to verified evidence, the server drops anything else and computes the score. Live Workers AI call verified on the owner's Cloudflare account.

- Job URL → tailored resume pipeline (docs/strategy/02-JOB-URL-PIPELINE.md), all tested end to end:
  - Paste a job link: Greenhouse/Lever/Ashby public APIs, schema.org JSON-LD, readable-text fallback; SSRF guard; LinkedIn/Indeed/Glassdoor refused (paste instead). Live-verified on real postings.
  - English only (internal/lang) for jobs, resumes and imports.
  - Resume import: PDF, Word, LinkedIn PDF, pasted text (text stored, never the file) → AI extracts unconfirmed evidence, ungrounded items dropped.
  - Writing check (AI): grammar, verbs, tense, quantify; suggestions must quote the resume and may not invent numbers.
  - ATS score (rules, no AI): keywords, sections, contact, dates, length, bullets; every lost point has a fix.
  - Tailoring (AI): built only from verified evidence, every bullet cites its source; invented employers/numbers/skills dropped; edit; export ATS-safe PDF and Word.
- Speed: pages load on demand (first load ~280 → ~130 KB gzipped).
- Hosting prep: Vercel project `offerbase-app` with Neon (pooled), Clerk, Workers AI token (run-only) env vars; Go function `api/index.go` + static SPA (`vercel.json`). Password sign-up/login disabled when Clerk is on.

- Real-model quality pass (2026-11-20) on Workers AI with a realistic resume and two live GitLab postings:
  - Extraction keeps whole bullets with their numbers and links achievements to their job (parent_id).
  - Tailoring files bullets under the job their evidence belongs to; drops "Worked as <title>" filler and repeats.
  - Match: soft traits listed but not scored; must-haves weigh double; a second yes/no check removes cross-domain links. Backend job 73%, unrelated sales job 40% (all domain requirements gaps).
- Cover letters and interview prep (grounded, not stored); writing check on tailored drafts (`POST /api/check`).
- Browser extension `extension/` (MV3, activeTab only): Save to Offerbase from LinkedIn/Indeed/any page → pre-filled Add job.
- Crash screen instead of a blank page; demo sign-up buttons can point at the real app (`VITE_APP_URL`); CI fix for the embedded web build.

- **Live (2026-11-21):** https://offerbase-app.vercel.app — real app on Vercel (Go function in sin1 next to Neon in Singapore, static SPA), Clerk sign-in, Neon (migrations 0001–0007), Workers AI. Verified live: Clerk sign-in, real job-link import, job page AI cards, resume page, settings, data persists, sign-out; no console errors. Warm API ~0.3 s.
- GitHub: private repo `tahmidbintaslim/offerbase`; draft PR #1 (redesign-v2 → main), CI green (test, web, e2e).
- Demo (https://offerbase-demo.vercel.app) now builds from GitHub `web/` in demo mode; sign-up links go to the real app.
- PR #1 merged. Custom domain https://offerbase.tahmid.space added to the app project via the Vercel API (Vercel DNS); Clerk authorized parties include it; free AI limit 5/day per user.
- Review fixes (PR #2): failed AI calls no longer use the daily limit; English check only when title/description change; concurrent first Clerk sign-in no longer 409s; Clerk email changes sync; JWKS refetch throttled after failures; pool size set via parsed config; OfferbaseBot UA points to an FAQ entry.

- Clerk production instance on offerbase.tahmid.space (2026-11-21): DNS records (5 CNAME + DMARC) on Vercel DNS, verified; live app uses the `pk_live` key. Free plan: authenticator-app 2FA and backup codes are paid in production, so they are off (dev too). Google sign-in is off in production until the owner adds Google OAuth credentials in the Clerk dashboard; email-code sign-in works. Production keys only work on offerbase.tahmid.space (not the *.vercel.app URLs).
- Extension default app URL → https://offerbase.tahmid.space.
- MVP plan / PRD v1 with late-2026 competitor refresh and free-AI-tier research (`docs/strategy/03-MVP-PLAN.md`); survey + interview kit (`docs/product/research-kit.md`); proposed DCO workflow (`docs/community/proposed/dco.yml`).

- Faster first paint (2026-11-22): landing page shows without waiting for /api/config or Clerk (3.4 s → 1.7 s warm); Clerk key baked in at build time (`VITE_CLERK_PUBLISHABLE_KEY`).
- Sprint A (part): AI eval harness `internal/aieval` (live or record/replay); "x of y free AI actions left today" on every AI action.

- PR #5 (pending): keep built-in AI on Workers AI, preserve its out-of-capacity response, and retry provider 503 once. Automatic unpaid Gemini fallback is not included (ADR-0009).

- Handover (2026-12-23): `docs/HANDOVER.md`; Figma synced with the current app (24 screens recaptured, components and text/shadow styles added, radius variables, CSS code syntax on all variables).
- HTTP server timeouts: read, write and idle limits added beside the header limit (self-hosted binary; Vercel sets its own).
- AI: an answer the server cannot read gives the daily call back (`ai.Refund`).
- Analytics: a signed-out visit that starts at the bare address now counts as a public-page visit (Clarity, Cloudflare); a signed-in one still loads neither.

## In progress
- Sprint A: evaluate lower-cost Workers AI models with the existing replay harness while preserving the free tier.

## Next
1. Owner: approve `docs/strategy/03-MVP-PLAN.md` (scope, Chrome Web Store $5, Groq as second free provider).
2. Sprint A: AI eval harness → cheaper built-in model (≈6× free capacity) + shared job-analysis cache + "AI actions left" UI.
3. Owner: branch protection on `main` (required checks test/web/e2e, no force push) and DCO (copy `docs/community/proposed/dco.yml` to `.github/workflows/`) — repo settings and CI files can't be changed from Claude's session.
4. Owner: Google OAuth client in Google Cloud → Clerk dashboard (production) to re-enable Google sign-in.
5. Post the survey (`docs/product/research-kit.md`), 8–12 interviews → `research-synthesis.md`.

## Blockers / awaiting owner
- Owner decision (2026-11-21): free tiers only. Workers AI free tier is 10,000 neurons/day for the whole account (~15–30 AI actions); per-user limit 5/day; users can bring their own key.
- tahmid.space expires 2027-01-08; owner will renew.

## Decisions
- See `docs/adr/`. Implementation rulings for M1 are in the PR description.

## Latest test status
- Go: `CI=true go test ./...` → all 12 packages pass; `gofmt`, `go vet` clean.
- Web: `npm test` → 12 tests pass; `npm run typecheck` clean; `npm run e2e` → full journey passes in Chromium (no overflow at 1280/390, no console or CSP errors).
- GitHub CI has never run (no repo yet).
