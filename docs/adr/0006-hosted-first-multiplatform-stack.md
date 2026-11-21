# ADR-0006: Hosted-first, multi-platform stack
- **Status:** Accepted (owner, 2026-11-16)
- **Date:** 2026-11-13
- **Supersedes:** the "self-host first" part of ADR-0005; extends ADR-0001

## Context
Owner requires web (PWA), iOS/Android and macOS/Windows/Linux apps, use of connected services (Clerk and others),
and a fast path to build. Every competitor is zero-install; self-host-only limits reach.

## Decision
- One React + TypeScript + Vite UI (Tailwind, shadcn/ui) shared by all platforms.
- Web/PWA on Vercel; desktop via Tauri 2 (Rust); mobile via Capacitor.
- Keep the Go API and MCP server; host on Railway; Neon Postgres + pgvector.
- Clerk for sign-in (Go verifies Clerk JWTs); existing local accounts remain as the self-host mode.
- Tiptap (MIT) for notes; Resend, Sentry, Stripe (later); S3-compatible file storage.

## Consequences
- Hosted services add vendor dependence and cost beyond free tiers; self-hosting stays possible but is second-class.
- Three shells to release and test; kept thin over one shared build.
- Tauri mobile is revisited once its plugin ecosystem matures.
