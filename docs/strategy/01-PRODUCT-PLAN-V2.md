# Offerbase — complete product plan (v2)

Status: **Proposed, awaiting owner approval** · 2026-11-13
Supersedes the scope of `00-MASTER-PLAN.md` where they differ. Research behind it: `docs/product/competitive-research.md`.

## 1. What we are building

One product on every screen: **web app (also installable as a PWA), iOS and Android apps, and desktop apps for macOS, Windows and Linux**, all from one interface codebase, backed by one API.

**Positioning:** the free, open job-search workspace where AI works from your real experience, with your own AI key, and your data stays yours.

## 2. The market: who leads and where they fail

| Area | Leaders | What they do well | Where users hurt |
|---|---|---|---|
| Job discovery | LinkedIn, Indeed, Wellfound, Jobright | Huge listings, matching | Ghost jobs; no reply after applying |
| Tracking | Teal, Huntr, Simplify, Careerflow | One-click capture, board/table views | Free tiers capped (10–100 jobs); AI paywalled at $29–40/month; data locked in |
| Resume and ATS | Jobscan, Teal, Rezi, Kickresume | Keyword match score, templates | Scores are estimates sold as truth; AI invents or genericises experience |
| Applying | Simplify (autofill), LazyApply and similar (auto-apply bots) | Speed | Autofill misses fields; bots get accounts restricted and flood recruiters |
| Interview prep | Final Round AI, Exponent, LeetCode, interviewing.io | Mock interviews, question banks | Disconnected from the jobs you actually applied to |
| Notes and organising | Notion, spreadsheets | Flexible | Manual; no link to jobs, resumes or AI |
| Open source | career-ops (70k+ GitHub stars) | AI-native, own your data | Terminal only; no real app, no mobile |

### What the surveys say (2026)
- **No response is the top frustration:** 55% name "no reply after applying" first; 53% were ghosted in the past year.
- **Ghost jobs:** 47% applied to a role that never existed; 80% of tech workers believe they did.
- **Fear of the filter:** 67% worry their resume is rejected before a person sees it; 68% say applicant tracking systems (ATS) make searching harder.
- **Developers specifically:** only 34% untouched by layoffs in 2025; over half applied below their level; entry-level developer employment down nearly 20% from its 2024 peak; live coding interviews are back, plus a new "explain your AI workflow" round.
- **Mental health:** 49% say the search harms it.

These are vendor surveys with different methods; treat the numbers as direction, not precision.

### The pains we will solve, in priority order
1. "I don't know where I stand." → automatic tracking, follow-up nudges, a response-rate dashboard, ghost-job warning signs.
2. "Tailoring every resume takes forever." → AI tailoring from verified facts, with a diff view.
3. "Will my resume pass the filter?" → an honest match score that shows exactly which requirements are covered and by what.
4. "Applying is repetitive." → capture extension, autofill, and batch-prepared applications you approve.
5. "AI tools are expensive and write nonsense." → bring your own key, grounded output only.
6. "My notes, contacts and prep are scattered." → Notion-style notes attached to every job.
7. "I prepare for interviews in a vacuum." → prep generated from the actual job and your own stories.

## 3. Core features

| # | Feature | What the user gets | Phase |
|---|---|---|---|
| 1 | **Capture** | Browser extension saves a job from any site in one click: title, company, salary, location, full description | 1 |
| 2 | **Tracker** | Table view and drag-and-drop board; salary, deadline, excitement rating, company logo; status history | 1 |
| 3 | **Notes** | Notion-style block editor (headings, checklists, slash menu) on every job, plus free pages | 1 |
| 4 | **Evidence library** | Your roles, results, projects and skills, marked verified. Import from an existing resume or LinkedIn export | 1 |
| 5 | **Job map** | AI reads a job description and breaks it into must-haves, nice-to-haves, seniority, pay, red flags | 2 |
| 6 | **Match score** | Each requirement mapped to your evidence: covered, partly covered, missing. One score with its reasons | 2 |
| 7 | **Resume tailoring** | A resume version per job, built only from verified evidence, with a side-by-side diff and PDF export | 2 |
| 8 | **Cover letter and answers** | Drafts for cover letters and screening questions, each line traceable to evidence | 2 |
| 9 | **Bring your own AI** | Paste a key (Anthropic, OpenAI, others) or point to a local model. We add no AI markup | 2 |
| 10 | **Claude integration** | MCP server (built), Claude plugin and skills: run your search from inside Claude | 2 |
| 11 | **Batch apply (assisted)** | Pick many jobs; AI prepares a packet for each; you review a queue; the extension fills forms; you press submit | 3 |
| 12 | **Follow-ups and insights** | Reminders, email status detection, response rate by source and resume version | 3 |
| 13 | **Interview prep** | Likely questions from the job, matched to your stories; mock interview with feedback | 3 |
| 14 | **Contacts** | Recruiters and referrals linked to jobs | 3 |

