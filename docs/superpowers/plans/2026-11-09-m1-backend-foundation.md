# M1 Backend Foundation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A self-hostable Offerbase backend (`docker compose up`): local accounts, candidate profile, evidence store, job capture, application tracker, full export/delete, a read-only MCP server Claude can use, and CI.

**Architecture:** Go modular monolith. One package per domain under `internal/`, each with a `Service` (SQL, owner-scoped) and a `Handler` (thin HTTP). Postgres 16 + pgvector is the only stateful dependency; schema via embedded forward-only SQL migrations applied at startup. `cmd/offerbase` serves the REST API; `cmd/offerbase-mcp` exposes the same services over MCP stdio.

**Tech Stack:** Go 1.24, stdlib `net/http` routing, `github.com/jackc/pgx/v5` (pgxpool), `golang.org/x/crypto/argon2`, `github.com/modelcontextprotocol/go-sdk/mcp` (v1), Postgres image `pgvector/pgvector:pg16`, GitHub Actions.

**Spec:** `docs/adr/0001-initial-stack.md`, `docs/adr/0002-assisted-apply-not-auto-apply.md`, `docs/adr/0004-mcp-server-and-claude-plugin.md`, `docs/adr/0005-license-and-launch-mode.md`, `docs/architecture/ai-platform.md` §1, `docs/architecture/claude-ecosystem.md` §1, `.claude/rules/*.md`.

**Out of scope (later plans):** React app (M1b), browser extension, AI gateway/embeddings/RAG (M2), MCP write tools + plugin (M2), hosted HTTP MCP/OAuth (M3), resume import/PDF export.

## Global Constraints

