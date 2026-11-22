# ADR-0009: Google Gemini as the fallback for the free built-in AI

- Status: Accepted (owner supplied the Gemini key and asked for it to be wired in, 2026-11-22)
- Context: the free Workers AI allowance (10,000 neurons a day per Cloudflare account) is shared with another of
  the owner's projects and was exhausted before any Offerbase call on 2026-11-22. Free tiers only (owner decision).

## Decision
- The built-in "Offerbase free AI" asks **Cloudflare Workers AI first** (it does not train on inputs) and, when that
  call fails, **Google Gemini** (`OFFERBASE_GEMINI_API_KEY` or `GEMINI_API_KEY`, optional `OFFERBASE_GEMINI_MODEL`,
  default `gemini-3.1-flash-lite`) through its OpenAI-compatible endpoint. With only the Gemini key set, Gemini
  answers alone. The per-user daily cap is unchanged.
- **Disclosure:** on Gemini's unpaid tier Google uses submitted content to improve its products and human
  reviewers may read it (Gemini API Additional Terms, read 2026-11-22). The app says so before every built-in AI
  action, in Settings, in the FAQ and on the Privacy page (`builtin_gemini` in `GET /api/ai/status`).
- Model choice by `internal/aieval` on 2026-11-22: `gemini-3.1-flash-lite` passed twice (46 grounded items from the
  test resume, backend match 100, unrelated sales job 0, 5 tailored bullets with none dropped, 3 letter paragraphs).
  `gemini-3.5-flash-lite`, `gemini-3.5-flash` and `gemini-3.8-flash` failed with 503 "high demand" or timeouts.
- A provider 503 is retried once after 2 seconds.

## Consequences
- This weakens "your data is never used for training" for built-in AI calls that fall back. Users who mind can
  bring their own key or turn AI off. Moving Offerbase to its own Cloudflare account, or a paid Gemini tier
  (no training), removes the trade-off.
- The stored model label names both models; it does not record which one answered.
- If the owner (the API customer) is in the EEA, Switzerland or the UK, Google applies its paid-tier data terms
  to the free tier, and the training caveat does not apply.
