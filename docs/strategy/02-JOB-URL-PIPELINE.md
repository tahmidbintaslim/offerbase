# Plan: job URL → AI-tailored, ATS-checked resume (owner request 2026-11-18)

Goal: beat "auto-apply" tools and LinkedIn/Jobright-style feeds on the thing that gets interviews:
a resume that fits *this* job, built only from the candidate's real experience, in English.

## The journey
1. **Paste a job URL** → we fetch the posting and fill title, company, location, pay, deadline,
   description and requirements. Non-English postings are rejected with a clear message.
2. **Add your resume once** → PDF, Word (.docx), LinkedIn "Save to PDF", or pasted text. We extract
   roles, achievements, projects, skills and education as *unverified* evidence for the user to confirm.
3. **Resume check (AI #1: writing)** → grammar, clarity, weak verbs, missing numbers, tense consistency.
   Suggestions only; the user accepts or rejects each.
4. **Job match (AI #2: fit)** → requirements mapped to verified evidence, gaps listed (built: ADR-0008).
5. **ATS score** → deterministic, explainable checks: keyword coverage against the posting, required
   sections present, parseable single-column layout, dates and contact info readable, length. Not an
   AI opinion; every point lost has a reason and a fix.
6. **Tailor** → AI drafts a version for this job: reorders and rephrases *verified* evidence only, with a
   source link on every bullet. Grammar/context check runs again on the draft.
7. **Export** → ATS-safe single-column PDF and DOCX.

## Rules
- English only (internal/lang). Other languages are rejected at job import and resume import.
- AI never invents facts (CLAUDE.md #4): tailoring selects/rephrases verified evidence; the server drops
  any bullet without a valid source.
- Scraping is a single, user-initiated fetch of a public page the user pasted, with an SSRF guard, size and
  time limits and an honest User-Agent. Sites whose terms forbid automated access (LinkedIn, Indeed,
  Glassdoor) are not fetched: the user pastes the text instead (or later uses the browser extension,
  which reads the page the user already has open). No crawling, no logins, no auto-apply (ADR-0002).
- Free built-in AI with a daily cap; bring-your-own key for everyone (ADR-0008).

## Build order
1. Go live: real app (Go API + web) on a new Vercel project with Clerk, Neon, Workers AI.
2. Job URL import (JSON-LD JobPosting, Greenhouse/Lever/Ashby public APIs, readable-text fallback + AI).
3. Resume import (PDF, DOCX, LinkedIn PDF, paste) → unverified evidence.
4. Resume check + ATS score + tailoring with sources.
5. PDF + DOCX export.
