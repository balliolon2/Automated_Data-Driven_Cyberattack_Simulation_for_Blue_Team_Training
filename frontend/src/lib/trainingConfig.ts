export type TrainingDifficultyLevel = "beginner" | "intermediate" | "advanced";

export function getTrainingLevelLabel(
  level: TrainingDifficultyLevel,
  t: (key: string) => string,
): string {
  return t(`training.levels.${level}.label`);
}

export type TrainingPresetKey = "quick" | "standard" | "intensive";

export interface TrainingPresetState {
  value: number;
  labelKey: TrainingPresetKey;
  enabled: boolean;
  isDefault: boolean;
}

export interface TrainingPresetDTO {
  value: number;
  label_key: TrainingPresetKey;
  enabled: boolean;
  is_default: boolean;
}

export interface LevelAvailability {
  level: TrainingDifficultyLevel;
  selectable: boolean;
  question_count: number;
  reason?: string;
}

export type LevelUpReason = "pre_test_early_pass" | "post_test_completed" | "";

export interface LearnerTrainingConfig {
  training_level: TrainingDifficultyLevel | null;
  selected_max_scenarios: number;
  configured: boolean;
  locked: boolean;
  locked_at?: string | null;
  default_max_scenarios: number;
  min_allowed_scenarios: number;
  max_allowed_scenarios: number;
  default_training_level?: TrainingDifficultyLevel | null;
  presets: TrainingPresetDTO[];
  available_levels: LevelAvailability[];
  level_up_eligible?: boolean;
  next_training_level?: TrainingDifficultyLevel | "";
  level_up_reason?: LevelUpReason;
}

export interface LevelUpTrainingTrackResponse {
  previous_level: TrainingDifficultyLevel;
  training_level: TrainingDifficultyLevel;
  selected_max_scenarios: number;
  reason: LevelUpReason;
  transition_id: string;
  transitioned_at: string;
  abandoned_sessions: number;
}

export function resolveInitialSetupSelection(config: LearnerTrainingConfig): {
  level: TrainingDifficultyLevel;
  maxScenarios: number;
} {
  const selectableLevels = config.available_levels
    .filter((l) => l.selectable)
    .map((l) => l.level);

  let level: TrainingDifficultyLevel = selectableLevels[0] ?? "advanced";
  if (config.configured && config.training_level && selectableLevels.includes(config.training_level)) {
    level = config.training_level;
  } else if (
    config.default_training_level &&
    selectableLevels.includes(config.default_training_level)
  ) {
    level = config.default_training_level;
  }

  const rawMax = config.configured
    ? config.selected_max_scenarios
    : config.default_max_scenarios;
  const maxScenarios = Math.min(
    config.max_allowed_scenarios,
    Math.max(config.min_allowed_scenarios, rawMax),
  );

  return { level, maxScenarios };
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
