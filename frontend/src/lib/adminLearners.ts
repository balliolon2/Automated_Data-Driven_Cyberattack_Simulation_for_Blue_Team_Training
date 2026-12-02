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
