import { BrowserRouter as Router, Routes, Route } from "react-router-dom"
import { I18nProvider } from "./i18n/index.tsx"
import Layout from "./components/Layout"
import LandingPage from "./pages/LandingPage"
import LoginPage from "./pages/LoginPage"
import RegisterPage from "./pages/RegisterPage"
import VerifyEmailPage from "./pages/VerifyEmailPage"
import ProfilePage from "./pages/ProfilePage"
import AdminSpecialistsPage from "./pages/AdminSpecialistsPage"
import AdminLearnersPage from "./pages/AdminLearnersPage"
import AdminLearnerDetailPage from "./pages/AdminLearnerDetailPage"
import AdminEvaluationsPage from "./pages/AdminEvaluationsPage"
import AdminStatisticsPage from "./pages/AdminStatisticsPage"
import AdminNfrPage from "./pages/AdminNfrPage"
import AdminTrainingConfigPage from "./pages/AdminTrainingConfigPage"
import ExamPage from "./pages/ExamPage"
import ExamRedirectPage from "./pages/ExamRedirectPage"
import ExamReviewPage from "./pages/ExamReviewPage"
import LearnTheoryPage from "./pages/LearnTheoryPage"
import EvaluationPage from "./pages/EvaluationPage"
import SimulationPage from "./pages/SimulationPage"
import ScenarioResultPage from "./pages/ScenarioResultPage"
import SimulationCompletePage from "./pages/SimulationCompletePage"
import SpecialistReviewPage from "./pages/SpecialistReviewPage"
import DiscussionsFeedPage from "./pages/DiscussionsFeedPage"
import ThreadEditorPage from "./pages/ThreadEditorPage"
import ThreadDetailPage from "./pages/ThreadDetailPage"
import QuestionnairePage from "./pages/QuestionnairePage"

function App() {
  return (
    <I18nProvider>
      <Router>
        <Routes>
          <Route path="/" element={<Layout />}>
            <Route index element={<LandingPage />} />
            <Route path="login" element={<LoginPage />} />
            <Route path="register" element={<RegisterPage />} />
            <Route path="verify-email" element={<VerifyEmailPage />} />
            <Route path="profile" element={<ProfilePage />} />
            <Route path="admin/specialists" element={<AdminSpecialistsPage />} />
            <Route path="admin/learners" element={<AdminLearnersPage />} />
            <Route path="admin/learners/:id" element={<AdminLearnerDetailPage />} />
            <Route path="admin/evaluations" element={<AdminEvaluationsPage />} />
            <Route path="admin/evaluations/statistics" element={<AdminStatisticsPage />} />
            <Route path="admin/nfr" element={<AdminNfrPage />} />
            <Route path="admin/training-config" element={<AdminTrainingConfigPage />} />
            <Route path="specialist/reviews" element={<SpecialistReviewPage />} />
            <Route path="discussions" element={<DiscussionsFeedPage />} />
            <Route path="discussions/new" element={<ThreadEditorPage />} />
            <Route path="discussions/:id" element={<ThreadDetailPage />} />
            <Route path="discussions/:id/edit" element={<ThreadEditorPage />} />
            <Route path="exam" element={<ExamRedirectPage />} />
            <Route path="pre-test" element={<ExamPage key="pre" mode="pre" />} />
            <Route path="post-test" element={<ExamPage key="post" mode="post" />} />
            <Route path="exams/review/:sessionId" element={<ExamReviewPage />} />
            <Route path="learn" element={<LearnTheoryPage />} />
            <Route path="evaluation" element={<EvaluationPage />} />
            <Route path="questionnaire" element={<QuestionnairePage />} />
            <Route path="simulation" element={<SimulationPage />} />
            <Route path="simulation/result/:id" element={<ScenarioResultPage />} />
            <Route path="simulation/complete" element={<SimulationCompletePage />} />
          </Route>
        </Routes>
      </Router>
    </I18nProvider>
  )
}

export default App
