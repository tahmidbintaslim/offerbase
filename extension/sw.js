// Toolbar click → read the job on this tab → open Offerbase's "Add job" form, pre-filled, for the user to review.
import { extractJob } from "./extract.js";

const DEFAULT_APP = "https://offerbase-app.vercel.app";

chrome.action.onClicked.addListener(async (tab) => {
  const { appUrl = DEFAULT_APP } = await chrome.storage.sync.get("appUrl");
  const base = appUrl.replace(/\/$/, "");
  try {
    const [{ result }] = await chrome.scripting.executeScript({ target: { tabId: tab.id }, func: extractJob });
    // The job travels in the #fragment: browsers never send it to any server.
    await chrome.tabs.create({ url: `${base}/tracker#import=${encodeURIComponent(JSON.stringify(result))}` });
  } catch (err) {
    // Chrome's own pages and the Web Store can't be read; open an empty form instead.
    console.warn("Offerbase: couldn't read this page", err);
    await chrome.tabs.create({ url: `${base}/tracker?new=1` });
  }
});
