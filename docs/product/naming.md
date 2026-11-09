# Product naming

## Criteria
Short, pronounceable worldwide, not generic (registrable as a trademark), says "your career, your data",
works as a GitHub org, npm/Go module, CLI, and MCP server name (`<name>-mcp`).

## Findings (2026-11-09)
- **"OpenCareer"**: no open-source project found under that exact name, but `opencareer.com` and `opencareer.app`
  are registered, and "Open" + generic noun is weak as a trademark. Fine as a codename; risky as the brand.
- Nearest open-source comparable: **career-ops** (MIT, AI job-search agent that runs inside a coding assistant).
  Name must clearly differ from it.

DNS check (registered = domain resolves; "?" = no DNS, **not** proof it is available — verify at a registrar):

| Candidate | Meaning | .com | .org | .dev | .app |
|---|---|---|---|---|---|
| OpenCareer | codename | REG | ? | ? | REG |
| **Offerline** | the line from search to offer | ? | ? | ? | REG |
| **Careerbase** | your career's database | ? | REG | REG | ? |
| OwnCareer | ownership | REG | ? | ? | ? |
| Hirelog | a log of your hiring journey | REG | ? | REG | ? |
| Pathkeeper | keeper of your path | REG | ? | REG | REG |

## Recommendation
Shortlist **Offerline** and **Careerbase**; keep **OpenCareer** as the internal codename until one clears.
Next steps for each finalist:
1. Registrar check: .com / .org / .dev.
2. Trademark search: USPTO (TESS), EUIPO, WIPO Global Brand DB, plus your home country, class 9 & 42.
3. GitHub org, npm, Go module path, X/Bluesky/Reddit handles.
4. Say it out loud in 3 languages; check for unfortunate meanings.
Rename cost is near zero now and very high after launch.

## Owner proposal: "HackJob" (2026-11-09)
DNS: hackjob.com and hackjob.org registered; hackjob.dev / .app / .io and gethackjob.com / hackjobhq.com show no DNS (verify at registrar).

**Assessment — not recommended as the brand:**
- In English, "hack job" is an idiom for *sloppy, badly done work* — the opposite of our core promise (quality, grounded, honest applications).
- "Hack" + "job applications" reads as gaming employers' systems, which conflicts with ADR-0002 and invites distrust from recruiters.
- Search results for the phrase are dominated by the idiom, hurting discoverability.
**Where it works:** it is memorable and resonates with developers. Fine as an event or feature name (e.g. a community "HackJob weekend" or a CLI nickname), not the product.
Recommendation: keep "OpenCareer" as codename; generate a fresh shortlist with the same developer energy but positive meaning.

## Fresh shortlist (2026-11-09)
DNS check of 15 more candidates; quick web search for conflicts.

| Candidate | .com | .org | .dev | .app | .io | Conflicts found | Verdict |
|---|---|---|---|---|---|---|---|
| **Offerbase** | ? | ? | ? | ? | REG | none found | **Top pick**: "base" = your own career data, "offer" = the goal |
| **Offerline** | ? | ? | ? | REG | — | none found | Strong second |
| Nextrole | ? | REG | ? | REG | REG | not searched | Clear meaning, more taken |
| Careerstack | ? | REG | REG | ? | REG | CareerStack AI (job tracker extension) + others | Drop |
| Rolebase | ? | ? | REG | ? | REG | Rolebase (HR tool, rolebase.io) | Drop |
| Jobcraft, Offerkit, Rolecraft, Landwise | all REG | | | | | | Drop |

## Decision (owner, 2026-11-09): **Offerbase**
"OpenCareer" is retired as codename. Interim public URL: **offerbase.tahmid.space** (domain purchase deferred by owner).
trademark search (USPTO, EUIPO, WIPO, home country; classes 9 & 42), claim GitHub org and social handles.
