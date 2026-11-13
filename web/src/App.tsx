import { Route, Routes } from "react-router";
import { RequireAuth } from "./auth/AuthProvider";
import { SignIn } from "./auth/SignIn";
import { Layout } from "./components/Layout";
import { EvidencePage } from "./evidence/EvidencePage";
import { JobDetail } from "./jobs/JobDetail";
import { JobsPage } from "./jobs/JobsPage";
import { ProfilePage } from "./profile/ProfilePage";
import { SettingsPage } from "./settings/SettingsPage";
import { TodayPage } from "./today/TodayPage";
import { TrackerBoard } from "./tracker/TrackerBoard";

export function AppRoutes() {
  return (
    <Routes>
      <Route path="/sign-in" element={<SignIn />} />
      <Route element={<RequireAuth />}>
        <Route element={<Layout />}>
          <Route index element={<TodayPage />} />
          <Route path="jobs" element={<JobsPage />} />
          <Route path="jobs/:id" element={<JobDetail />} />
          <Route path="tracker" element={<TrackerBoard />} />
          <Route path="evidence" element={<EvidencePage />} />
          <Route path="profile" element={<ProfilePage />} />
          <Route path="settings" element={<SettingsPage />} />
          <Route path="*" element={<h1>Page not found</h1>} />
        </Route>
      </Route>
    </Routes>
  );
}
