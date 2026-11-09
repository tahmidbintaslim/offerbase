# Open source & legal

> Planning notes, not legal advice. Budget for a short review by a lawyer (license, trademark, privacy policy) before public launch.

## License
| Option | Pros | Cons |
|---|---|---|
| **Apache-2.0 (recommended)** | Permissive, explicit patent grant, contributor- and company-friendly, fits plugin/MCP ecosystem | Others can run a closed hosted fork |
| AGPL-3.0 | Hosted forks must share changes | Many companies forbid AGPL; fewer contributors and integrators |
| MIT | Simplest | No patent grant |
Protect the project with a **trademark policy** (forks must rename), not with the license.

## Contributions
- **DCO** (`Signed-off-by`) via the DCO GitHub app; no CLA for now.
- Files at launch: `LICENSE`, `NOTICE`, `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md` (Contributor Covenant 2.1), `SECURITY.md`
  (private disclosure via GitHub Security Advisories), `GOVERNANCE.md` (maintainer-led, how to become a maintainer), `TRADEMARK.md`.
- Dependency license check in CI (allow MIT/BSD/Apache/ISC/MPL; flag GPL/AGPL/unknown).

## Trademark
Search before choosing the name (USPTO, EUIPO, WIPO Global Brand DB, home country; classes 9 and 42).
File once the name is final and there is a launch date. Register the domain and GitHub org the same day.

## Clean room
See `.claude/rules/clean-room.md` and `docs/clean-room/RESEARCH_LOG.md`. No competitor code, assets, copy or non-public info.

## Third-party platforms (terms of service)
| Platform | Position |
|---|---|
| LinkedIn | User Agreement prohibits bots, scraping and automated activity. **No** automation. Support the user's own **data export** import and manual/extension capture of the page the user is viewing (no crawling). |
| Indeed and other boards | Same stance: user-initiated capture only; review each ToS before any adapter. |
| Greenhouse / Lever / Ashby | Public, unauthenticated job-board APIs for published postings; respect rate limits. |
| Gmail API | `gmail.readonly` is a **restricted scope**: a hosted app needs Google verification and an annual security assessment. MVP: self-host IMAP or user's own Google OAuth client; hosted Gmail later. |
| Anthropic / OpenAI / others | Follow usage policies; disclose to users which provider receives which data. |

## Privacy & data protection
- Data minimization; telemetry off by default; full export and deletion.
- Self-hosted: the user is in control of their own data; we ship privacy-safe defaults.
- Hosted (later): privacy policy, terms, DPA/subprocessor list (AI providers, hosting), GDPR (EU/UK) and CCPA/CPRA rights handling,
  breach process, data residency statement, retention limits, encryption at rest for resumes and API keys.
- AI providers: prefer zero-retention / no-training API terms; show users the provider and data before each send.

## AI regulation
- **EU AI Act:** AI used *by employers* for recruitment/selection is high-risk (Annex III). OpenCareer is candidate-side, which is
  likely outside that category, but transparency duties for AI-generated content may still apply. Confirm with counsel before an EU hosted launch.
- **NYC Local Law 144** and similar laws target employers' automated hiring tools — not us — but avoid marketing that implies we screen candidates for employers.
- **Truthfulness:** generated applications must not misrepresent the candidate (grounding validator + user approval). This is both ethics and liability.

## Security
Threat model before beta (`docs/security/threat-model.md`): authz between users, file uploads, prompt injection via job descriptions/emails,
extension permissions, stored API keys, MCP token scope. Private vulnerability reporting enabled on day one.
