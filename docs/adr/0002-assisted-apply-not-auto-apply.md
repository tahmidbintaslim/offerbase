# ADR-0002: AI-assisted batch apply, not unattended auto-apply
- **Status:** Accepted (owner, 2026-11-09)
- **Date:** 2026-11-09

## Context
The owner wants AI to bulk apply, track and monitor. Unattended auto-apply bots violate major job boards' terms
(e.g. LinkedIn's User Agreement bans bots/automation; accounts get restricted), produce low-quality applications,
and invite misrepresentation.

## Decision
- AI may **discover, rank, and batch-prepare** application packets at scale.
- Every packet passes a quality gate (fit threshold + grounding validator) and a **human review queue**.
- Submission is **user-initiated**: the extension autofills the approved packet; the user clicks submit.
- No automation of LinkedIn/Indeed or any site whose terms forbid it; no CAPTCHA bypass; no crawling behind logins.
- Tracking/monitoring automation is allowed via public ATS APIs, user-captured pages and opt-in email ingestion.

## Consequences
- Slower than spray-and-pray bots, by design; marketed as quality + speed.
- Lower legal/ToS risk for users and the project; trustworthy brand.
- Revisit only for platforms that offer an official candidate-side apply API.
