export type TrainingDifficultyLevel = "beginner" | "intermediate" | "advanced";

export type TrainingPresetKey = "quick" | "standard" | "intensive";

export interface TrainingPresetState {
  value: number;
  labelKey: TrainingPresetKey;
  enabled: boolean;
  isDefault: boolean;
}

export interface AdminTrainingConfig {
  default_max_scenarios: number;
  min_allowed_scenarios: number;
  max_allowed_scenarios: number;
  default_training_level?: TrainingDifficultyLevel | null;
  updated_at: string;
  updated_by_nickname?: string | null;
}

const STANDARD_PRESETS: ReadonlyArray<{ value: number; labelKey: TrainingPresetKey }> = [
  { value: 5, labelKey: "quick" },
  { value: 10, labelKey: "standard" },
  { value: 15, labelKey: "intensive" },
];

export function computeTrainingPresets(
  minAllowed: number,
  defaultMax: number,
  maxAllowed: number,
): TrainingPresetState[] {
  return STANDARD_PRESETS.map((preset) => ({
    value: preset.value,
    labelKey: preset.labelKey,
    enabled: preset.value >= minAllowed && preset.value <= maxAllowed,
    isDefault: preset.value === defaultMax,
  }));
}

export function validateAdminTrainingBounds(
  minAllowed: number,
  defaultMax: number,
  maxAllowed: number,
): "range" | "order" | null {
  if (
    !Number.isInteger(minAllowed) ||
    !Number.isInteger(defaultMax) ||
    !Number.isInteger(maxAllowed) ||
    minAllowed < 1 ||
    maxAllowed > 50 ||
    defaultMax < 1 ||
    defaultMax > 50
  ) {
    return "range";
  }
  if (minAllowed > defaultMax || defaultMax > maxAllowed) {
    return "order";
  }
  return null;
}
