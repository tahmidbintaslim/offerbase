# Save to Offerbase (browser extension)

One click saves the job posting you're looking at to your Offerbase tracker. Works on LinkedIn, Indeed,
Glassdoor, company career pages and any page where you select the job text first.

## How it works
1. Click the toolbar button on a job posting.
2. The extension reads that one page (structured job data, the job board's layout, or your text selection).
3. Offerbase opens with the **Add job** form pre-filled. You review it and click Save.

Nothing is read until you click, nothing runs in the background, and the job travels to Offerbase in the
link's `#` fragment, which browsers never send to any server. No account or key is stored in the extension.

## Install (development)
1. Open `chrome://extensions`, turn on **Developer mode**.
2. **Load unpacked** → choose this `extension/` folder.
3. Right-click the button → **Options** to set your Offerbase address if you self-host
   (default: https://offerbase-app.vercel.app).

## Test
- Extractor and pre-fill: `cd web && npm test` (`src/test/extension.test.tsx`).
- The extension loads in Chromium with its service worker and options page (checked with Playwright).
