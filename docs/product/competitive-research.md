# Competitive research (2026-11-13)

Public sources only (clean-room). Prices come from third-party reviews and conflict; verify on vendor pages before quoting.

## Who we're up against
| Product | What it is | Free tier | Paid | How it makes money |
|---|---|---|---|---|
| **Teal** | Tracker (table + stage pipeline header) + resume builder | Unlimited tracking, extension, basic resume | Teal+ ≈ $9/wk–$29/mo: AI writing, full keyword match | Freemium; AI and matching paywalled. Price reportedly rose 44% in a year |
| **Huntr** | Kanban tracker with company logos + AI resume tools + autofill | Capped (40–100 jobs, sources differ) | Pro ≈ $40/mo ($30/mo quarterly) | Freemium + B2B "Huntr Advisor" for career centres |
| **Simplify** | Free autofill extension + auto-tracking + curated job lists | Autofill, tracker, resume builder | Simplify+ ≈ $35–40/mo: AI writing, Autopilot (auto-submit, beta) | Free product drives volume (claims 2M+ users, 200M+ applications); also sells to **employers** (Talent Scout). No public pricing page, no refunds |
| **Careerflow** | Tracker + LinkedIn optimiser + human resume review | 10 jobs | cheaper than Jobscan | Freemium; UX and bug complaints |
| **Jobscan** | Resume-vs-job keyword scanner | 5 scans/mo | most expensive | Subscription |
| **career-ops** (open source, MIT) | AI job-search agent that runs inside Claude Code/Codex: scans portals, scores jobs A–F, tailors CVs, batch mode | Free | — | None. 70k+ GitHub stars: proof of demand for open, AI-native, own-your-data tools |

## What they all do (table stakes we lack)
1. **Browser extension capture** — one click from any job board. We have a paste form.
2. **Salary, location, excitement rating, deadline** on every job. We have title/company/location.
3. **Two tracker views**: table (Teal) and kanban with drag-and-drop (Huntr). We have a select + Move button.
4. **Company logos and colour-coded stages** for instant scanning.
5. **Resume builder + per-job tailoring + match score** — the paid core of every competitor. We have none yet.
6. **Contacts, interview dates, follow-up reminders** attached to a job.
7. **Onboarding** that gets a first job saved in under a minute.
8. **Marketing site** with product shots and a clear free promise.

## Where they are weak (our openings)
| Their weakness | Our move |
|---|---|
| AI and matching paywalled at $29–40/mo; prices rising; opaque pricing, no refunds (Simplify) | **Free core + bring-your-own AI** (Claude via MCP, or own API key). No AI markup |
| Data locked in; Simplify also sells candidate access to employers | **Candidate-owned**: full export, delete, open source, no employer side |
| AI writes generic or invented bullets | **Evidence-grounded**: every line cites a verified fact |
| Auto-apply bots (Simplify Autopilot, others) → spam, bans; autofill accuracy 40–50% on some ATS | **Assisted apply**: prepare fast, human submits (ADR-0002) |
| Free tiers capped at 10–100 jobs | **Unlimited tracking** |
| career-ops is powerful but terminal-only, no UI, no team/mobile | **Same openness with a real product UI**, plus MCP so Claude users keep their workflow |

## Product strategy changes this implies
1. **Reprioritise M2**: extension capture → richer job fields → table + drag-drop kanban → resume/fit score. These are the reasons people pick a tracker at all.
2. **Positioning line**: "The free, open job tracker where the AI works from your real experience."
3. **Hosted version matters sooner**: every competitor is zero-install. Self-host only limits us to a small technical audience.
4. Keep B2B (career centres, like Huntr Advisor) as the later revenue path; never an employer side.

## Design findings (from public product pages)
- **Category look is light, friendly, product-first**: white/near-white ground, one strong brand colour (Teal green + yellow CTA, Huntr violet, Simplify teal-blue), rounded cards, big real product screenshots.
- **Tracker patterns**: stage pipeline header with counts (Teal); kanban columns with count, quick-add "+", cards showing logo, title, company, age (Huntr); dense sortable table with salary columns (Teal).
- **What went wrong with "Passport & visas"**: a metaphor imposed on a working tool. Stamps and serif captions cost scanability, hid the conventions users expect, and added no capability. Dropped.
- **New direction**: modern product UI at the level of the best in category, with a distinct brand colour system, real light/dark toggle (not only OS-driven), proper mobile navigation (bottom tab bar), table + board views, and a marketing landing page.

## Sources
Teal: weekday.works/post/teal-hq-review, wobo.ai/blog/teal-review, tealhq.com/tools/job-tracker · Huntr: huntr.co/product/job-tracker, loopcv.pro/directory/huntr, resumly.ai/alternatives/huntr-alternatives · Simplify: simplify.jobs/copilot, weekday.works/post/simplify-jobs-review, finalroundai.com community thread on Simplify+ pricing · Careerflow: careerflow.ai/job-tracker, jobshinobi.com comparison · career-ops: github.com/santifer/career-ops, Vercel community post.

## Vendor-page check (2026-12-29)
Read on the vendors' own pages. Re-check before publishing; these replace the third-party prices above.

| Product | Free tracking | Paid plan | Source |
|---|---|---|---|
| Teal | Unlimited jobs and resumes; AI: 5 bullets, 2 summaries, 2 cover letters; top 5 keywords | $13/week, $29/30 days, $79/90 days | tealhq.com/pricing |
| Huntr | Up to 100 jobs; 2 tailored resumes; unlimited autofill | $40/month, $90/3 months, $160/6 months | huntr.co/pricing |
| Simplify | Tracker, matches and autofill free; MCP server for assistants | Simplify+ $39.99/month | help.simplify.jobs "What's included in Simplify+", simplify.jobs/llms.txt |
| Careerflow | FAQ says no limit on tracked jobs, premium page says "limited" | From $8.99/week, $23.99/month | careerflow.ai/faq, careerflow.ai/premium (search excerpts only) |

What this changes: unlimited free tracking is **not** unique to us (Teal and Simplify have it), and neither is an MCP server (Simplify has one that also writes).
What we did not find on their pages: open source or self-hosting, bring-your-own AI key, and AI text traced to facts the person verified.