**On the match score:** no tool can see an employer's real filter, so every "ATS score" on the market is an estimate. Ours will say so, and show its working. That honesty is a selling point against Jobscan-style scores.

**On bulk apply:** fully unattended bots are the one thing we will not build (ADR-0002 stands). LinkedIn's terms ban them, and one competitor-published figure claims 23% of bot users had accounts restricted within 90 days (unverified). Batch preparation plus one-click submit gives most of the speed without the risk.

## 4. Technology: one codebase, every platform

| Layer | Choice | Why |
|---|---|---|
| **Interface (all platforms)** | React + TypeScript + Vite, Tailwind CSS, shadcn/ui components | One UI for web, mobile and desktop. Already our base. Largest component ecosystem; matches the Figma kits |
| **Web + PWA** | Same build, hosted on **Vercel**, installable, works offline for reading | Zero install, the way every competitor is used |
| **Desktop (macOS, Windows, Linux)** | **Tauri 2** (Rust shell around the same UI) | Mature on desktop, ~10 MB installers instead of Electron's 100+ MB, fast, native menus and tray; can talk to local AI models |
| **Mobile (iOS, Android)** | **Capacitor** around the same UI | Most mature way to ship a web codebase to app stores (95%+ shared code). Tauri 2 mobile works but reviewers still report rough edges; revisit in a year |
| **API** | **Go** (keep what is built and tested) on **Railway** | Fast, simple, 29 passing tests, official MCP SDK. A Rust rewrite would cost weeks and add nothing users can see |
| **Sign-in** | **Clerk** (email, Google, GitHub, passkeys); Go verifies Clerk tokens | Removes our hand-rolled accounts, adds social login and security features. Local accounts stay as a self-host option since they exist |
| **Database** | **Neon** Postgres with pgvector | Serverless, branches per preview, same Postgres we already use |
| **Notes editor** | **Tiptap** (MIT) with a Notion-style block UI | Proven; BlockNote is nicer out of the box but parts are GPL, which clashes with our Apache-2.0 licence |
| **Files (resumes, PDFs)** | S3-compatible storage (Cloudflare R2) | Cheap, standard |
| **AI** | Our Go gateway: user's own key, any provider, or local models; evidence search in Postgres | No AI cost to us; grounded output |
| **Email, errors, payments** | **Resend**, **Sentry**, **Stripe** (later) | All already connected to this workspace |
| **Extension** | Chromium extension (TypeScript), Firefox later | Capture and autofill |

**Where Rust and Go each sit:** Go runs the server; Rust (through Tauri) runs the desktop shell. That follows the industry pattern without rewriting working code.

**Offline:** phase 1 keeps a local cache so the apps open and read without a connection. Full offline editing with sync is a later phase, only if users ask for it.

**What changes from today:** self-host-first becomes **hosted-first, self-host still possible**. The Go API, database schema, MCP server and tests are kept. Sign-in moves to Clerk. The "Passport" visual theme is removed.

## 5. Design: fun, colourful, fast

**Principles**
1. Colourful with purpose: each stage and each kind of thing has its own colour, so the board reads at a glance.
2. Friendly, never childish: rounded shapes, lively empty states, small celebrations for real milestones (an interview, an offer).
3. Fast to use: keyboard shortcuts, command palette, drag and drop, instant feedback.
4. Truly responsive: sidebar on desktop, bottom tab bar on phones, both designed, not squeezed.
5. Light, dark and system themes with a visible toggle.
6. Accessible: WCAG 2.2 AA.

**Process (design before code, your approval at each gate)**
| Step | Tool | Output | Gate |
|---|---|---|---|
| 1. Brand | `ui-ux-pro-max:brand` | Name treatment, logo directions, colour system, voice | You pick a direction |
| 2. Design system | `ui-ux-pro-max:design` + `design-system` | Colour, type, spacing tokens; components, in Figma with light/dark | You approve |
| 3. Screens | `impeccable` + Figma | Every key screen at desktop and mobile, light and dark, in Figma | You approve |
| 4. Rules for code | Figma `create_design_system_rules` | Rules that keep code matching Figma | — |
| 5. Build | shadcn/ui + Tailwind | The app, matched against Figma | Review on a live link |

