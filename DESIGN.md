---
name: Offerbase
description: A candidate-owned career workspace, set as a passport you carry, with every application change pressed in as a dated ink stamp.
colors:
  cover-navy: "#1c2b4b"
  cover-raised: "#263962"
  cover-text: "#dfe5f1"
  cover-muted: "#a8b4cc"
  cover-focus: "#8fb4ff"
  foil-gold: "#d4b062"
  foil-ink: "#5c4512"
  security-paper: "#eef1f6"
  surface: "#ffffff"
  surface-sunk: "#f6f8fb"
  rule: "#d3dae6"
  rule-strong: "#b3bfd3"
  ink: "#141b2d"
  ink-muted: "#4c566d"
  link: "#24468a"
  primary: "#1c2b4b"
  primary-hover: "#2b3f6b"
  primary-text: "#ffffff"
  danger: "#a8352e"
  focus-amber: "#b8650a"
  selection: "#d9d0f2"
  ink-saved: "#4a5160"
  ink-applied: "#5a3e9e"
  ink-interviewing: "#146a80"
  ink-offer: "#2a7048"
  ink-rejected: "#a8352e"
  ink-withdrawn: "#646976"
typography:
  display:
    fontFamily: "Source Serif 4 Variable, Georgia, serif"
    fontSize: "2rem"
    fontWeight: 600
    lineHeight: 1.2
    letterSpacing: "-0.01em"
  headline:
    fontFamily: "Source Serif 4 Variable, Georgia, serif"
    fontSize: "1.3rem"
    fontWeight: 600
    lineHeight: 1.2
    letterSpacing: "-0.01em"
  title:
    fontFamily: "Source Serif 4 Variable, Georgia, serif"
    fontSize: "1.05rem"
    fontWeight: 600
    lineHeight: 1.2
    letterSpacing: "-0.01em"
  entry-title:
    fontFamily: "system-ui, -apple-system, Segoe UI, Roboto, Helvetica Neue, sans-serif"
    fontSize: "1rem"
    fontWeight: 650
  body:
    fontFamily: "system-ui, -apple-system, Segoe UI, Roboto, Helvetica Neue, sans-serif"
    fontSize: "15px"
    fontWeight: 400
    lineHeight: 1.55
    fontFeature: "tnum"
  label:
    fontFamily: "system-ui, -apple-system, Segoe UI, Roboto, Helvetica Neue, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 600
  caption:
    fontFamily: "Source Serif 4 Variable, Georgia, serif"
    fontSize: "0.8rem"
    fontWeight: 600
    letterSpacing: "0.1em"
    fontFeature: "lnum, tnum"
  stamp-label:
    fontFamily: "Source Serif 4 Variable, Georgia, serif"
    fontSize: "0.74rem"
    fontWeight: 700
    lineHeight: 1.15
    letterSpacing: "0.12em"
  stamp-count:
    fontFamily: "Source Serif 4 Variable, Georgia, serif"
    fontSize: "1.9rem"
    fontWeight: 600
    lineHeight: 1
    letterSpacing: "0em"
  wordmark:
    fontFamily: "Source Serif 4 Variable, Georgia, serif"
    fontSize: "1.05rem"
    fontWeight: 600
    letterSpacing: "0.22em"
rounded:
  stamp: "3px"
  sm: "6px"
  lg: "10px"
  full: "999px"
spacing:
  "1": "4px"
  "2": "8px"
  "3": "12px"
  "4": "16px"
  "5": "20px"
  "6": "24px"
  "8": "32px"
  "10": "40px"
  "12": "48px"
components:
  button-primary:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.primary-text}"
    rounded: "{rounded.sm}"
    padding: "8px 16px"
    height: "40px"
  button-primary-hover:
    backgroundColor: "{colors.primary-hover}"
  button-secondary:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.ink}"
    rounded: "{rounded.sm}"
    padding: "8px 16px"
    height: "40px"
  button-secondary-hover:
    backgroundColor: "{colors.surface-sunk}"
  button-danger:
    textColor: "{colors.danger}"
    rounded: "{rounded.sm}"
    padding: "8px 16px"
    height: "40px"
  input:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.ink}"
    typography: "{typography.body}"
    rounded: "{rounded.sm}"
    padding: "9px 12px"
    height: "40px"
  nav-item:
    textColor: "{colors.cover-text}"
    rounded: "{rounded.sm}"
    padding: "8px 12px"
    height: "40px"
  nav-item-active:
    backgroundColor: "{colors.cover-raised}"
    textColor: "{colors.primary-text}"
  panel:
    backgroundColor: "{colors.surface}"
    rounded: "{rounded.lg}"
    padding: "24px"
  tag:
    textColor: "{colors.ink-muted}"
    rounded: "4px"
    padding: "0 8px"
    height: "24px"
  stamp:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.ink-saved}"
    typography: "{typography.stamp-label}"
    rounded: "{rounded.stamp}"
    padding: "8px 14px"
    width: "7.5rem"
