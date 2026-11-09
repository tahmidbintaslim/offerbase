# ADR-0004: MCP server and Claude plugin as first-class interfaces
- **Status:** Accepted (owner, 2026-11-09)
- **Date:** 2026-11-09

## Decision
Ship an MCP server (stdio first, then Streamable HTTP + OAuth) that uses the same service layer and authorization
as the REST API, plus a Claude plugin bundling skills, commands and MCP config. AI-assisted tools return cited drafts;
there is no submit tool.

## Consequences
Users can use their own Claude subscription instead of an API key; lower hosting cost; differentiator.
Adds an interface to secure and test (tool-level authz tests, prompt-injection tests). Not Claude-only: any MCP client works.
