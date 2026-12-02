import { useMemo, useState } from "react";
import {
  CartesianGrid,
  Line,
  LineChart,
  ReferenceLine,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import { TrendingUp } from "lucide-react";
import { useI18n } from "../i18n/index.tsx";
import { resolveDomainName } from "../i18n/format.ts";
import { cn } from "../lib/utils";
import {
  CANONICAL_DOMAIN_IDS,
  DOMAIN_CHART_COLORS,
  transformHistoryToChartRows,
  type CanonicalDomainId,
  type ProficiencyChartRow,
  type ProficiencyHistoryStep,
} from "../lib/proficiencyHistory.ts";

export interface ProficiencyHistoryChartProps {
  steps: ProficiencyHistoryStep[];
  threshold?: number;
  highlightDomainIds?: string[];
  activeStepIndex?: number;
  title?: string;
  compact?: boolean;
}

interface CustomTooltipProps {
  active?: boolean;
  payload?: Array<{ payload?: ProficiencyChartRow }>;
  visibleDomains: Record<CanonicalDomainId, boolean>;
}

function ProficiencyHistoryTooltip({
  active,
  payload,
  visibleDomains,
}: CustomTooltipProps) {
  const { locale, t, formatDate } = useI18n();
  if (!active || !payload || payload.length === 0) return null;
  const row = payload[0]?.payload;
  if (!row) return null;

  const step = row.step;
  const localizedTitle =
    step.event_type === "pre_test"
      ? t("proficiencyHistory.baselineLabel")
      : locale === "th" && step.scenario_title_th
        ? step.scenario_title_th
        : step.scenario_title || step.label;

  return (
    <div className="bg-graphite-950 border border-graphite-700 rounded-lg p-3 shadow-xl text-xs space-y-2 max-w-xs">
      <div className="border-b border-graphite-800 pb-1.5 space-y-0.5">
        <div className="flex items-center justify-between gap-3">
          <span className="font-mono font-bold text-white">{step.label}</span>
          <span className="font-mono text-graphite-400">
            {formatDate(step.recorded_at)}
          </span>
        </div>
        <p className="text-graphite-200 font-medium leading-snug break-words">
          {localizedTitle}
        </p>
      </div>

      <div className="space-y-1">
        {CANONICAL_DOMAIN_IDS.filter((id) => visibleDomains[id]).map((domainId) => {
          const entry = step.domains.find((d) => d.domain_id === domainId);
          if (!entry) return null;
          const domainLabel = resolveDomainName(domainId, entry.domain_name, locale);
          const showDelta = step.event_type === "scenario" && Math.abs(entry.delta) > 0.005;

          return (
            <div key={domainId} className="flex items-center justify-between gap-3">
              <div className="flex items-center gap-1.5 min-w-0">
                <span
                  className="w-2 h-2 rounded-full shrink-0"
                  style={{ backgroundColor: DOMAIN_CHART_COLORS[domainId] }}
                />
                <span className="text-graphite-300 truncate">{domainLabel}</span>
              </div>
              <div className="flex items-center gap-1.5 font-mono shrink-0">
                <span className="text-white font-semibold">
                  {entry.score_after.toFixed(1)}%
                </span>
                {showDelta && (
                  <span
                    className={cn(
                      "font-semibold",
                      entry.delta > 0 ? "text-emerald-400" : "text-rose-400",
                    )}
                  >
                    ({entry.delta > 0 ? `+${entry.delta.toFixed(1)}%` : `${entry.delta.toFixed(1)}%`})
                  </span>
                )}
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
}

export default function ProficiencyHistoryChart({
  steps,
  threshold = 70,
  highlightDomainIds,
  activeStepIndex,
  title,
  compact = false,
}: ProficiencyHistoryChartProps) {
  const { locale, t } = useI18n();
  const [hiddenDomains, setHiddenDomains] = useState<Record<CanonicalDomainId, boolean>>({
    domain1: false,
    domain2: false,
    domain3: false,
    domain4: false,
    domain5: false,
  });

  const visibleDomains = useMemo(
    () => ({
      domain1: !hiddenDomains.domain1,
      domain2: !hiddenDomains.domain2,
      domain3: !hiddenDomains.domain3,
      domain4: !hiddenDomains.domain4,
      domain5: !hiddenDomains.domain5,
    }),
    [hiddenDomains],
  );

  const chartRows = useMemo(() => transformHistoryToChartRows(steps), [steps]);

  const anyHidden = CANONICAL_DOMAIN_IDS.some((id) => hiddenDomains[id]);
  const visibleCount = CANONICAL_DOMAIN_IDS.filter((id) => !hiddenDomains[id]).length;

  const highlightSet = useMemo(
    () => new Set(highlightDomainIds ?? []),
    [highlightDomainIds],
  );
  const hasHighlightFilter = highlightSet.size > 0;

  const activeStep =
    typeof activeStepIndex === "number"
      ? steps.find((s) => s.step_index === activeStepIndex)
      : undefined;

  const domainNameById = useMemo(() => {
    const map: Record<string, string> = {};
    for (const s of steps) {
      for (const d of s.domains) {
        if (!map[d.domain_id] && d.domain_name) {
          map[d.domain_id] = d.domain_name;
        }
      }
    }
    return map;
  }, [steps]);

  const toggleDomain = (domainId: CanonicalDomainId) => {
    setHiddenDomains((prev) => {
      const currentlyHidden = prev[domainId];
      if (!currentlyHidden && visibleCount <= 1) {
        return prev;
      }
      return { ...prev, [domainId]: !currentlyHidden };
    });
  };

  const resetAllDomains = () => {
    setHiddenDomains({
      domain1: false,
      domain2: false,
      domain3: false,
      domain4: false,
      domain5: false,
    });
  };

  return (
    <div className="bg-graphite-900 border border-graphite-800 rounded-lg p-6 space-y-4">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-2 border-b border-graphite-800 pb-3">
        <div className="space-y-0.5">
          <h3 className="text-lg font-semibold tracking-tight text-white flex items-center gap-2">
            <TrendingUp className="w-4 h-4 text-emerald-400 shrink-0" />
            <span>{title ?? t("proficiencyHistory.title")}</span>
          </h3>
          <p className="text-xs text-graphite-400">
            {t("proficiencyHistory.subtitle")}
          </p>
        </div>

        {steps.length > 0 && anyHidden && (
          <button
            type="button"
            onClick={resetAllDomains}
            className="self-start sm:self-auto px-2.5 py-1 rounded border border-graphite-700 bg-graphite-800 hover:bg-graphite-700 text-xs font-mono text-graphite-200 transition-colors cursor-pointer"
          >
            {t("proficiencyHistory.showAll")}
          </button>
        )}
      </div>

      {steps.length === 0 ? (
        <div className="py-10 text-center border border-dashed border-graphite-800 rounded-lg px-4">
          <p className="text-sm text-graphite-400">
            {t("proficiencyHistory.emptyState")}
          </p>
        </div>
      ) : (
        <>
          {/* Interactive Domain Legend Pills */}
          <div className="flex flex-wrap items-center gap-2">
            {CANONICAL_DOMAIN_IDS.map((domainId) => {
              const isVisible = visibleDomains[domainId];
              const isHighlighted = hasHighlightFilter && highlightSet.has(domainId);
              const color = DOMAIN_CHART_COLORS[domainId];
              const label = resolveDomainName(
                domainId,
                domainNameById[domainId] ?? domainId,
                locale,
              );

              return (
                <button
                  key={domainId}
                  type="button"
                  onClick={() => toggleDomain(domainId)}
                  aria-pressed={isVisible}
                  className={cn(
                    "inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full border text-xs transition-all cursor-pointer",
                    isVisible
                      ? isHighlighted
                        ? "bg-graphite-800 border-graphite-500 text-white font-semibold"
                        : "bg-graphite-950/80 border-graphite-700 text-graphite-200 hover:border-graphite-500"
                      : "bg-graphite-950/30 border-graphite-800/60 text-graphite-400 opacity-50 hover:opacity-80",
                  )}
                >
                  <span
                    className="w-2.5 h-2.5 rounded-full shrink-0"
                    style={{ backgroundColor: color }}
                  />
                  <span className="truncate max-w-[14rem]">{label}</span>
                </button>
              );
            })}
          </div>

          <div className={cn("w-full", compact ? "h-56" : "h-72")}>
            <ResponsiveContainer width="100%" height="100%">
              <LineChart
                data={chartRows}
                margin={{ top: 14, right: 16, left: -12, bottom: 6 }}
              >
                <CartesianGrid strokeDasharray="3 3" stroke="#27272a" />
                <XAxis
                  dataKey="label"
                  tick={{ fill: "#d4d4d8", fontSize: 12, fontFamily: "ui-monospace, monospace" }}
                />
                <YAxis
                  domain={[0, 100]}
                  ticks={[0, 25, 50, 70, 100]}
                  tickFormatter={(v) => `${v}%`}
                  tick={{ fill: "#a1a1aa", fontSize: 12, fontFamily: "ui-monospace, monospace" }}
                />
                <Tooltip
                  content={<ProficiencyHistoryTooltip visibleDomains={visibleDomains} />}
                />
                <ReferenceLine
                  y={threshold}
                  stroke="#94a3b8"
                  strokeDasharray="5 5"
                  label={{
                    value: t("proficiencyHistory.thresholdLabel", { threshold }),
                    position: "insideTopRight",
                    fill: "#cbd5e1",
                    fontSize: 12,
                  }}
                />
                {activeStep && (
                  <ReferenceLine
                    x={activeStep.label}
                    stroke="#e2e8f0"
                    strokeDasharray="3 3"
                    strokeOpacity={0.55}
                    label={{
                      value: t("proficiencyHistory.viewedStepMarker", { label: activeStep.label }),
                      position: "top",
                      fill: "#e2e8f0",
                      fontSize: 12,
                    }}
                  />
                )}

                {CANONICAL_DOMAIN_IDS.map((domainId) => {
                  if (!visibleDomains[domainId]) return null;
                  const isHighlighted = !hasHighlightFilter || highlightSet.has(domainId);
                  const strokeWidth = hasHighlightFilter ? (isHighlighted ? 3 : 1.75) : 2.25;
                  const strokeOpacity = hasHighlightFilter ? (isHighlighted ? 1 : 0.4) : 0.95;
                  const dotRadius = hasHighlightFilter ? (isHighlighted ? 4 : 2.5) : 3.5;

                  return (
                    <Line
                      key={domainId}
                      type="monotone"
                      dataKey={domainId}
                      stroke={DOMAIN_CHART_COLORS[domainId]}
                      strokeWidth={strokeWidth}
                      strokeOpacity={strokeOpacity}
                      dot={{
                        r: dotRadius,
                        fill: DOMAIN_CHART_COLORS[domainId],
                        strokeWidth: 0,
                      }}
                      activeDot={{ r: dotRadius + 2 }}
                      isAnimationActive={false}
                    />
                  );
                })}
              </LineChart>
            </ResponsiveContainer>
          </div>

          <div className="flex flex-wrap items-center justify-between gap-2 text-xs text-graphite-400">
            <span>
              {steps.length === 1
                ? t("proficiencyHistory.preTestOnlyHint")
                : t("proficiencyHistory.toggleDomainHint")}
            </span>
          </div>
        </>
      )}
    </div>
  );
}