---

# Design System: Offerbase

## Overview

**Creative North Star: "Passport & Visas"**

Your career is a document you carry and own, not a feed you rent. The shell is a passport's navy cover; the work area is a cool security-paper page with a faint guilloche line pattern; each application is an entry in that document, and every status change is a dated ink stamp pressed into its pages. The world refuses the category default of a grey SaaS sidebar with one blue accent and coloured status pills.

The ambition is "distinct but calm": a real identity carried with the precision of a daily tool. Expression lives in a small number of details (the stamps, the seal, the serif captions, the guilloche ground) while everything a candidate works in (forms, lists, buttons) stays in a quiet system sans with standard controls. Density is moderate: ruled lists like lines in a document, generous page padding, one soft panel elevation.

Dark mode is a full remap, not an inversion: the cover deepens to near-black navy, the paper becomes ink-dark (#0d1322) with a dark guilloche, and every status ink lifts to a lighter tint of the same hue so stamps stay legible (values in `web/src/styles/tokens.css` and the sidecar's `darkValue`).

**Key Characteristics:**
- Navy passport-cover rail, security-paper work area with guilloche pattern, never cream.
- One ink per application status; status is always shown as a stamp, never a pill.
- Foil gold appears in exactly two places: the brand mark and the verified-evidence seal.
- Serif captions (Source Serif 4, self-hosted) for headings, dates and stamps; system sans for work.
- Standard, keyboard-complete web controls; strict CSP (no inline styles, self-hosted fonts and icons).

## Colors

A cool, document-like palette: navy cover, blue-grey security paper, and six saturated-but-sober printing inks reserved for status.

### Primary
- **Passport Cover Navy** (cover-navy, also `primary`): the shell rail, the sign-in cover, and the primary button. The same navy that binds the passport is the colour of the one action that matters on a screen.
- **Cover Raised Navy** (cover-raised): hover and active nav items and the rail's account divider.

### Secondary
- **Foil Gold** (foil-gold): the brand mark, the wordmark, and the rosette of the verified-evidence seal. Nothing else.
- **Foil Shadow Ink** (foil-ink): the ring and check drawn over the foil rosette.

### Tertiary: status inks
- **Graphite** (ink-saved): saved.
- **Visa Violet** (ink-applied): applied.
- **Entry Teal** (ink-interviewing): interviewing.
- **Approval Green** (ink-offer): offer.
- **Refusal Red** (ink-rejected): rejected; shares its value with `danger`.
- **Withdrawn Grey** (ink-withdrawn): withdrawn.

### Neutral
- **Security Paper** (security-paper): page ground, always tiled with the guilloche SVG (`guilloche-light.svg`, navy strokes at 10% opacity).
- **Page White** (surface): panels, entry lists, inputs, secondary buttons, stamp ground.
- **Sunk Paper** (surface-sunk): hover fill for secondary buttons, empty states.
- **Hairline Rule / Strong Rule** (rule, rule-strong): dividers between entries and panel borders; strong rule for control and tag outlines.
- **Document Ink / Faded Ink** (ink, ink-muted): body text and secondary text.
- **Link Blue** (link): text links and the caret.
- **Cover Text / Cover Muted / Cover Focus** (cover-text, cover-muted, cover-focus): text, icons and focus ring on the navy rail.
- **Focus Amber** (focus-amber): the 3px focus outline on paper.
- **Selection Lilac** (selection): text selection.

### Named Rules
**The Two Foils Rule.** Foil gold is reserved for the brand mark and the verified-evidence seal. It never marks a button, a status, a heading or a highlight. Its rarity is what makes "verified" mean something.

**The One Ink Per Status Rule.** Each application status owns exactly one ink, and that ink is used only for that status's stamp. Status inks are never used as fills, backgrounds or decorative accents.

**The Security Paper Rule.** The work-area ground is cool blue-grey paper with the guilloche pattern. Never cream, never flat white.

## Typography

**Display Font:** Source Serif 4 Variable (self-hosted via @fontsource-variable, with Georgia, serif)
**Body Font:** system-ui stack (system-ui, -apple-system, Segoe UI, Roboto, Helvetica Neue, sans-serif)
**Label/Mono Font:** none yet; dates and IDs use the serif caption style (see the deferred decision below).

**Character:** The serif reads like the printed captions of a passport's data page: firm, institutional, a little formal. The system sans does the daily work without competing. Numerals are tabular throughout.

### Hierarchy
- **Display** (600, 2rem, 1.2; 1.6rem under 860px): page titles, e.g. "Today". Balanced wrapping.
- **Headline** (600, 1.3rem, 1.2): section headings inside a page and panel headings.
- **Title** (600, 1.05rem, 1.2): small headings; tracker column headings sit at 1rem.
- **Entry title** (sans 650, 1rem): the name of a job or evidence item in a ruled list. Ink colour, underline only on hover.
- **Body** (400, 15px, 1.55): all working text, max 72ch.
- **Label** (600, 0.875rem): form labels and legends; small text at 0.8rem.
- **Caption** (serif 600, 0.8rem, 0.1em tracking, uppercase, lining tabular numerals, ink-muted): dates and IDs, e.g. the Today dateline and "Saved 12 Nov" on jobs.
- **Stamp label / Stamp count** (serif 700 0.74rem tracked 0.12em uppercase / serif 600 1.9rem): inside stamps only.
- **Wordmark** (serif 600, 1.05rem, 0.22em tracking, uppercase, foil): "OFFERBASE" in the rail; 1.6rem on the sign-in cover.

### Named Rules
**The Printed Caption Rule.** Serif is for things a passport would print: headings, dates, IDs, stamps and the wordmark. Anything the candidate types, clicks or scans as a list stays in the system sans.

**Deferred: the machine-readable zone.** The direction contract asks for dates and IDs in a mono face like a passport's MRZ. The build sets them in the serif caption style instead, pending owner approval of a mono font dependency. Until then, use the caption style; do not substitute a system monospace.

## Layout

A two-column app shell: a sticky 232px navy rail at left (brand at top, nav, account pinned to the bottom) and a work area padded 32px/40px/48px with a 1160px max width. The tracker opts out of the max width so the board can use every column. The rail colour runs the full page height.

Spacing is a 4px-based scale (4, 8, 12, 16, 20, 24, 32, 40, 48). Rhythm: 24px between panels and grid columns, 40px above a section heading, 16px stacks inside forms, 12px between controls in a row.

Today uses a 3fr/2fr two-column grid that collapses to one column under 1000px. The tracker is a horizontally scrolling board of columns at least 264px wide with proximity scroll-snap.

Under 860px the rail becomes a top bar: brand and sign-out on one row, the nav as a horizontally scrolling row beneath with a faded trailing edge; page padding drops to 24px/16px. Under 760px the sign-in cover stacks above the form. All layouts hold at 390px and 200% zoom.

## Elevation & Depth

Mostly flat paper with one soft lift. Panels and entry lists sit on the page with a single, low, cool-tinted ambient shadow plus a hairline border; nothing floats higher, nothing lifts on hover. In dark mode the shadow deepens to read against ink-dark paper.

### Shadow Vocabulary
- **Panel** (`box-shadow: 0 1px 2px rgba(20, 30, 60, 0.06), 0 2px 8px rgba(20, 30, 60, 0.05)`): panels and entry lists only.
- **Stamp double rule** (`box-shadow: inset 0 0 0 3px <ground>, inset 0 0 0 4px <ink>`): not elevation; the inset shadow draws the stamp's inner hairline inside its 2px border.

### Named Rules
**The Single Sheet Rule.** There is one elevation: a sheet lying on the page. Depth beyond that comes from the cover/paper contrast, not from more shadow.

## Shapes

Gently softened rectangles for working surfaces: 6px on controls, notices, fieldsets and nav items; 10px on panels, entry lists, the visa page and empty states; 4px on tags. Stamps are the one place shape varies on purpose: each status has its own anatomy, like stamps from different border posts.

- Saved: rectangle, 3px corners.
- Applied: rounded rectangle (10px), tilted 1.5deg.
- Interviewing: oval (999px), tilted -1deg.
- Offer: heavy 3px double rule, tilted 2.5deg.
- Rejected: rectangle, tilted 1.5deg.
- Withdrawn: dashed rule, tilted -1deg.

Empty states use a 1px dashed strong rule; unverified evidence shows an empty dashed 14px ring.

## Components

### Buttons
Quiet and standard, with one navy voice.
- **Shape:** gently softened (6px), 40px minimum height, 8px/16px padding, 600 weight, optional 18–20px leading icon.
- **Primary:** cover navy fill, white text. One per view at most, top right of the page head ("Save a job").
- **Secondary (default):** white fill, strong-rule border, ink text; hover darkens the border to faded ink and fills sunk paper.
- **Quiet:** transparent until hover. **Danger:** red text and red border on transparent. **Link:** underlined link-blue text, 24px target.
- **Hover / Focus:** 150ms background and border transitions on the out-expo ease; 3px amber focus outline, 2px offset. Disabled at 55% opacity.

### Chips (tags)
- **Style:** neutral outline only: 24px tall, 4px corners, strong-rule border, 0.75rem 600 faded-ink text, capitalised. Used for evidence kind. Never coloured; status is never a chip.

### Cards / Containers
- **Panels:** white, 10px corners, hairline border, the Panel shadow, 24px padding.
- **Entries:** lists are ruled entries in one white sheet (hairline between rows, 16px/20px row padding), not floating cards. A flat variant drops the sheet inside a panel.
- **Notices:** white, 6px, strong-rule border, 12px/16px padding. **Empty states:** sunk paper, dashed border, 32px/24px padding, muted text.

### Inputs / Fields
- **Style:** white field, strong-rule 1px border, 6px corners, 40px minimum height, 9px/12px padding; label above in 0.875rem 600; placeholder in faded ink.
- **Focus:** the shared 3px amber outline. Hover darkens the border to faded ink.
- **Error:** `aria-invalid` turns the border red; error text in red. Checkboxes are 20px with navy accent colour.

### Navigation
- **Rail:** navy cover. Items are 40px tall with a 20px Material Symbols icon and 500-weight sans label in cover text; icons in cover muted. Hover and active fill with cover-raised; active text and icon go white. Focus ring switches to cover focus blue on navy.
- **Mobile:** a horizontally scrolling row under the brand, trailing edge faded.

### Ink Stamp (signature)
The status of an application, always. A serif uppercase label in the status ink inside a 2px double-rule border (outer rule, 3px clear gap, inner hairline) on a white ground, rotated a few degrees. Variants carry a count (Today's stage row, 1.9rem numeral) or a date ("12 NOV 2026", day-month-year with a hairline above). A small variant serves boards and lists. When a status changes, the new stamp presses in once (scale 1.4 to 0.96 to 1 over 500ms, out-expo); reduced motion shows it static. The visible face is hidden from assistive tech; a single visually-hidden text node carries "Label (count) date".

### Visa Page (signature)
The place stamps are pressed: a white sheet tiled with the guilloche pattern, 10px corners, 24px padding, stamps wrapped with 24px/20px gaps. Today's stage counts and an application's status history both render as a visa page; in history, each stamp sits above a short muted note.

### Verified Seal (signature)
Verified evidence wears a 28px foil rosette with a foil-ink ring and check, followed by "Verified" in 0.8rem 600. Unverified evidence shows an empty dashed ring and "Not verified" in faded ink. The seal is earned, never decorative.

### Brand Mark
A foil seal: two concentric rings (the inner dotted), an O monogram and four compass ticks, 36px in the rail beside the tracked-caps wordmark.

## Do's and Don'ts

### Do:
- **Do** show every application status as an ink stamp in that status's ink, with the date when the status has one.
- **Do** keep foil gold to the brand mark and the verified seal (The Two Foils Rule).
- **Do** set dates and IDs in the serif caption style (0.8rem, 0.1em tracking, uppercase, tabular numerals) until a mono face is approved.
- **Do** lay lists out as ruled entries in one sheet; reach for a panel only to group a section.
- **Do** keep the work-area ground as security paper with the guilloche pattern, in both themes.
- **Do** self-host every font and icon, and take icons from Material Symbols Rounded as inline SVG paths.
- **Do** honour reduced motion: the stamp press is the only animation and it switches off.

### Don't:
- **Don't** use coloured pills or filled badges for status; status is a stamp.
- **Don't** use foil gold for buttons, highlights, headings or any status.
- **Don't** use a cream or warm paper ground.
- **Don't** build the shell as a grey SaaS sidebar with a single blue accent.
- **Don't** use purple gradients, sparkles or glassmorphism.
- **Don't** add a second elevation level or hover lift; panels stay on the single sheet.
- **Don't** imitate any competitor's or third-party brand's look.
