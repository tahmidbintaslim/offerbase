// Pricing, FAQ, Privacy and Terms. Plain content pages on the public site layout.
import { Check } from "lucide-react";
import type { ReactNode } from "react";
import { Link } from "react-router";
import { cn } from "../lib/cn";
import { buttonClass } from "../ui/Button";
import { AuthLink } from "./AuthLink";
import { FAQS } from "./faqs";
import { SiteHero, SiteLayout } from "./SiteLayout";

const PLANS = [
  {
    name: "Free",
    price: "$0",
    note: "forever",
    blurb: "Everything you need to run your search, hosted by us.",
    items: ["Unlimited jobs and applications", "Board, table and stage history", "Notes on every job", "Evidence library", "Resume score against each posting", "Free AI (daily limit): match checks, tailored resumes, cover letters and interview prep", "Or bring your own AI key, no paywall", "Export and delete any time"],
    cta: ["/sign-up", "Start free"],
    featured: true,
  },
  {
    name: "Self-hosted",
    price: "$0",
    note: "open source",
    blurb: "The same app on your own computer or server.",
    items: ["Everything in Free", "Your data never leaves your machine", "One Docker command", "Apache-2.0 licence"],
    cta: ["/faq", "How it works"],
  },
  {
    name: "Pro",
    price: "Later",
    note: "pricing not final",
    blurb: "For heavy AI users who'd rather not manage a key.",
    items: ["Everything in Free", "Higher daily AI limits on stronger models", "File storage for resumes", "Priority support"],
    cta: null,
  },
] as const;

export function PricingPage() {
  return (
    <SiteLayout>
      <SiteHero eyebrow="Pricing" title="Free for the whole search. Really.">
        Tracking a job search shouldn't cost money when you're between jobs. The core of Offerbase is free and open source, with no job limit.
      </SiteHero>
      <section className="mx-auto grid max-w-6xl gap-5 px-5 pb-16 md:grid-cols-3">
        {PLANS.map((p) => (
          <article key={p.name} className={cn("card flex flex-col p-6", "featured" in p && "ring-2 ring-brand")}>
            <h2 className="text-xl font-extrabold">{p.name}</h2>
            <p className="mt-3">
              <span className="text-4xl font-extrabold">{p.price}</span> <span className="text-muted">{p.note}</span>
            </p>
            <p className="mt-2 text-muted">{p.blurb}</p>
            <ul className="mt-5 flex flex-1 flex-col gap-2">
              {p.items.map((i) => (
                <li key={i} className="flex gap-2">
                  <Check size={18} className="mt-0.5 shrink-0 text-offer" aria-hidden="true" />
                  {i}
                </li>
              ))}
            </ul>
            {p.cta ? (
              p.cta[0] === "/sign-up" ? (
                <AuthLink to="/sign-up" className={cn(buttonClass("primary"), "mt-6")}>
                  {p.cta[1]}
                </AuthLink>
              ) : (
                <Link to={p.cta[0]} className={cn(buttonClass("secondary"), "mt-6")}>
                  {p.cta[1]}
                </Link>
              )
            ) : (
              <p className="mt-6 rounded-xl bg-sunk px-4 py-2.5 text-center text-sm font-semibold text-muted">Not available yet</p>
            )}
          </article>
        ))}
      </section>
      <p className="mx-auto max-w-6xl px-5 pb-16 text-sm text-muted">There is no employer side. We will never charge recruiters for access to you.</p>
    </SiteLayout>
  );
}

export function FaqPage() {
  return (
    <SiteLayout>
      <SiteHero eyebrow="FAQ" title="Questions, answered plainly" />
      <section className="mx-auto flex max-w-3xl flex-col gap-3 px-5 pb-16">
        {FAQS.map(([q, a]) => (
          <details key={q} className="card p-5">
            <summary className="font-bold">{q}</summary>
            <p className="mt-2 text-muted">{a}</p>
          </details>
        ))}
      </section>
    </SiteLayout>
  );
}

