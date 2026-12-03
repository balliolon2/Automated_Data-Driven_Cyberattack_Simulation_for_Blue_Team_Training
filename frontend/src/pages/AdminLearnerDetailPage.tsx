import { useEffect, useState } from "react";
import { Link, useLocation, useParams } from "react-router-dom";
import axios from "axios";
import {
  ArrowLeft,
  CheckCircle2,
  Clock,
  Eye,
  Loader2,
  ShieldAlert,
  TrendingUp,
  UserX,
} from "lucide-react";
import AdminPortalTabs from "../components/AdminPortalTabs";
import DomainBreakdown, { type DomainStatus } from "../components/DomainBreakdown";
import ProficiencyHistoryChart from "../components/ProficiencyHistoryChart";
import { useI18n } from "../i18n";
import { resolveApiError, resolveDomainName } from "../i18n/format";
import { cn } from "../lib/utils";
import {
  type AdminLearnerHistoryResponse,
  type LearnerStage,
  formatElapsedDuration,
  formatLearningGain,
  formatScorePct,
} from "../lib/adminLearners";

export default function AdminLearnerDetailPage() {
  const { id } = useParams<{ id: string }>();
  const location = useLocation();
  const { locale, t, formatDate } = useI18n();

  const token = localStorage.getItem("token");
  const userRole = localStorage.getItem("userRole");

  const fromSearch =
    (location.state as { fromSearch?: string } | null)?.fromSearch ?? "";
  const backTo = `/admin/learners${fromSearch}`;

  const [data, setData] = useState<AdminLearnerHistoryResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [notFound, setNotFound] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (userRole !== "admin" || !token || !id) {
      setLoading(false);
      return;
    }
    let cancelled = false;
    const fetchHistory = async () => {
      try {
        setLoading(true);
        setError("");
        setNotFound(false);
        const res = await axios.get<AdminLearnerHistoryResponse>(
          `/api/admin/learners/${id}/history`,
          { headers: { Authorization: `Bearer ${token}` } },
        );
        if (!cancelled) {
          setData(res.data);
        }
      } catch (err: unknown) {
        if (cancelled) return;
        const status = (err as { response?: { status?: number } })?.response?.status;
        if (status === 404) {
          setNotFound(true);
        } else {
          setError(resolveApiError(err, t, t("admin.learners.dossier.loadFailed")));
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    };
    fetchHistory();
    return () => {
      cancelled = true;
    };
  }, [id, userRole, token, t]);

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

  const unlockReasonLabel = (reason: string | null): string | null => {
    if (reason === "all_domains_passed") return t("admin.learners.unlockAllDomainsPassed");
    if (reason === "max_scenarios_reached") return t("admin.learners.unlockMaxScenariosReached");
    return null;
  };

  const verdictBadge = (verdict: string) => {
    switch (verdict) {
      case "correct_tp":
        return {
          label: t("admin.learners.dossier.verdictCorrectTP"),
          cls: "bg-emerald-500/15 text-emerald-300 border-emerald-500/30",
        };
      case "correct_fp":
        return {
          label: t("admin.learners.dossier.verdictCorrectFP"),
          cls: "bg-emerald-500/15 text-emerald-300 border-emerald-500/30",
        };
      case "incorrect_expected_tp":
        return {
          label: t("admin.learners.dossier.verdictIncorrectExpectedTP"),
          cls: "bg-rose-500/15 text-rose-300 border-rose-500/30",
        };
      case "incorrect_expected_fp":
        return {
          label: t("admin.learners.dossier.verdictIncorrectExpectedFP"),
          cls: "bg-rose-500/15 text-rose-300 border-rose-500/30",
        };
      default:
        return null;
    }
  };

  const learner = data?.learner;
  const domainStatuses: DomainStatus[] = (data?.current_proficiency ?? []).map((d) => ({
    domain_id: d.domain_id,
    domain_name: d.domain_name,
    proficiency_score: d.proficiency_score,
    threshold: d.threshold,
    passed: d.passed,
  }));

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8 space-y-6">
      <AdminPortalTabs active="learners" />

      <div>
        <Link
          to={backTo}
          className="inline-flex items-center gap-2 text-sm font-medium text-graphite-300 hover:text-white transition-colors"
        >
          <ArrowLeft className="w-4 h-4" />
          <span>{t("admin.learners.dossier.backToLearners")}</span>
        </Link>
      </div>

      {loading ? (
        <div className="rounded-xl border border-graphite-800 bg-graphite-900 py-16 flex items-center justify-center gap-2 text-sm text-graphite-300">
          <Loader2 className="w-4 h-4 animate-spin" />
          <span>Loading...</span>
        </div>
      ) : notFound ? (
        <div className="rounded-xl border border-graphite-800 bg-graphite-900 p-10 text-center space-y-3">
          <UserX className="w-10 h-10 text-graphite-400 mx-auto" />
          <h1 className="text-xl font-bold text-white">{t("admin.learners.dossier.notFoundTitle")}</h1>
          <p className="text-sm text-graphite-400">{t("admin.learners.dossier.notFoundBody")}</p>
        </div>
      ) : error ? (
        <div className="rounded-lg border border-rose-500/40 bg-rose-500/10 px-4 py-3 text-sm text-rose-200">
          {error}
        </div>
      ) : (
        data &&
        learner && (
          <div className="space-y-6">
            {/* Profile & Track Header */}
            <div className="rounded-xl border border-graphite-800 bg-graphite-900 p-6 space-y-4">
              <div className="flex flex-col lg:flex-row lg:items-start lg:justify-between gap-4">
                <div className="space-y-1.5">
                  <div className="flex flex-wrap items-center gap-2.5">
                    <h1 className="text-2xl font-bold text-white tracking-tight">
                      {learner.nickname}
                    </h1>
                    <span className="px-2 py-0.5 rounded text-xs font-mono bg-graphite-800 text-graphite-200 border border-graphite-700">
                      {learner.participant_code}
                    </span>
                    {!learner.email_verified && (
                      <span className="px-2 py-0.5 rounded text-xs font-medium bg-amber-500/15 text-amber-300 border border-amber-500/30">
                        {t("admin.learners.badgeUnverified")}
                      </span>
                    )}
                    <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded text-xs font-medium bg-graphite-800 text-graphite-200 border border-graphite-700">
                      <Eye className="w-3 h-3" />
                      {t("admin.learners.readOnlyBadge")}
                    </span>
                  </div>
                  <p className="text-sm font-mono text-graphite-300 break-all">{learner.email}</p>
                </div>

                <div className="flex flex-wrap items-center gap-2">
                  <span className="px-2.5 py-1 rounded-md text-xs font-medium bg-graphite-800 text-graphite-100 border border-graphite-700">
                    {levelLabel(learner.difficulty_level)}
                  </span>
                  <span className="px-2.5 py-1 rounded-md text-xs font-mono bg-graphite-950 text-graphite-200 border border-graphite-800">
                    {t("admin.learners.scenarioProgress", {
                      completed: learner.completed_scenarios,
                      max: learner.selected_max_scenarios,
                    })}
                  </span>
                  <span className="px-2.5 py-1 rounded-md text-xs font-medium bg-sky-500/15 text-sky-300 border border-sky-500/30">
                    {stageLabel(learner.current_stage)}
                  </span>
                  {unlockReasonLabel(learner.post_test_unlock_reason) && (
                    <span className="px-2.5 py-1 rounded-md text-xs font-medium bg-emerald-500/15 text-emerald-300 border border-emerald-500/30">
                      {unlockReasonLabel(learner.post_test_unlock_reason)}
                    </span>
                  )}
                  {learner.questionnaire_submitted && (
                    <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-md text-xs font-medium bg-emerald-500/15 text-emerald-300 border border-emerald-500/30">
                      <CheckCircle2 className="w-3.5 h-3.5" />
                      {t("admin.learners.questionnaireSubmittedTag")}
                    </span>
                  )}
                </div>
              </div>

              <div className="grid grid-cols-1 sm:grid-cols-3 gap-4 pt-3 border-t border-graphite-800 text-xs">
                <div>
                  <span className="text-graphite-400">{t("admin.learners.dossier.joinedLabel")}: </span>
                  <span className="font-mono text-graphite-200">{formatDate(learner.created_at)}</span>
                </div>
                <div>
                  <span className="text-graphite-400">{t("admin.learners.dossier.lastLoginLabel")}: </span>
                  <span className="font-mono text-graphite-200">
                    {learner.last_login ? formatDate(learner.last_login) : "—"}
                  </span>
                </div>
                <div className="flex items-center gap-1.5">
                  <Clock className="w-3.5 h-3.5 text-graphite-400" />
                  <span className="text-graphite-400">{t("admin.learners.dossier.totalTimeLabel")}: </span>
                  <span className="font-mono text-graphite-200">
                    {formatElapsedDuration(learner.total_simulation_elapsed_sec)}
                  </span>
                </div>
              </div>
            </div>

            {/* Pre-Test vs Post-Test + Learning Gain */}
            <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
              {/* Pre-Test Card */}
              <div className="rounded-xl border border-graphite-800 bg-graphite-900 p-5 space-y-2">
                <div className="flex items-center justify-between gap-2">
                  <p className="text-xs font-semibold uppercase tracking-wider text-graphite-400">
                    {t("admin.learners.dossier.preTestTitle")}
                  </p>
                  {data.exams.pre_test?.difficulty_level && (
                    <span className="px-2 py-0.5 rounded text-xs font-medium bg-graphite-800 text-graphite-200 border border-graphite-700">
                      {levelLabel(data.exams.pre_test.difficulty_level)}
                    </span>
                  )}
                </div>
                {data.exams.pre_test ? (
                  <>
                    <p className="text-3xl font-bold font-mono text-white">
                      {formatScorePct(data.exams.pre_test.score)}
                    </p>
                    <p className="text-xs font-mono text-graphite-300">
                      {t("admin.learners.dossier.examScoreMeta", {
                        correct: data.exams.pre_test.correct_count,
                        total: data.exams.pre_test.total_questions,
                      })}
                      {data.exams.pre_test.time_spent_seconds != null &&
                        ` · ${formatElapsedDuration(data.exams.pre_test.time_spent_seconds)}`}
                    </p>
                    {data.exams.pre_test.completed_at && (
                      <p className="text-xs font-mono text-graphite-400">
                        {formatDate(data.exams.pre_test.completed_at)}
                      </p>
                    )}
                  </>
                ) : (
                  <p className="text-sm text-graphite-400 pt-2">
                    {t("admin.learners.dossier.examNotCompleted")}
                  </p>
                )}
              </div>

              {/* Post-Test Card */}
              <div className="rounded-xl border border-graphite-800 bg-graphite-900 p-5 space-y-2">
                <div className="flex items-center justify-between gap-2">
                  <p className="text-xs font-semibold uppercase tracking-wider text-graphite-400">
                    {t("admin.learners.dossier.postTestTitle")}
                  </p>
                  {data.exams.post_test?.difficulty_level && (
                    <span className="px-2 py-0.5 rounded text-xs font-medium bg-graphite-800 text-graphite-200 border border-graphite-700">
                      {levelLabel(data.exams.post_test.difficulty_level)}
                    </span>
                  )}
                </div>
                {data.exams.post_test ? (
                  <>
                    <p className="text-3xl font-bold font-mono text-white">
                      {formatScorePct(data.exams.post_test.score)}
                    </p>
                    <p className="text-xs font-mono text-graphite-300">
                      {t("admin.learners.dossier.examScoreMeta", {
                        correct: data.exams.post_test.correct_count,
                        total: data.exams.post_test.total_questions,
                      })}
                      {data.exams.post_test.time_spent_seconds != null &&
                        ` · ${formatElapsedDuration(data.exams.post_test.time_spent_seconds)}`}
                    </p>
                    {data.exams.post_test.completed_at && (
                      <p className="text-xs font-mono text-graphite-400">
                        {formatDate(data.exams.post_test.completed_at)}
                      </p>
                    )}
                  </>
                ) : (
                  <p className="text-sm text-graphite-400 pt-2">
                    {t("admin.learners.dossier.examNotCompleted")}
                  </p>
                )}
              </div>

              {/* Learning Gain Card */}
              <div className="rounded-xl border border-graphite-800 bg-graphite-900 p-5 space-y-2">
                <div className="flex items-center gap-1.5">
                  <TrendingUp className="w-4 h-4 text-graphite-400" />
                  <p className="text-xs font-semibold uppercase tracking-wider text-graphite-400">
                    {t("admin.learners.dossier.learningGainTitle")}
                  </p>
                </div>
                <p
                  className={cn(
                    "text-3xl font-bold font-mono",
                    data.exams.learning_gain == null
                      ? "text-graphite-500"
                      : data.exams.learning_gain >= 0
                        ? "text-emerald-400"
                        : "text-rose-400",
                  )}
                >
                  {formatLearningGain(data.exams.learning_gain)}
                </p>
                {data.exams.domain_deltas.length > 0 && (
                  <div className="pt-2 flex flex-wrap gap-1.5">
                    {data.exams.domain_deltas.map((d) => (
                      <span
                        key={d.domain_id}
                        className={cn(
                          "px-2 py-0.5 rounded text-xs font-mono border",
                          d.delta >= 0
                            ? "bg-emerald-500/10 text-emerald-300 border-emerald-500/30"
                            : "bg-rose-500/10 text-rose-300 border-rose-500/30",
                        )}
                      >
                        {d.domain_id.replace("domain", "D")}: {formatLearningGain(d.delta)}
                      </span>
                    ))}
                  </div>
                )}
              </div>
            </div>

            {/* Current 5-Domain Proficiency (Read-Only, no studyDomainHref) */}
            {domainStatuses.length > 0 ? (
              <DomainBreakdown
                domains={domainStatuses}
                title={t("admin.learners.dossier.proficiencySectionTitle")}
                showThresholdLine={true}
              />
            ) : (
              <div className="rounded-xl border border-graphite-800 bg-graphite-900 p-6 space-y-2">
                <h2 className="text-lg font-semibold text-white">
                  {t("admin.learners.dossier.proficiencySectionTitle")}
                </h2>
                <p className="text-sm text-graphite-400">
                  {t("admin.learners.dossier.proficiencyEmpty")}
                </p>
              </div>
            )}

            {/* Historical Trend Line Chart */}
            {data.proficiency_history.steps.length > 0 ? (
              <ProficiencyHistoryChart
                steps={data.proficiency_history.steps}
                threshold={data.proficiency_history.threshold}
                title={t("admin.learners.dossier.historyChartTitle")}
              />
            ) : (
              <div className="rounded-xl border border-graphite-800 bg-graphite-900 p-6 space-y-2">
                <h2 className="text-lg font-semibold text-white">
                  {t("admin.learners.dossier.historyChartTitle")}
                </h2>
                <p className="text-sm text-graphite-400">
                  {t("admin.learners.dossier.historyChartEmpty")}
                </p>
              </div>
            )}

            {/* Training Track Transitions Timeline (shown for multi-track learners) */}
            {data.level_transitions && data.level_transitions.length > 0 && (
              <div className="rounded-xl border border-indigo-500/30 bg-graphite-900 overflow-hidden">
                <div className="px-6 py-4 border-b border-graphite-800 flex items-center justify-between gap-2">
                  <h2 className="text-lg font-semibold text-white">
                    {t("admin.learners.dossier.transitionsTitle")}
                  </h2>
                </div>
                <div className="divide-y divide-graphite-800">
                  {data.level_transitions.map((tr) => (
                    <div
                      key={tr.transition_id}
                      className="px-6 py-3.5 flex flex-wrap items-center justify-between gap-3 text-sm"
                    >
                      <div className="flex flex-wrap items-center gap-2.5">
                        <span className="font-semibold text-white">
                          {levelLabel(tr.from_level)} → {levelLabel(tr.to_level)}
                        </span>
                        <span className="px-2 py-0.5 rounded text-xs font-medium bg-indigo-500/15 text-indigo-300 border border-indigo-500/30">
                          {tr.reason === "pre_test_early_pass"
                            ? t("admin.learners.dossier.transitionReasonEarlyPass")
                            : t("admin.learners.dossier.transitionReasonPostCompleted")}
                        </span>
                        {tr.previous_max_scenarios !== tr.new_max_scenarios && (
                          <span className="text-xs text-graphite-300">
                            {t("admin.learners.dossier.transitionCapDelta", {
                              prev: tr.previous_max_scenarios,
                              next: tr.new_max_scenarios,
                            })}
                          </span>
                        )}
                      </div>
                      <span className="text-xs font-mono text-graphite-400">
                        {formatDate(tr.created_at)}
                      </span>
                    </div>
                  ))}
                </div>
              </div>
            )}

            {/* Completed Scenario History Table */}
            <div className="rounded-xl border border-graphite-800 bg-graphite-900 overflow-hidden">
              <div className="px-6 py-4 border-b border-graphite-800">
                <h2 className="text-lg font-semibold text-white">
                  {t("admin.learners.dossier.scenariosSectionTitle")}
                </h2>
              </div>

              {data.scenario_history.length === 0 ? (
                <div className="p-6 text-sm text-graphite-400">
                  {t("admin.learners.dossier.scenariosEmpty")}
                </div>
              ) : (
                <div className="overflow-x-auto">
                  <table className="w-full text-left border-collapse">
                    <thead>
                      <tr className="border-b border-graphite-800 bg-graphite-950/70 text-xs font-semibold text-graphite-300 uppercase tracking-wider">
                        <th className="py-3 px-4">{t("admin.learners.dossier.colStep")}</th>
                        <th className="py-3 px-4">{t("admin.learners.dossier.colScenario")}</th>
                        <th className="py-3 px-4">{t("admin.learners.dossier.colDomain")}</th>
                        <th className="py-3 px-4">{t("admin.learners.dossier.colScore")}</th>
                        <th className="py-3 px-4">{t("admin.learners.dossier.colVerdict")}</th>
                        <th className="py-3 px-4">{t("admin.learners.dossier.colActionsTime")}</th>
                        <th className="py-3 px-4">{t("admin.learners.dossier.colCompletedAt")}</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-graphite-800/80 text-sm">
                      {data.scenario_history.map((item) => {
                        const title =
                          locale === "th" && item.scenario_title_th
                            ? item.scenario_title_th
                            : item.scenario_title;
                        const badge = verdictBadge(item.tp_fp_verdict);
                        return (
                          <tr key={item.session_id} className="hover:bg-graphite-800/40">
                            <td className="py-3 px-4 font-mono text-xs text-graphite-300">
                              S{item.step_index}
                            </td>
                            <td className="py-3 px-4">
                              <div className="font-medium text-white">{title}</div>
                              <span className="inline-block mt-1 px-2 py-0.5 rounded text-xs bg-graphite-800 text-graphite-300 border border-graphite-700">
                                {levelLabel(item.difficulty_level)}
                              </span>
                            </td>
                            <td className="py-3 px-4 text-xs text-graphite-200">
                              {resolveDomainName(item.domain_id, item.domain_name, locale)}
                            </td>
                            <td className="py-3 px-4 font-mono text-xs text-white">
                              {formatScorePct(item.final_score)}
                            </td>
                            <td className="py-3 px-4">
                              {badge ? (
                                <span
                                  className={cn(
                                    "inline-block px-2 py-0.5 rounded text-xs font-medium border",
                                    badge.cls,
                                  )}
                                >
                                  {badge.label}
                                </span>
                              ) : (
                                <span className="font-mono text-xs text-graphite-500">—</span>
                              )}
                            </td>
                            <td className="py-3 px-4 font-mono text-xs text-graphite-300">
                              <div>
                                {t("admin.learners.dossier.actionsCount", { count: item.total_actions })}
                              </div>
                              <div className="text-graphite-400">
                                {formatElapsedDuration(item.elapsed_seconds)}
                              </div>
                            </td>
                            <td className="py-3 px-4 font-mono text-xs text-graphite-300">
                              {item.completed_at ? formatDate(item.completed_at) : "—"}
                            </td>
                          </tr>
                        );
                      })}
                    </tbody>
                  </table>
                </div>
              )}
            </div>
          </div>
        )
      )}
    </div>
  );
}
