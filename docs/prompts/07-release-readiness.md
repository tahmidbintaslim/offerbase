# Prompt 07 — Release readiness
Target: <version>
Check and report pass/fail with evidence for each:
- Full test suite + E2E core journey.
- security-auditor review of changes since last release; `govulncheck`, `npm audit`.
- Data export, deletion, backup/restore work for every table.
- AI disclosures visible; telemetry off by default.
- Migrations apply on a fresh DB and on a copy of the previous release's schema.
- Docs, CHANGELOG, upgrade notes.
Do not tag, publish or deploy. List blockers and wait.
