import { BrowserRouter, Route, Routes } from "react-router";

import { RequireAuth } from "../auth/RequireAuth";
import { AdaptiveLayout } from "../layouts/AdaptiveLayout";
import { AppLayout } from "../layouts/AppLayout";
import { FocusLayout } from "../layouts/FocusLayout";
import { PublicLayout } from "../layouts/PublicLayout";
import { CheckEmailPage } from "../pages/CheckEmailPage";
import { ConfirmPage } from "../pages/ConfirmPage";
import { LandingPage } from "../pages/LandingPage";
import { PrivacyPage, TermsPage } from "../pages/LegalPages";
import { LearnPage } from "../pages/LearnPage";
import { LessonPage } from "../pages/LessonPage";
import { NotFoundPage } from "../pages/NotFoundPage";
import { ProgressPage } from "../pages/ProgressPage";
import { ReviewPage } from "../pages/ReviewPage";
import { SessionPage } from "../pages/SessionPage";
import { SettingsPage } from "../pages/SettingsPage";
import { SourcesPage } from "../pages/SourcesPage";
import { VerbDetailPage } from "../pages/VerbDetailPage";
import { VerbsPage } from "../pages/VerbsPage";

export function AppRouter() {
  return (
    <BrowserRouter>
      <Routes>
        <Route element={<PublicLayout />}>
          <Route index element={<LandingPage />} />
          <Route path="auth/check-email" element={<CheckEmailPage />} />
          <Route path="auth/confirm" element={<ConfirmPage />} />
        </Route>
        <Route element={<RequireAuth />}>
          <Route element={<AppLayout />}>
            <Route path="learn" element={<LearnPage />} />
            <Route path="review" element={<ReviewPage />} />
            <Route path="progress" element={<ProgressPage />} />
            <Route path="verbs" element={<VerbsPage />} />
            <Route path="verbs/:id" element={<VerbDetailPage />} />
            <Route path="settings" element={<SettingsPage />} />
          </Route>
          <Route element={<FocusLayout />}>
            <Route path="learn/lesson/:id" element={<LessonPage />} />
            <Route path="session/:id" element={<SessionPage />} />
          </Route>
        </Route>
        <Route element={<AdaptiveLayout />}>
          <Route path="sources" element={<SourcesPage />} />
          <Route path="privacy" element={<PrivacyPage />} />
          <Route path="terms" element={<TermsPage />} />
          <Route path="*" element={<NotFoundPage />} />
        </Route>
      </Routes>
    </BrowserRouter>
  );
}
