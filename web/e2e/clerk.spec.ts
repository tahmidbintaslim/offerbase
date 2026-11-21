import { expect, test } from "@playwright/test";

// A Clerk test user (+clerk_test addresses accept the fixed code 424242 and never send email).
const EMAIL = process.env.CLERK_E2E_EMAIL ?? "e2e+clerk_test@example.com";

test("hosted sign-in with Clerk: email code → app → API with Bearer token → security panel → sign out", async ({ page }) => {
  const problems: string[] = [];
  // Clerk's own Cloudflare iframe logs CSP noise from its own policy; we only fail on our page's errors.
  page.on("pageerror", (e) => problems.push(e.message));
  page.on("console", (m) => m.type() === "error" && /Content Security Policy/.test(m.text()) && !/challenges\.cloudflare\.com/.test(m.text()) && problems.push(m.text().slice(0, 200)));

  await page.goto("/sign-in");
  await page.getByLabel(/email address/i).fill(EMAIL);
  await page.getByRole("button", { name: "Continue", exact: true }).click();
  const code = page.getByRole("textbox").first();
  await expect(code).toBeVisible({ timeout: 20_000 });
  await code.click();
  await page.keyboard.type("424242");

  // Landing in the app proves Go accepted the Clerk token on /api/me and provisioned the user.
  await expect(page.getByRole("navigation", { name: "Main" }).first()).toBeVisible({ timeout: 30_000 });
  const me = await page.evaluate(async () => {
    const r = await fetch("/api/me");
    return r.status;
  });
  expect(me, "no cookie session exists in Clerk mode, so a bare fetch must be rejected").toBe(401);

  // A write through the app's client (Bearer token) works.
  await page.goto("/tracker?new=1");
  const title = `Clerk E2E ${Date.now()}`;
  await page.getByLabel("Job title").fill(title);
  await page.getByLabel("Company").fill("Initech");
  await page.getByRole("button", { name: "Save job" }).click();
  await expect(page.getByText(title).first()).toBeVisible();

  await page.goto("/settings");
  await expect(page.getByRole("heading", { name: "Sign-in and security" })).toBeVisible();
  await page.getByRole("button", { name: /security/i }).first().click();
  await expect(page.getByText(/two-step verification/i).first()).toBeVisible({ timeout: 15_000 });

  await page.getByRole("button", { name: "Sign out" }).first().click();
  await expect(page.getByRole("heading", { name: /Your whole job search/ })).toBeVisible({ timeout: 15_000 });
  expect(problems).toEqual([]);
});
