import { Navigate, Route, Routes } from "react-router";
import { RequireAuth } from "./auth/AuthProvider";
import { SignIn } from "./auth/SignIn";
import { Layout } from "./components/Layout";
import { ContactsPage } from "./contacts/ContactsPage";
import { EvidencePage } from "./evidence/EvidencePage";
import { InsightsPage } from "./insights/InsightsPage";
import { HomePage } from "./home/HomePage";
import { JobDetail } from "./jobs/JobDetail";
import { LandingPage } from "./landing/LandingPage";
import { FaqPage, PricingPage, PrivacyPage, TermsPage } from "./site/PublicPages";
import { ProfilePage } from "./profile/ProfilePage";
import { SettingsPage } from "./settings/SettingsPage";
import { TrackerPage } from "./tracker/TrackerPage";

export function AppRoutes() {
  return (
    <Routes>
      <Route path="/welcome" element={<LandingPage />} />
      <Route path="/pricing" element={<PricingPage />} />
      <Route path="/faq" element={<FaqPage />} />
      <Route path="/privacy" element={<PrivacyPage />} />
      <Route path="/terms" element={<TermsPage />} />
      <Route path="/sign-in" element={<SignIn />} />
      <Route path="/sign-up" element={<SignIn initialMode="signup" />} />
      <Route element={<RequireAuth />}>
        <Route element={<Layout />}>
          <Route index element={<HomePage />} />
          <Route path="tracker" element={<TrackerPage />} />
          <Route path="jobs" element={<Navigate to="/tracker?view=table" replace />} />
          <Route path="jobs/:id" element={<JobDetail />} />
          <Route path="evidence" element={<EvidencePage />} />
          <Route path="contacts" element={<ContactsPage />} />
          <Route path="insights" element={<InsightsPage />} />
          <Route path="profile" element={<ProfilePage />} />
          <Route path="settings" element={<SettingsPage />} />
          <Route path="*" element={<h1 className="text-2xl font-extrabold">Page not found</h1>} />
        </Route>
      </Route>
    </Routes>
  );
}
