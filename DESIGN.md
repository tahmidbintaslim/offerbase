# Design system

The visual system is documented in [`docs/design/brand-guidelines.md`](docs/design/brand-guidelines.md); tokens live in
[`web/src/styles/app.css`](web/src/styles/app.css) (Tailwind v4 `@theme`, with a `[data-theme="dark"]` override).

Rules for code:
1. Use token utilities (`bg-surface`, `text-muted`, `bg-applied-soft`…); never hard-code colours.
2. Stage colour comes from `lib/stages.ts` (`STAGE[status]`), always next to the stage label.
3. Reuse `ui/Button`, `components/Field`, `ui/StageChip`, `ui/CompanyAvatar`, `components/StateView`, `PageHead` before writing new markup.
4. Every data view has loading, empty, error and success states.
5. No injected `<style>` tags or data-URI assets: the app ships a strict CSP. Prefer native elements (`<dialog>`, `<select>`).
6. Check 390px and dark mode before calling a screen done (`npm run e2e` fails on horizontal overflow).
