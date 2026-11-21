import { fireEvent, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { extractJob } from "../../../extension/extract.js";
import { ME, mockApi, renderApp } from "./render";

const page = (html: string) => (document.body.innerHTML = html);
afterEach(() => {
  document.body.innerHTML = "";
  document.head.innerHTML = "";
  window.getSelection()?.removeAllRanges();
});

describe("Save to Offerbase extension: reading the open page", () => {
  it("reads schema.org JobPosting, including @graph and nested organisation/location", () => {
    page(`<script type="application/ld+json">${JSON.stringify({ "@context": "https://schema.org", "@graph": [
      { "@type": "WebPage", name: "x" },
      { "@type": "JobPosting", title: "Senior Go Engineer", hiringOrganization: { "@type": "Organization", name: "Globex" },
        jobLocation: { address: { addressLocality: "Berlin", addressCountry: "DE" } },
        description: "<p>We build payments.</p><ul><li>Go</li><li>PostgreSQL</li></ul>" },
    ] })}</script><h1>Ignored heading</h1>`);
    const j = extractJob();
    expect(j).toMatchObject({ title: "Senior Go Engineer", company: "Globex", location: "Berlin, DE" });
    expect(j.description).toContain("We build payments.");
    expect(j.description).toContain("• Go");
  });

  it("reads a LinkedIn-style job page the user has open (no structured data)", () => {
    page(`<h1 class="top-card-layout__title">Platform Engineer</h1>
      <a class="topcard__org-name-link">Initech</a>
      <span class="topcard__flavor--bullet">Remote</span>
      <div class="show-more-less-html__markup">Run Kubernetes clusters and mentor engineers on the platform team.</div>`);
    expect(extractJob()).toMatchObject({ title: "Platform Engineer", company: "Initech", location: "Remote", description: "Run Kubernetes clusters and mentor engineers on the platform team." });
  });

  it("uses the user's text selection on any other page", () => {
    document.title = "Careers | Hooli";
    page(`<main><p id="d">Hooli is hiring a data engineer to build pipelines in Python and SQL for our analytics team, working closely with product.</p><p>Footer</p></main>`);
    const range = document.createRange();
    range.selectNodeContents(document.getElementById("d")!);
    window.getSelection()!.addRange(range);
    const j = extractJob();
    expect(j.title).toBe("Careers | Hooli");
    expect(j.description).toMatch(/^Hooli is hiring a data engineer/);
    expect(j.description).not.toContain("Footer");
  });
});

describe("Save to Offerbase extension: arriving in the app", () => {
  it("opens Add job pre-filled for the user to review", async () => {
    sessionStorage.setItem("offerbase-import", JSON.stringify({ title: "Senior Go Engineer", company: "Globex", url: "https://globex.example/jobs/1", location: "Berlin", description: "We build payments." }));
    mockApi(({ path }) => (path === "/api/me" ? [200, ME] : path === "/api/jobs" || path === "/api/applications" ? [200, []] : undefined));
    renderApp("/tracker");
    const titleField = (await screen.findByLabelText("Job title")) as HTMLInputElement;
    await waitFor(() => expect(titleField.value).toBe("Senior Go Engineer"));
    expect((screen.getByLabelText("Company") as HTMLInputElement).value).toBe("Globex");
    expect((screen.getByLabelText("Description") as HTMLTextAreaElement).value).toBe("We build payments.");
    expect(sessionStorage.getItem("offerbase-import")).toBeNull(); // used once
    fireEvent.click(screen.getByRole("button", { name: "Cancel" }));
  });
});
