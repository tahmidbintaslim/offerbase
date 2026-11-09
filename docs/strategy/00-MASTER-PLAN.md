# Pre-launch master plan

Status: **Approved by owner** · 2026-11-09 (name still open)
Goal: settle name, positioning, research, brand, stack, AI/automation scope, Claude ecosystem and
legal posture **before** creating the public GitHub repo.

## Documents
| Area | Doc | Owner decision needed |
|---|---|---|
| Name | [`product/naming.md`](../product/naming.md) | Pick 1 of the shortlist, then run trademark search |
| Positioning & marketing | [`product/positioning-and-marketing.md`](../product/positioning-and-marketing.md) | Confirm beachhead audience |
| User research | [`product/user-research-plan.md`](../product/user-research-plan.md) | Approve interview plan |
| Brand & design | [`design/brand-and-design.md`](../design/brand-and-design.md) | Approve brand attributes |
| AI platform (RAG, prompts, prep, automation) | [`architecture/ai-platform.md`](../architecture/ai-platform.md) | ADR-0002, ADR-0003 |
| Claude skills / MCP / plugin / connector | [`architecture/claude-ecosystem.md`](../architecture/claude-ecosystem.md) | ADR-0004 |
| Tech stack | [`adr/0001-initial-stack.md`](../adr/0001-initial-stack.md) | Accept ADR-0001 |
| Open source & legal | [`legal/open-source-and-legal.md`](../legal/open-source-and-legal.md) | License, trademark, counsel |

## Headline recommendations
1. **Yes to Claude skills, MCP, plugin and connector** — make them a first-class product surface, not an add-on.
   An OpenCareer MCP server lets anyone with Claude (or any MCP client) use their own AI subscription
   against their own career data. This is the strongest differentiator and keeps hosting AI costs near zero.
2. **AI-assisted bulk apply, not unattended auto-apply.** AI finds, ranks and prepares a queue of
   tailored applications; the candidate reviews and the extension autofills; the human clicks submit.
   Unattended bots on LinkedIn/Indeed violate their terms, get accounts restricted, and flood recruiters
   with low-quality applications — bad for users and fatal for an open-source brand. (ADR-0002)
3. **Track and monitor automatically** where it is legitimate: opt-in email parsing for status updates,
   public ATS job-board APIs (Greenhouse, Lever, Ashby) for company watchlists, and the extension for capture.
4. **Own the AI stack:** versioned prompts in the repo, an evidence store with Postgres + pgvector RAG,
   citation-checked generation, and an eval suite. Bring-your-own provider, including local models. (ADR-0003)
5. **Beachhead audience: technical job seekers** (developers, data, design, PM). They self-host, already use
   Claude, contribute code, and are the audience of the nearest open-source comparable (career-ops).

## Sequence (before repo goes public)
| Week | Work |
|---|---|
| 1 | Name shortlist → trademark/domain check → decide. Start user interviews (recruit 10–12). |
| 1–2 | Accept ADRs 0001–0004. License decision. Brand attributes + logo brief. |
| 2–3 | Synthesize research → PRD v1. Low-fi flows for the core journey. |
| 3 | Create GitHub org + repo under the chosen name, push this package, open M1 backlog. |
| 4+ | Build M1 (profile + evidence store + job capture + tracker) and the MCP server in parallel. |

## Open decisions (owner)
- [ ] Product name — owner proposed "HackJob"; see `product/naming.md`
- [x] License: Apache-2.0 + DCO (ADR-0005)
- [x] Launch: self-host + MCP/plugin first, hosted later (ADR-0005)
- [x] Assisted apply, human submits (ADR-0002)
- [x] Email ingestion: IMAP / user-supplied OAuth client first (follows from ADR-0005)
- [ ] Budget for a trademark attorney / legal review
