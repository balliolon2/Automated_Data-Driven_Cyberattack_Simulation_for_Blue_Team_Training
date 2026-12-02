import { useEffect, useMemo, useState } from "react";
import { useLocation, useNavigate, useSearchParams } from "react-router-dom";
import axios from "axios";
import {
  ArrowDown,
  ArrowUp,
  ArrowUpDown,
  ChevronLeft,
  ChevronRight,
  Download,
  Eye,
  FileJson,
  Loader2,
  Search,
  ShieldAlert,
  Users,
  X,
} from "lucide-react";
import AdminPortalTabs from "../components/AdminPortalTabs";
import { useI18n } from "../i18n";
import { resolveApiError } from "../i18n/format";
import { cn } from "../lib/utils";
import {
  type AdminLearnerRow,
  type AdminLearnersFilterState,
  type AdminLearnersResponse,
  type LearnerSortBy,
  type LearnerStage,
  type SortDir,
  buildAdminLearnersExportUrl,
  buildAdminLearnersQueryParams,
  extractDownloadFilename,
  formatElapsedDuration,
  formatLearningGain,
  formatScorePct,
  isScenarioRangeValid,
} from "../lib/adminLearners";

const VALID_SORT_COLUMNS: LearnerSortBy[] = [
  "created_at",
  "last_login",
  "nickname",
  "difficulty_level",
  "selected_max_scenarios",
  "completed_scenarios",
  "pre_test_score",
  "post_test_score",
  "learning_gain",
  "average_proficiency",
  "total_simulation_elapsed_sec",
];

function parseFilterState(params: URLSearchParams): AdminLearnersFilterState {
  const rawSortBy = params.get("sort_by") as LearnerSortBy | null;
  const sortBy: LearnerSortBy =
    rawSortBy && VALID_SORT_COLUMNS.includes(rawSortBy) ? rawSortBy : "created_at";
  const rawDir = params.get("sort_dir");
  const sortDir: SortDir = rawDir === "asc" ? "asc" : "desc";
  const pageRaw = Number(params.get("page") || "1");
  const page = Number.isFinite(pageRaw) && pageRaw >= 1 ? Math.floor(pageRaw) : 1;
  return {
    search: params.get("search") || "",
    level: params.get("level") || "",
    stage: params.get("stage") || "",
    minScenarios: params.get("min_scenarios") || "",
    maxScenarios: params.get("max_scenarios") || "",
    sortBy,
    sortDir,
    page,
    pageSize: 20,
  };
}

