import { describe, it } from "node:test";
import assert from "node:assert/strict";
import { computeDeltaBarSegments } from "../src/lib/proficiencyHistory.ts";

describe("computeDeltaBarSegments", () => {
  it("computes positive delta segments and transition text", () => {
    const seg = computeDeltaBarSegments(45.0, 52.0, 7.0);
    assert.equal(seg.hasDelta, true);
    assert.equal(seg.direction, "up");
    assert.equal(seg.baseWidthPct, 45);
    assert.equal(seg.deltaLeftPct, 45);
    assert.equal(seg.deltaWidthPct, 7);
    assert.equal(seg.beforeText, "45.0%");
    assert.equal(seg.afterText, "52.0%");
    assert.equal(seg.deltaText, "+7.0%");
  });

  it("computes negative delta segments and transition text", () => {
    const seg = computeDeltaBarSegments(60.0, 56.5, -3.5);
    assert.equal(seg.hasDelta, true);
    assert.equal(seg.direction, "down");
    assert.equal(seg.baseWidthPct, 56.5);
    assert.equal(seg.deltaLeftPct, 56.5);
    assert.equal(seg.deltaWidthPct, 3.5);
    assert.equal(seg.beforeText, "60.0%");
    assert.equal(seg.afterText, "56.5%");
    assert.equal(seg.deltaText, "-3.5%");
  });

  it("computes flat unchanged state when delta is zero", () => {
    const seg = computeDeltaBarSegments(70.0, 70.0, 0);
    assert.equal(seg.hasDelta, true);
    assert.equal(seg.direction, "flat");
    assert.equal(seg.baseWidthPct, 70);
    assert.equal(seg.deltaWidthPct, 0);
    assert.equal(seg.deltaText, "0.0%");
  });

  it("clamps out-of-range scores to [0, 100] and handles missing scoreBefore", () => {
    const clamped = computeDeltaBarSegments(95.0, 108.0, 13.0);
    assert.equal(clamped.baseWidthPct, 95);
    assert.equal(clamped.deltaLeftPct, 95);
    assert.equal(clamped.deltaWidthPct, 5);

    const noBefore = computeDeltaBarSegments(null, 64.2);
    assert.equal(noBefore.hasDelta, false);
    assert.equal(noBefore.direction, "flat");
    assert.equal(noBefore.baseWidthPct, 64.2);
  });
});
