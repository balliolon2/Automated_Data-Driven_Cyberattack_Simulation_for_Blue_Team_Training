import { useState } from "react";
import axios from "axios";
import { CheckCircle2, Lock, Loader2, Sparkles } from "lucide-react";
import { useI18n } from "../i18n";
import { resolveApiError } from "../i18n/format";
import {
  resolveInitialSetupSelection,
  type LearnerTrainingConfig,
  type TrainingDifficultyLevel,
} from "../lib/trainingConfig";

interface TrainingTrackSetupGateProps {
  config: LearnerTrainingConfig;
  isEditingExisting?: boolean;
  onSaved: (updated: LearnerTrainingConfig) => void;
  onCancelEdit?: () => void;
}

const TRACK_ORDER: TrainingDifficultyLevel[] = [
  "beginner",
  "intermediate",
  "advanced",
];

export default function TrainingTrackSetupGate({
  config,
  isEditingExisting = false,
  onSaved,
  onCancelEdit,
}: TrainingTrackSetupGateProps) {
  const { t } = useI18n();
  const initial = resolveInitialSetupSelection(config);

  const [selectedLevel, setSelectedLevel] = useState<TrainingDifficultyLevel>(initial.level);
  const [selectedMax, setSelectedMax] = useState<number>(initial.maxScenarios);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  const availabilityByLevel = new Map(
    config.available_levels.map((item) => [item.level, item]),
  );

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");

    if (
      !Number.isInteger(selectedMax) ||
      selectedMax < config.min_allowed_scenarios ||
      selectedMax > config.max_allowed_scenarios
    ) {
      setError(
        t("errors.INVALID_MAX_SCENARIOS", {
          min: config.min_allowed_scenarios,
          max: config.max_allowed_scenarios,
        }),
      );
      return;
    }

    const token = localStorage.getItem("token");
    try {
      setSaving(true);
      const res = await axios.put<LearnerTrainingConfig>(
        "/api/training/config",
        {
          training_level: selectedLevel,
          selected_max_scenarios: selectedMax,
        },
        { headers: { Authorization: `Bearer ${token}` } },
      );
      onSaved(res.data);
    } catch (err: unknown) {
      setError(resolveApiError(err, t, t("training.setupGate.saveFailed")));
    } finally {
      setSaving(false);
    }
  };

  return (
    <form
      onSubmit={handleSubmit}
      className="max-w-3xl mx-auto mt-8 bg-graphite-900 border border-graphite-800 rounded-xl p-6 sm:p-8 space-y-6 animate-slide-up text-left"
    >
      <div className="space-y-2 border-b border-graphite-800 pb-5">
        <div className="flex items-center gap-2 text-xs font-mono uppercase tracking-wider text-emerald-400">
          <Sparkles className="w-4 h-4" />
          <span>{t("training.setupGate.eyebrow")}</span>
        </div>
        <h2 className="text-2xl sm:text-3xl font-bold text-white tracking-tight">
          {t("training.setupGate.title")}
        </h2>
        <p className="text-base text-graphite-300 leading-relaxed">
          {t("training.setupGate.subtitle")}
        </p>
      </div>

      {error && (
        <div className="p-4 rounded-lg bg-rose-500/10 border border-rose-500/30 text-rose-300 text-sm">
          {error}
        </div>
      )}

      {/* 1. Training Level Cards */}
      <div className="space-y-3">
        <label className="block text-sm font-semibold text-white">
          {t("training.setupGate.levelSectionTitle")}
        </label>
        <div className="grid grid-cols-1 md:grid-cols-3 gap-3.5">
          {TRACK_ORDER.map((lvl) => {
            const avail = availabilityByLevel.get(lvl);
            const selectable = avail?.selectable ?? false;
            const isSelected = selectedLevel === lvl && selectable;
            return (
              <button
                key={lvl}
                type="button"
                disabled={!selectable}
                aria-disabled={!selectable}
                onClick={() => selectable && setSelectedLevel(lvl)}
                className={`p-4 rounded-xl border text-left transition-all flex flex-col justify-between gap-3 ${
                  !selectable
                    ? "bg-graphite-950/60 border-graphite-800/70 text-graphite-500 opacity-65 cursor-not-allowed"
                    : isSelected
                    ? "bg-emerald-500/10 border-emerald-400 text-white shadow-sm cursor-pointer"
                    : "bg-graphite-950 border-graphite-800 text-graphite-200 hover:border-graphite-600 cursor-pointer"
                }`}
              >
                <div className="space-y-2">
                  <div className="flex items-center justify-between gap-2">
                    <span className="text-base font-bold text-white">
                      {t(`training.levels.${lvl}.label`)}
                    </span>
                    {!selectable ? (
                      <span className="px-2 py-0.5 rounded text-xs font-mono font-semibold bg-graphite-800 text-graphite-300 border border-graphite-700">
                        {t("training.setupGate.comingSoon")}
                      </span>
                    ) : isSelected ? (
                      <CheckCircle2 className="w-4 h-4 text-emerald-400 shrink-0" />
                    ) : null}
                  </div>
                  <p className="text-xs font-mono text-graphite-400">
                    {t(`training.levels.${lvl}.audience`)}
                  </p>
                </div>
                <p className="text-sm text-graphite-300 leading-relaxed">
                  {t(`training.levels.${lvl}.outcome`)}
                </p>
              </button>
            );
          })}
        </div>
      </div>

      {/* 2. Max Scenarios Selector */}
      <div className="space-y-3 border-t border-graphite-800 pt-5">
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-1">
          <label className="block text-sm font-semibold text-white">
            {t("training.setupGate.maxScenariosTitle")}
          </label>
          <span className="text-xs font-mono text-graphite-400">
            {t("training.setupGate.allowedRangeHint", {
              min: config.min_allowed_scenarios,
              max: config.max_allowed_scenarios,
            })}
          </span>
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
          {config.presets.map((preset) => {
            const active = selectedMax === preset.value && preset.enabled;
            return (
              <button
                key={preset.value}
                type="button"
                disabled={!preset.enabled}
                onClick={() => preset.enabled && setSelectedMax(preset.value)}
                className={`p-3.5 rounded-lg border text-left transition-all ${
                  !preset.enabled
                    ? "bg-graphite-950/50 border-graphite-800/70 text-graphite-500 opacity-55 cursor-not-allowed"
                    : active
                    ? "bg-white text-black border-white font-semibold cursor-pointer"
                    : "bg-graphite-950 border-graphite-800 text-graphite-200 hover:border-graphite-600 cursor-pointer"
                }`}
              >
                <div className="flex items-center justify-between gap-2">
                  <span className="text-base font-mono font-bold">
                    {t("training.setupGate.presetCount", { count: preset.value })}
                  </span>
                  {preset.is_default && (
                    <span
                      className={`px-2 py-0.5 rounded text-xs font-mono font-semibold border ${
                        active
                          ? "bg-black/10 text-black border-black/20"
                          : "bg-emerald-500/15 text-emerald-300 border-emerald-500/30"
                      }`}
                    >
                      {t("training.setupGate.defaultBadge")}
                    </span>
                  )}
                </div>
                <div
                  className={`text-xs mt-1 ${
                    active ? "text-graphite-700" : "text-graphite-400"
                  }`}
                >
                  {t(`training.setupGate.presetMeta.${preset.label_key}`)}
                </div>
              </button>
            );
          })}
        </div>

        <div className="flex flex-col sm:flex-row sm:items-center gap-3 pt-1">
          <label
            htmlFor="custom-max-scenarios"
            className="text-sm text-graphite-300 shrink-0"
          >
            {t("training.setupGate.customLabel")}
          </label>
          <input
            id="custom-max-scenarios"
            type="number"
            min={config.min_allowed_scenarios}
            max={config.max_allowed_scenarios}
            value={Number.isNaN(selectedMax) ? "" : selectedMax}
            onChange={(e) => setSelectedMax(Number.parseInt(e.target.value, 10))}
            className="w-28 px-3 py-2 bg-graphite-950 border border-graphite-700 rounded-lg text-sm font-mono text-white focus:outline-none focus:border-white"
          />
        </div>
      </div>

      {/* Lock Notice */}
      <div className="rounded-lg border border-amber-500/30 bg-amber-500/10 p-4 flex items-start gap-3">
        <Lock className="w-4 h-4 text-amber-400 shrink-0 mt-0.5" />
        <p className="text-sm text-graphite-200 leading-relaxed">
          {t("training.setupGate.lockNotice")}
        </p>
      </div>

      {/* Actions */}
      <div className="flex flex-col-reverse sm:flex-row sm:justify-end gap-3 pt-2">
        {isEditingExisting && onCancelEdit && (
          <button
            type="button"
            onClick={onCancelEdit}
            disabled={saving}
            className="px-4 py-2.5 rounded-lg border border-graphite-700 text-sm text-graphite-200 hover:text-white cursor-pointer"
          >
            {t("common.cancel")}
          </button>
        )}
        <button
          type="submit"
          disabled={saving}
          className="inline-flex items-center justify-center gap-2 px-6 py-2.5 rounded-lg bg-white text-black text-sm font-semibold hover:bg-white/90 transition-colors cursor-pointer disabled:opacity-50"
        >
          {saving && <Loader2 className="w-4 h-4 animate-spin" />}
          <span>{t("training.setupGate.saveContinue")}</span>
        </button>
      </div>
    </form>
  );
}
