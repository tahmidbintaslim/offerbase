# ADR-0001: Initial stack and architecture style
- **Status:** Accepted (owner, 2026-11-09)
- **Date:** 2026-11-09
- **Deciders:** owner

## Context
One maintainer plus Claude must build quickly; contributors must understand it; users must self-host it in one command.
New requirements since first draft: RAG over candidate evidence, background jobs, an MCP server, a browser extension, document export.

## Options considered
1. Go + React/TS/Vite + PostgreSQL (+pgvector), modular monolith, Docker Compose. (proposed)
2. TypeScript end-to-end (Node backend). One language; weaker ops/concurrency profile; MCP SDK equally available.
3. Microservices. Rejected for MVP: operational cost with no scaling need.

## Decision
| Concern | Choice |
|---|---|
| Backend | Go, modular monolith (`internal/<module>`), stdlib `net/http` routing |
| API | OpenAPI 3.1 spec first; generated Go server stubs and TS client |
| DB | PostgreSQL 16+ with **pgvector**; forward-only SQL migrations |
| Queue | Postgres-backed job queue (e.g. River) — no Redis |
| AI | In-house gateway module; Anthropic default, OpenAI-compatible, Ollama local |
| MCP | `cmd/opencareer-mcp` using official `modelcontextprotocol/go-sdk` (v1 stable) |
| Frontend | React + TypeScript + Vite; Tailwind + Radix-based components owned in repo |
| Extension | Chromium MV3, TypeScript, shares generated API client |
| Documents | JSON Resume import/export; PDF via Typst templates (single binary, OSS) |
| Files | Local disk volume for self-host; S3-compatible interface for hosted |
| Auth | Local accounts (argon2id) for self-host; OIDC for hosted (later) |
| Deploy | `docker compose up` (app, postgres); single container image |
| Tests | Go test + testcontainers; Vitest; Playwright E2E; prompt evals |

## Consequences
- Two languages; generated types keep them in sync.
- Postgres is the only stateful dependency (data, vectors, queue).
- Remaining choices (router lib, data-fetching lib, OpenAPI generator) are made in the first implementation milestone.
