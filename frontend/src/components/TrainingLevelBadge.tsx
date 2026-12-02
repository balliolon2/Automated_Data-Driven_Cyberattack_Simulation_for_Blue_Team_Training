import { Layers } from "lucide-react";
import { useI18n } from "../i18n";
import type { TrainingDifficultyLevel } from "../lib/trainingConfig";

interface TrainingLevelBadgeProps {
  level?: TrainingDifficultyLevel | string | null;
  className?: string;
}

const LEVEL_STYLES: Record<TrainingDifficultyLevel, string> = {
  beginner: "bg-sky-500/10 text-sky-300 border-sky-500/30",
  intermediate: "bg-amber-500/10 text-amber-300 border-amber-500/30",
  advanced: "bg-emerald-500/10 text-emerald-300 border-emerald-500/30",
};

export default function TrainingLevelBadge({
  level,
  className = "",
}: TrainingLevelBadgeProps) {
  const { t } = useI18n();

  const normalized =
    level === "beginner" || level === "intermediate" || level === "advanced"
      ? level
      : null;

  const style = normalized
    ? LEVEL_STYLES[normalized]
    : "bg-graphite-800 text-graphite-300 border-graphite-700";

  const label = normalized
    ? t(`training.levels.${normalized}.label`)
    : t("training.levels.unconfigured");

  return (
    <span
      className={`inline-flex items-center gap-1.5 px-2.5 py-1 rounded-md text-xs font-mono font-semibold border ${style} ${className}`}
    >
      <Layers className="w-3.5 h-3.5 shrink-0" />
      <span>{label}</span>
    </span>
  );
}
