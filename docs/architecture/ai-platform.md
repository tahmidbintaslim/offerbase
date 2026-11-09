# AI platform: profile, RAG, prompts, preparation and automation

## 1. Candidate profile = evidence store
The core data model is not "a resume". It is a set of **evidence items** the candidate owns:

| Item | Examples | Key fields |
|---|---|---|
| Role | Job, internship, volunteer | org, title, dates |
| Achievement | "Cut p95 latency 40%" | role_id, metric, context, verified_by_user |
| Project | OSS repo, side project | links, stack, outcome |
| Skill | Go, stakeholder mgmt | level, evidence_ids |
| Education / cert | | issuer, dates |
| Story | STAR story for interviews | situation, task, action, result, evidence_ids |

Every item has `owner_id`, `source` (typed by user / imported from resume / imported from JSON Resume),
and `verified_by_user`. **Only verified items may be used in generated output.**
Interchange: import/export **JSON Resume** schema plus a full native export.

## 2. Retrieval (RAG)
- **Postgres + pgvector** — no extra datastore. Hybrid search: full-text (tsvector) + vector similarity, merged by rank.
- Chunk = one evidence item (they are small; no arbitrary text chunking needed).
- Job descriptions are parsed into structured requirements (must-have / nice-to-have skills, seniority, location, comp).
- For each requirement, retrieve top-k evidence → fit score + gap list. Matching is explainable: show which evidence covers which requirement.
- Embeddings: pluggable (provider API or local, e.g. Ollama). Store model name + dims per vector so models can change.

## 3. Prompts we own
- Prompts live in-repo as versioned templates: `prompts/<task>/<version>.md` + JSON output schema.
- Tasks: `parse_job`, `match_fit`, `tailor_resume`, `cover_letter`, `screening_answers`, `interview_questions`,
  `mock_interview_feedback`, `classify_email_status`.
- Structured output only (JSON schema). Generated text references `evidence_ids`.
- **Grounding validator** (deterministic code, not another LLM): every bullet must cite ≥1 verified evidence id;
  numbers/dates/org names in the output must appear in the cited evidence. Fail → drop line and tell the user.
- **Evals:** `evals/<task>/*.yaml` golden cases incl. adversarial ones (job description says "must have 10 yrs Rust",
  candidate has 2 → output must not claim 10). Run in CI on prompt changes. Track pass rate per prompt version.
- Prompt-injection defence: job descriptions and emails are untrusted input; wrap as data, never as instructions;
  no tools are callable from content-derived text.

## 4. AI gateway
One Go module: `ai.Complete(ctx, task, input) (output, usage, err)`.
Providers: Anthropic (default), OpenAI-compatible endpoints, Ollama (local). Per-user keys, encrypted at rest.
Logs usage (tokens, cost, latency) — never prompt content. Per-user and per-task disable switches.

## 5. Candidate preparation
- **Tailored packet** per job: resume variant, cover letter, screening answers — all cited, all editable, diff vs master.
- **Interview prep:** likely questions from JD + role level; map each to the candidate's STAR stories; flag gaps with no story.
- **Mock interview:** text Q&A with rubric feedback (voice later).
- **Company brief:** from public sources the user provides/approves (no scraping of gated sites).
- **Post-interview log:** questions asked, self-rating, follow-ups → feeds future prep.

## 6. Automation: bulk apply, track, monitor (see ADR-0002)
| Capability | How | Human in loop |
|---|---|---|
| **Discover / monitor** | Company watchlist via public ATS job-board APIs (Greenhouse, Lever, Ashby; others by adapter), RSS, user-captured jobs | User picks companies & filters |
| **Rank** | Fit score + gaps on every new job; daily digest | — |
| **Batch prepare** | Select N jobs → AI builds a packet for each in a background queue | Review queue: approve / edit / skip each |
| **Apply** | Extension opens the application page and autofills from the approved packet | **User clicks submit** |
| **Track** | Extension records submission; opt-in email ingestion classifies replies (received, rejection, interview, offer) | User confirms status changes |
| **Follow up** | Reminders + drafted follow-up emails | User sends |
| **Monitor** | Detect closed postings, stale applications, upcoming interviews | — |

Not built: unattended submission, LinkedIn/Indeed automation, CAPTCHA bypass, scraping behind logins, mass messaging recruiters.
Guardrails: configurable daily cap on prepared packets; quality gate (fit score threshold + no ungrounded lines) before a packet enters the queue.

## 7. Background jobs
Postgres-backed queue (e.g. River for Go) for embeddings, packet generation, watchlist polling, email sync. No Redis for MVP.