function Legal({ title, children }: { title: string; children: ReactNode }) {
  return (
    <SiteLayout>
      <SiteHero eyebrow="Legal" title={title}>
        Last updated 13 December 2026. This is a plain-language draft ahead of public launch and may change; it is not legal advice.
      </SiteHero>
      <article className="mx-auto max-w-3xl px-5 pb-16 [&_h2]:mb-2 [&_h2]:mt-8 [&_h2]:text-xl [&_h2]:font-extrabold [&_li]:ml-5 [&_li]:list-disc [&_p]:mb-3 [&_ul]:mb-3">
        {children}
      </article>
    </SiteLayout>
  );
}

export function PrivacyPage() {
  return (
    <Legal title="Privacy">
      <p>Offerbase exists to keep your job search yours. This page explains what the hosted version stores, why, and who helps us run it. Self-hosted installs send nothing to us.</p>
      <h2>What we store</h2>
      <ul>
        <li>Your account: email address and sign-in details (handled by our sign-in provider).</li>
        <li>What you put in: profile, evidence, jobs, applications, notes and contacts.</li>
        <li>Basic technical logs needed to keep the service running, without the content of your records.</li>
      </ul>
      <h2>What we never do</h2>
      <ul>
        <li>Sell or rent your data, or show ads.</li>
        <li>Give employers or recruiters access to you or your search.</li>
        <li>Use analytics, tracking scripts or tracking cookies inside the signed-in app.</li>
        <li>Send your data to an AI provider without you turning that on. When you do, the app tells you which provider receives it.</li>
      </ul>
      <h2>Who helps us run it</h2>
      <ul>
        <li>Clerk, for sign-in and account security.</li>
        <li>Neon, which hosts our PostgreSQL database.</li>
        <li>Cloudflare Workers AI, only when you run an action with Offerbase free AI. It receives that job description and your verified evidence.</li>
        <li>The AI provider you choose (Anthropic, OpenAI, OpenRouter, Groq, Together or Mistral), only when you use your own key. Your key stays in your browser; we pass it on per request and never store it.</li>
        <li>Our hosting provider, which serves the app.</li>
        <li>Cloudflare Web Analytics, on our public pages only (welcome, pricing, FAQ, privacy and terms). It counts visits and page speed without cookies and without identifying you, and it never runs inside the signed-in app.</li>
        <li>Sentry, which receives a technical report when the app crashes: the error, where in the code it happened, and your browser and device type. It gets no names, emails, cookies, resumes, notes, job details or form contents.</li>
        {import.meta.env.VITE_CLARITY_ID && (
          <li>Microsoft Clarity, on our public pages only (welcome, pricing, FAQ, privacy and terms). It records how visitors scroll and click so we can improve those pages, and may set its own cookies. It never runs inside the signed-in app.</li>
        )}
      </ul>
      <h2>Your controls</h2>
      <p>
        From Settings you can download all your data as a JSON file, or delete your account, which removes your records from our database straight away. Backups roll off within a short retention window.
      </p>
      <h2>Contact</h2>
      <p>A privacy contact address will be published here before public launch.</p>
    </Legal>
  );
}

export function TermsPage() {
  return (
    <Legal title="Terms of use">
      <h2>The short version</h2>
      <p>Use Offerbase to organise your own job search. Be honest, don't abuse the service, and remember you're responsible for what you send to employers.</p>
      <h2>Your content</h2>
      <p>You own everything you put into Offerbase. You give us only the permission needed to store and show it back to you. You can export or delete it at any time.</p>
      <h2>Acceptable use</h2>
      <ul>
        <li>Don't use Offerbase to send automated applications, scrape sites against their rules, or spam employers.</li>
        <li>Don't try to access other people's accounts or data, or disrupt the service.</li>
        <li>Don't store content you have no right to store.</li>
      </ul>
      <h2>AI features</h2>
      <p>AI suggestions are drafts. Check everything before you send it; you are responsible for the accuracy of your applications.</p>
      <h2>The service</h2>
      <p>The hosted version is provided as is while we're pre-launch. We may change or pause features, and we'll give notice before anything that affects your data. The open-source code is licensed separately under Apache-2.0.</p>
      <h2>Ending</h2>
      <p>You can stop using Offerbase and delete your account at any time. We may suspend accounts that break these terms.</p>
    </Legal>
  );
}
