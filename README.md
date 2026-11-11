# Offerbase
Open-source, candidate-owned career workspace: your profile, career evidence, saved jobs and
application tracker in one place you control — usable from Claude (or any MCP client).
**Pre-alpha:** web app, API and read-only MCP server work; no AI features yet.

## Quickstart (self-host)
```bash
git clone https://github.com/offerbase/offerbase && cd offerbase
OFFERBASE_ALLOW_SIGNUP=true docker compose up -d
curl -s localhost:8080/healthz   # → ok
```
Open http://localhost:8080 and create your account (the first account is always allowed;
restart without `OFFERBASE_ALLOW_SIGNUP=true` afterwards so nobody else can sign up).
API contract: [`api/openapi.yaml`](api/openapi.yaml). Behind HTTPS (e.g. `offerbase.tahmid.space`) set `OFFERBASE_SECURE_COOKIES=true`.
Ports are bound to `127.0.0.1`; put a TLS reverse proxy in front to expose it.

## Use it from Claude (MCP)
```bash
go build -o bin/offerbase-mcp ./cmd/offerbase-mcp
claude mcp add offerbase -e DATABASE_URL='postgres://offerbase:offerbase@localhost:5432/postgres?sslmode=disable' \
  -- "$PWD/bin/offerbase-mcp" -user you@example.com
```
Then ask Claude: *"What jobs am I tracking?"* Tools are read-only: `get_profile`, `search_evidence`,
`list_jobs`, `get_job`, `list_applications`.

## Develop
Requires Go 1.26, Node 22 and Docker.
```bash
docker compose up -d db
go test ./...
go run ./cmd/offerbase      # API on :8080, needs DATABASE_URL (see .env.example)
cd web && npm ci && npm run dev   # UI with hot reload on :5173, proxies /api to :8080
npm test                    # UI unit tests
npm run e2e                 # full journey in a real browser against the Go server
```

## Project
- Status: [`docs/project/PROGRESS.md`](docs/project/PROGRESS.md) · Plan: [`docs/strategy/00-MASTER-PLAN.md`](docs/strategy/00-MASTER-PLAN.md)
- Engineering rules (humans too): [`CLAUDE.md`](CLAUDE.md)
- License: [Apache-2.0](LICENSE) · Trademark: [`TRADEMARK.md`](TRADEMARK.md)
