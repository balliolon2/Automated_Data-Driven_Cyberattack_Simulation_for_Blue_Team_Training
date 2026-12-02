export interface DomainProficiencyDelta {
  domain_id: string;
  domain_name: string;
  score_before: number | null;
  score_after: number;
  delta: number;
  threshold: number;
  passed: boolean;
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
