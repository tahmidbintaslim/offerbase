# Market gaps and next features (2026-12-17)

Source: nine public repos the owner shared, read from their public READMEs only (clean-room rules; logged in
`docs/clean-room/RESEARCH_LOG.md`). This records user needs in our words, not how anyone builds them.

## What the field offers that Offerbase lacks

| Need users have | Seen in | Offerbase today |
|---|---|---|
| Use the tracker from Claude.ai and ChatGPT, not only a local CLI | JobSync (MCP), freehire (MCP, ChatGPT Actions), JobSpy (MCP) | `offerbase-mcp` is stdio and read-only (5 tools). Hosted users can't connect it. |
| Add or update jobs from the assistant, with a confirm step | JobSync (paste a posting, confirm card) | Read-only MCP; adding happens in the web app or extension. |
| Find new roles from company job boards without scraping | JobSync (Greenhouse boards), career-ops (open employer registry), freehire (ATS adapters) | No discovery: every job is captured by hand. |
| Know a posting is still open before spending time on it | career-ops | Not checked. |
| Follow-up nudges for quiet applications and drafted notes (never sent) | ai-job-search, career-ops | No reminders or drafts. |
| Interview question bank tagged by skill, reused across jobs | JobSync | Prep card per job only. |
| Status updates proposed from email, approved by the user | ai-job-search (Gmail) | None. |
| Student and new-grad role feeds | Summer2027-Internships, Internships-2027 (curated GitHub lists) | None. Fits the career-centre money path. |

## Out of bounds (we will not build these)
- Auto-apply or background form submission (Jobs_Applier_AI_Agent, freehire Pro): ADR-0002, rule 9.
- Scraping LinkedIn, Indeed, Glassdoor (JobSpy): breaks their terms. Discovery uses only public ATS feeds that
  companies publish for this purpose.

## Recommended order
1. **Remote MCP for Claude.ai and ChatGPT** (already planned in ADR-0004: Streamable HTTP + OAuth). Host it at
   `offerbase.tahmid.space/mcp`, sign-in through Clerk, the same owner checks as the API. Add three write tools with
   a preview-then-confirm step: add a job from pasted text or a URL, move an application's stage, log a note.
   Why first: it is the "AI-ready" promise, it is our launch story, and only JobSync and freehire do it today.
2. **Job discovery from public ATS boards** (Greenhouse, Lever, Ashby JSON feeds): the user follows companies,
   Offerbase lists new roles, ranks them with the existing match score, and checks that saved postings are still
   live. Needs an ADR (new external integration).
3. **Follow-ups**: a "gone quiet" list (no update in N days) and a drafted follow-up or thank-you note grounded in
   the user's own records. Drafts only; the user sends.
4. Later: question bank, email-proposed status updates (needs an ADR and per-user opt-in), internship feeds.

Each item ships with tests, an export/delete path for any new table, and AI-send disclosure, per `CLAUDE.md`.
