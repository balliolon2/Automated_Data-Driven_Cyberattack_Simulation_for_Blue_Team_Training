import { Sparkles } from "lucide-react";
import { useI18n } from "../i18n/index.tsx";
import { cn } from "../lib/utils";

interface PreTestLevelUpCalloutProps {
  className?: string;
}

export default function PreTestLevelUpCallout({
  className,
}: PreTestLevelUpCalloutProps) {
  const { t } = useI18n();

  return (
    <div
      className={cn(
        "rounded-lg border border-indigo-500/35 bg-gradient-to-r from-indigo-500/10 via-graphite-900 to-graphite-900 p-5 sm:p-6 flex flex-col sm:flex-row sm:items-center justify-between gap-4",
        className,
      )}
    >
      <div className="flex items-start gap-3.5">
        <div className="p-2.5 rounded-md bg-indigo-500/15 border border-indigo-500/30 text-indigo-300 shrink-0">
          <Sparkles className="w-5 h-5" />
        </div>
        <div className="space-y-1">
          <div className="flex flex-wrap items-center gap-2">
            <h3 className="text-base font-semibold text-white">
              {t("evaluation.levelUpCallout.title")}
            </h3>
            <span className="px-2 py-0.5 rounded text-xs font-mono font-semibold bg-indigo-500/20 text-indigo-300 border border-indigo-500/30">
              {t("evaluation.levelUpCallout.badge")}
            </span>
          </div>
          <p className="text-base text-graphite-300 leading-relaxed">
            {t("evaluation.levelUpCallout.description")}
          </p>
        </div>
      </div>

      <button
        type="button"
        disabled
        aria-disabled="true"
        className="inline-flex items-center justify-center gap-2 px-4 py-2.5 rounded-md border border-indigo-500/30 bg-graphite-950 text-indigo-200 text-sm font-medium opacity-80 cursor-not-allowed whitespace-nowrap shrink-0"
      >
        <span>{t("evaluation.levelUpCallout.comingSoonAction")}</span>
      </button>
    </div>
  );
}
