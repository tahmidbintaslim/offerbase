# ADR-0005: Apache-2.0 license; self-host + MCP first
- **Status:** Accepted (owner, 2026-11-09)

## Decision
- License: **Apache-2.0**, protected by a trademark policy (forks must rename). Contributions under **DCO**.
- Launch mode: **self-hosted** (`docker compose up`) plus the **MCP server and Claude plugin**. No hosted service at launch.

## Consequences
- No privacy policy/DPA, billing, or Google restricted-scope verification needed for launch; email ingestion ships as IMAP / user-supplied OAuth client.
- Non-technical users wait for a later hosted offering.
- `NOTICE` and `TRADEMARK.md` are added once the product name is final.
