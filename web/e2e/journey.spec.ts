import { expect, test, type Page } from "@playwright/test";

/** Fails if the page is wider than the viewport (horizontal scrolling). */
async function noOverflow(page: Page, where: string) {
  for (const width of [1280, 390]) {
    await page.setViewportSize({ width, height: 900 });
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
    expect(overflow, `${where} overflows at ${width}px`).toBeLessThanOrEqual(0);
  }
  await page.setViewportSize({ width: 1280, height: 900 });
}

test("core journey: sign up → evidence → job → track → export → delete", async ({ page }) => {
  const problems: string[] = [];
  page.on("console", (m) => m.type() === "error" && !m.text().includes("401") && problems.push(m.text()));
  page.on("pageerror", (e) => problems.push(e.message));
  const email = `e2e-${Date.now()}@example.com`;

  await page.goto("/");
  await expect(page.getByRole("heading", { name: "Sign in" })).toBeVisible();
  await page.getByRole("button", { name: "Create an account instead" }).click();
  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Password").fill("e2e-password-123");
  await page.getByRole("button", { name: "Create account" }).click();
  await expect(page.getByRole("heading", { name: "Today", exact: true })).toBeVisible();
  await expect(page.getByText("Start by saving a job")).toBeVisible();
  await noOverflow(page, "today (empty)");

  await page.getByRole("link", { name: "Profile" }).click();
  await page.getByLabel("Full name").fill("Ada Lovelace");
  await page.getByRole("button", { name: "Save profile" }).click();
  await expect(page.getByRole("status")).toHaveText("Saved");
  await noOverflow(page, "profile");

  await page.getByRole("link", { name: "Evidence", exact: true }).click();
  await page.getByLabel("Title").fill("Cut p95 latency 40%");
  await page.getByLabel("I confirm this is accurate (verified)").check();
  await page.getByRole("button", { name: "Add evidence" }).click();
  await expect(page.getByRole("heading", { name: "Cut p95 latency 40%" })).toBeVisible();
  await expect(page.locator(".seal")).toHaveText("Verified");
  await noOverflow(page, "evidence");

  await page.getByRole("link", { name: "Jobs", exact: true }).click();
  await page.getByLabel("Job title").fill("Backend Engineer " + "x".repeat(150));
  await page.getByLabel("Company").fill("Acme" + "C".repeat(190)); // unbroken string must not overflow
  await page.getByLabel("Posting URL (optional)").fill("https://boards.greenhouse.io/acme/jobs/1");
  await page.getByLabel("Description").fill("Build APIs. ".repeat(200));
  await page.getByRole("button", { name: "Save job" }).click();
  await expect(page.getByRole("status")).toBeVisible();
  await noOverflow(page, "jobs list");
  await page.getByRole("status").getByRole("link").click();
  await expect(page.getByRole("button", { name: "Show more" })).toBeVisible();
  await noOverflow(page, "job detail");
  const jobUrl = page.url();

  await page.getByRole("button", { name: "Track this job" }).click();
  await page.getByLabel("Application status").selectOption("applied");
  await page.getByRole("button", { name: "Update status" }).click();
  await expect(page.getByText(/Saved → Applied/)).toBeVisible();

  await page.goto(jobUrl); // deep-link reload is served by the SPA fallback
  await expect(page.getByLabel("Application status")).toHaveValue("applied");

  await page.getByRole("link", { name: "Tracker", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Applied (1)" })).toBeVisible();
  await noOverflow(page, "tracker");

  const exported = await (await page.request.get("/api/export")).json();
  expect(exported.jobs).toHaveLength(1);
  expect(exported.evidence[0].title).toBe("Cut p95 latency 40%");
  expect(exported.applications[0].status).toBe("applied");

  await page.getByRole("link", { name: "Settings" }).click();
  await page.getByLabel(`Type ${email} to confirm`).fill(email);
  await page.getByRole("button", { name: "Delete my account" }).click();
  await expect(page.getByRole("heading", { name: "Sign in" })).toBeVisible();
  expect((await page.request.get("/api/me")).status()).toBe(401);

  expect(problems, "console errors (CSP or runtime)").toEqual([]);
});
