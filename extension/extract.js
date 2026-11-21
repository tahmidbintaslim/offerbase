// Runs in the page the user is looking at, only when they click the toolbar button (activeTab).
// Must stay self-contained: Chrome serializes this one function into the page.
export function extractJob() {
  const clean = (s) => (s || "").replace(/ /g, " ").replace(/[ \t]+/g, " ").replace(/\n{3,}/g, "\n\n").trim();
  const htmlToText = (html) => {
    const doc = new DOMParser().parseFromString(String(html || ""), "text/html");
    doc.querySelectorAll("li").forEach((li) => li.prepend("• "));
    doc.querySelectorAll("br").forEach((br) => br.replaceWith("\n"));
    doc.querySelectorAll("p, div, li, h1, h2, h3, h4, ul, ol").forEach((el) => el.append("\n"));
    return clean(doc.body.textContent);
  };
  const text = (sel) => {
    for (const s of sel) {
      const el = document.querySelector(s);
      const t = clean(el?.innerText ?? el?.textContent); // jsdom has no innerText
      if (t) return t;
    }
    return "";
  };
  const out = { url: location.href, title: "", company: "", location: "", description: "" };

  // 1. schema.org JobPosting (most career sites and ATSs publish it).
  const postings = [];
  const visit = (n) => {
    if (!n || typeof n !== "object") return;
    if (Array.isArray(n)) return n.forEach(visit);
    const t = n["@type"];
    if (t === "JobPosting" || (Array.isArray(t) && t.includes("JobPosting"))) postings.push(n);
    if (n["@graph"]) visit(n["@graph"]);
  };
  document.querySelectorAll('script[type="application/ld+json"]').forEach((s) => {
    try {
      visit(JSON.parse(s.textContent));
    } catch {
      // ignore malformed blocks
    }
  });
  const jp = postings[0];
  if (jp) {
    out.title = clean(jp.title);
    const org = Array.isArray(jp.hiringOrganization) ? jp.hiringOrganization[0] : jp.hiringOrganization;
    out.company = clean(typeof org === "string" ? org : org?.name);
    const loc = Array.isArray(jp.jobLocation) ? jp.jobLocation[0] : jp.jobLocation;
    const a = loc?.address || {};
    out.location = clean([a.addressLocality, a.addressRegion, a.addressCountry?.name ?? a.addressCountry].filter((x) => typeof x === "string" && x).join(", "));
    if (!out.location && jp.jobLocationType === "TELECOMMUTE") out.location = "Remote";
    out.description = htmlToText(jp.description);
  }

  // 2. Well-known job boards' page layout (the page the user already has open).
  out.title ||= text([".job-details-jobs-unified-top-card__job-title", ".top-card-layout__title", "h1.jobsearch-JobInfoHeader-title", '[data-testid="jobsearch-JobInfoHeader-title"]', "h1"]);
  out.company ||= text([".job-details-jobs-unified-top-card__company-name", ".topcard__org-name-link", '[data-testid="inlineHeader-companyName"]', '[data-company-name="true"]', '[class*="EmployerProfile_employerName"]']);
  out.location ||= text([".job-details-jobs-unified-top-card__bullet", ".topcard__flavor--bullet", '[data-testid="inlineHeader-companyLocation"]', '[data-testid="job-location"]']);
  out.description ||= text(["#job-details", ".jobs-description__content", ".show-more-less-html__markup", "#jobDescriptionText", '[class*="JobDetails_jobDescription"]']);

  // 3. Whatever the user selected, else the page's main text.
  const selected = clean(window.getSelection?.().toString());
  if (selected.length > 80) out.description = selected;
  out.description ||= text(["main", "article", "[role=main]"]);
  out.title ||= clean(document.title);
  out.company ||= clean(document.querySelector('meta[property="og:site_name"]')?.content);

  out.title = out.title.slice(0, 200);
  out.company = out.company.slice(0, 200);
  out.location = out.location.slice(0, 200);
  out.description = out.description.slice(0, 20000);
  return out;
}