export default function AdminLearnersPage() {
  const { t, formatDate } = useI18n();
  const navigate = useNavigate();
  const location = useLocation();
  const [searchParams, setSearchParams] = useSearchParams();

  const token = localStorage.getItem("token");
  const userRole = localStorage.getItem("userRole");

  const filterState = useMemo(() => parseFilterState(searchParams), [searchParams]);
  const [searchInput, setSearchInput] = useState(filterState.search);
  const [minInput, setMinInput] = useState(filterState.minScenarios);
  const [maxInput, setMaxInput] = useState(filterState.maxScenarios);

  const [data, setData] = useState<AdminLearnersResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [exportingFormat, setExportingFormat] = useState<"csv" | "json" | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    setSearchInput(filterState.search);
    setMinInput(filterState.minScenarios);
    setMaxInput(filterState.maxScenarios);
  }, [filterState.search, filterState.minScenarios, filterState.maxScenarios]);

  const updateFilters = (patch: Partial<AdminLearnersFilterState>, resetPage = true) => {
    const next: AdminLearnersFilterState = {
      ...filterState,
      ...patch,
      page: resetPage ? 1 : (patch.page ?? filterState.page),
    };
    setSearchParams(buildAdminLearnersQueryParams(next), { replace: true });
  };

  // Debounce text search & scenario range inputs into URL params
  useEffect(() => {
    const timer = window.setTimeout(() => {
      if (
        searchInput !== filterState.search ||
        minInput !== filterState.minScenarios ||
        maxInput !== filterState.maxScenarios
      ) {
        if (!isScenarioRangeValid(minInput, maxInput)) {
          return;
        }
        updateFilters({
          search: searchInput,
          minScenarios: minInput,
          maxScenarios: maxInput,
        });
      }
    }, 300);
    return () => window.clearTimeout(timer);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [searchInput, minInput, maxInput]);

  const rangeValid = isScenarioRangeValid(minInput, maxInput);

  useEffect(() => {
    if (userRole !== "admin" || !token) {
      setLoading(false);
      return;
    }
    if (!isScenarioRangeValid(filterState.minScenarios, filterState.maxScenarios)) {
      setLoading(false);
      return;
    }

    let cancelled = false;
    const fetchLearners = async () => {
      try {
        setLoading(true);
        setError("");
        const params = buildAdminLearnersQueryParams(filterState);
        const queryStr = params.toString();
        const res = await axios.get<AdminLearnersResponse>(
          `/api/admin/learners${queryStr ? `?${queryStr}` : ""}`,
          { headers: { Authorization: `Bearer ${token}` } },
        );
        if (!cancelled) {
          setData(res.data);
        }
      } catch (err: unknown) {
        if (!cancelled) {
          setError(resolveApiError(err, t, t("admin.learners.loadFailed")));
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    };
    fetchLearners();
    return () => {
      cancelled = true;
    };
  }, [userRole, token, filterState, t]);

  const handleSort = (col: LearnerSortBy) => {
    const nextDir: SortDir =
      filterState.sortBy === col && filterState.sortDir === "desc" ? "asc" : "desc";
    updateFilters({ sortBy: col, sortDir: nextDir }, true);
  };

  const hasActiveFilters =
    Boolean(filterState.search) ||
    Boolean(filterState.level) ||
    Boolean(filterState.stage) ||
    Boolean(filterState.minScenarios) ||
    Boolean(filterState.maxScenarios);

  const handleClearFilters = () => {
    setSearchInput("");
    setMinInput("");
    setMaxInput("");
    setSearchParams(new URLSearchParams(), { replace: true });
  };

  const openLearnerDossier = (userId: string) => {
    navigate(`/admin/learners/${userId}`, {
      state: { fromSearch: location.search },
    });
  };

  const handleExport = async (format: "csv" | "json") => {
    if (!token || !rangeValid || exportingFormat) return;
    try {
      setExportingFormat(format);
      setError("");
      const url = buildAdminLearnersExportUrl(filterState, format);
      const res = await axios.get<Blob>(url, {
        headers: { Authorization: `Bearer ${token}` },
        responseType: "blob",
      });
      const fallbackName = `learner_progress.${format}`;
      const filename = extractDownloadFilename(
        res.headers["content-disposition"] as string | undefined,
        fallbackName,
      );
      const blobUrl = URL.createObjectURL(res.data);
      const link = document.createElement("a");
      link.href = blobUrl;
      link.download = filename;
      document.body.appendChild(link);
      link.click();
      link.remove();
      URL.revokeObjectURL(blobUrl);
    } catch (err: unknown) {
      setError(resolveApiError(err, t, t("admin.learners.exportFailed")));
    } finally {
      setExportingFormat(null);
    }
  };

  if (userRole !== "admin") {
    return (
      <div className="max-w-3xl mx-auto py-16 px-4">
        <div className="rounded-xl border border-rose-500/30 bg-graphite-900 p-8 text-center space-y-3">
          <ShieldAlert className="w-10 h-10 text-rose-400 mx-auto" />
          <h1 className="text-xl font-bold text-white">{t("admin.learners.accessDeniedTitle")}</h1>
          <p className="text-sm text-graphite-300">{t("admin.learners.accessDeniedBody")}</p>
        </div>
      </div>
    );
  }

  const stageLabel = (stage: LearnerStage): string => {
    switch (stage) {
      case "questionnaire_done":
        return t("admin.learners.stageQuestionnaireDone");
      case "post_test_done":
        return t("admin.learners.stagePostTestDone");
      case "training":
        return t("admin.learners.stageTraining");
      case "pre_test_done":
        return t("admin.learners.stagePreTestDone");
      default:
        return t("admin.learners.stageNotStarted");
    }
  };

  const stageBadgeClass = (stage: LearnerStage): string => {
    switch (stage) {
      case "questionnaire_done":
        return "bg-emerald-500/15 text-emerald-300 border-emerald-500/30";
      case "post_test_done":
        return "bg-sky-500/15 text-sky-300 border-sky-500/30";
      case "training":
        return "bg-amber-500/15 text-amber-300 border-amber-500/30";
      case "pre_test_done":
        return "bg-violet-500/15 text-violet-300 border-violet-500/30";
      default:
        return "bg-graphite-800 text-graphite-300 border-graphite-700";
    }
  };

  const levelLabel = (lvl: string | null): string => {
    switch (lvl) {
      case "beginner":
        return t("admin.learners.levelBeginner");
      case "intermediate":
        return t("admin.learners.levelIntermediate");
      case "advanced":
        return t("admin.learners.levelAdvanced");
      default:
        return t("admin.learners.levelUnset");
    }
  };

  const unlockReasonLabel = (reason: string | null): string | null => {
    if (reason === "all_domains_passed") return t("admin.learners.unlockAllDomainsPassed");
    if (reason === "max_scenarios_reached") return t("admin.learners.unlockMaxScenariosReached");
    return null;
  };

  const renderSortIcon = (col: LearnerSortBy) => {
    if (filterState.sortBy !== col) {
      return <ArrowUpDown className="w-3.5 h-3.5 text-graphite-500" />;
    }
    return filterState.sortDir === "asc" ? (
      <ArrowUp className="w-3.5 h-3.5 text-white" />
    ) : (
      <ArrowDown className="w-3.5 h-3.5 text-white" />
    );
  };

  const summary = data?.summary;
  const pagination = data?.pagination;
  const items = data?.items ?? [];

  const fromIdx =
    pagination && pagination.total_items > 0
      ? (pagination.page - 1) * pagination.page_size + 1
      : 0;
  const toIdx =
    pagination && pagination.total_items > 0
      ? Math.min(pagination.page * pagination.page_size, pagination.total_items)
      : 0;

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8 space-y-6">
      <AdminPortalTabs active="learners" />

      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div className="space-y-1">
          <div className="flex items-center gap-2.5">
            <Users className="w-6 h-6 text-white shrink-0" />
            <h1 className="text-2xl font-bold text-white tracking-tight">
              {t("admin.learners.title")}
            </h1>
            <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded text-xs font-medium bg-graphite-800 text-graphite-200 border border-graphite-700">
              <Eye className="w-3 h-3" />
              {t("admin.learners.readOnlyBadge")}
            </span>
          </div>
          <p className="text-sm text-graphite-300 max-w-3xl">{t("admin.learners.subtitle")}</p>
        </div>

        <div className="flex flex-wrap items-center gap-2 shrink-0">
          <button
            type="button"
            disabled={loading || !rangeValid || exportingFormat !== null}
            onClick={() => handleExport("csv")}
            className="inline-flex items-center gap-2 px-3.5 py-2 rounded-md border border-graphite-700 bg-graphite-900 text-sm font-medium text-graphite-100 hover:text-white hover:border-graphite-600 disabled:opacity-40 transition-colors"
          >
            {exportingFormat === "csv" ? (
              <Loader2 className="w-4 h-4 animate-spin" />
            ) : (
              <Download className="w-4 h-4" />
            )}
            <span>
              {exportingFormat === "csv"
                ? t("admin.learners.exporting")
                : t("admin.learners.exportCsv")}
            </span>
          </button>
          <button
            type="button"
            disabled={loading || !rangeValid || exportingFormat !== null}
            onClick={() => handleExport("json")}
            className="inline-flex items-center gap-2 px-3.5 py-2 rounded-md border border-graphite-700 bg-graphite-900 text-sm font-medium text-graphite-100 hover:text-white hover:border-graphite-600 disabled:opacity-40 transition-colors"
          >
            {exportingFormat === "json" ? (
              <Loader2 className="w-4 h-4 animate-spin" />
            ) : (
              <FileJson className="w-4 h-4" />
            )}
            <span>
              {exportingFormat === "json"
                ? t("admin.learners.exporting")
                : t("admin.learners.exportJson")}
            </span>
          </button>
        </div>
      </div>

      {/* KPI Strip */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <div className="rounded-xl border border-graphite-800 bg-graphite-900 p-4">
          <p className="text-xs font-medium text-graphite-400 uppercase tracking-wider">
            {t("admin.learners.kpiTotalLearners")}
          </p>
          <p className="mt-1.5 text-2xl font-bold font-mono text-white">
            {summary ? summary.total_learners : "—"}
          </p>
        </div>
        <div className="rounded-xl border border-graphite-800 bg-graphite-900 p-4">
          <p className="text-xs font-medium text-graphite-400 uppercase tracking-wider">
            {t("admin.learners.kpiFilteredCount")}
          </p>
          <p className="mt-1.5 text-2xl font-bold font-mono text-white">
            {summary ? summary.filtered_count : "—"}
          </p>
        </div>
        <div className="rounded-xl border border-graphite-800 bg-graphite-900 p-4">
          <div className="flex items-center justify-between gap-2">
            <p className="text-xs font-medium text-graphite-400 uppercase tracking-wider">
              {t("admin.learners.kpiAvgLearningGain")}
            </p>
            {summary && (
              <span className="text-xs font-mono text-graphite-400">
                {t("admin.learners.kpiSampleSize", { count: summary.learning_gain_sample_size })}
              </span>
            )}
          </div>
          <p
            className={cn(
              "mt-1.5 text-2xl font-bold font-mono",
              summary?.avg_learning_gain == null
                ? "text-graphite-400"
                : summary.avg_learning_gain >= 0
                  ? "text-emerald-400"
                  : "text-rose-400",
            )}
          >
            {summary ? formatLearningGain(summary.avg_learning_gain) : "—"}
          </p>
        </div>
        <div className="rounded-xl border border-graphite-800 bg-graphite-900 p-4">
          <p className="text-xs font-medium text-graphite-400 uppercase tracking-wider">
            {t("admin.learners.kpiAvgCompletedScenarios")}
          </p>
          <p className="mt-1.5 text-2xl font-bold font-mono text-white">
            {summary ? summary.avg_completed_scenarios.toFixed(2) : "—"}
          </p>
        </div>
      </div>

      {/* Filter Bar */}
      <div className="rounded-xl border border-graphite-800 bg-graphite-900 p-4 space-y-3">
        <div className="grid grid-cols-1 md:grid-cols-12 gap-3 items-center">
          <div className="md:col-span-4 relative">
            <Search className="w-4 h-4 text-graphite-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
            <input
              type="text"
              value={searchInput}
              onChange={(e) => setSearchInput(e.target.value)}
              placeholder={t("admin.learners.searchPlaceholder")}
              aria-label={t("admin.learners.searchPlaceholder")}
              className="w-full pl-9 pr-3 py-2 rounded-md bg-graphite-950 border border-graphite-800 text-sm text-graphite-50 placeholder:text-graphite-500 focus:outline-none focus:border-graphite-600"
            />
          </div>

          <div className="md:col-span-2">
            <select
              value={filterState.level}
              onChange={(e) => updateFilters({ level: e.target.value })}
              aria-label={t("admin.learners.filterLevelAll")}
              className="w-full px-3 py-2 rounded-md bg-graphite-950 border border-graphite-800 text-sm text-graphite-50 focus:outline-none focus:border-graphite-600"
            >
              <option value="">{t("admin.learners.filterLevelAll")}</option>
              <option value="beginner">{t("admin.learners.levelBeginner")}</option>
              <option value="intermediate">{t("admin.learners.levelIntermediate")}</option>
              <option value="advanced">{t("admin.learners.levelAdvanced")}</option>
            </select>
          </div>

          <div className="md:col-span-3">
            <select
              value={filterState.stage}
              onChange={(e) => updateFilters({ stage: e.target.value })}
              aria-label={t("admin.learners.filterStageAll")}
              className="w-full px-3 py-2 rounded-md bg-graphite-950 border border-graphite-800 text-sm text-graphite-50 focus:outline-none focus:border-graphite-600"
            >
              <option value="">{t("admin.learners.filterStageAll")}</option>
              <option value="not_started">{t("admin.learners.stageNotStarted")}</option>
              <option value="pre_test_done">{t("admin.learners.stagePreTestDone")}</option>
              <option value="training">{t("admin.learners.stageTraining")}</option>
              <option value="post_test_done">{t("admin.learners.stagePostTestDone")}</option>
              <option value="questionnaire_done">{t("admin.learners.stageQuestionnaireDone")}</option>
            </select>
          </div>

          <div className="md:col-span-3 flex items-center gap-2">
            <input
              type="number"
              min={0}
              value={minInput}
              onChange={(e) => setMinInput(e.target.value)}
              placeholder={t("admin.learners.minScenariosPlaceholder")}
              aria-label={t("admin.learners.minScenariosPlaceholder")}
              className="w-full px-2.5 py-2 rounded-md bg-graphite-950 border border-graphite-800 text-sm font-mono text-graphite-50 placeholder:text-graphite-500 focus:outline-none focus:border-graphite-600"
            />
            <span className="text-graphite-500 text-sm">–</span>
            <input
              type="number"
              min={0}
              value={maxInput}
              onChange={(e) => setMaxInput(e.target.value)}
              placeholder={t("admin.learners.maxScenariosPlaceholder")}
              aria-label={t("admin.learners.maxScenariosPlaceholder")}
              className="w-full px-2.5 py-2 rounded-md bg-graphite-950 border border-graphite-800 text-sm font-mono text-graphite-50 placeholder:text-graphite-500 focus:outline-none focus:border-graphite-600"
            />
            {hasActiveFilters && (
              <button
                type="button"
                onClick={handleClearFilters}
                title={t("admin.learners.clearFilters")}
                className="shrink-0 inline-flex items-center gap-1 px-2.5 py-2 rounded-md border border-graphite-700 bg-graphite-800 text-xs font-medium text-graphite-200 hover:text-white hover:border-graphite-600"
              >
                <X className="w-3.5 h-3.5" />
                <span className="hidden xl:inline">{t("admin.learners.clearFilters")}</span>
              </button>
            )}
          </div>
        </div>

        {!rangeValid && (
          <p className="text-xs text-rose-400">{t("admin.learners.invalidScenarioRange")}</p>
        )}
      </div>

      {/* Error banner */}
      {error && (
        <div className="rounded-lg border border-rose-500/40 bg-rose-500/10 px-4 py-3 text-sm text-rose-200">
          {error}
        </div>
      )}

      {/* Cohort Table */}
      <div className="rounded-xl border border-graphite-800 bg-graphite-900 overflow-hidden">
        {loading ? (
          <div className="py-16 flex items-center justify-center gap-2 text-sm text-graphite-300">
            <Loader2 className="w-4 h-4 animate-spin" />
            <span>Loading...</span>
          </div>
        ) : items.length === 0 ? (
          <div className="py-16 px-6 text-center space-y-2">
            <p className="text-base font-semibold text-white">{t("admin.learners.emptyTitle")}</p>
            <p className="text-sm text-graphite-400">{t("admin.learners.emptyBody")}</p>
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left border-collapse">
              <thead>
                <tr className="border-b border-graphite-800 bg-graphite-950/70 text-xs font-semibold text-graphite-300 uppercase tracking-wider">
                  <th className="py-3 px-4">
                    <button
                      type="button"
                      onClick={() => handleSort("nickname")}
                      className="inline-flex items-center gap-1.5 hover:text-white"
                    >
                      <span>{t("admin.learners.colLearner")}</span>
                      {renderSortIcon("nickname")}
                    </button>
                  </th>
                  <th className="py-3 px-4">
                    <button
                      type="button"
                      onClick={() => handleSort("selected_max_scenarios")}
                      className="inline-flex items-center gap-1.5 hover:text-white"
                    >
                      <span>{t("admin.learners.colTrack")}</span>
                      {renderSortIcon("selected_max_scenarios")}
                    </button>
                  </th>
                  <th className="py-3 px-4">{t("admin.learners.colStage")}</th>
                  <th className="py-3 px-4">
                    <button
                      type="button"
                      onClick={() => handleSort("learning_gain")}
                      className="inline-flex items-center gap-1.5 hover:text-white"
                    >
                      <span>{t("admin.learners.colScores")}</span>
                      {renderSortIcon("learning_gain")}
                    </button>
                  </th>
                  <th className="py-3 px-4">
                    <button
                      type="button"
                      onClick={() => handleSort("average_proficiency")}
                      className="inline-flex items-center gap-1.5 hover:text-white"
                    >
                      <span>{t("admin.learners.colProficiency")}</span>
                      {renderSortIcon("average_proficiency")}
                    </button>
                  </th>
                  <th className="py-3 px-4">
                    <button
                      type="button"
                      onClick={() => handleSort("total_simulation_elapsed_sec")}
                      className="inline-flex items-center gap-1.5 hover:text-white"
                    >
                      <span>{t("admin.learners.colActivity")}</span>
                      {renderSortIcon("total_simulation_elapsed_sec")}
                    </button>
                  </th>
                </tr>
              </thead>
              <tbody className="divide-y divide-graphite-800/80 text-sm">
                {items.map((row: AdminLearnerRow) => {
                  const unlockTxt = unlockReasonLabel(row.post_test_unlock_reason);
                  const domainEntries: Array<[string, number | null]> = [
                    ["D1", row.domain_scores.domain1],
                    ["D2", row.domain_scores.domain2],
                    ["D3", row.domain_scores.domain3],
                    ["D4", row.domain_scores.domain4],
                    ["D5", row.domain_scores.domain5],
                  ];

                  return (
                    <tr
                      key={row.user_id}
                      tabIndex={0}
                      onClick={() => openLearnerDossier(row.user_id)}
                      onKeyDown={(e) => {
                        if (e.key === "Enter" || e.key === " ") {
                          e.preventDefault();
                          openLearnerDossier(row.user_id);
                        }
                      }}
                      className="hover:bg-graphite-800/50 focus:bg-graphite-800/60 focus:outline-none cursor-pointer transition-colors"
                    >
                      {/* Learner */}
                      <td className="py-3.5 px-4 align-top">
                        <div className="flex items-center gap-2 flex-wrap">
                          <span className="font-semibold text-white">{row.nickname}</span>
                          {!row.email_verified && (
                            <span className="px-2 py-0.5 rounded text-xs font-medium bg-amber-500/15 text-amber-300 border border-amber-500/30">
                              {t("admin.learners.badgeUnverified")}
                            </span>
                          )}
                        </div>
                        <p className="mt-0.5 text-xs font-mono text-graphite-400 break-all">
                          {row.email}
                        </p>
                      </td>

                      {/* Track */}
                      <td className="py-3.5 px-4 align-top">
                        <span className="inline-block px-2 py-0.5 rounded text-xs font-medium bg-graphite-800 text-graphite-200 border border-graphite-700">
                          {levelLabel(row.difficulty_level)}
                        </span>
                        <p className="mt-1 text-xs font-mono text-graphite-300">
                          {t("admin.learners.scenarioProgress", {
                            completed: row.completed_scenarios,
                            max: row.selected_max_scenarios,
                          })}
                        </p>
                      </td>

                      {/* Stage */}
                      <td className="py-3.5 px-4 align-top space-y-1">
                        <span
                          className={cn(
                            "inline-block px-2.5 py-0.5 rounded-full text-xs font-medium border",
                            stageBadgeClass(row.current_stage),
                          )}
                        >
                          {stageLabel(row.current_stage)}
                        </span>
                        {unlockTxt && (
                          <p className="text-xs text-graphite-400">{unlockTxt}</p>
                        )}
                      </td>

                      {/* Pre / Post / Delta */}
                      <td className="py-3.5 px-4 align-top font-mono text-xs space-y-0.5">
                        <div className="text-graphite-200">
                          {formatScorePct(row.pre_test_score)} → {formatScorePct(row.post_test_score)}
                        </div>
                        <div
                          className={cn(
                            "font-semibold",
                            row.learning_gain === null
                              ? "text-graphite-500"
                              : row.learning_gain >= 0
                                ? "text-emerald-400"
                                : "text-rose-400",
                          )}
                        >
                          Δ {formatLearningGain(row.learning_gain)}
                        </div>
                      </td>

                      {/* Proficiency */}
                      <td className="py-3.5 px-4 align-top space-y-1.5">
                        <div className="text-xs font-mono font-semibold text-white">
                          {formatScorePct(row.average_proficiency)}
                        </div>
                        <div className="flex flex-wrap gap-1">
                          {domainEntries.map(([label, score]) => (
                            <span
                              key={label}
                              className={cn(
                                "px-1.5 py-0.5 rounded text-xs font-mono border",
                                score === null
                                  ? "bg-graphite-950 text-graphite-500 border-graphite-800"
                                  : score >= 70
                                    ? "bg-emerald-500/15 text-emerald-300 border-emerald-500/30"
                                    : "bg-amber-500/15 text-amber-300 border-amber-500/30",
                              )}
                            >
                              {label}
                            </span>
                          ))}
                        </div>
                      </td>

                      {/* Activity */}
                      <td className="py-3.5 px-4 align-top font-mono text-xs space-y-0.5">
                        <div className="text-graphite-100">
                          {formatElapsedDuration(row.total_simulation_elapsed_sec)}
                        </div>
                        <div className="text-graphite-400">
                          {row.last_login ? formatDate(row.last_login) : "—"}
                        </div>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}

        {/* Pagination */}
        {pagination && pagination.total_items > 0 && (
          <div className="flex flex-col sm:flex-row items-center justify-between gap-3 px-4 py-3 border-t border-graphite-800 bg-graphite-950/50 text-xs text-graphite-300">
            <div>
              {t("admin.learners.paginationShowing", {
                from: fromIdx,
                to: toIdx,
                total: pagination.total_items,
              })}
            </div>
            <div className="flex items-center gap-2">
              <button
                type="button"
                disabled={pagination.page <= 1}
                onClick={() => updateFilters({ page: pagination.page - 1 }, false)}
                className="inline-flex items-center gap-1 px-3 py-1.5 rounded-md border border-graphite-700 bg-graphite-900 text-graphite-200 disabled:opacity-40 hover:text-white"
              >
                <ChevronLeft className="w-3.5 h-3.5" />
                <span>{t("admin.learners.paginationPrev")}</span>
              </button>
              <span className="font-mono px-2">
                {t("admin.learners.paginationPageOf", {
                  page: pagination.page,
                  totalPages: pagination.total_pages,
                })}
              </span>
              <button
                type="button"
                disabled={pagination.page >= pagination.total_pages}
                onClick={() => updateFilters({ page: pagination.page + 1 }, false)}
                className="inline-flex items-center gap-1 px-3 py-1.5 rounded-md border border-graphite-700 bg-graphite-900 text-graphite-200 disabled:opacity-40 hover:text-white"
              >
                <span>{t("admin.learners.paginationNext")}</span>
                <ChevronRight className="w-3.5 h-3.5" />
              </button>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
