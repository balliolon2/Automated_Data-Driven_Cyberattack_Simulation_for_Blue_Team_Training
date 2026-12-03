import type { LevelUpReason, TrainingDifficultyLevel } from "./trainingConfig";

export type PostTestUnlockReason =
  | "all_domains_passed"
  | "max_scenarios_reached"
  | "";

export interface SimulationStatusEligibilityInput {
  all_domains_passed?: boolean;
  completed_scenarios?: number;
  max_scenarios?: number;
  training_level?: string | null;
  needs_training?: boolean;
  post_test_eligible?: boolean;
  post_test_unlock_reason?: string;
  level_up_eligible?: boolean;
  next_training_level?: TrainingDifficultyLevel | "";
  level_up_reason?: LevelUpReason;
}

export interface ResolvedPostTestEligibility {
  eligible: boolean;
  unlockReason: PostTestUnlockReason;
  unlockedByCap: boolean;
  unlockedByMastery: boolean;
}

function normalizeUnlockReason(raw?: string): PostTestUnlockReason {
  if (raw === "all_domains_passed" || raw === "max_scenarios_reached") {
    return raw;
  }
  return "";
}

/**
 * Resolves Post-Test eligibility from server-owned status flags while preserving
 * a defensive fallback for older payloads that omit post_test_eligible.
 */
export function resolvePostTestEligibility(
  status: SimulationStatusEligibilityInput,
): ResolvedPostTestEligibility {
  const allPassed = Boolean(status.all_domains_passed);
  const completed = status.completed_scenarios ?? 0;
  const maxScenarios =
    typeof status.max_scenarios === "number" &&
    Number.isFinite(status.max_scenarios) &&
    status.max_scenarios > 0
      ? status.max_scenarios
      : 0;
  const capReached = maxScenarios > 0 && completed >= maxScenarios;

  const eligible =
    typeof status.post_test_eligible === "boolean"
      ? status.post_test_eligible
      : (allPassed && completed >= 1) || capReached || status.needs_training === false;

  let unlockReason = normalizeUnlockReason(status.post_test_unlock_reason);
  if (eligible && !unlockReason) {
    if (allPassed && completed >= 1) {
      unlockReason = "all_domains_passed";
    } else if (capReached) {
      unlockReason = "max_scenarios_reached";
    }
  }
  if (!eligible) {
    unlockReason = "";
  }

  return {
    eligible,
    unlockReason,
    unlockedByCap: eligible && unlockReason === "max_scenarios_reached",
    unlockedByMastery: eligible && unlockReason === "all_domains_passed",
  };
}

/**
 * Maps a POST /api/exams/post-test error into either active-session recovery or
 * an inline error display so failures never silently redirect.
 */
export function resolveStartPostTestErrorAction(
  err: unknown,
): "resume_active" | "show_error" {
  const maybe = err as {
    response?: { status?: number; data?: { code?: string } };
  } | null;
  if (
    maybe?.response?.status === 400 &&
    maybe?.response?.data?.code === "EXAM_SESSION_ACTIVE"
  ) {
    return "resume_active";
  }
  return "show_error";
}

export type EvaluationCtaMode = "training" | "start_post_test" | "view_summary";

export function resolveEvaluationCtaMode({
  eligible,
  hasCompletedPostTest,
}: {
  eligible: boolean;
  hasCompletedPostTest: boolean;
}): EvaluationCtaMode {
  if (!eligible) {
    return "training";
  }
  return hasCompletedPostTest ? "view_summary" : "start_post_test";
}

/**
 * Determines whether to display the non-blocking Early-Pass Pre-Test Level-Up
 * Coming Soon callout (5/5 domains >= 70% right after Pre-Test, before any Simulation).
 */
export function shouldShowPreTestLevelUpCallout({
  examType,
  domains,
  completedScenarios,
  trainingLevel,
}: {
  examType?: string;
  domains: ReadonlyArray<{ passed: boolean }>;
  completedScenarios?: number;
  trainingLevel?: string | null;
}): boolean {
  if (trainingLevel === "advanced") {
    return false;
  }
  if (examType !== undefined && examType !== "pre") {
    return false;
  }
  if (completedScenarios !== undefined && completedScenarios !== 0) {
    return false;
  }
  return domains.length >= 5 && domains.every((d) => d.passed);
}
