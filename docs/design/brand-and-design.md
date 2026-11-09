# Brand & design

## Brand attributes
**On your side · Calm · Honest · Capable.** A job search is stressful; the product should feel like a steady,
competent friend — not a hype machine, not a slot machine of applications.

| We are | We are not |
|---|---|
| Plain-spoken, specific | Hype ("10x your offers!") |
| Encouraging, never patronizing | Gamified streak pressure |
| Transparent about AI | "Magic" black boxes |
| Candidate-first | Recruiter-surveillance tool |

## Voice examples
- Empty tracker: "No applications yet. Save a job from any careers page, or paste a link."
- AI disclosure: "This will send your selected experience and the job description to Anthropic. Nothing else."
- Grounding warning: "We couldn't find evidence for this line in your profile, so we left it out."

## Visual direction (to brief a designer / Figma)
- Avoid the generic AI look (purple gradients, sparkles, glassmorphism).
- Warm neutral base, one confident accent color, one success and one warning color; WCAG AA contrast in light and dark.
- Typography: one highly legible sans for UI (e.g. Inter or IBM Plex Sans), mono for data; resume templates separate.
- Dense but calm: the tracker and editor are tools people live in for weeks.
- Logo: simple mark that works at 16px (favicon, extension icon) and in monochrome.

## Design system
- Tokens first (color, type, spacing, radius, shadow) in one source → CSS variables.
- Accessible primitives (Radix-based, e.g. shadcn/ui) + Tailwind, owned in-repo so contributors can change them. (Decide in ADR with frontend.)
- Component inventory for MVP: app shell, nav, Kanban board, data table, resume editor blocks, diff/compare view,
  evidence chips with citations, AI disclosure dialog, empty/error/loading states, toasts.

## Key screens (low-fi first, after research)
1. Onboarding: import resume / LinkedIn data export / JSON Resume → evidence review.
2. Evidence library (the "career database").
3. Job inbox: captured + watched jobs with fit score and gaps.
4. Application packet review queue (batch-prepared applications, approve one by one).
5. Tracker board.
6. Resume tailoring with side-by-side diff and citations.
7. Interview prep workspace.
8. Settings: AI providers, data export/delete, privacy.

## Design principles
1. Show the source: every AI suggestion links back to the evidence it used.
2. One primary action per screen.
3. Reversible by default: drafts, undo, version history on resumes.
4. Speed for power users: keyboard shortcuts, bulk actions, command palette.
5. Accessible: keyboard-complete, screen-reader labelled, reduced-motion respected.

Next: research synthesis → user flows → low-fi wireframes → visual identity → tokens in Figma → code.
