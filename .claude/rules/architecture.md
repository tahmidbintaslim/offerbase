# Architecture rules
- Modular monolith. One module per domain: `profile`, `resume`, `jobs`, `applications`,
  `contacts`, `interviews`, `tasks`, `ai`. Modules talk through exported service interfaces,
  never through each other's tables.
- The OpenAPI spec is the contract. Change the spec first, then server and client.
- Any change to module boundaries, stack, data ownership or external integrations needs an ADR
  in `docs/adr/` and owner approval before code.
- Prefer the standard library and boring, well-known dependencies. Every new dependency needs a
  one-line justification in the PR.
