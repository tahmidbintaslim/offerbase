import { lazy, Suspense } from "react";
import { Navigate, Route, Routes } from "react-router";
import { GuessedSignedOut, RequireAuth } from "./auth/AuthProvider";
import { SignIn } from "./auth/SignIn";
import { Layout } from "./components/Layout";
import { HomePage } from "./home/HomePage";
import { LandingPage } from "./landing/LandingPage";
import { RouteTitle } from "./lib/title";
import { NotFound } from "./site/NotFound";

// Each page loads when first opened, so the landing page and home stay light.
const page = <K extends string>(load: () => Promise<Record<K, React.ComponentType>>, name: K) => lazy(() => load().then((m) => ({ default: m[name] })));
const ContactsPage = page(() => import("./contacts/ContactsPage"), "ContactsPage");
const EvidencePage = page(() => import("./evidence/EvidencePage"), "EvidencePage");
const InsightsPage = page(() => import("./insights/InsightsPage"), "InsightsPage");
const JobDetail = page(() => import("./jobs/JobDetail"), "JobDetail");
const ProfilePage = page(() => import("./profile/ProfilePage"), "ProfilePage");
const SettingsPage = page(() => import("./settings/SettingsPage"), "SettingsPage");
const ResumePage = page(() => import("./resume/ResumePage"), "ResumePage");
const TrackerPage = page(() => import("./tracker/TrackerPage"), "TrackerPage");
const FaqPage = page(() => import("./site/PublicPages"), "FaqPage");
const PricingPage = page(() => import("./site/PublicPages"), "PricingPage");
const PrivacyPage = page(() => import("./site/PublicPages"), "PrivacyPage");
const TermsPage = page(() => import("./site/PublicPages"), "TermsPage");

export function AppRoutes() {
  return (
    <Suspense fallback={<p className="p-6 text-muted">Loading…</p>}>
    <RouteTitle />
    <Routes>
      <Route path="/welcome" element={<GuessedSignedOut><LandingPage /></GuessedSignedOut>} />
      <Route path="/pricing" element={<PricingPage />} />
      <Route path="/faq" element={<FaqPage />} />
      <Route path="/privacy" element={<PrivacyPage />} />
      <Route path="/terms" element={<TermsPage />} />
      <Route path="/sign-in" element={<SignIn />} />
      <Route path="/sign-up" element={<SignIn initialMode="signup" />} />
      <Route path="*" element={<NotFound />} />
      <Route element={<RequireAuth />}>
        <Route element={<Layout />}>
          <Route index element={<HomePage />} />
          <Route path="tracker" element={<TrackerPage />} />
          <Route path="jobs" element={<Navigate to="/tracker?view=table" replace />} />
          <Route path="jobs/:id" element={<JobDetail />} />
          <Route path="resume" element={<ResumePage />} />
          <Route path="evidence" element={<EvidencePage />} />
          <Route path="contacts" element={<ContactsPage />} />
          <Route path="insights" element={<InsightsPage />} />
          <Route path="profile" element={<ProfilePage />} />
          <Route path="settings" element={<SettingsPage />} />
        </Route>
      </Route>
    </Routes>
    </Suspense>
  );
}
