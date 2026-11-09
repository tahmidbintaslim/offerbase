# ADR-0001: Initial stack and architecture style
- **Status:** Proposed
- **Date:** 2026-11-09
- **Deciders:** owner

## Context
OpenCareer needs a stack that one maintainer plus Claude can build quickly and that open-source
contributors can understand and self-host.

## Options considered
1. Go + React/TS/Vite + PostgreSQL, modular monolith, Docker Compose. (proposed)
2. TypeScript end-to-end (Node backend). One language, weaker static guarantees and ops profile.
3. Microservices. Rejected for MVP: operational cost with no current scaling need.

## Decision (proposed)
Option 1. OpenAPI-first REST; generated TS client; Postgres as the only stateful dependency for MVP;
provider-independent AI gateway module; Chromium MV3 extension.

## Consequences
- Two languages in repo; API types generated to keep them in sync.
- Self-hosting = `docker compose up`.
- Open questions for the audit: auth approach, file storage, job queue (start with Postgres-backed), data-fetching library.
