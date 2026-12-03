export type LearnerStage =
  | "not_started"
  | "pre_test_done"
  | "training"
  | "post_test_done"
  | "questionnaire_done";

export type LearnerDifficultyLevel = "beginner" | "intermediate" | "advanced";

export type LearnerSortBy =
  | "created_at"
  | "last_login"
  | "nickname"
  | "difficulty_level"
  | "selected_max_scenarios"
  | "completed_scenarios"
  | "pre_test_score"
  | "post_test_score"
  | "learning_gain"
  | "average_proficiency"
  | "total_simulation_elapsed_sec";

export type SortDir = "asc" | "desc";

export interface AdminLearnerDomainScores {
  domain1: number | null;
  domain2: number | null;
  domain3: number | null;
  domain4: number | null;
  domain5: number | null;
}

export interface AdminLearnerRow {
  user_id: string;
  participant_code: string;
  nickname: string;
  email: string;
  email_verified: boolean;
  created_at: string;
  last_login: string | null;
  difficulty_level: LearnerDifficultyLevel | null;
  selected_max_scenarios: number;
  completed_scenarios: number;
  current_stage: LearnerStage;
  post_test_unlock_reason: string | null;
  questionnaire_submitted: boolean;
  pre_test_score: number | null;
  post_test_score: number | null;
  learning_gain: number | null;
  average_proficiency: number | null;
  domain_scores: AdminLearnerDomainScores;
  total_simulation_elapsed_sec: number;
}

export interface AdminLearnerSummary {
  total_learners: number;
  filtered_count: number;
  avg_learning_gain: number | null;
  learning_gain_sample_size: number;
  avg_completed_scenarios: number;
}

export interface AdminLearnerPagination {
  page: number;
  page_size: number;
  total_items: number;
  total_pages: number;
}

export interface AdminLearnersResponse {
  summary: AdminLearnerSummary;
  pagination: AdminLearnerPagination;
  items: AdminLearnerRow[];
}

export interface AdminLearnersFilterState {
  search: string;
  level: string;
  stage: string;
  minScenarios: string;
  maxScenarios: string;
  sortBy: LearnerSortBy;
  sortDir: SortDir;
  page: number;
  pageSize: number;
}

export function formatScorePct(value: number | null | undefined): string {
  if (value === null || value === undefined || Number.isNaN(value)) {
    return "—";
  }
  return `${value.toFixed(1)}%`;
}

export function formatLearningGain(value: number | null | undefined): string {
  if (value === null || value === undefined || Number.isNaN(value)) {
    return "—";
  }
  const sign = value > 0 ? "+" : "";
  return `${sign}${value.toFixed(1)}%`;
}

export function formatElapsedDuration(totalSeconds: number | null | undefined): string {
  if (!totalSeconds || totalSeconds <= 0) {
    return "0m 0s";
  }
  const sec = Math.floor(totalSeconds);
  const hours = Math.floor(sec / 3600);
  const minutes = Math.floor((sec % 3600) / 60);
  const seconds = sec % 60;
  if (hours > 0) {
    return `${hours}h ${minutes}m`;
  }
  return `${minutes}m ${seconds}s`;
}

export function isScenarioRangeValid(minRaw: string, maxRaw: string): boolean {
  const minTrim = minRaw.trim();
  const maxTrim = maxRaw.trim();
  if (!minTrim || !maxTrim) {
    return true;
  }
  const minVal = Number(minTrim);
  const maxVal = Number(maxTrim);
  if (!Number.isFinite(minVal) || !Number.isFinite(maxVal)) {
    return false;
  }
  return minVal <= maxVal;
}

