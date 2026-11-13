---
version: 1
slug: "web-src"
primary_target: "web/src"
related_targets: ["web/src/App.tsx"]
---

# Offerbase web app (signed-in app shell and all screens)

Scope: the authenticated web app (Today, Jobs, Job detail, Tracker, Evidence, Profile, Settings) and the sign-in screen. Mode: Operate.
Audience and job: technical job seekers first, anyone second; capture jobs fast, see what needs attention, keep verified evidence, follow each application's history.
Constraints: standard web controls; strict CSP (no inline styles/scripts, self-hosted fonts and icons); WCAG 2.2 AA; Material Symbols icons (Apache-2.0).

## Direction contract

THESIS: Your career is a document you carry and own, not a feed you rent. Each application is an entry in that document and every status change is a dated stamp in its pages. Refuses the category default: a grey SaaS sidebar with one blue accent and coloured pills.

OWN-WORLD: Passport navy cover as the shell rail, foil-gold for the brand mark and the evidence seal only. Work area is a cool security-paper ground with a faint guilloche line pattern, never cream. Status inks: violet (applied), teal (interviewing), green (offer), red (rejected), graphite (saved, withdrawn). Headings in a serif set like a passport's printed captions; UI in the system sans; dates and IDs in mono like the machine-readable zone.

STORY: The candidate sees what needs them today, captures a job in seconds, moves applications along, and trusts that every fact is theirs and verified.

FIRST VIEWPORT: Today screen. Navy rail at left (brand, nav, account at bottom). Work area: serif greeting, a row of stage counts set as large numerals each under its ink-coloured stamp label, then two columns: "Needs you" (applications quiet for 7+ days, next steps) and "Recently saved, not tracked"; an evidence-to-verify note. Primary action "Save a job" top right.

FORM: Passport & visas, my top-ranked grounded candidate (IMPECCABLE'S PICK, position 1 of 7). seed:0f27df2cde1fae2a. Signature move: status changes rendered as dated ink stamps (double rule, caps, slight angle) that press in when a status changes; history reads as a visa page of stamps. Verified evidence wears an embossed seal.

FINISH: unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance
