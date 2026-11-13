# Progress

**Current milestone:** Plan v2 (`docs/strategy/01-PRODUCT-PLAN-V2.md`) awaiting owner approval; then Phase 0 design.
**Last updated:** 2026-11-13

## Done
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

## In progress
- (none — M1 final review done; 3 Important findings fixed, 12 minors deferred and listed in the PR)

## Next
1. Owner: create GitHub repo (`offerbase/offerbase`) → push `main` + `m1-backend`, open PR, enable branch protection + DCO app.
3. User interviews (`docs/product/user-research-plan.md`) → PRD v1.
4. M2: AI gateway, embeddings/RAG, grounding validator, MCP write tools + Claude plugin, browser extension.

## Blockers / awaiting owner
- GitHub repo not created yet (needed to push and run CI on GitHub).

## Decisions
- See `docs/adr/`. Implementation rulings for M1 are in the PR description.

## Latest test status
- Web: `npm test` → 19 tests pass; `npm run typecheck` clean; `npm run e2e` → core journey passes (real Go server + Chromium, 1280 and 390 px, no console/CSP errors).
- Go: `CI=true go test -race ./...` → 29 tests pass, 0 fail (local Postgres 16 + pgvector). `gofmt` and `go vet` clean.
- Docker image build + `docker compose up` + restart persistence verified locally. GitHub CI not yet run (no repo).
