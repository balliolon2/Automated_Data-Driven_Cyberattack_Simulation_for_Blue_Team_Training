export interface DomainProficiencyDelta {
  domain_id: string;
  domain_name: string;
  score_before: number | null;
  score_after: number;
  delta: number;
  threshold: number;
  passed: boolean;
}

export interface ProficiencyHistoryStep {
  step_index: number;
  event_type: "pre_test" | "scenario" | string;
  label: string;
  session_id: string;
  scenario_id?: string;
  scenario_title?: string;
  scenario_title_th?: string;
  targeted_domain_id?: string;
  affected_domain_ids?: string[];
  recorded_at: string;
  domains: DomainProficiencyDelta[];
}

export interface ProficiencyHistoryResponse {
  user_id: string;
  threshold: number;
  steps: ProficiencyHistoryStep[];
}

export const CANONICAL_DOMAIN_IDS = [
  "domain1",
  "domain2",
  "domain3",
  "domain4",
  "domain5",
] as const;

export type CanonicalDomainId = (typeof CANONICAL_DOMAIN_IDS)[number];

export const DOMAIN_CHART_COLORS: Record<CanonicalDomainId, string> = {
  domain1: "#38bdf8", // Sky
  domain2: "#a78bfa", // Violet
  domain3: "#fbbf24", // Amber
  domain4: "#34d399", // Emerald
  domain5: "#fb7185", // Rose
};

export interface ProficiencyChartRow {
  step_index: number;
  label: string;
  domain1?: number;
  domain2?: number;
  domain3?: number;
  domain4?: number;
  domain5?: number;
  step: ProficiencyHistoryStep;
}

export function transformHistoryToChartRows(
  steps: ProficiencyHistoryStep[],
): ProficiencyChartRow[] {
  return steps.map((step) => {
    const row: ProficiencyChartRow = {
      step_index: step.step_index,
      label: step.label,
      step,
    };
    for (const domain of step.domains) {
      if (domain.domain_id === "domain1") row.domain1 = domain.score_after;
      if (domain.domain_id === "domain2") row.domain2 = domain.score_after;
      if (domain.domain_id === "domain3") row.domain3 = domain.score_after;
      if (domain.domain_id === "domain4") row.domain4 = domain.score_after;
      if (domain.domain_id === "domain5") row.domain5 = domain.score_after;
    }
    return row;
  });
}

export interface DeltaBarSegments {
  hasDelta: boolean;
  direction: "up" | "down" | "flat";
  baseWidthPct: number;
  deltaLeftPct: number;
  deltaWidthPct: number;
  beforeText: string;
  afterText: string;
  deltaText: string;
}

function clampPercent(value: number): number {
  if (!Number.isFinite(value)) return 0;
  return Math.min(100, Math.max(0, value));
}

export function computeDeltaBarSegments(
  scoreBefore: number | null | undefined,
  scoreAfter: number,
  explicitDelta?: number,
): DeltaBarSegments {
  const afterClamped = clampPercent(scoreAfter);
  const afterText = `${scoreAfter.toFixed(1)}%`;

  if (scoreBefore === null || scoreBefore === undefined || !Number.isFinite(scoreBefore)) {
    return {
      hasDelta: false,
      direction: "flat",
      baseWidthPct: afterClamped,
      deltaLeftPct: afterClamped,
      deltaWidthPct: 0,
      beforeText: afterText,
      afterText,
      deltaText: "0.0%",
    };
  }

  const beforeClamped = clampPercent(scoreBefore);
  const resolvedDelta =
    typeof explicitDelta === "number" && Number.isFinite(explicitDelta)
      ? explicitDelta
      : Math.round((scoreAfter - scoreBefore) * 100) / 100;

  const beforeText = `${scoreBefore.toFixed(1)}%`;

  if (resolvedDelta > 0.005) {
    return {
      hasDelta: true,
      direction: "up",
      baseWidthPct: beforeClamped,
      deltaLeftPct: beforeClamped,
      deltaWidthPct: Math.max(0, afterClamped - beforeClamped),
      beforeText,
      afterText,
      deltaText: `+${resolvedDelta.toFixed(1)}%`,
    };
  }

  if (resolvedDelta < -0.005) {
    return {
      hasDelta: true,
      direction: "down",
      baseWidthPct: afterClamped,
      deltaLeftPct: afterClamped,
      deltaWidthPct: Math.max(0, beforeClamped - afterClamped),
      beforeText,
      afterText,
      deltaText: `${resolvedDelta.toFixed(1)}%`,
    };
  }

  return {
    hasDelta: true,
    direction: "flat",
    baseWidthPct: afterClamped,
    deltaLeftPct: afterClamped,
    deltaWidthPct: 0,
    beforeText,
    afterText,
    deltaText: "0.0%",
  };
}
