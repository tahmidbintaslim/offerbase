# Positioning & marketing

## Positioning statement
For job seekers who are tired of renting their career data to a dozen paid tools,
**OpenCareer** is an open-source career workspace that keeps your profile, resumes, applications and
interview prep in one place you own — and lets the AI you already use (Claude or any other) work on it
without making anything up.

## Differentiators (must be true in the product, not just the copy)
1. **You own it:** self-host in one command, export everything (JSON Resume + full export), delete everything.
2. **Bring your own AI:** works inside Claude via MCP/plugin; or plug in any API key or a local model.
3. **Never fabricates:** every AI-written bullet cites evidence from your own records.
4. **Whole journey:** profile → evidence → jobs → tailored packet → tracking → prep → offers, not one feature.
5. **Respectful automation:** batch-prepares applications fast; you stay the one who submits.

## Audience
| Segment | Why | When |
|---|---|---|
| **Technical job seekers** (devs, data, design, PM) | Self-host, use Claude, contribute, vocal online | Beachhead (beta) |
| Career switchers / bootcamp grads | High volume, need tailoring + prep | v1 |
| Career coaches & university career centers | Multi-client, distribution channel | Later |
| Non-technical job seekers | Need hosted version | After hosted offering |

## Competitive frame (clean-room: public info only — log sources in `docs/clean-room/RESEARCH_LOG.md`)
- Paid trackers/resume builders (Teal, Huntr, Careerflow, Simplify): polished, subscription, closed data.
- Job boards (LinkedIn, Indeed): discovery, not candidate-owned workspace.
- Auto-apply bots: volume over quality, ToS risk. We position explicitly against "spray and pray".
- Open-source tools (career-ops, JobTrac, Job Application Manager): narrower scope; we win on full journey + MCP + data model.

## Channels
| Channel | Tactic |
|---|---|
| GitHub | Great README with GIF, `docker compose up` in < 5 min, good-first-issues |
| Claude plugin marketplace + MCP registries | Ship the plugin and MCP server as an equal launch artifact |
| Hacker News (Show HN), Lobsters | Launch post: "open-source career OS that works inside Claude" |
| Reddit (r/cscareerquestions, r/selfhosted, r/ClaudeAI, r/jobs) | Follow each sub's self-promo rules; value posts first |
| dev.to / personal blog | Build-in-public series (built with Claude Code) |
| Product Hunt | Second wave, after hosted demo exists |
| Discord or GitHub Discussions | Community home (pick one; Discussions first) |

## Launch sequence
1. **Pre-launch (now → beta):** landing page + waitlist, build-in-public posts, 10–12 research interviews double as early adopters.
2. **Private beta:** 30–50 technical job seekers; weekly feedback; fix the core journey.
3. **Public launch:** Show HN + r/selfhosted + plugin marketplace same week; demo video; docs ready; triage rota for issues.
4. **Growth:** integrations contributed by community (new ATS adapters, resume templates, translations).

## Metrics that matter
- Weekly active candidates (self-hosted opt-in ping is OFF by default → rely on hosted + survey).
- Activation: profile + ≥1 evidence item + ≥1 tracked application in first session.
- Applications tracked per active user; self-reported interview rate.
- Contributors: monthly active contributors, time-to-first-response on issues.
- Stars are vanity; track them, don't optimize for them.

## Sustainability (decide later)
Options: GitHub Sponsors / Open Collective; optional paid hosted version; paid support for career centers.
Avoid open-core that paywalls privacy or export features.
