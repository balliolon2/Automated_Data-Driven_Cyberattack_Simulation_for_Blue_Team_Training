import test from "node:test";
import assert from "node:assert/strict";
import { computeScenarioProgress } from "../src/lib/scenarioProgress.ts";

test("computeScenarioProgress handles Scenario 1 of 10 in active mode", () => {
  const got = computeScenarioProgress({
    mode: "active",
    completedScenarios: 0,
    maxScenarios: 10,
    currentScenarioNumber: 1,
  });
  assert.equal(got.completed, 0);
  assert.equal(got.max, 10);
  assert.equal(got.hasValidMax, true);
  assert.equal(got.currentNumber, 1);
  assert.equal(got.remaining, 10);
  assert.equal(got.completedPercent, 0);
  assert.equal(got.activeSegmentPercent, 10);
  assert.equal(got.isOverCap, false);
  assert.equal(got.isQuotaReached, false);
});

test("computeScenarioProgress handles mid-run Scenario 5 of 10 in active mode", () => {
  const got = computeScenarioProgress({
    mode: "active",
    completedScenarios: 4,
    maxScenarios: 10,
  });
  assert.equal(got.completed, 4);
  assert.equal(got.max, 10);
  assert.equal(got.currentNumber, 5);
  assert.equal(got.remaining, 6);
  assert.equal(got.completedPercent, 40);
  assert.equal(got.activeSegmentPercent, 10);
});

test("computeScenarioProgress handles completed mode without active segment", () => {
  const got = computeScenarioProgress({
    mode: "completed",
    completedScenarios: 4,
    maxScenarios: 10,
  });
  assert.equal(got.completedPercent, 40);
  assert.equal(got.activeSegmentPercent, 0);
  assert.equal(got.remaining, 6);
});

test("computeScenarioProgress preserves truthful over-cap numbers while clamping bar width to 100%", () => {
  const atCap = computeScenarioProgress({
    mode: "active",
    completedScenarios: 10,
    maxScenarios: 10,
  });
  assert.equal(atCap.currentNumber, 11);
  assert.equal(atCap.completedPercent, 100);
  assert.equal(atCap.activeSegmentPercent, 0);
  assert.equal(atCap.remaining, 0);
  assert.equal(atCap.isQuotaReached, true);
  assert.equal(atCap.isOverCap, false);

  const overCap = computeScenarioProgress({
    mode: "active",
    completedScenarios: 11,
    maxScenarios: 10,
  });
  assert.equal(overCap.completed, 11);
  assert.equal(overCap.currentNumber, 12);
  assert.equal(overCap.completedPercent, 100);
  assert.equal(overCap.activeSegmentPercent, 0);
  assert.equal(overCap.remaining, 0);
  assert.equal(overCap.isOverCap, true);
  assert.equal(overCap.isQuotaReached, true);
});

test("computeScenarioProgress never fabricates 15 when maxScenarios is missing or invalid", () => {
  for (const invalidMax of [null, undefined, 0, -5, Number.NaN]) {
    const got = computeScenarioProgress({
      mode: "active",
      completedScenarios: 3,
      maxScenarios: invalidMax,
    });
    assert.equal(got.hasValidMax, false);
    assert.equal(got.max, null);
    assert.equal(got.remaining, null);
    assert.equal(got.completedPercent, 0);
    assert.equal(got.activeSegmentPercent, 0);
    assert.equal(got.currentNumber, 4);
  }
});

test("computeScenarioProgress detects historical review only when order differs from completed", () => {
  const historical = computeScenarioProgress({
    mode: "completed",
    completedScenarios: 5,
    maxScenarios: 10,
    scenarioOrderNumber: 2,
  });
  assert.equal(historical.isHistoricalReview, true);
  assert.equal(historical.orderNumber, 2);

  const latest = computeScenarioProgress({
    mode: "completed",
    completedScenarios: 5,
    maxScenarios: 10,
    scenarioOrderNumber: 5,
  });
  assert.equal(latest.isHistoricalReview, false);
  assert.equal(latest.orderNumber, 5);
});
