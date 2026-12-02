import test from "node:test";
import assert from "node:assert/strict";
import {
  computeTrainingPresets,
  resolveInitialSetupSelection,
  validateAdminTrainingBounds,
  type LearnerTrainingConfig,
} from "../src/lib/trainingConfig.ts";

test("computeTrainingPresets enables 5, 10, 15 and marks 10 as default for standard 3..15 bounds", () => {
  const presets = computeTrainingPresets(3, 10, 15);
  assert.deepEqual(presets, [
    { value: 5, labelKey: "quick", enabled: true, isDefault: false },
    { value: 10, labelKey: "standard", enabled: true, isDefault: true },
    { value: 15, labelKey: "intensive", enabled: true, isDefault: false },
  ]);
});

test("computeTrainingPresets disables presets outside [min, max] when admin narrows bounds", () => {
  const presets = computeTrainingPresets(4, 8, 12);
  assert.deepEqual(presets, [
    { value: 5, labelKey: "quick", enabled: true, isDefault: false },
    { value: 10, labelKey: "standard", enabled: true, isDefault: false },
    { value: 15, labelKey: "intensive", enabled: false, isDefault: false },
  ]);
});

test("computeTrainingPresets disables presets outside [1, 5] and marks 5 default when matching", () => {
  const presets = computeTrainingPresets(1, 5, 5);
  assert.deepEqual(presets, [
    { value: 5, labelKey: "quick", enabled: true, isDefault: true },
    { value: 10, labelKey: "standard", enabled: false, isDefault: false },
    { value: 15, labelKey: "intensive", enabled: false, isDefault: false },
  ]);
});

test("validateAdminTrainingBounds validates 1..50 range and min <= default <= max", () => {
  assert.equal(validateAdminTrainingBounds(3, 10, 15), null);
  assert.equal(validateAdminTrainingBounds(1, 1, 50), null);
  assert.equal(validateAdminTrainingBounds(0, 10, 15), "range");
  assert.equal(validateAdminTrainingBounds(3, 10, 51), "range");
  assert.equal(validateAdminTrainingBounds(8, 5, 15), "order");
  assert.equal(validateAdminTrainingBounds(3, 16, 15), "order");
  assert.equal(validateAdminTrainingBounds(Number.NaN, 10, 15), "range");
});

test("resolveInitialSetupSelection falls back to first selectable track when default_training_level is coming soon", () => {
  const cfg: LearnerTrainingConfig = {
    training_level: null,
    selected_max_scenarios: 10,
    configured: false,
    locked: false,
    default_max_scenarios: 8,
    min_allowed_scenarios: 3,
    max_allowed_scenarios: 12,
    default_training_level: "beginner",
    presets: [],
    available_levels: [
      { level: "beginner", selectable: false, question_count: 0, reason: "coming_soon" },
      { level: "intermediate", selectable: false, question_count: 0, reason: "coming_soon" },
      { level: "advanced", selectable: true, question_count: 540 },
    ],
  };
  assert.deepEqual(resolveInitialSetupSelection(cfg), {
    level: "advanced",
    maxScenarios: 8,
  });
});
