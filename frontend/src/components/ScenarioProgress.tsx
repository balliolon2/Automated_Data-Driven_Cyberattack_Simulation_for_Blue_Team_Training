import { useI18n } from "../i18n";
import { computeScenarioProgress } from "../lib/scenarioProgress";
import { cn } from "../lib/utils";

export interface ScenarioProgressProps {
  variant: "compact" | "card";
  mode: "active" | "completed";
  completedScenarios: number;
  maxScenarios?: number | null;
  currentScenarioNumber?: number | null;
  scenarioOrderNumber?: number | null;
  postTestEligible?: boolean;
  unlockedByMastery?: boolean;
  unlockedByCap?: boolean;
  showRemaining?: boolean;
  summaryTextMode?: "label" | "summary";
  className?: string;
}

export default function ScenarioProgress({
  variant,
  mode,
  completedScenarios,
  maxScenarios,
  currentScenarioNumber,
  scenarioOrderNumber,
  postTestEligible = false,
  unlockedByMastery = false,
  unlockedByCap = false,
  showRemaining = false,
  summaryTextMode = "label",
  className,
}: ScenarioProgressProps) {
  const { t } = useI18n();
  const progress = computeScenarioProgress({
    mode,
    completedScenarios,
    maxScenarios,
    currentScenarioNumber,
    scenarioOrderNumber,
  });

  const barValueNow =
    progress.hasValidMax && progress.max !== null
      ? Math.min(progress.completed, progress.max)
      : progress.completed;

  const progressBar = (
    <div
      role="progressbar"
      aria-label={t("scenarioProgress.ariaLabel")}
      aria-valuenow={barValueNow}
      aria-valuemin={0}
      aria-valuemax={progress.max ?? undefined}
      className={cn(
        "w-full rounded-full bg-graphite-800 overflow-hidden flex",
        variant === "compact" ? "h-1.5" : "h-2",
      )}
    >
      {progress.completedPercent > 0 && (
        <div
          className="h-full bg-emerald-500 transition-all duration-300"
          style={{ width: `${progress.completedPercent}%` }}
        />
      )}
      {progress.activeSegmentPercent > 0 && (
        <div
          className="h-full bg-cyan-400/50 animate-pulse transition-all duration-300"
          style={{ width: `${progress.activeSegmentPercent}%` }}
        />
      )}
    </div>
  );

  if (variant === "compact") {
    const activeTitle = progress.hasValidMax
      ? t("scenarioProgress.activeCounter", {
          current: progress.currentNumber,
          max: progress.max as number,
        })
      : t("scenarioProgress.activeCounterNoMax", {
          current: progress.currentNumber,
        });

    return (
      <div
        className={cn(
          "w-full md:w-56 shrink-0 rounded-md border border-graphite-800 bg-graphite-900/90 px-3.5 py-2.5 space-y-2",
          className,
        )}
      >
        <div className="flex items-center justify-between gap-3">
          <span className="text-sm font-mono font-semibold text-graphite-50 tabular-nums">
            {activeTitle}
          </span>
          <span className="text-xs font-mono text-graphite-400 tabular-nums">
            {t("scenarioProgress.completedSubLabel", {
              completed: progress.completed,
            })}
          </span>
        </div>
        {progressBar}
      </div>
    );
  }

  const cardLeftText =
    summaryTextMode === "summary"
      ? progress.hasValidMax
        ? t("scenarioProgress.completedSummary", {
            completed: progress.completed,
            max: progress.max as number,
          })
        : t("scenarioProgress.completedSummaryNoMax", {
            completed: progress.completed,
          })
      : t("scenarioProgress.completedLabel");

  const cardRightCount = progress.hasValidMax
    ? `${progress.completed} / ${progress.max}`
    : `${progress.completed} / —`;

  let statusLine: { text: string; tone: "emerald" | "muted" } | null = null;
  if (postTestEligible && unlockedByMastery) {
    statusLine = {
      text: t("scenarioProgress.masteryUnlocked"),
      tone: "emerald",
    };
  } else if (postTestEligible && (unlockedByCap || progress.isQuotaReached)) {
    statusLine = {
      text: t("scenarioProgress.quotaCompleteUnlocked"),
      tone: "emerald",
    };
  } else if (showRemaining && progress.remaining !== null) {
    statusLine = {
      text: t("scenarioProgress.remainingQuota", {
        remaining: progress.remaining,
      }),
      tone: "muted",
    };
  }

  return (
    <div className={cn("w-full space-y-2.5", className)}>
      <div className="flex flex-wrap items-center justify-between gap-2">
        <span className="text-sm font-medium text-graphite-300">
          {cardLeftText}
        </span>
        <div className="flex items-center gap-2">
          {progress.isHistoricalReview && progress.orderNumber !== null && (
            <span className="px-2 py-0.5 rounded bg-graphite-800 border border-graphite-700 text-xs font-mono text-graphite-200 tabular-nums">
              {t("scenarioProgress.historicalOrderBadge", {
                order: progress.orderNumber,
              })}
            </span>
          )}
          {summaryTextMode === "label" && (
            <span className="text-sm font-mono font-semibold text-white tabular-nums">
              {cardRightCount}
            </span>
          )}
        </div>
      </div>
      {progressBar}
      {statusLine && (
        <p
          className={cn(
            "text-xs font-mono",
            statusLine.tone === "emerald"
              ? "text-emerald-400"
              : "text-graphite-400",
          )}
        >
          {statusLine.text}
        </p>
      )}
    </div>
  );
}
