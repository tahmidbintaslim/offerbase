# ADR-0003: Evidence store with Postgres/pgvector RAG and in-repo prompts
- **Status:** Accepted (owner, 2026-11-09)
- **Date:** 2026-11-09

## Decision
- Candidate data modelled as verified **evidence items**; generated content may only cite verified items.
- Hybrid retrieval (full-text + pgvector) in Postgres; one item = one chunk.
- Prompts versioned in repo with JSON output schemas; deterministic grounding validator; eval suite in CI.
- Pluggable providers incl. local models.

## Consequences
No vector DB to operate. Embedding model changes need re-embedding (store model id per vector).
Grounding validator may reject good phrasing; users can add the missing evidence and regenerate.
