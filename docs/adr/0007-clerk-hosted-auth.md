# ADR-0007: Clerk for hosted sign-in, local accounts for self-hosting

- Status: Accepted (owner request, 2026-11-17)
- Context: The hosted app needs production sign-in (social login, email verification, bot protection,
  MFA later) without us running an identity stack. Self-hosters must keep working with no third party.

## Decision
- If `OFFERBASE_CLERK_PUBLISHABLE_KEY` is set, the web app loads Clerk (lazy chunk) and the API accepts
  `Authorization: Bearer <Clerk session token>`. Otherwise only local password accounts and the
  `ob_session` cookie exist, and no Clerk code or request is ever loaded.
- The Go API verifies tokens itself: RS256 signature against the instance JWKS (cached, refetched at most
  once a minute on an unknown `kid`), `iss` derived from the publishable key, `exp`/`nbf` with 5 s skew,
  and `azp` against `OFFERBASE_CLERK_AUTHORIZED_PARTIES`. No Clerk secret key is needed by the server.
- The session token carries an `email` claim (instance config `session.claims`). First sign-in creates
  a local `users` row with `clerk_id`; all data stays owner-scoped by our own user id.
- An email already owned by a local password account is never linked automatically (409), preventing
  account takeover through an unverified identity.
- In Clerk mode the CSP is widened for Clerk's hosts, Cloudflare challenges and `style-src 'unsafe-inline'`
  (Clerk's components inject styles). Self-hosted mode keeps the strict CSP.

- Clerk instance settings (2026-11-18): Google and email-code sign-in; two-step verification with an
  authenticator app and backup codes (optional per user, managed in Settings → Sign-in and security);
  Clerk Billing off (the template had enabled sample plans). Clerk's own "Delete account" is hidden in the
  UI because ours deletes Offerbase data too.
- Live test: `npm run e2e:clerk` signs in a Clerk test user (`e2e+clerk_test@example.com`, code 424242)
  against the real development instance, saves a job through Bearer-token API calls, opens the security
  panel and signs out. It needs internet and is not part of the default suite.

## Consequences
- No new Go dependency; ~150 lines with tests (`internal/auth/clerk.go`).
- Account deletion deletes our data; the Clerk identity remains until the user deletes it in Clerk
  (follow-up: call Clerk's Backend API with a secret key once we host).
- Clerk app: "Offerbase" (`app_3MDUeNE0a7uAdXVFC0SBKC3h6lO`), development instance `wired-moth-4543`.
  A production instance needs a real domain (offerbase.tahmid.space) and DNS records.