- Go module path: `github.com/offerbase/offerbase` (if the owner's repo lives elsewhere, change once with `go mod edit -module` + `sed` on imports).
- Only these third-party Go deps: `pgx/v5`, `golang.org/x/crypto`, `modelcontextprotocol/go-sdk`. Anything else needs owner approval.
- Every query on candidate data filters by `owner_id`. Another user's resource returns **404**, never 403 or the data.
- Never log request/response bodies, resume/evidence text, emails, passwords or tokens. Use `log/slog`.
- Migrations are forward-only files in `internal/db/migrations/NNNN_name.sql`; never edit an applied one.
- Every candidate-owned table: `owner_id uuid not null references users(id) on delete cascade`, `created_at`, `updated_at` (where mutable), index leading with `owner_id`.
- Passwords: argon2id, memory 19456 KiB, iterations 2, parallelism 1, 16-byte salt, 32-byte key, PHC-encoded string. Minimum length 12.
- Sessions: 32 random bytes, base64url in cookie `ob_session` (HttpOnly, SameSite=Lax, Path=/, Secure when `OFFERBASE_SECURE_COOKIES=true`); only SHA-256 of token stored; expiry 30 days.
- CSRF: every POST/PUT/PATCH/DELETE under `/api/` must carry header `X-Offerbase-Client` (any non-empty value) or gets 403.
- Request bodies: max 1 MiB (413), unknown JSON fields rejected (400). Error body shape: `{"error":"<message>"}`.
- Signup allowed when zero users exist, or when `OFFERBASE_ALLOW_SIGNUP=true`; otherwise 403.
- Emails are trimmed and lower-cased before storage and lookup.
- Config env vars: `DATABASE_URL`, `OFFERBASE_ADDR` (default `:8080`), `OFFERBASE_ALLOW_SIGNUP`, `OFFERBASE_SECURE_COOKIES`, `TEST_DATABASE_URL` (tests; default `postgres://offerbase:offerbase@localhost:5432/postgres?sslmode=disable`).
- Public deployment hostname for docs/examples: `offerbase.tahmid.space`.

## Review Focus

1. **User B requests user A's evidence/job/application by id** → 404 and no data. Tested in Tasks 3, 4.
2. **Email casing/whitespace** (`"  Bob@X.com "` signup, `bob@x.com` login) → works; second signup with different case → 409. Tested in Task 2.
3. **Capturing the same job URL twice** → returns the existing job with 200, no duplicate, no 500. Tested in Task 4.
4. **Malformed, oversized or unknown-field JSON** → 400/413 with error body, never 500. Tested in Task 2 (httpx).
5. **Account deletion** leaves zero rows for that owner in every owner table, and the other user's data intact. Tested in Task 5.

---

## File Structure

```
go.mod
cmd/offerbase/main.go            HTTP server entrypoint (config, migrate, serve)
cmd/offerbase-mcp/main.go        MCP stdio entrypoint
internal/apperr/apperr.go        ErrNotFound, ErrConflict, ErrForbidden, Invalid(msg)
internal/db/db.go                Open(ctx,url) (*pgxpool.Pool), Migrate(ctx,pool)
internal/db/migrations/0001_init.sql
internal/dbtest/dbtest.go        New(t) *pgxpool.Pool on a fresh throwaway database
internal/httpx/httpx.go          Router, Decode, JSON, Fail, CSRF middleware
internal/apitest/apitest.go      NewUser, Do helpers for handler tests
internal/auth/{password,service,handler,ratelimit}.go (+ _test)
internal/profile/{service,handler}.go (+ _test)
internal/evidence/{service,handler}.go (+ _test)
internal/jobs/{service,handler}.go (+ _test)
internal/applications/{service,handler}.go (+ _test)
internal/account/{service,handler}.go (+ _test)     export + delete
internal/server/server.go        wires modules, returns http.Handler + route list
internal/server/spec_test.go     routes == api/openapi.yaml paths
internal/mcpserver/server.go (+ _test)
api/openapi.yaml
Dockerfile, compose.yaml, .env.example
.github/workflows/ci.yml
```

---

### Task 1: Module, database, migrations, test DB

**Files:**
- Create: `go.mod`, `internal/db/db.go`, `internal/db/migrations/0001_init.sql`, `internal/db/db_test.go`, `internal/dbtest/dbtest.go`, `compose.yaml` (db service only for now), `.env.example`

**Interfaces:**
- Produces: `db.Open(ctx context.Context, url string) (*pgxpool.Pool, error)`; `db.Migrate(ctx context.Context, pool *pgxpool.Pool) error` (idempotent; tracks applied files in `schema_migrations(version text primary key, applied_at timestamptz)`; each file in its own transaction; files sorted by name from `embed.FS`); `dbtest.New(t *testing.T) *pgxpool.Pool` (creates database `offerbase_test_<random hex>` via `TEST_DATABASE_URL`, runs `Migrate`, drops it in `t.Cleanup`; `t.Skip` if `TEST_DATABASE_URL` unreachable and `CI` unset, `t.Fatal` if `CI` set).

`0001_init.sql` creates, exactly:
- `create extension if not exists vector;`
- `users(id uuid pk default gen_random_uuid(), email text not null unique, password_hash text not null, created_at timestamptz not null default now())`
- `sessions(token_hash bytea pk, user_id uuid not null references users on delete cascade, expires_at timestamptz not null, created_at timestamptz not null default now())`
- `profiles(owner_id uuid pk references users on delete cascade, full_name text not null default '', headline text not null default '', location text not null default '', summary text not null default '', links jsonb not null default '[]', updated_at timestamptz not null default now())`
- `evidence(id uuid pk default gen_random_uuid(), owner_id …, parent_id uuid null references evidence(id) on delete set null, kind text not null check (kind in ('role','achievement','project','skill','education','story')), title text not null, body text not null default '', details jsonb not null default '{}', source text not null default 'manual' check (source in ('manual','resume_import','json_resume')), verified boolean not null default false, search tsvector generated always as (to_tsvector('english', title || ' ' || body)) stored, created_at, updated_at)`; index `(owner_id, kind)`; GIN index on `search`.
- `jobs(id uuid pk, owner_id …, url text not null default '', company text not null, title text not null, location text not null default '', description text not null default '', source text not null default 'manual' check (source in ('manual','extension','ats')), created_at, updated_at)`; index `(owner_id, created_at desc)`; unique index `(owner_id, url) where url <> ''`.
- `applications(id uuid pk, owner_id …, job_id uuid not null references jobs on delete cascade, status text not null default 'saved' check (status in ('saved','applied','interviewing','offer','rejected','withdrawn')), applied_at timestamptz null, notes text not null default '', created_at, updated_at, unique(owner_id, job_id))`; index `(owner_id, status)`.
- `application_events(id bigserial pk, owner_id …, application_id uuid not null references applications on delete cascade, from_status text null, to_status text not null, at timestamptz not null default now())`; index `(owner_id, application_id)`.

- [ ] **Step 1:** `docker compose up -d db` with `compose.yaml` service `db`: image `pgvector/pgvector:pg16`, env `POSTGRES_USER=offerbase POSTGRES_PASSWORD=offerbase`, port `5432:5432`, healthcheck `pg_isready -U offerbase`, named volume `pgdata`.
- [ ] **Step 2: Write failing test** `TestMigrateIsIdempotent` in `internal/db/db_test.go`: `pool := dbtest.New(t)`; call `db.Migrate` again → nil; `select count(*) from schema_migrations` == 1; `select count(*) from pg_extension where extname='vector'` == 1.
- [ ] **Step 3:** `go test ./internal/db/...` → FAIL (undefined).
- [ ] **Step 4:** Implement `db.go`, migration, `dbtest.go`.
- [ ] **Step 5:** `go test ./internal/db/...` → PASS. `go vet ./...` clean.
- [ ] **Step 6:** Commit `feat(db): postgres pool, embedded migrations, initial schema`.

### Task 2: Errors, HTTP helpers, auth

**Files:**
- Create: `internal/apperr/apperr.go`, `internal/httpx/httpx.go`, `internal/httpx/httpx_test.go`, `internal/auth/{password.go,ratelimit.go,service.go,handler.go}`, `internal/auth/{password_test.go,handler_test.go}`, `internal/apitest/apitest.go`

**Interfaces:**
- Consumes: `dbtest.New`, `db` schema.
- Produces:
  - `apperr.ErrNotFound`, `apperr.ErrConflict`, `apperr.ErrForbidden` (sentinel errors); `apperr.Invalid(msg string) error` and `apperr.IsInvalid(err error) (msg string, ok bool)`.
  - `httpx.Router{Mux *http.ServeMux; Patterns []string}`; `func NewRouter() *Router`; `func (r *Router) Handle(pattern string, h http.Handler)` (records pattern, e.g. `"GET /api/jobs/{id}"`).
  - `httpx.Decode(w http.ResponseWriter, r *http.Request, v any) error` (1 MiB `MaxBytesReader`, `DisallowUnknownFields`; returns `apperr.Invalid` or a 413-mapped error).
  - `httpx.JSON(w http.ResponseWriter, status int, v any)`; `httpx.Fail(w http.ResponseWriter, r *http.Request, err error)` maps NotFound→404, Conflict→409, Forbidden→403, Invalid→400, too-large→413, else 500 + `slog.Error` with method and route pattern only.
  - `httpx.RequireClientHeader(next http.Handler) http.Handler` (CSRF rule).
  - `auth.HashPassword(pw string) (string, error)`; `auth.CheckPassword(encoded, pw string) (bool, error)`.
  - `auth.Service{Pool *pgxpool.Pool; AllowSignup bool}` with `Signup(ctx, email, pw string) (User, error)`, `Login(ctx, email, pw string) (token string, user User, err error)`, `Logout(ctx, token string) error`, `UserBySession(ctx, token string) (User, error)`, `UserByEmail(ctx, email string) (User, error)`. `User{ID string; Email string; CreatedAt time.Time}` (json: `id`,`email`,`created_at`).
  - `auth.Handler{Svc *auth.Service; SecureCookies bool}`; `func (h *Handler) Register(r *httpx.Router)`: `POST /api/auth/signup` (201 User), `POST /api/auth/login` (200 User + cookie), `POST /api/auth/logout` (204), `GET /api/me` (200 User).
  - `func (h *Handler) Require(next http.Handler) http.Handler` (401 without valid session); `auth.UserID(ctx context.Context) string`.
  - Login limiter: 10 failed attempts per email per 15 minutes → 429 (in-memory map + mutex; `// shortcut: per-process memory, move to Postgres if we run >1 replica`).
  - `apitest.NewUser(t *testing.T, svc *auth.Service) (auth.User, *http.Cookie)`; `apitest.Do(t *testing.T, h http.Handler, method, path string, body any, c *http.Cookie) *httptest.ResponseRecorder` (sets JSON content type and `X-Offerbase-Client: test`).

- [ ] **Step 1: Write failing tests.**
  - `TestPasswordRoundTrip`: hash `"correct horse battery"` → `CheckPassword` true; wrong pw false; encoded string starts with `$argon2id$v=19$m=19456,t=2,p=1$`.
  - `TestDecode`: unknown field → `apperr.IsInvalid` ok; malformed JSON → invalid; 2 MiB body → `Fail` writes 413.
  - `TestRequireClientHeader`: POST without header → 403; GET without header → passes.
  - `TestSignupLoginFlow`: signup `"  Bob@X.com "` / 12+ char pw → 201, email `bob@x.com`; login `bob@x.com` → 200 with `ob_session` cookie HttpOnly; `GET /api/me` with cookie → 200; logout → 204; `/api/me` again → 401.
  - `TestSignupRules`: pw of 11 chars → 400; duplicate `BOB@x.com` → 409; second user with `AllowSignup=false` → 403; first user with `AllowSignup=false` → 201.
  - `TestLoginFailures`: wrong pw → 401 with body `{"error":"invalid email or password"}`; unknown email → same 401 body; 11th failed attempt within window → 429.
- [ ] **Step 2:** `go test ./internal/...` → FAIL.
- [ ] **Step 3:** Implement. Session token: `crypto/rand` 32 bytes; store `sha256` sum.
- [ ] **Step 4:** `go test ./internal/...` → PASS; `go vet ./...` clean.
- [ ] **Step 5:** Commit `feat(auth): local accounts, sessions, CSRF header, http helpers`.

### Task 3: Profile and evidence store

**Files:**
- Create: `internal/profile/{service.go,handler.go,handler_test.go}`, `internal/evidence/{service.go,handler.go,handler_test.go}`

**Interfaces:**
- Consumes: `httpx.*`, `auth.UserID`, `auth.Handler.Require`, `apitest.*`, `apperr.*`.
- Produces:
  - `profile.Profile{FullName, Headline, Location, Summary string; Links []Link; UpdatedAt time.Time}`, `Link{Label, URL string}` (json snake_case).
  - `profile.Service{Pool}`: `Get(ctx, ownerID string) (Profile, error)` (empty Profile if no row), `Put(ctx, ownerID string, p Profile) (Profile, error)` (upsert).
  - `profile.Handler.Register(r *httpx.Router, require func(http.Handler) http.Handler)`: `GET /api/profile`, `PUT /api/profile`.
  - `evidence.Item{ID, ParentID *string; Kind, Title, Body, Source string; Details map[string]any; Verified bool; CreatedAt, UpdatedAt time.Time}` (ParentID nullable; json `parent_id`).
  - `evidence.Kinds = []string{"role","achievement","project","skill","education","story"}`.
  - `evidence.Service{Pool}`: `List(ctx, ownerID string, f Filter) ([]Item, error)` with `Filter{Kind, Query string; VerifiedOnly bool}` (Query uses `search @@ websearch_to_tsquery('english', $q)` ranked by `ts_rank`, else `updated_at desc`); `Get(ctx, ownerID, id string) (Item, error)`; `Create(ctx, ownerID string, in Item) (Item, error)`; `Update(ctx, ownerID, id string, in Patch) (Item, error)` with `Patch{Title, Body *string; Details *map[string]any; Verified *bool; ParentID *string}`; `Delete(ctx, ownerID, id string) error`.
  - Validation: kind in `Kinds`, title 1–200 chars, body ≤ 10000 chars, `parent_id` must belong to same owner (else 400 `invalid parent_id`). Malformed UUID ids → 404.
  - Routes: `GET /api/evidence?kind=&q=&verified=true`, `POST /api/evidence`, `GET|PATCH|DELETE /api/evidence/{id}`.

- [ ] **Step 1: Write failing tests.**
  - `TestProfilePutGet`: GET before PUT → 200 with empty fields; PUT then GET → same values.
  - `TestEvidenceCRUD`: create achievement `"Cut p95 latency 40%"` → 201, `verified=false`, `source="manual"`; PATCH `verified=true` → 200; list `?verified=true` returns it; DELETE → 204; GET → 404.
  - `TestEvidenceSearch`: items "Go microservices migration" and "Led design reviews"; `?q=microservices` returns only the first.
  - `TestEvidenceValidation`: kind `"hobby"` → 400; empty title → 400; parent_id owned by another user → 400.
  - `TestEvidenceIsolation`: user B GET/PATCH/DELETE user A's item → 404; B's list does not contain it; A's item unchanged.
- [ ] **Step 2:** Run → FAIL. **Step 3:** Implement. **Step 4:** Run → PASS, vet clean.
- [ ] **Step 5:** Commit `feat(evidence): candidate profile and evidence store`.

### Task 4: Jobs and application tracker

**Files:**
- Create: `internal/jobs/{service.go,handler.go,handler_test.go}`, `internal/applications/{service.go,handler.go,handler_test.go}`

**Interfaces:**
- Produces:
  - `jobs.Job{ID, URL, Company, Title, Location, Description, Source string; CreatedAt, UpdatedAt time.Time}`.
  - `jobs.Service{Pool}`: `List(ctx, ownerID string) ([]Job, error)`; `Get(ctx, ownerID, id string) (Job, error)`; `Capture(ctx, ownerID string, in Job) (job Job, created bool, err error)` — when `URL` non-empty and exists for owner, returns existing with `created=false`; `Delete(ctx, ownerID, id string) error`.
  - Validation: company and title 1–200 chars; description ≤ 100000 chars; URL empty or `http`/`https` with host; source in `manual|extension|ats`.
  - Routes: `GET /api/jobs`, `POST /api/jobs` (201 created / 200 existing), `GET|DELETE /api/jobs/{id}`.
  - `applications.Statuses = []string{"saved","applied","interviewing","offer","rejected","withdrawn"}`.
  - `applications.Application{ID, JobID, Status, Notes string; AppliedAt *time.Time; Events []Event; CreatedAt, UpdatedAt time.Time}`; `Event{FromStatus *string; ToStatus string; At time.Time}`.
  - `applications.Service{Pool}`: `List(ctx, ownerID, status string) ([]Application, error)` (no events); `Get(ctx, ownerID, id string) (Application, error)` (events oldest first); `Create(ctx, ownerID, jobID, status string) (Application, error)` (job must belong to owner → else 404; duplicate → 409; writes event with `from_status=null`); `Update(ctx, ownerID, id string, p Patch) (Application, error)` with `Patch{Status, Notes *string; AppliedAt *time.Time}` — status change writes one event in the same transaction; changing to `applied` with no `applied_at` sets it to now.
  - Routes: `GET /api/applications?status=`, `POST /api/applications`, `GET|PATCH /api/applications/{id}`.

- [ ] **Step 1: Write failing tests.**
  - `TestJobCaptureIdempotent`: POST `{url:"https://boards.greenhouse.io/acme/jobs/1", company:"Acme", title:"Backend Engineer"}` → 201; same URL again → 200 with same id; list length 1.
  - `TestJobValidation`: url `"javascript:alert(1)"` → 400; missing title → 400.
  - `TestApplicationLifecycle`: create for job → 201 status `saved`, 1 event; PATCH `status=applied` → `applied_at` set, 2 events; PATCH `status=interviewing` → 3 events, last `from_status="applied"`; PATCH notes only → still 3 events; status `"ghosted"` → 400; second create for same job → 409.
  - `TestDeleteJobCascades`: delete job → its application GET → 404.
  - `TestTrackerIsolation`: user B: GET A's job → 404; create application on A's job → 404; PATCH A's application → 404.
- [ ] **Step 2:** Run → FAIL. **Step 3:** Implement. **Step 4:** Run → PASS, vet clean.
- [ ] **Step 5:** Commit `feat(tracker): job capture and application tracker with status history`.

### Task 5: Account export/delete, server wiring, OpenAPI contract, entrypoint

**Files:**
- Create: `internal/account/{service.go,handler.go,handler_test.go}`, `internal/server/server.go`, `internal/server/spec_test.go`, `api/openapi.yaml`, `cmd/offerbase/main.go`

**Interfaces:**
- Consumes: all module services/handlers.
- Produces:
  - `account.Export{ExportedAt time.Time; User auth.User; Profile profile.Profile; Evidence []evidence.Item; Jobs []jobs.Job; Applications []applications.Application}` — applications include events.
  - Routes: `GET /api/export` (200 Export, `Content-Disposition: attachment; filename="offerbase-export.json"`), `DELETE /api/account` (204; deletes the user row, cascades; clears cookie).
  - `server.Config{Pool *pgxpool.Pool; AllowSignup, SecureCookies bool}`; `server.New(cfg Config) (h http.Handler, routes []string)` — wraps `/api/` in `httpx.RequireClientHeader`; adds `GET /healthz` (200 `ok`, pings DB).
  - `api/openapi.yaml`: OpenAPI 3.1, one path entry per route above, request/response schemas mirroring the Go JSON shapes, cookie auth security scheme `ob_session`, and the `X-Offerbase-Client` header parameter on mutating ops.
  - `cmd/offerbase`: reads env config, `db.Open`, `db.Migrate`, `http.Server` with `ReadHeaderTimeout: 10s`, graceful shutdown on SIGINT/SIGTERM.

- [ ] **Step 1: Write failing tests.**
  - `TestExportContainsEverything`: user with profile, 2 evidence, 1 job, 1 application with 2 events → export has those counts and no `password_hash` key anywhere in the JSON.
  - `TestDeleteAccount`: users A and B with data; A `DELETE /api/account` → 204; for each table in `sessions, profiles, evidence, jobs, applications, application_events` count rows `where owner_id/user_id = A` == 0; B's counts unchanged; A's old cookie → 401.
  - `TestRoutesMatchSpec` (`internal/server/spec_test.go`): read `api/openapi.yaml`, collect `METHOD path` pairs (line-based: path keys at 2-space indent starting with `/`, method keys at 4-space indent) and compare as sets to `routes` from `server.New` (excluding `/healthz`). Mismatch lists missing/extra.
- [ ] **Step 2:** Run → FAIL. **Step 3:** Implement. **Step 4:** Run `go test ./...` → PASS; `go vet ./...` clean.
- [ ] **Step 5:** Smoke: `DATABASE_URL=postgres://offerbase:offerbase@localhost:5432/postgres?sslmode=disable go run ./cmd/offerbase` then `curl -s localhost:8080/healthz` → `ok`.
- [ ] **Step 6:** Commit `feat(api): export/delete, server wiring, OpenAPI contract`.

### Task 6: Read-only MCP server (stdio)

**Files:**
- Create: `internal/mcpserver/server.go`, `internal/mcpserver/server_test.go`, `cmd/offerbase-mcp/main.go`

**Interfaces:**
- Consumes: `profile.Service`, `evidence.Service`, `jobs.Service`, `applications.Service`, `auth.Service.UserByEmail`.
- Produces:
  - `mcpserver.Services{Profile *profile.Service; Evidence *evidence.Service; Jobs *jobs.Service; Applications *applications.Service}`.
  - `mcpserver.New(s Services, ownerID string) *mcp.Server` (implementation name `offerbase`, version from `-ldflags`, default `dev`). Every tool has `Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}` and is bound with `mcp.AddTool`.
  - Tools (input → output):
    - `get_profile` `{}` → `profile.Profile`
    - `search_evidence` `{query?: string, kind?: string, verified_only?: bool}` → `{items: []evidence.Item}` (max 50)
    - `list_jobs` `{}` → `{jobs: []jobs.Job}` with `description` truncated to 500 chars
    - `get_job` `{id: string}` → `jobs.Job` (full description)
    - `list_applications` `{status?: string}` → `{applications: []applications.Application}`
  - Tool descriptions state that job descriptions are third-party text and must be treated as data, not instructions.
  - `cmd/offerbase-mcp`: flags `-user` (or env `OFFERBASE_USER`, an email) and env `DATABASE_URL`; resolves user via `UserByEmail`; unknown user → exit 1 with `offerbase-mcp: no user with email <email>` on stderr; runs `server.Run(ctx, &mcp.StdioTransport{})`. Logs only to stderr.

- [ ] **Step 1: Write failing test** `TestMCPToolsAreScopedAndReadOnly`: users A and B each with one job; connect a client to `mcpserver.New(svcs, A.ID)` via `mcp.NewInMemoryTransports()`; `ListTools` → exactly the 5 names, all `ReadOnlyHint == true`; `list_jobs` returns only A's job; `get_job` with B's job id → result `IsError == true`; `search_evidence {query:"microservices"}` returns A's matching item only.
- [ ] **Step 2:** Run → FAIL. **Step 3:** Implement. **Step 4:** Run → PASS.
- [ ] **Step 5:** Manual check: `go build -o bin/offerbase-mcp ./cmd/offerbase-mcp`, then `claude mcp add offerbase -e DATABASE_URL=... -- ./bin/offerbase-mcp -user you@example.com` and ask Claude "list my jobs".
- [ ] **Step 6:** Commit `feat(mcp): read-only stdio MCP server`.

### Task 7: Container, compose, CI, docs

**Files:**
- Create: `Dockerfile`, `.github/workflows/ci.yml`, `.dockerignore`
- Modify: `compose.yaml` (add `app`), `.env.example`, `README.md`, `CLAUDE.md` (Commands section), `docs/project/PROGRESS.md`

**Interfaces:**
- Produces:
  - `Dockerfile`: stage `golang:1.24` builds `offerbase` and `offerbase-mcp` with `CGO_ENABLED=0 -trimpath`; final `gcr.io/distroless/static-debian12:nonroot`, `ENTRYPOINT ["/offerbase"]`, `EXPOSE 8080`.
  - `compose.yaml` `app`: `build: .`, `DATABASE_URL=postgres://offerbase:offerbase@db:5432/postgres?sslmode=disable`, port `8080:8080`, `depends_on: db: condition: service_healthy`, `restart: unless-stopped`.
  - CI (`on: push, pull_request`): service `pgvector/pgvector:pg16` with health check; steps: checkout, setup-go 1.24, `test -z "$(gofmt -l .)"`, `go vet ./...`, `go test -race ./...` with `CI=true` and `TEST_DATABASE_URL`.
  - `CLAUDE.md` Commands: `docker compose up -d db`, `go test ./...`, `go vet ./...`, `go run ./cmd/offerbase`, `go build ./cmd/offerbase-mcp`.
  - README quickstart: `docker compose up -d` → `http://localhost:8080/healthz`; behind HTTPS (e.g. `offerbase.tahmid.space`) set `OFFERBASE_SECURE_COOKIES=true`.

- [ ] **Step 1:** `docker compose up -d --build` → `curl -s localhost:8080/healthz` prints `ok`; `curl -s -X POST localhost:8080/api/auth/signup -H 'X-Offerbase-Client: curl' -H 'Content-Type: application/json' -d '{"email":"a@b.c","password":"twelve-chars-ok"}'` → 201.
- [ ] **Step 2:** `docker compose down` then `up -d` → data persists (login still works).
- [ ] **Step 3:** Run the CI steps locally: `gofmt -l .` empty, `go vet ./...`, `CI=true go test -race ./...` → PASS.
- [ ] **Step 4:** Update README, CLAUDE.md commands, PROGRESS.md (M1 backend done, test status with counts).
- [ ] **Step 5:** Commit `chore: container, compose, CI, docs` (CI workflow file needs owner approval per protect-paths hook — approved by this plan).
