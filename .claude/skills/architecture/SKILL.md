---
name: architecture
description: Use when a change touches module boundaries, the stack, data ownership, external integrations, or needs an ADR.
---
# Architecture workflow
1. Read `.claude/rules/architecture.md`, existing ADRs in `docs/adr/`, and the code involved.
2. Write the decision as an ADR from `docs/adr/0000-template.md`: context, options (max 3), decision, consequences.
3. Prefer the option that is simplest to operate and easiest for a new contributor to understand.
4. Mark the ADR `Proposed`. Only the owner changes it to `Accepted`. No code depending on it before then.