**Screens to design:** landing page, onboarding, home, tracker (board and table), job detail with notes, evidence library, resume tailoring with diff, match score, batch review queue, interview prep, settings (AI keys, theme, data).

## 6. Business model

| Tier | Price | What |
|---|---|---|
| **Free (open source)** | $0 | Everything, unlimited tracking, with your own AI key. Self-host or use our hosted version |
| **Pro (hosted, later)** | about $8–10/month | Managed AI credits for people without a key, cloud file storage, priority sync |
| **Teams (later)** | per seat | Career centres and bootcamps (the Huntr Advisor path) |

No employer side, ever: we never sell candidate access.

## 7. Roadmap

| Phase | Weeks | Delivers |
|---|---|---|
| **0. Design** | 1–2 | Brand, design system and all key screens in Figma, approved |
| **1. Foundation** | 3–6 | Clerk sign-in, Neon, new UI (web + PWA) with tracker, notes, evidence, resume import; capture extension; deployed on Vercel + Railway |
| **2. AI core** | 7–10 | Bring-your-own key, job map, match score, resume tailoring and export, cover letters; Claude plugin |
| **3. Everywhere** | 11–13 | Desktop apps (Tauri) and mobile apps (Capacitor); store submissions |
| **4. Apply and prepare** | 14–17 | Batch apply queue, autofill, follow-ups and insights, interview prep, contacts |
| **5. Launch** | 18–20 | Landing page, docs, private beta, public launch |

Timings are estimates for one owner working with Claude; app-store review adds waiting time.

## 8. Risks

| Risk | Mitigation |
|---|---|
| Three platforms triple the testing | One UI codebase; platform shells stay thin; automated tests run on the shared build |
| App Store rejects a "website in a wrapper" | Add real native value: share-sheet capture, notifications, offline reading |
| Clerk and hosted services add cost and lock-in | Free tiers cover early use; local accounts remain for self-hosters |
| AI output quality varies by the user's model | Grounding check runs on every output regardless of model |
| Autofill breaks as job sites change | Start with the three big application systems (Greenhouse, Lever, Ashby); community-maintained adapters |

## 9. Decisions needed from the owner
1. Approve this plan as the direction.
2. Approve the stack in section 4, including **hosted-first with Clerk** (recorded as ADR-0006, replacing the self-host-first part of ADR-0005).
3. Confirm **Tauri for desktop + Capacitor for mobile**.
4. Confirm assisted batch apply (no unattended bots).
5. Then I start Phase 0: brand directions for you to choose from.

## Sources
Job-seeker surveys: [Resume Genius 2026](https://resumegenius.com/blog/job-hunting/job-seeker-insights-report-2026), [Enhancv ghost jobs](https://enhancv.com/blog/ghost-jobs-survey-2026-bls-data-comparison/), [iHire via CPA Practice Advisor](https://www.cpapracticeadvisor.com/2026/04/30/ghost-jobs-still-haunting-67-of-job-seekers-report-finds/), [Dice Tech Sentiment 2026](https://www.dice.com/technologists/ebooks/tech-sentiment-report/), [Pin tech job market](https://www.pin.com/blog/tech-job-market-report/).
Platforms: [Tauri v2 review](https://andamp.io/insights/blog/tauri-v2-one-codebase-4-all), [cross-platform 2026 deep dive](https://ttlab.hopto.org/blog/culture/2026-05-25-cross-platform-mobile-react-native-flutter-expo-capacitor-tauri-kotlin-mp-lynx-2026-deep-dive?lang=en), [framework decision matrix](https://www.oflight.co.jp/en/columns/mobile-framework-decision-matrix-2026).
Editors: [Tiptap vs BlockNote](https://tiptap.dev/alternatives/blocknote-vs-tiptap). Match scores: [match-score analysis](https://jobshinobi.com/blog/jobscan-resume-scanner-vs-ats-real-screening). Auto-apply risk: [Scale.jobs](https://blog.scale.jobs/jobright-ai-review-vs-scale-jobs-which-job-application-assistant-is-more-efficient). Competitors: see `docs/product/competitive-research.md`.
