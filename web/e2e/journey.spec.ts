import { expect, test, type Page } from "@playwright/test";
import { startFakeAi } from "./fakeAi";

/** Fails if the page is wider than the viewport (horizontal scrolling). */
async function noOverflow(page: Page, where: string) {
  for (const width of [1280, 390]) {
    await page.setViewportSize({ width, height: 900 });
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
    expect(overflow, `${where} overflows at ${width}px`).toBeLessThanOrEqual(0);
  }
  await page.setViewportSize({ width: 1280, height: 900 });
}

const nav = (page: Page, name: string) => page.getByRole("navigation", { name: "Main" }).first().getByRole("link", { name, exact: true }).click();

test("core journey: landing → sign up → evidence → job → notes → move → export → delete", async ({ page }) => {
  const problems: string[] = [];
  page.on("console", (m) => m.type() === "error" && !/status of (401|422|503)/.test(m.text()) && !m.text().includes("401") && problems.push(m.text().slice(0, 200)));
  page.on("pageerror", (e) => problems.push(e.message));
  const email = `e2e-${Date.now()}@example.com`;

  await page.goto("/");
  await expect(page.getByRole("heading", { name: /Your whole job search/ })).toBeVisible();
  await noOverflow(page, "landing");
  for (const [path, heading] of [["/pricing", /Free for the whole search/], ["/faq", /Questions/], ["/privacy", "Privacy"], ["/terms", "Terms of use"]] as const) {
    await page.goto(path);
    await expect(page.getByRole("heading", { level: 1, name: heading })).toBeVisible();
    await noOverflow(page, path);
  }
  await page.goto("/welcome");
  await page.getByLabel("Stage for Staff Engineer at Initech").selectOption("interviewing");
  await expect(page.getByRole("region", { name: /Interviewing/ }).getByText("Staff Engineer")).toBeVisible();
  await page.getByRole("link", { name: /Start tracking free/ }).click();
  await expect(page.getByRole("heading", { name: "Create account" })).toBeVisible();
  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Password").fill("e2e-password-123");
  await page.getByRole("button", { name: "Create account" }).click();
  await expect(page.getByText("Welcome to Offerbase")).toBeVisible();
  await noOverflow(page, "home (empty)");

  await nav(page, "Profile");
  await page.getByLabel("Full name").fill("Ada Lovelace");
  await page.getByRole("button", { name: "Save profile" }).click();
  await expect(page.getByRole("status")).toHaveText("Saved");

  await nav(page, "Evidence");
  await page.getByLabel("Title").fill("Cut p95 latency 40%");
  await page.getByLabel("I confirm this is accurate (verified)").check();
  await page.getByRole("button", { name: "Add evidence" }).click();
  await expect(page.getByRole("heading", { name: "Cut p95 latency 40%" })).toBeVisible();
  await expect(page.getByText("Verified", { exact: true })).toBeVisible();
  await noOverflow(page, "evidence");

  await nav(page, "Tracker");
  await page.getByRole("button", { name: "Add job" }).click();
  await page.getByLabel("Paste a job link").fill("https://www.linkedin.com/jobs/view/123");
  await page.getByRole("button", { name: "Get job details" }).click();
  await expect(page.getByRole("alert")).toContainText("doesn't allow automated reading");
  await page.getByLabel("Job title").fill("Backend Engineer " + "x".repeat(150));
  await page.getByLabel("Company").fill("Acme" + "C".repeat(190)); // unbroken strings must not overflow
  await page.getByLabel("Posting link").fill("https://boards.greenhouse.io/acme/jobs/1");
  await page.getByLabel("Description").fill("Build APIs. ".repeat(200));
  await page.getByRole("button", { name: "Save job" }).click();
  await expect(page.getByRole("heading", { name: "Saved" })).toContainText("1");
  await noOverflow(page, "tracker board");

  // Theme toggle is real: dark, then back.
  await page.getByRole("radio", { name: "Dark theme" }).first().click();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  await page.getByRole("radio", { name: "Light theme" }).first().click();

  await page.getByRole("link", { name: /^Backend Engineer/ }).click();
  await expect(page.getByRole("button", { name: "Show more" })).toBeVisible();
  await noOverflow(page, "job page");
  const jobUrl = page.url();

  await page.getByRole("textbox", { name: "Notes" }).click();
  await page.keyboard.type("Ask about on-call rotation");
  await expect(page.getByRole("status").filter({ hasText: "Saved" })).toBeVisible();
  await page.getByLabel("Pay from").fill("150000");
  await page.getByLabel("Currency").fill("usd");
  const detailPath = "/api" + new URL(jobUrl).pathname;
  const [detailsSaved] = await Promise.all([
    page.waitForResponse((r) => r.request().method() === "PATCH" && new URL(r.url()).pathname === detailPath),
    page.getByRole("button", { name: "Save details" }).click(),
  ]);
  expect(detailsSaved.ok(), "job details were saved").toBe(true);
  const [stageSaved] = await Promise.all([
    page.waitForResponse((r) => r.request().method() === "POST" && new URL(r.url()).pathname === "/api/applications"),
    page.getByLabel("Stage", { exact: true }).selectOption("applied"),
  ]);
  expect(stageSaved.ok(), "first application was saved").toBe(true);
  // The initial History hint also contains "Applied"; require the actual event.
  await expect(page.getByRole("region", { name: "History" }).getByText("Applied", { exact: true })).toBeVisible();

  const next = page.getByRole("region", { name: "Next step" });
  await next.getByLabel("What will you do next?").fill("Email the recruiter");
  await next.getByLabel("By when").fill("2020-01-02");
  await next.getByRole("button", { name: "Save next step" }).click();
  await expect(next.getByText(/days overdue/)).toBeVisible();
  await nav(page, "Home");
  await expect(page.getByRole("region", { name: "Today" }).getByText("Email the recruiter")).toBeVisible();
  await noOverflow(page, "home with a due step");

  await page.goto(jobUrl); // deep-link reload is served by the SPA fallback
  await expect(page.getByText("Ask about on-call rotation")).toBeVisible();
  await expect(page.getByLabel("Stage", { exact: true })).toHaveValue("applied");
  await expect(page.getByLabel("Pay from")).toHaveValue("150000");
  await expect(page.getByLabel("Currency")).toHaveValue("USD");
  // AI match: the disclosure names the provider; this server has no Cloudflare token, so the API explains.
  await expect(page.getByText(/to Offerbase free AI/).first()).toBeVisible();
  await page.getByRole("button", { name: "Check my match" }).click();
  await expect(page.getByRole("alert").filter({ hasText: /isn't set up on this server/ })).toBeVisible();

  await nav(page, "Tracker");
  await noOverflow(page, "tracker board with a due step");
  // A card can be dropped anywhere in an empty column, not only near its heading.
  for (const [from, to] of [["Applied", "Interviewing"], ["Interviewing", "Applied"]]) {
    const grip = await page.getByRole("button", { name: /^Drag Backend Engineer/ }).boundingBox();
    const column = await page.getByRole("region", { name: new RegExp(`^${to}`) }).boundingBox();
    await page.mouse.move(grip!.x + 8, grip!.y + 8);
    await page.mouse.down();
    await page.mouse.move(column!.x + column!.width - 30, grip!.y + 260, { steps: 12 });
    await page.mouse.up();
    await expect(page.getByRole("region", { name: new RegExp(`^${to}`) }).getByRole("link", { name: /^Backend Engineer/ }), `dragged from ${from}`).toBeVisible();
  }
  await page.getByRole("tab", { name: "Table" }).click();
  await expect(page.getByRole("cell", { name: "USD 150k+" })).toBeVisible();
  await noOverflow(page, "tracker table");

  // Resume: a real Word upload through multipart, then the English-only rule on pasted text.
  await nav(page, "Resume");
  await page.getByLabel("Choose resume file").setInputFiles(new URL("./fixtures/resume.docx", import.meta.url).pathname);
  await expect(page.getByRole("heading", { name: "resume", exact: true })).toBeVisible();
  await expect(page.getByText(/Word · added/)).toBeVisible();
  await page.getByText("Show the text we read").click();
  await expect(page.getByText(/Cut the p95 latency of the payments API by 40%/)).toBeVisible();
  await page.getByRole("button", { name: "Add another" }).click();
  await page.getByRole("tab", { name: "Paste text" }).click();
  await page.getByLabel("Resume text").fill("Ich bin ein erfahrener Backend-Entwickler mit fünf Jahren Erfahrung in Go und Postgres. Ich habe zwölf Dienste migriert und vier Entwickler betreut, und ich übernehme gerne Verantwortung für zuverlässige Systeme im Zahlungsverkehr.");
  await page.getByRole("button", { name: "Save resume" }).click();
  await expect(page.getByRole("alert")).toContainText("English only");
  await noOverflow(page, "resume");

  // ATS score is rule-based, so the real server computes it here with no AI.
  await page.goto(jobUrl);
  await page.getByRole("button", { name: "Score my resume" }).click();
  await expect(page.getByText("out of 100")).toBeVisible();
  await expect(page.getByText("Keywords from the posting").first()).toBeVisible();
  await noOverflow(page, "job page with ATS");

  // AI features end to end through the real server, using "your own key" pointed at a local fake AI.
  const fakeAi = await startFakeAi(18099);
  await nav(page, "Settings");
  await page.getByLabel(/Your OpenAI-compatible key/).check();
  await page.getByLabel("Service").selectOption("custom");
  await page.getByLabel("Base URL").fill("http://localhost:18099/v1");
  await page.getByLabel("API key").fill("e2e-key");
  await page.goto(jobUrl);
  await expect(page.getByText(/to http:\/\/localhost:18099\/v1, using your key/).first()).toBeVisible();
  await page.getByRole("button", { name: "Check my match" }).click();
  await expect(page.getByText("67%")).toBeVisible(); // invented evidence id dropped: Kubernetes (nice-to-have) is a gap; must-haves count double
  await page.getByRole("button", { name: "Tailor my resume" }).click();
  const tailor = page.getByRole("region", { name: "Tailored resume" });
  await expect(tailor.getByText("• Cut p95 latency 40%")).toBeVisible();
  await expect(tailor.getByText("Founded Stripe")).toHaveCount(0);
  await expect(tailor.getByText(/Left out 1 AI line/)).toBeVisible();
  const pdf = page.waitForEvent("download");
  await tailor.getByRole("button", { name: "PDF" }).click();
  expect((await pdf).suggestedFilename()).toMatch(/\.pdf$/);
  const docx = page.waitForEvent("download");
  await tailor.getByRole("button", { name: "Word" }).click();
  expect((await docx).suggestedFilename()).toMatch(/\.docx$/);
  await noOverflow(page, "job page with tailoring");
  const prep = page.getByRole("region", { name: "Apply and prepare" });
  await prep.getByRole("button", { name: "Draft a cover letter" }).click();
  await expect(prep.getByText("Cut p95 latency 40%", { exact: true })).toBeVisible();
  await expect(prep.getByText(/tripled revenue/)).toHaveCount(0);
  await expect(prep.getByText(/Left out 1 paragraph/)).toBeVisible();
  await prep.getByRole("tab", { name: "Interview prep" }).click();
  await prep.getByRole("button", { name: "Prepare me" }).click();
  await expect(prep.getByText("Answer with: Cut p95 latency 40%")).toBeVisible();
  await expect(prep.getByText("No story in your evidence yet. Prepare one.")).toBeVisible();

  await nav(page, "Resume");
  const card = page.getByRole("article", { name: "resume" });
  await card.getByRole("button", { name: "Turn into evidence" }).click();
  await expect(card.getByText(/Added 1 item to your evidence as unconfirmed, and left out 1/)).toBeVisible();
  await card.getByRole("button", { name: "Check my writing" }).click();
  await expect(card.getByText("Migrated 12 services from Python to Go with zero downtime, alongside four engineers.")).toBeVisible();
  await expect(card.getByText("Add that it saved 300 hours")).toHaveCount(0);
  fakeAi.close();

  await nav(page, "Contacts");
  await page.getByRole("button", { name: "Add contact" }).click();
  await page.getByLabel("Name").fill("Lena Ortiz");
  await page.getByLabel("Related job").selectOption({ index: 1 });
  await page.getByRole("button", { name: "Save contact" }).click();
  await expect(page.getByRole("heading", { name: "Lena Ortiz" })).toBeVisible();
  await noOverflow(page, "contacts");

  await nav(page, "Insights");
  await expect(page.getByText("Applications sent")).toBeVisible();
  await noOverflow(page, "insights");

  const exported = await (await page.request.get("/api/export")).json();
  expect(exported.contacts[0].name).toBe("Lena Ortiz");
  expect(exported.jobs).toHaveLength(1);
  expect(exported.jobs[0].salary_min).toBe(150000);
  expect(JSON.stringify(exported.jobs[0].notes)).toContain("on-call rotation");
  expect(exported.applications[0].status).toBe("applied");
  expect(exported.applications[0]).toMatchObject({ next_step: "Email the recruiter", next_step_due: "2020-01-02" });

  await nav(page, "Settings");
  await page.getByLabel(`Type ${email} to confirm`).fill(email);
  await page.getByRole("button", { name: "Delete my account" }).click();
  await expect(page.getByRole("heading", { name: /Your whole job search/ })).toBeVisible();
  expect((await page.request.get("/api/me")).status()).toBe(401);

  expect(problems, "console errors (CSP or runtime)").toEqual([]);
});
