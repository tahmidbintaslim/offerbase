---
paths:
  - "**/*.ts"
  - "**/*.tsx"
---
# React/TypeScript rules
- `strict` TypeScript. No `any` without a comment saying why.
- API types are generated from the OpenAPI spec, never hand-written.
- Server state via one data-fetching library (decide in ADR); no ad-hoc fetch in components.
- Accessible by default: semantic HTML, labels on inputs, keyboard reachable, visible focus.
- Every async view handles loading, empty, error and success states.
