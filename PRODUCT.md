# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

- **Primary:** technical job seekers (software, data, design and product roles) in an active search. They save and track dozens of jobs over weeks, tailor applications, and prepare for interviews. They are comfortable self-hosting, often already use Claude, and value speed, density and keyboard use.
- **Also served from day one:** career switchers and less technical seekers. Onboarding, empty states and copy stay plain enough that anyone can follow them (owner: "both, tech first").
- Later audiences (career coaches, university career centres) are not designed for yet.

## Product Purpose

Offerbase is an open-source, candidate-owned career workspace: profile, career evidence (verified facts), saved jobs, an application tracker and, later, AI-assisted tailoring and interview prep, in one place the candidate controls. Success means a candidate runs their whole search here, trusts what it produces, and can leave with all their data at any time.

## Positioning

- Candidate-owned: self-hosted with one command, full JSON export, full deletion.
- Bring your own AI: works inside Claude (and any MCP client) against the candidate's own data.
- Never fabricates: AI output may only use evidence the candidate has marked verified, and cites it.
- Assisted, not automated, applying: AI prepares; the human submits (ADR-0002). No spray-and-pray.

## Operating Context

- Daily-use tool during a stressful period: quick capture of a job, scanning the tracker, editing evidence, checking status history.
- Desktop first for deep work, phone for quick checks and updates.
- Used alongside job boards, ATS application forms, email and Claude.
- Self-hosted behind the owner's reverse proxy; interim public URL offerbase.tahmid.space.

## Capabilities and Constraints

- Live today (M1): accounts, profile, evidence library (kinds: role, achievement, project, skill, education, story; verified flag; search), job capture (deduplicated by URL), job detail, application tracker (statuses: saved, applied, interviewing, offer, rejected, withdrawn) with history, data export, account deletion, read-only MCP server.
- Planned: AI fit analysis, evidence-grounded tailoring, cover letters, browser extension capture and autofill, batch review queue, interview prep.
- Target platforms (plan v2): web + PWA, iOS/Android (Capacitor), macOS/Windows/Linux (Tauri), one shared UI.
- Technical: React + TypeScript SPA embedded in a Go binary; strict CSP (`default-src 'self'`, no inline styles or scripts, no third-party requests, no CDN fonts). Any font or icon must be self-hosted and openly licensed.
- Terminology: "evidence" means verified career facts; "track" means start an application record for a saved job.

## Brand Commitments

- Name: **Offerbase**.
- Brand attributes (docs/design/brand-and-design.md): on your side, calm, honest, capable. Plain-spoken, encouraging, never hype. Transparent about AI. Candidate-first, never a recruiter-surveillance tool.
- Owner direction (2026-11): **fun, colourful, fast**; category-standard patterns (board, table, sidebar, bottom tabs); real light/dark toggle. The earlier "Passport & visas" theme was rejected. See `docs/design/brand-guidelines.md`.
- Do not imitate competitors' or third-party brands' look (clean-room rule); community UI kits are inspiration for patterns only.

## Evidence on Hand

- No users, testimonials, metrics, logos or press yet. Do not invent any.
- Research plan exists (docs/product/user-research-plan.md); interviews not yet run.

## Product Principles

1. Show the source: every AI suggestion links back to the evidence it used.
2. The candidate stays in control: reversible actions, explicit confirmation for anything destructive or outward-facing.
3. Fast for daily use: capture in seconds, scan at a glance, keyboard-complete.
4. Honest by default: never overstate what the product or the AI did.

## Accessibility & Inclusion

WCAG 2.2 AA: contrast, keyboard-complete operation, visible and unobscured focus, 24×24 px minimum targets, screen-reader labels and announcements, respect for reduced motion, and layouts that work at 390 px and 200% zoom.
