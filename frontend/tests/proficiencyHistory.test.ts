import { describe, it } from "node:test";
import assert from "node:assert/strict";
import {
  CANONICAL_DOMAIN_IDS,
  DOMAIN_CHART_COLORS,
  computeDeltaBarSegments,
  transformHistoryToChartRows,
  type ProficiencyHistoryStep,
} from "../src/lib/proficiencyHistory.ts";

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

describe("transformHistoryToChartRows", () => {
  it("exposes fixed 5-domain palette and flattens steps for Recharts", () => {
    assert.equal(CANONICAL_DOMAIN_IDS.length, 5);
    assert.equal(DOMAIN_CHART_COLORS.domain1, "#38bdf8");
    assert.equal(DOMAIN_CHART_COLORS.domain5, "#fb7185");

    const steps: ProficiencyHistoryStep[] = [
      {
        step_index: 0,
        event_type: "pre_test",
        label: "Pre-Test",
        session_id: "pre-1",
        recorded_at: "2026-12-02T08:00:00Z",
        domains: [
          { domain_id: "domain1", domain_name: "General Security Concepts", score_before: null, score_after: 50, delta: 0, threshold: 70, passed: false },
          { domain_id: "domain2", domain_name: "Threats, Vulnerabilities, and Mitigations", score_before: null, score_after: 60, delta: 0, threshold: 70, passed: false },
        ],
      },
      {
        step_index: 1,
        event_type: "scenario",
        label: "S1",
        session_id: "sim-1",
        scenario_id: "sc-1",
        scenario_title: "Phishing Triage",
        scenario_title_th: "คัดแยกฟิชชิ่ง",
        targeted_domain_id: "domain1",
        affected_domain_ids: ["domain1"],
        recorded_at: "2026-12-02T09:00:00Z",
        domains: [
          { domain_id: "domain1", domain_name: "General Security Concepts", score_before: 50, score_after: 65, delta: 15, threshold: 70, passed: false },
          { domain_id: "domain2", domain_name: "Threats, Vulnerabilities, and Mitigations", score_before: 60, score_after: 60, delta: 0, threshold: 70, passed: false },
        ],
      },
    ];

    const rows = transformHistoryToChartRows(steps);
    assert.equal(rows.length, 2);
    assert.equal(rows[0].label, "Pre-Test");
    assert.equal(rows[0].domain1, 50);
    assert.equal(rows[1].label, "S1");
    assert.equal(rows[1].domain1, 65);
    assert.equal(rows[1].step.scenario_title_th, "คัดแยกฟิชชิ่ง");
  });
});
