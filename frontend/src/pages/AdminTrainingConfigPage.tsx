import { useEffect, useState } from "react";
import axios from "axios";
import {
  CheckCircle2,
  Clock,
  Loader2,
  RotateCcw,
  Save,
  ShieldAlert,
  SlidersHorizontal,
} from "lucide-react";
import AdminPortalTabs from "../components/AdminPortalTabs";
import { useI18n } from "../i18n";
import { resolveApiError } from "../i18n/format";
import {
  type AdminTrainingConfig,
  type TrainingDifficultyLevel,
  computeTrainingPresets,
  validateAdminTrainingBounds,
} from "../lib/trainingConfig";

export default function AdminTrainingConfigPage() {
  const { t, formatDate } = useI18n();
  const token = localStorage.getItem("token");
  const userRole = localStorage.getItem("userRole");

  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [saveSuccess, setSaveSuccess] = useState("");

  const [minAllowed, setMinAllowed] = useState<number>(3);
  const [defaultMax, setDefaultMax] = useState<number>(10);
  const [maxAllowed, setMaxAllowed] = useState<number>(15);
  const [defaultLevel, setDefaultLevel] = useState<"" | TrainingDifficultyLevel>("");
  const [updatedAt, setUpdatedAt] = useState<string>("");
  const [updatedByNickname, setUpdatedByNickname] = useState<string | null>(null);

  const applyConfig = (cfg: AdminTrainingConfig) => {
    setMinAllowed(cfg.min_allowed_scenarios);
    setDefaultMax(cfg.default_max_scenarios);
    setMaxAllowed(cfg.max_allowed_scenarios);
    setDefaultLevel(cfg.default_training_level ?? "");
    setUpdatedAt(cfg.updated_at || "");
    setUpdatedByNickname(cfg.updated_by_nickname ?? null);
  };

  const fetchConfig = async () => {
    if (!token) return;
    try {
      setLoading(true);
      setError("");
      const res = await axios.get<AdminTrainingConfig>("/api/admin/training-config", {
        headers: { Authorization: `Bearer ${token}` },
      });
      applyConfig(res.data);
    } catch (err: unknown) {
      setError(resolveApiError(err, t, t("admin.trainingConfig.loadFailed")));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (userRole === "admin") {
      fetchConfig();
    } else {
      setLoading(false);
    }
  }, [userRole]);

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    setSaveSuccess("");

    const validationErr = validateAdminTrainingBounds(minAllowed, defaultMax, maxAllowed);
    if (validationErr === "range") {
      setError(t("admin.trainingConfig.validationRange"));
      return;
    }
    if (validationErr === "order") {
      setError(t("admin.trainingConfig.validationOrder"));
      return;
    }

    try {
      setSaving(true);
      const res = await axios.put<AdminTrainingConfig>(
        "/api/admin/training-config",
        {
          min_allowed_scenarios: minAllowed,
          default_max_scenarios: defaultMax,
          max_allowed_scenarios: maxAllowed,
          default_training_level: defaultLevel === "" ? null : defaultLevel,
        },
        { headers: { Authorization: `Bearer ${token}` } },
      );
      applyConfig(res.data);
      setSaveSuccess(t("admin.trainingConfig.saveSuccess"));
    } catch (err: unknown) {
      setError(resolveApiError(err, t, t("admin.trainingConfig.saveFailed")));
    } finally {
      setSaving(false);
    }
  };

  if (userRole !== "admin") {
    return (
      <div className="min-h-[50vh] flex flex-col items-center justify-center space-y-4">
        <ShieldAlert className="w-12 h-12 text-rose-500" />
        <h2 className="text-xl font-bold text-white">{t("admin.accessDeniedTitle")}</h2>
        <p className="text-base text-graphite-300">{t("admin.accessDeniedDesc")}</p>
      </div>
    );
  }

  const presets = computeTrainingPresets(minAllowed, defaultMax, maxAllowed);
  const boundsIncomplete = validateAdminTrainingBounds(minAllowed, defaultMax, maxAllowed) !== null;
  const formattedUpdatedAt = updatedAt
    ? formatDate(updatedAt, {
        year: "numeric",
        month: "short",
        day: "numeric",
        hour: "2-digit",
        minute: "2-digit",
      })
    : "";

  const boundFields = [
    {
      id: "min-allowed-scenarios",
      label: t("admin.trainingConfig.minLabel"),
      hint: t("admin.trainingConfig.minHint"),
      value: minAllowed,
      onChange: setMinAllowed,
    },
    {
      id: "default-max-scenarios",
      label: t("admin.trainingConfig.defaultLabel"),
      hint: t("admin.trainingConfig.defaultHint"),
      value: defaultMax,
      onChange: setDefaultMax,
    },
    {
      id: "max-allowed-scenarios",
      label: t("admin.trainingConfig.maxLabel"),
      hint: t("admin.trainingConfig.maxHint"),
      value: maxAllowed,
      onChange: setMaxAllowed,
    },
  ];

  return (
    <div className="max-w-5xl mx-auto space-y-8 animate-fade-in">
      <AdminPortalTabs active="training-config" />

      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-graphite-800 pb-6">
        <div>
          <div className="flex items-center gap-2.5">
            <SlidersHorizontal className="w-6 h-6 text-emerald-400" />
            <h1 className="text-2xl sm:text-3xl font-bold text-white tracking-tight">
              {t("admin.trainingConfig.title")}
            </h1>
          </div>
          <p className="text-sm sm:text-base text-graphite-300 mt-1.5 leading-relaxed">
            {t("admin.trainingConfig.subtitle")}
          </p>
        </div>
      </div>

      {error && (
        <div className="p-4 rounded-lg bg-rose-500/10 border border-rose-500/30 text-rose-300 text-sm">
          {error}
        </div>
      )}

      {saveSuccess && (
        <div className="p-4 rounded-lg bg-emerald-500/10 border border-emerald-500/30 text-emerald-300 text-sm flex items-center gap-2">
          <CheckCircle2 className="w-4 h-4 shrink-0" />
          <span>{saveSuccess}</span>
        </div>
      )}

      {loading ? (
        <div className="py-20 flex justify-center items-center">
          <Loader2 className="w-8 h-8 animate-spin text-white" />
        </div>
      ) : (
        <form onSubmit={handleSave} className="space-y-6">
          <div className="bg-graphite-900 border border-graphite-800 rounded-xl p-6 space-y-6">
            <div className="grid grid-cols-1 md:grid-cols-3 gap-5">
              {boundFields.map((field) => (
                <div key={field.id}>
                  <label
                    htmlFor={field.id}
                    className="block text-sm font-medium text-graphite-200 mb-1.5"
                  >
                    {field.label}
                  </label>
                  <input
                    id={field.id}
                    type="number"
                    min={1}
                    max={50}
                    value={Number.isNaN(field.value) ? "" : field.value}
                    onChange={(e) => field.onChange(Number.parseInt(e.target.value, 10))}
                    className="w-full px-3.5 py-2.5 bg-graphite-950 border border-graphite-800 rounded-lg text-sm font-mono text-white focus:outline-none focus:border-white"
                  />
                  <p className="text-xs text-graphite-400 mt-1.5">{field.hint}</p>
                </div>
              ))}
            </div>

            <div className="border-t border-graphite-800 pt-5">
              <label
                htmlFor="default-training-level"
                className="block text-sm font-medium text-graphite-200 mb-1.5"
              >
                {t("admin.trainingConfig.defaultLevelLabel")}
              </label>
              <select
                id="default-training-level"
                value={defaultLevel}
                onChange={(e) =>
                  setDefaultLevel(e.target.value as "" | TrainingDifficultyLevel)
                }
                className="w-full sm:w-80 px-3.5 py-2.5 bg-graphite-950 border border-graphite-800 rounded-lg text-sm text-white focus:outline-none focus:border-white"
              >
                <option value="">{t("admin.trainingConfig.levelAuto")}</option>
                <option value="beginner">{t("admin.trainingConfig.levelBeginner")}</option>
                <option value="intermediate">{t("admin.trainingConfig.levelIntermediate")}</option>
                <option value="advanced">{t("admin.trainingConfig.levelAdvanced")}</option>
              </select>
              <p className="text-xs text-graphite-400 mt-1.5">
                {t("admin.trainingConfig.defaultLevelHint")}
              </p>
            </div>

            {/* Live Learner Preset Preview */}
            <div className="border-t border-graphite-800 pt-5 space-y-3">
              <div>
                <h2 className="text-sm font-semibold text-white">
                  {t("admin.trainingConfig.previewTitle")}
                </h2>
                <p className="text-xs text-graphite-400 mt-0.5">
                  {t("admin.trainingConfig.previewDesc")}
                </p>
              </div>
              {boundsIncomplete ? (
                <div className="p-3.5 rounded-lg border border-dashed border-graphite-700 bg-graphite-950/60 text-xs text-graphite-400">
                  {t("admin.trainingConfig.validationOrder")}
                </div>
              ) : (
                <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
                  {presets.map((preset) => (
                    <div
                      key={preset.value}
                      className={`p-3.5 rounded-lg border flex items-center justify-between gap-2 ${
                        preset.enabled
                          ? preset.isDefault
                            ? "bg-emerald-500/10 border-emerald-500/40 text-white"
                            : "bg-graphite-950 border-graphite-700 text-graphite-100"
                          : "bg-graphite-950/50 border-graphite-800/70 text-graphite-500 opacity-60"
                      }`}
                    >
                      <div>
                        <div className="text-sm font-mono font-bold">
                          {t("admin.trainingConfig.presetScenarios", { count: preset.value })}
                        </div>
                        <div className="text-xs text-graphite-400">
                          {t(`admin.trainingConfig.presetNames.${preset.labelKey}`)}
                        </div>
                      </div>
                      <div className="flex flex-col items-end gap-1">
                        {preset.isDefault && (
                          <span className="px-2 py-0.5 rounded text-xs font-mono font-semibold bg-emerald-500/20 text-emerald-300 border border-emerald-500/30">
                            {t("admin.trainingConfig.defaultBadge")}
                          </span>
                        )}
                        <span className="text-xs font-mono">
                          {preset.enabled
                            ? t("admin.trainingConfig.presetEnabled")
                            : t("admin.trainingConfig.presetDisabled")}
                        </span>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>

            <div className="border-t border-graphite-800 pt-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4">
              <div className="flex items-center gap-2 text-xs text-graphite-400 font-mono">
                <Clock className="w-4 h-4 shrink-0 text-graphite-500" />
                {formattedUpdatedAt ? (
                  <span>
                    {updatedByNickname
                      ? t("admin.trainingConfig.auditWithUser", {
                          user: updatedByNickname,
                          date: formattedUpdatedAt,
                        })
                      : t("admin.trainingConfig.auditDateOnly", {
                          date: formattedUpdatedAt,
                        })}
                  </span>
                ) : (
                  <span>{t("admin.trainingConfig.auditNever")}</span>
                )}
              </div>

              <div className="flex items-center gap-3">
                <button
                  type="button"
                  onClick={fetchConfig}
                  disabled={saving}
                  className="inline-flex items-center gap-2 px-4 py-2 rounded-lg border border-graphite-700 bg-graphite-950 text-sm text-graphite-200 hover:text-white hover:border-graphite-600 transition-colors cursor-pointer disabled:opacity-50"
                >
                  <RotateCcw className="w-4 h-4" />
                  <span>{t("admin.trainingConfig.resetBtn")}</span>
                </button>
                <button
                  type="submit"
                  disabled={saving}
                  className="inline-flex items-center gap-2 px-5 py-2 rounded-lg bg-white text-black text-sm font-semibold hover:bg-white/90 transition-colors cursor-pointer disabled:opacity-50"
                >
                  {saving ? (
                    <Loader2 className="w-4 h-4 animate-spin" />
                  ) : (
                    <Save className="w-4 h-4" />
                  )}
                  <span>{t("admin.trainingConfig.saveBtn")}</span>
                </button>
              </div>
            </div>
          </div>
        </form>
      )}
    </div>
  );
}
