---
name: react-frontend
description: Use when implementing React/TypeScript screens, components, or client data flows.
---
# React frontend workflow
1. Regenerate API types from the OpenAPI spec if it changed.
2. Reuse existing components and tokens before creating new ones. Search first.
3. Build all four states: loading, empty, error, success. Keyboard + screen-reader usable.
4. Run lint, typecheck, unit tests. For user-facing flows, verify in the browser (Playwright MCP) at desktop and mobile widths.
