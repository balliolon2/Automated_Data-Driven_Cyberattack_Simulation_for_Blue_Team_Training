import { useState } from "react";
import { useNavigate } from "react-router-dom";
import axios from "axios";
import { ArrowRight, CheckCircle2, Sparkles, X } from "lucide-react";
import { useI18n } from "../i18n/index.tsx";
import type {
  LevelUpTrainingTrackResponse,
  TrainingDifficultyLevel,
} from "../lib/trainingConfig";
import { cn } from "../lib/utils";

export interface PreTestLevelUpCalloutProps {
  currentLevel: TrainingDifficultyLevel;
  nextLevel: TrainingDifficultyLevel;
  reason: "pre_test_early_pass" | "post_test_completed";
  selectedMaxScenarios: number;
  minAllowedScenarios?: number;
  maxAllowedScenarios?: number;
  onLeveledUp?: (resp: LevelUpTrainingTrackResponse) => void;
  onDismiss?: () => void;
  className?: string;
}

function formatTrackLabel(level: TrainingDifficultyLevel, t: (key: string) => string): string {
  return t(`training.levels.${level}.name`);
}

export default function PreTestLevelUpCallout({
  currentLevel,
  nextLevel,
  reason,
  selectedMaxScenarios,
  minAllowedScenarios = 3,
  maxAllowedScenarios = 15,
  onLeveledUp,
  onDismiss,
  className,
}: PreTestLevelUpCalloutProps) {
  const { t } = useI18n();
  const navigate = useNavigate();

  const [modalOpen, setModalOpen] = useState(false);
  const [targetCap, setTargetCap] = useState(() =>
    Math.min(maxAllowedScenarios, Math.max(minAllowedScenarios, selectedMaxScenarios || 10)),
  );
  const [submitting, setSubmitting] = useState(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  if (currentLevel === "advanced" || !nextLevel) {
    return null;
  }

  const currentLabel = formatTrackLabel(currentLevel, t);
  const nextLabel = formatTrackLabel(nextLevel, t);

  const title =
    reason === "post_test_completed"
      ? t("evaluation.levelUpCallout.postTestTitle", {
          currentLevel: currentLabel,
          nextLevel: nextLabel,
        })
      : t("evaluation.levelUpCallout.earlyPassTitle");

  const description =
    reason === "post_test_completed"
      ? t("evaluation.levelUpCallout.postTestDescription", {
          currentLevel: currentLabel,
          nextLevel: nextLabel,
        })
      : t("evaluation.levelUpCallout.earlyPassDescription", {
          nextLevel: nextLabel,
        });

  const presetValues = [5, 10, 15].filter(
    (v) => v >= minAllowedScenarios && v <= maxAllowedScenarios,
  );

  const handleConfirm = async () => {
    setSubmitting(true);
    setErrorMsg(null);
    try {
      const token = localStorage.getItem("token");
      const res = await axios.post<LevelUpTrainingTrackResponse>(
        "/api/training/level-up",
        {
          target_level: nextLevel,
          selected_max_scenarios: targetCap,
        },
        {
          headers: token ? { Authorization: `Bearer ${token}` } : undefined,
        },
      );
      setModalOpen(false);
      onLeveledUp?.(res.data);
      navigate("/pre-test");
    } catch (err: unknown) {
      const apiMsg = axios.isAxiosError(err)
        ? (err.response?.data as { error?: string } | undefined)?.error
        : undefined;
      setErrorMsg(apiMsg || t("evaluation.levelUpCallout.modalError"));
    } finally {
      setSubmitting(false);
    }
  };

  const handleContinueCurrent = () => {
    setModalOpen(false);
    setErrorMsg(null);
    onDismiss?.();
  };

  return (
    <>
      <div
        data-testid="level-up-callout"
        className={cn(
          "rounded-lg border border-indigo-500/40 bg-gradient-to-r from-indigo-500/10 via-graphite-900 to-graphite-900 p-5 sm:p-6 flex flex-col lg:flex-row lg:items-center justify-between gap-4",
          className,
        )}
      >
        <div className="flex items-start gap-3.5">
          <div className="p-2.5 rounded-md bg-indigo-500/15 border border-indigo-500/30 text-indigo-300 shrink-0">
            <Sparkles className="w-5 h-5" />
          </div>
          <div className="space-y-1">
            <div className="flex flex-wrap items-center gap-2">
              <h3 className="text-base font-semibold text-white">{title}</h3>
              <span className="px-2 py-0.5 rounded text-xs font-mono font-semibold bg-indigo-500/20 text-indigo-300 border border-indigo-500/30">
                {t("evaluation.levelUpCallout.badge")}
              </span>
            </div>
            <p className="text-base text-graphite-300 leading-relaxed">{description}</p>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-2.5 shrink-0">
          {onDismiss && (
            <button
              type="button"
              onClick={handleContinueCurrent}
              className="px-4 py-2.5 rounded-md border border-graphite-700 bg-graphite-950 hover:bg-graphite-800 text-graphite-200 text-sm font-medium transition-colors whitespace-nowrap"
            >
              {t("evaluation.levelUpCallout.continueButton")}
            </button>
          )}
          <button
            type="button"
            onClick={() => {
              setTargetCap(
                Math.min(
                  maxAllowedScenarios,
                  Math.max(minAllowedScenarios, selectedMaxScenarios || 10),
                ),
              );
              setErrorMsg(null);
              setModalOpen(true);
            }}
            className="inline-flex items-center justify-center gap-2 px-4 py-2.5 rounded-md bg-indigo-600 hover:bg-indigo-500 text-white text-sm font-semibold transition-colors whitespace-nowrap"
          >
            <span>{t("evaluation.levelUpCallout.actionButton", { nextLevel: nextLabel })}</span>
            <ArrowRight className="w-4 h-4" />
          </button>
        </div>
      </div>

      {modalOpen && (
        <div
          role="dialog"
          aria-modal="true"
          aria-labelledby="level-up-modal-title"
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-4"
        >
          <div className="w-full max-w-lg rounded-lg border border-graphite-700 bg-graphite-900 p-6 shadow-2xl space-y-5">
            <div className="flex items-start justify-between gap-3">
              <div className="space-y-1">
                <h2 id="level-up-modal-title" className="text-lg font-bold text-white">
                  {t("evaluation.levelUpCallout.modalTitle")}
                </h2>
                <p className="text-sm text-graphite-300">
                  {t("evaluation.levelUpCallout.modalSubtitle", {
                    currentLevel: currentLabel,
                    nextLevel: nextLabel,
                  })}
                </p>
              </div>
              <button
                type="button"
                aria-label="Close"
                onClick={() => setModalOpen(false)}
                className="p-1.5 rounded text-graphite-400 hover:text-white hover:bg-graphite-800"
              >
                <X className="w-4 h-4" />
              </button>
            </div>

            <div className="flex items-center justify-center gap-3 rounded-md border border-indigo-500/30 bg-indigo-500/10 px-4 py-3 text-sm font-mono">
              <span className="text-graphite-200 font-semibold">{currentLabel}</span>
              <ArrowRight className="w-4 h-4 text-indigo-300" />
              <span className="text-indigo-300 font-bold">{nextLabel}</span>
            </div>

            <div className="flex items-start gap-2.5 rounded-md border border-emerald-500/25 bg-emerald-500/10 p-3.5 text-sm text-emerald-200">
              <CheckCircle2 className="w-4 h-4 text-emerald-400 shrink-0 mt-0.5" />
              <span className="leading-relaxed">
                {t("evaluation.levelUpCallout.modalHistoryNotice", {
                  currentLevel: currentLabel,
                })}
              </span>
            </div>

            <div className="space-y-2">
              <label
                htmlFor="level-up-max-scenarios"
                className="block text-sm font-medium text-graphite-200"
              >
                {t("evaluation.levelUpCallout.modalScenariosLabel", {
                  nextLevel: nextLabel,
                  min: minAllowedScenarios,
                  max: maxAllowedScenarios,
                })}
              </label>
              <div className="flex flex-wrap items-center gap-2">
                {presetValues.map((preset) => (
                  <button
                    key={preset}
                    type="button"
                    onClick={() => setTargetCap(preset)}
                    className={cn(
                      "px-3 py-1.5 rounded-md border text-sm font-mono transition-colors",
                      targetCap === preset
                        ? "border-indigo-400 bg-indigo-500/20 text-indigo-200 font-semibold"
                        : "border-graphite-700 bg-graphite-950 text-graphite-300 hover:border-graphite-600",
                    )}
                  >
                    {preset}
                  </button>
                ))}
                <input
                  id="level-up-max-scenarios"
                  type="number"
                  min={minAllowedScenarios}
                  max={maxAllowedScenarios}
                  value={targetCap}
                  onChange={(e) => {
                    const parsed = Number(e.target.value);
                    if (!Number.isNaN(parsed)) {
                      setTargetCap(parsed);
                    }
                  }}
                  className="w-24 rounded-md border border-graphite-700 bg-graphite-950 px-3 py-1.5 text-sm font-mono text-white focus:border-indigo-400 focus:outline-none"
                />
              </div>
            </div>

            {errorMsg && (
              <div className="rounded-md border border-red-500/30 bg-red-500/10 px-3.5 py-2.5 text-sm text-red-300">
                {errorMsg}
              </div>
            )}

            <div className="flex flex-wrap items-center justify-end gap-2.5 pt-2 border-t border-graphite-800">
              <button
                type="button"
                disabled={submitting}
                onClick={handleContinueCurrent}
                className="px-4 py-2 rounded-md border border-graphite-700 bg-graphite-950 hover:bg-graphite-800 text-graphite-200 text-sm font-medium transition-colors"
              >
                {t("evaluation.levelUpCallout.modalCancel")}
              </button>
              <button
                type="button"
                disabled={
                  submitting ||
                  targetCap < minAllowedScenarios ||
                  targetCap > maxAllowedScenarios
                }
                onClick={handleConfirm}
                className="inline-flex items-center gap-2 px-4 py-2 rounded-md bg-indigo-600 hover:bg-indigo-500 disabled:opacity-50 text-white text-sm font-semibold transition-colors"
              >
                <span>
                  {submitting
                    ? t("evaluation.levelUpCallout.modalConfirming")
                    : t("evaluation.levelUpCallout.modalConfirm")}
                </span>
              </button>
            </div>
          </div>
        </div>
      )}
    </>
  );
}
