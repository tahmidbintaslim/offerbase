---
name: product-strategy
description: Use when deciding whether/how to build a feature, prioritizing the backlog, or writing a PRD section for OpenCareer.
---
# Product strategy workflow
1. State the job-seeker problem in one sentence and which step of the core journey it serves
   (profile → resume → discover → evaluate → tailor → cover letter → track → contacts → interview → offer).
2. Check MVP scope in `docs/product/`. If it is excluded or deferred (unattended auto-apply — see ADR-0002, scraping, mobile, marketplace, autonomous agents), say so and stop.
3. Write: user story, acceptance criteria (testable), out-of-scope list, privacy impact, AI involvement.
4. Estimate size (S/M/L) and dependencies. Recommend one option; don't list five.
5. Owner approves → create GitHub issue text and update `docs/project/PROGRESS.md`.
