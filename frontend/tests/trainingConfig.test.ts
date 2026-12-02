import test from "node:test";
import assert from "node:assert/strict";
import {
  computeTrainingPresets,
  validateAdminTrainingBounds,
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
