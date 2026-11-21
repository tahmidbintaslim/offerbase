const input = document.getElementById("appUrl");
const status = document.getElementById("status");
const { appUrl = "https://offerbase.tahmid.space" } = await chrome.storage.sync.get("appUrl");
input.value = appUrl;
document.getElementById("form").addEventListener("submit", async (e) => {
  e.preventDefault();
  await chrome.storage.sync.set({ appUrl: input.value.trim().replace(/\/$/, "") });
  status.textContent = "Saved.";
});