export function buildAdminLearnersQueryParams(state: AdminLearnersFilterState): URLSearchParams {
  const params = new URLSearchParams();
  if (state.search.trim()) params.set("search", state.search.trim());
  if (state.level) params.set("level", state.level);
  if (state.stage) params.set("stage", state.stage);
  if (state.minScenarios.trim()) params.set("min_scenarios", state.minScenarios.trim());
  if (state.maxScenarios.trim()) params.set("max_scenarios", state.maxScenarios.trim());
  if (state.sortBy !== "created_at") params.set("sort_by", state.sortBy);
  if (state.sortDir !== "desc") params.set("sort_dir", state.sortDir);
  if (state.page > 1) params.set("page", String(state.page));
  if (state.pageSize !== 20) params.set("page_size", String(state.pageSize));
  return params;
}

export function buildAdminLearnersExportUrl(
  state: AdminLearnersFilterState,
  format: "csv" | "json",
): string {
  const params = buildAdminLearnersQueryParams({
    ...state,
    page: 1,
    pageSize: 20,
  });
  params.set("format", format);
  return `/api/admin/learners/export?${params.toString()}`;
}

export function extractDownloadFilename(
  contentDisposition: string | undefined,
  fallback: string,
): string {
  if (!contentDisposition) return fallback;
  const match = /filename="?([^";\n]+)"?/i.exec(contentDisposition);
  return match?.[1]?.trim() || fallback;
}

export interface AdminLearnerDomainScoreItem {
  domain_id: string;
  domain_name: string;
  total_count: number;
  correct_count: number;
  incorrect: number;
  unanswered: number;
  percentage: number;
  threshold: number;
  passed: boolean;
}

export interface AdminLearnerExamSummary {
  session_id: string;
  difficulty_level?: LearnerDifficultyLevel | string;
  score: number;
  correct_count: number;
  total_questions: number;
  time_spent_seconds: number | null;
  completed_at: string | null;
  unlock_reason?: string | null;
  domain_scores: AdminLearnerDomainScoreItem[];
}

export interface AdminLearnerDomainDelta {
  domain_id: string;
  domain_name: string;
  pre_percentage: number;
  post_percentage: number;
  delta: number;
}

export interface AdminLearnerCurrentDomain {
  domain_id: string;
  domain_name: string;
  proficiency_score: number;
  threshold: number;
  passed: boolean;
  scenarios_completed: number;
}

export interface AdminLearnerScenarioItem {
  step_index: number;
  session_id: string;
  scenario_id: string;
  scenario_title: string;
  scenario_title_th?: string;
  domain_id: string;
  domain_name: string;
  difficulty_level: LearnerDifficultyLevel | string;
  final_score: number | null;
  tp_fp_correct: boolean | null;
  expected_is_true_positive: boolean;
  tp_fp_verdict: string;
  total_actions: number;
  elapsed_seconds: number;
  completion_reason: string;
  completed_at: string | null;
}

export interface AdminLearnerLevelTransition {
  transition_id: string;
  from_level: LearnerDifficultyLevel | string;
  to_level: LearnerDifficultyLevel | string;
  reason: "pre_test_early_pass" | "post_test_completed" | string;
  previous_max_scenarios: number;
  new_max_scenarios: number;
  created_at: string;
}

export interface AdminLearnerHistoryResponse {
  learner: {
    user_id: string;
    participant_code: string;
    nickname: string;
    email: string;
    email_verified: boolean;
    created_at: string;
    last_login: string | null;
    difficulty_level: LearnerDifficultyLevel | null;
    selected_max_scenarios: number;
    completed_scenarios: number;
    current_stage: LearnerStage;
    post_test_unlock_reason: string | null;
    questionnaire_submitted: boolean;
    total_simulation_elapsed_sec: number;
  };
  exams: {
    pre_test: AdminLearnerExamSummary | null;
    post_test: AdminLearnerExamSummary | null;
    learning_gain: number | null;
    domain_deltas: AdminLearnerDomainDelta[];
  };
  current_proficiency: AdminLearnerCurrentDomain[];
  proficiency_history: {
    user_id: string;
    threshold: number;
    steps: import("./proficiencyHistory").ProficiencyHistoryStep[];
  };
  scenario_history: AdminLearnerScenarioItem[];
  level_transitions?: AdminLearnerLevelTransition[];
}
