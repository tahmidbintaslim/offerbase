# ADR-0008: AI gateway — free built-in open model first, bring-your-own key for everyone

- Status: Accepted (owner decision, 2026-11-18)
- Context: AI features (job-description mapping, match score, later tailoring) must be usable by everyone
  for free, while anyone can use their own provider. Every free call costs us money unless it is capped.

## Decision
- **Default provider: "Offerbase free AI"** — an open-weights model on Cloudflare Workers AI, called by the
  Go server with our account token (`OFFERBASE_CF_ACCOUNT_ID`, `OFFERBASE_CF_AI_TOKEN`, optional
  `OFFERBASE_AI_BUILTIN_MODEL`). Capped per user per UTC day (`OFFERBASE_AI_DAILY_LIMIT`, default 20) in
  table `ai_usage`. Unset token = built-in AI unavailable (self-hosters bring their own).
- **Bring your own key, open to all, no paywall:** Anthropic, or any OpenAI-compatible API (OpenAI,
  OpenRouter, Groq, Together, Mistral). The key lives only in the user's browser (localStorage) and is
  sent per request in `X-AI-Key`; the server forwards it and never stores or logs it. BYO calls do not
  count against the daily cap.
- Custom base URLs (e.g. a local Ollama) only on self-hosted servers with
  `OFFERBASE_AI_ALLOW_CUSTOM_BASE_URL=true`; hosted servers accept a fixed allowlist, preventing SSRF.
- **Grounding:** the model only maps job requirements to the IDs of the candidate's *verified* evidence.
  The server drops any ID that is not the owner's verified evidence. The match score is computed by the
  server (matched requirements ÷ requirements), never taken from the model, so it is explainable.
- **Disclosure:** every AI action is user-initiated and the UI names the provider that will receive the
  job description and verified evidence before the click. AI can be turned off in Settings.

## Consequences
- No AI SDK dependencies: three small net/http clients.
- BYO keys don't follow the user across devices (by design for now; encrypted server-side storage later).
- Free-tier quality is lower than frontier models; users who care can switch to their own key in one step.
