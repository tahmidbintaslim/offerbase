# Offerbase MVP plan and PRD v1

Status: **Proposed, awaiting owner approval**. Written 2026-11-21.
Constraint (owner decision): **free tiers only**. The one possible exception is the Chrome Web Store's $5 one-time fee, which needs the owner's OK.
Builds on: `01-PRODUCT-PLAN-V2.md` (direction), `docs/product/competitive-research.md` (13 Nov), and the research refresh in §2.
This is a provisional PRD. Interviews and the survey (`docs/product/research-kit.md`) can change the priorities in §4.

## 1. The bet

**Position:** _The job-search copilot that never makes things up about you. Free, open source, and your data stays yours._

We will not beat Simplify on autofill volume, or Jobright on job-feed size, in an MVP. We win on three things the leaders do badly and users openly complain about:

1. **Truthful AI.** Reviewers have caught Jobright and others inventing skills in "tailored" resumes. Every line Offerbase writes cites a verified fact the user recorded. We already have this.
2. **Honest and free.** One-star reviews across Teal, Simplify and Jobright are dominated by hidden pricing, no trials, weekly plans (about $676 a year) and refund disputes. Offerbase has no paywall on the core and no AI markup, and users can bring their own key.
3. **Your data.** There have been leaks (Simplify's support messages in Feb 2026) and resume data turning into spam. We offer full export, deletion, open source and self-hosting.

We still need **table stakes at competitive quality**, or nobody reaches the differentiators.

## 2. Market in late 2026 (what changed since 13 Nov)

| Product                                | Users choose it for                                                                                              | Free limits                     | Paid             |
| -------------------------------------- | ---------------------------------------------------------------------------------------------------------------- | ------------------------------- | ---------------- |
| Teal                                   | Unlimited free tracker, clipper on 40+ boards                                                                    | Top 5 keywords, 2 cover letters | $13/wk · $29/mo  |
| Huntr                                  | Kanban, map view, free unlimited autofill                                                                        | 100 jobs, 2 tailored resumes    | $40/mo           |
| Simplify                               | Free autofill (about 90% on Greenhouse, 40–50% on iCIMS/Taleo), auto-tracking, **Gmail status sync**, iPhone app | Autofill and tracker free       | $39.99/mo        |
| Jobright                               | Matched job feed with explained score, H1B filter, referral finder                                               | 4 autofills/day, 2 resumes/day  | $39.99/mo        |
| Careerflow                             | LinkedIn optimiser                                                                                               | **10 jobs**                     | $23.99–44.99/mo  |
| Jobscan                                | ATS match rate                                                                                                   | 5 scans/mo                      | $49.95/mo        |
| LinkedIn Premium / Indeed Career Scout | AI match on listings / free AI job agent                                                                         | —                               | $29.99/mo / free |

**Table stakes now:** unlimited tracker, one-click clipper, autofill on Greenhouse/Lever/Ashby, keyword match score, AI bullets and cover letters, resume versions with PDF export, contacts, a job feed, email status sync, and a mobile-friendly tracker.

**Gaps nobody fills well:** truthful tailoring, honest pricing, data ownership, autofill on Workday/iCIMS, an audit trail of what was submitted, coverage outside the US, and funnel insights you can trust.

Sources: listed in `docs/clean-room/RESEARCH_LOG.md` (2026-11-21). The numbers come from third-party reviews and are directional.

## 3. Where Offerbase stands

| Table stake                                                  | Status                                           | Gap to close                                                            |
| ------------------------------------------------------------ | ------------------------------------------------ | ----------------------------------------------------------------------- |
| Tracker (board + table, history, salary/deadline/excitement) | ✅ Have                                          | —                                                                       |
| Clipper                                                      | 🟡 Extension saves the URL and pre-fills Add job | Capture the full description in one click without leaving the page      |
| Job link import                                              | ✅ Greenhouse/Lever/Ashby/JSON-LD                | —                                                                       |
| Resume import → evidence                                     | ✅ PDF/DOCX/LinkedIn                             | —                                                                       |
| Match score with reasons                                     | ✅ Grounded                                      | Add a keyword coverage view (an ATS rules score exists)                 |
| Tailored resume + PDF/DOCX                                   | ✅ Grounded, one template                        | 2–3 ATS-safe templates; a master resume editor                          |
| Cover letter, interview prep                                 | ✅ Grounded                                      | —                                                                       |
| Contacts, insights                                           | ✅ Have                                          | —                                                                       |
| **Autofill**                                                 | ❌                                               | Greenhouse, Lever, Ashby first                                          |
| **Follow-ups and reminders**                                 | ❌                                               | Due dates on jobs, a Today list, weekly email digest                    |
| **Email status updates**                                     | ❌                                               | Forward-to-Offerbase address (see §4 P1)                                |
| **Job feed**                                                 | ❌                                               | Follow companies through their public ATS boards (P1)                   |
| Onboarding                                                   | 🟡                                               | Guided first run: resume → evidence → first job → first tailored resume |
| Mobile                                                       | 🟡 Responsive                                    | PWA install + share target                                              |
| **Free AI capacity**                                         | 🔴 About 35 actions/day for _all_ users          | §4 P0-1                                                                 |

## 4. MVP scope (ship before public launch)

Effort: S ≤ 1 day, M 2–4 days, L about a week (one owner with Claude).

### P0: must have

| #   | Item                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | Why                                                                                | Effort |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------- | ------ |
| 1   | **Free AI capacity × 6–10.** (a) Switch the routine built-in model from llama-3.3-70b (about 285 neurons per action) to qwen3-30b-a3b or gemma-4-26b (about 45–55 neurons, about 200 actions/day), only after an eval on our golden set (resume extraction, match, tailoring) shows grounding quality holds. (b) Cache the job-description analysis by text hash, so the same posting is analysed once for everyone. Job posts are public, so this involves no candidate data. (c) Optional second free provider (Groq with zero data retention), used only when Workers AI returns 429. (d) Show "x of 5 free AI actions left today" before each AI button. | Free AI is the hook. At 35/day a single Product Hunt launch exhausts it in minutes | M      |
| 2   | **AI eval harness.** A fixed set of resumes and jobs plus assertions (no invented employers, numbers or skills; every bullet cites evidence; match is stable), run per model.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | The safety net for item 1 and every future prompt change                           | M      |
| 3   | **Autofill (assisted).** The extension fills Greenhouse, Lever and Ashby forms from the profile, the tailored resume (file) and grounded answers. The user reviews and clicks submit. It logs _exactly what was filled_ to the application record (our audit trail).                                                                                                                                                                                                                                                                                                                                                                                         | The biggest table stake we lack; ADR-0002-compliant                                | L      |
| 4   | **One-click capture.** The extension reads the page's description and saves straight to Offerbase (falling back to the current pre-fill flow).                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | Teal/Huntr parity                                                                  | S–M    |
| 5   | **Follow-ups.** A "next step + due date" on each job, a Today list on Home, overdue badges, and an optional weekly email digest (Resend free tier: 100 emails/day).                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | "I don't know where I stand" is the #1 pain                                        | M      |
| 6   | **Onboarding.** A 4-step first run with progress; demo data the user can clear; empty states that teach.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Activation                                                                         | M      |
| 7   | **Resume templates.** A master resume editor plus 3 ATS-safe templates (classic, compact, modern). Every template is single-column and keeps text selectable.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | Rezi/Kickresume/Teal parity                                                        | M      |
| 8   | **In-app feedback.** A "Feedback" button that opens a GitHub issue form (the repo is public) or sends an email.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | Research loop at zero cost                                                         | S      |
| 9   | **Launch hygiene.** Clerk production (done), PWA manifest, OG images, an honest status page link, and a privacy page listing every processor (Clerk, Neon, Vercel, Cloudflare, Groq if used).                                                                                                                                                                                                                                                                                                                                                                                                                                                                | Trust                                                                              | S      |

### P1: right after launch

- **Email status sync without Gmail scopes.** Each user gets a private forwarding address (Cloudflare Email Routing → Worker → our API, all free). Rejection, interview and offer emails become _suggested_ status changes the user accepts. Gmail API read access would need Google's paid CASA security assessment, so we skip it.
- **Job feed (follow companies).** Users follow companies, and we poll their public Greenhouse/Lever/Ashby boards daily and rank new roles by match. These are public APIs with no scraping of LinkedIn or Indeed.
- **Funnel insights** by resume version and source; a ghost-job signal (repost age, no reply in 30 days).
- **Text mock interview** with feedback from the user's own stories.
- **Firefox extension** (free listing).

### P2: later

Desktop and mobile shells (Tauri/Capacitor), MCP write tools + Claude plugin, Workday/iCIMS autofill adapters, career-centre teams.

### Never

Unattended auto-submit, an employer side, selling data, non-English content (for now).

## 5. Free-tier budget

| Service                  | Free limit (verify before launch)                                                                                           | What happens when we outgrow it                                |
| ------------------------ | --------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------- |
| Vercel Hobby             | Generous for an SPA + one Go function. **Hobby is for non-commercial use**, so it fits only while Offerbase charges nothing | Move to Pro when revenue starts                                |
| Neon free                | 0.5 GB storage, autosuspend                                                                                                 | Plenty for thousands of text-only users (we never store files) |
| Clerk free               | Free monthly active users limit; **no authenticator-app 2FA in production** (paid). Email codes + Google sign-in            | Users secure their Google account; revisit 2FA if revenue      |
| Workers AI               | 10,000 neurons/day per account                                                                                              | P0-1 stretches it to about 200 actions/day; BYOK beyond that   |
| Groq (optional)          | About 1k requests/day per model, zero retention on                                                                          | Fallback only                                                  |
| Resend                   | 3,000/month, 100/day                                                                                                        | Weekly digest opt-in only                                      |
| Cloudflare Email Routing | Free                                                                                                                        | P1 status sync                                                 |
| Chrome Web Store         | **$5 one-time** developer fee                                                                                               | Owner decision; the extension can be side-loaded until then    |

Excluded on purpose: Gemini's free API tier (trains on inputs, and not allowed in the EEA/UK) and Mistral's free tier (trains by default).

## 6. Success metrics (MVP)

- **Activation:** a new user gets a tailored resume or match result within the first session. Target 40%.
- **Week-2 retention:** comes back and updates a job. Target 25%.
- **Truthfulness:** 0 ungrounded claims in the eval set; user-reported "made up" rate under 1% of AI outputs.
- **Capacity:** no "free AI is used up" errors before 18:00 UTC on a normal day.

## 7. Order of work

1. Sprint A (capacity and safety): P0-2 eval harness → P0-1 model swap + job-analysis cache + remaining-actions UI.
2. Sprint B (daily use): P0-5 follow-ups, P0-6 onboarding, P0-8 feedback.
3. Sprint C (applying): P0-4 capture, P0-3 autofill with audit trail.
4. Sprint D (polish): P0-7 templates, P0-9 launch hygiene → private beta (20–50 users from the survey) → public launch (Show HN, r/cscareerquestions, Product Hunt).

Research runs in parallel: post the survey this week and hold 8–12 interviews during Sprints A–B. Revisit this plan after the interviews.

## 8. Decisions for the owner

1. Approve this MVP scope and order.
2. Chrome Web Store $5 one-time fee: yes or no (default: side-load until launch).
3. OK to add Groq (zero retention) as a second free AI provider? It is a new data processor and will be disclosed in the UI and the privacy page.

## 9. Sprint A findings (2026-11-22)

- **The free AI allowance is shared with another project.** Offerbase's Cloudflare account also runs the worker `bangla-ai-engine`, which used about 5,000–5,600 of the 10,000 daily neurons on 21 and 22 Nov. On 22 Nov the allowance was exhausted by 08:40 UTC with zero Offerbase AI calls. Free AI on the live site therefore fails on some days regardless of which model we pick. Fix (free): give Offerbase its own Cloudflare account, or move the other worker.
- **Model candidates on Workers AI today** (cost for 3k input + 1k output tokens): `llama-3.3-70b-fp8-fast` about 285 neurons (current); `gemma-4-26b-a4b-it` about 55; `glm-4.7-flash` about 53; `gpt-oss-20b` about 82. `qwen3-30b-a3b` is no longer listed.
- **Eval harness built** (`internal/aieval`): drives extraction, match (strong and unrelated job), tailoring and cover letter through the real API and fails a model that misses the bar. Runs live with a Cloudflare token or in record/replay mode. **No model has been evaluated yet**, because the allowance was exhausted; the built-in model is unchanged.
- **Job-analysis cache needs a redesign first.** Match sends the job and the evidence in one call, so there is no job-only result to share between users. Splitting it into "extract requirements" (cacheable) and "map evidence" changes quality and needs the eval harness; deferred until a model is chosen.
- **Shipped:** every AI action now shows "x of y free AI actions left today".

