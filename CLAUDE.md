# Offerbase — Engineering Constitution

Offerbase is an open-source, community-first **Career Management OS**: one candidate-owned
place for profile, resumes, job capture, applications, contacts, interviews, offers and insights.

The repository owner is product owner, architect of record and release authority.
Claude proposes, investigates, implements approved work and reports. The owner decides.

## Status
M1 planned; pre-launch plan in `docs/strategy/00-MASTER-PLAN.md`. Read `docs/project/PROGRESS.md` and `git log -20` at the start of every
session. Do not trust old conversation summaries over those two sources.

## Stack (ADR-0001, accepted)
Go modular monolith · PostgreSQL + pgvector · OpenAPI-first REST · React + TypeScript + Vite ·
Docker Compose · Chromium MV3 extension · provider-independent AI gateway · MCP server (Go SDK).
Current plan: `docs/superpowers/plans/`.

## Non-negotiable rules
1. **Understand before changing.** Inspect code, deps and tests before editing. Plan first for anything non-trivial.
2. **Approval required** before: commits, pushes, deploys, destructive migrations, dependency additions,
   architecture changes, security-sensitive changes, anything published externally.
3. **Candidate data is protected.** Authorize every read/write by owner. No secrets in code or logs.
   Telemetry off by default. Disclose every send to an external AI provider.
4. **AI never invents candidate facts.** Tailoring may only rephrase or select verified evidence
   from the candidate's own records. Every generated claim must trace to a source record.
5. **Clean room.** Never copy proprietary code, assets, copy, branding or non-public details from
   Teal, Huntr, Careerflow, LinkedIn, Indeed, Simplify or others. See `.claude/rules/clean-room.md`.
6. **Verify before claiming done.** Run the relevant tests/lint/typecheck and report real output.
   If something was not run, say so.
7. **Build for humans.** Plain Go and TypeScript, standard tooling, documented decisions. No behavior
   that only works with this Claude configuration.
8. **Don't overbuild.** Finish the MVP journey before adding features. No speculative abstractions.
9. **No unattended applying or ToS-violating automation.** AI prepares; the user submits (ADR-0002).
10. **Keep decisions traceable.** Significant decisions → `docs/adr/`. Progress → `docs/project/PROGRESS.md`.

## Where things live
- Rules (auto-scoped by path): `.claude/rules/`
- Skills (task workflows): `.claude/skills/`
- Subagents (specialists): `.claude/agents/`
- Reusable prompts: `docs/prompts/`
- Product / architecture / security / clean-room / community docs: `docs/`

## Working pattern
One session = one meaningful outcome: spec → inspect → plan → owner approves → implement →
test → review diff → update PROGRESS.md → owner approves commit.

Use subagents sparingly and only in relevant pairs (e.g. architect + backend + database for API
design; designer + frontend for UI; qa + security for release). The main session owns integration;
never let parallel agents edit the same files.

## Commands
Not defined yet. Fill in once the toolchain exists (build, test, lint, typecheck, migrate, run).
