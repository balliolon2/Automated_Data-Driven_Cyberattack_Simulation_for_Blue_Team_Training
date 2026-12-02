export interface ScenarioProgressInput {
  mode: "active" | "completed";
  completedScenarios: number;
  maxScenarios?: number | null;
  currentScenarioNumber?: number | null;
  scenarioOrderNumber?: number | null;
}

export interface ComputedScenarioProgress {
  completed: number;
  max: number | null;
  hasValidMax: boolean;
  currentNumber: number;
  remaining: number | null;
  completedPercent: number;
  activeSegmentPercent: number;
  isOverCap: boolean;
  isQuotaReached: boolean;
  isHistoricalReview: boolean;
  orderNumber: number | null;
}

function clamp(value: number, min: number, max: number): number {
  return Math.min(max, Math.max(min, value));
}

function normalizeNonNegativeInt(value: number | null | undefined): number {
  if (typeof value !== "number" || !Number.isFinite(value)) {
    return 0;
  }
  return Math.max(0, Math.floor(value));
}

function normalizePositiveInt(
  value: number | null | undefined,
): number | null {
  if (typeof value !== "number" || !Number.isFinite(value) || value <= 0) {
    return null;
  }
  return Math.floor(value);
}

export function computeScenarioProgress(
  input: ScenarioProgressInput,
): ComputedScenarioProgress {
  const completed = normalizeNonNegativeInt(input.completedScenarios);
  const max = normalizePositiveInt(input.maxScenarios);
  const hasValidMax = max !== null;

  const explicitCurrent = normalizePositiveInt(input.currentScenarioNumber);
  const currentNumber = explicitCurrent ?? completed + 1;

  const orderNumber = normalizePositiveInt(input.scenarioOrderNumber);

  const remaining = hasValidMax ? Math.max(0, max - completed) : null;
  const isOverCap = hasValidMax && completed > max;
  const isQuotaReached = hasValidMax && completed >= max;

  const completedPercent = hasValidMax
    ? clamp((completed / max) * 100, 0, 100)
    : 0;
  const activeSegmentPercent =
    input.mode === "active" && hasValidMax && completed < max
      ? Math.min(100 - completedPercent, (1 / max) * 100)
      : 0;

  const isHistoricalReview =
    orderNumber !== null && orderNumber > 0 && orderNumber !== completed;

  return {
    completed,
    max,
    hasValidMax,
    currentNumber,
    remaining,
    completedPercent,
    activeSegmentPercent,
    isOverCap,
    isQuotaReached,
    isHistoricalReview,
    orderNumber,
  };
}
