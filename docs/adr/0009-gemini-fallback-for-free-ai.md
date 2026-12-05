# ADR-0009: Keep the free built-in AI on Workers AI

- Status: Proposed in PR #5; supersedes the automatic Gemini fallback proposed earlier in the PR.
- Context: the free Workers AI allowance is shared with another project and can be depleted. The application sends résumé text and other personal content to its built-in provider. Google's unpaid-service terms direct developers not to submit personal, sensitive, or confidential information.

## Decision

- The built-in free AI uses Cloudflare Workers AI only. When Workers AI is at capacity, return the existing capacity message and refund the failed action's daily use.
- Do not read Gemini credentials for built-in requests. There is no Gemini-only mode or automatic fallback from app content. Explicit bring-your-own-key workflows are unchanged.
- Keep the one retry after an upstream 503. Test routing with mock providers and synthetic input; do not send real résumés to an unpaid model for evaluation.

## Consequences

Free built-in AI can be temporarily unavailable when account quota is depleted. Evaluate cheaper Workers AI models with the replay harness before changing the default. A future fallback needs a separate decision and proof that its data handling and provider terms match the content it receives.
