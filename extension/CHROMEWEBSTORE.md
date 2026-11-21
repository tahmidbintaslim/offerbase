# Chrome Web Store: Save to Offerbase

- **Status:** not submitted. Last updated 2026-11-20.
- **Version:** 0.1.0
- **Category:** Productivity

## Short description (≤132 chars)
Save the job posting you're viewing to your Offerbase job tracker in one click. Reads the page only when you click.

## Detailed description
Save to Offerbase adds a button to your toolbar. On any job posting (LinkedIn, Indeed, Glassdoor, company
career pages), click it and Offerbase opens with the job's title, company, location and description filled
in, ready for you to review and save to your tracker. On other pages, select the job text first.

- Reads only the tab you click on, only at the moment you click.
- Sends nothing to us or anyone else: the details are handed to your own Offerbase tab.
- Works with the hosted Offerbase app or your own self-hosted server (set the address in Options).

## Permissions justification
| Permission | Why |
|---|---|
| `activeTab` | To read the job posting on the tab where you clicked the button, only at that moment. No access to other tabs or sites. |
| `scripting` | To run the one-time reader on that tab after your click, which collects the title, company, location and description. |
| `storage` | To remember the Offerbase address you set in Options (for people who host their own Offerbase). |

No host permissions. No content scripts run automatically.

## Privacy and data use
- Data handled: the job posting text on the page you click (not personal data).
- Not collected, sold, or transmitted to the developer. It is passed to the user's own Offerbase tab via the URL fragment.
- No analytics, no remote code.
- Privacy policy: https://offerbase-app.vercel.app/privacy (must be live before submission).

## Assets still needed
- Icons 16/48/128 px (none bundled yet; Chrome shows a default).
- At least one 1280×800 screenshot.

## Version history
- 0.1.0 (2026-11-20): first version.
