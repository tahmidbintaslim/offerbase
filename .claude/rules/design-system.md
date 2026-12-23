---
paths:
  - "web/src/**"
---
# Design system rules (Figma ↔ code)
Figma file: https://www.figma.com/design/SKTdwWId5N00gScBv8lrXy (pages: Screens, Components, Tokens, Screens · Nov 2026 archive). Radius: collection "Offerbase shape" (`radius/card` = `--radius-card`). Text styles and shadow styles mirror the code; see docs/HANDOVER.md.
- Figma variable `group/name` (collection "Offerbase colors", modes Light/Dark) = CSS `--color-name` in `web/src/styles/app.css` = Tailwind utility `bg-name` / `text-name` / `border-name`. Change a colour in both places in the same PR.
- Never hard-code hex values or use Tailwind's default palette (`bg-red-500`); only token utilities.
- Stage colour: `STAGE[status]` from `lib/stages.ts`, always beside the stage label.
- Components to reuse first: `ui/Button` (`buttonClass` for links), `components/Field` (`Field`, `TextArea`, `Select`), `ui/StageChip`, `ui/CompanyAvatar`, `ui/Logo`, `components/StateView`, `PageHead`, `components/ThemeToggle`.
- Icons: `lucide-react` only, `aria-hidden`, with a text label or `aria-label` on the control.
- Layout: content works at 390px; phones use the bottom tab bar, desktop the sidebar. Class `card` for panels; radius and shadow come from tokens.
- Dark mode: tokens switch under `[data-theme="dark"]`; don't write `dark:` colour overrides for token colours.
- CSP: no injected `<style>`, no data-URI assets, no third-party requests. Prefer native `<dialog>`/`<select>`.
- Implementing from Figma: read the frame with the Figma MCP (`get_design_context`), map its variables to the tokens above, and reuse the components listed; don't paste generated markup.
