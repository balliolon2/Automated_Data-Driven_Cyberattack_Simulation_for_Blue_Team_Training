import { useState, useEffect, useRef } from "react";
import { useParams, useNavigate, Link } from "react-router-dom";
import axios from "axios";
import { CheckCircle2, XCircle, ChevronRight, Award, ShieldAlert, ShieldCheck, Loader2, MessageSquare, Plus, Search, BookOpen } from "lucide-react";
import DomainBreakdown, { type DomainStatus } from "../components/DomainBreakdown";
import ProficiencyHistoryChart from "../components/ProficiencyHistoryChart";
import type {
  DomainProficiencyDelta,
  ProficiencyHistoryResponse,
  ProficiencyHistoryStep,
} from "../lib/proficiencyHistory";
import ScenarioProgress from "../components/ScenarioProgress";
import TrainingLevelBadge from "../components/TrainingLevelBadge";
import type { TrainingDifficultyLevel } from "../lib/trainingConfig";
import { useI18n } from "../i18n";
import { resolveScenarioLocale } from "../i18n/format";
import { resolvePostTestEligibility, type SimulationStatusEligibilityInput } from "../lib/postTestUnlock";
import type { LocalizableScenario } from "../i18n/types";
import { cn } from "../lib/utils";

interface TelemetryLog {
  timestamp?: string;
  source?: string;
  severity?: string;
  message?: string;
  [key: string]: unknown;
}

interface FindingResult {
  id: string;
  description: string;
  domain_id: string;
  found: boolean;
  points: number;
  earned?: number;
  evidence_log_indices?: number[] | null;
  matched_log_indices?: number[] | null;
  explanation: string;
}

interface ResponseActionResult {
  id: string;
  label: string;
  phase: string;
  domain_id: string;
  selected: boolean;
  is_correct: boolean;
  points: number;
  earned: number;
  explanation: string;
}

interface SimulationSession {
  session_id: string;
  scenario_id: string;
  difficulty_level?: TrainingDifficultyLevel;
  status: string;
  final_score: number;
  skill_gap: any;
  rubric_version?: string;
}

interface Scenario {
  title: string;
  description?: string;
  domain_id: string;
  initial_logs?: TelemetryLog[] | null;
  tp_fp_explanation?: string;
  translations?: LocalizableScenario["translations"];
}

interface ResultData {
  total_score: number;
  tp_fp_correct: boolean;
  tp_fp_points: number;
  findings_points: number;
  response_points: number;
  gross_findings_points?: number;
  evidence_penalty?: number;
  noise_log_indices?: number[] | null;
  selected_log_indices?: number[] | null;
  domain_scores: Record<string, any>;
  findings_detail: FindingResult[];
  response_detail: ResponseActionResult[];
  tp_fp_explanation: string;
}

// New sessions serialise evidence fields as arrays (empty when nothing was
// selected). Legacy stored results lack them and arrive as null, so presence
// checks must be structural rather than truthy.
function hasEvidenceReview(
  result: ResultData | null,
  session: SimulationSession | null,
): boolean {
  if (!result) return false;
  if (
    !Array.isArray(result.selected_log_indices) ||
    !Array.isArray(result.noise_log_indices) ||
    typeof result.evidence_penalty !== "number" ||
    typeof result.findings_points !== "number"
  ) {
    return false;
  }
  const findings = result.findings_detail ?? [];
  if (
    !findings.every(
      (finding) =>
        typeof finding.earned === "number" &&
        Array.isArray(finding.evidence_log_indices) &&
        Array.isArray(finding.matched_log_indices),
    )
  ) {
    return false;
  }
  // Only a recognised new-rubric session may show this panel. A missing or
  // unknown rubric_version means a legacy result, even if evidence arrays were
  // reconstructed, so those keep the old findings presentation.
  const rubricVersion = session?.rubric_version;
  if (
    typeof rubricVersion !== "string" ||
    rubricVersion.length === 0 ||
    rubricVersion.startsWith("rubric-v1")
  ) {
    return false;
  }
  return true;
}

function logField(log: TelemetryLog | undefined, ...keys: string[]): string {
  if (!log) return "—";
  for (const key of keys) {
    const value = log[key];
    if (value !== undefined && value !== null && String(value).length > 0) {
      return String(value);
    }
  }
  return "—";
}

function EvidenceLogRow({
  index,
  log,
  tone = "default",
}: {
  index: number;
  log?: TelemetryLog;
  tone?: "default" | "matched" | "missed" | "noise";
}) {
  const accent =
    tone === "matched"
      ? "border-emerald-500/20 bg-emerald-950/5"
      : tone === "missed"
        ? "border-graphite-800/80 bg-graphite-950/40"
        : tone === "noise"
          ? "border-red-500/15 bg-red-950/5"
          : "border-graphite-800/80 bg-graphite-950/40";

  return (
    <div className={cn("rounded border px-3.5 py-2.5 font-mono text-log space-y-1", accent)}>
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-graphite-400">
        <span className="text-cyan-300">#{index}</span>
        <span>{logField(log, "timestamp", "Timestamp")}</span>
        <span className="text-sky-300">{logField(log, "source", "Source")}</span>
        <span className="uppercase font-bold text-amber-400">
          {logField(log, "severity", "Severity")}
        </span>
      </div>
      <p className="text-graphite-100 break-words">
        {logField(log, "message", "Message")}
      </p>
    </div>
  );
}

export default function ScenarioResultPage() {
  const { locale, t } = useI18n();
  const { id } = useParams<{ id: string }>();
  const [loading, setLoading] = useState(true);
  const [session, setSession] = useState<SimulationSession | null>(null);
  const [scenario, setScenario] = useState<Scenario | null>(null);
  const [result, setResult] = useState<ResultData | null>(null);
  const [domainProficiencies, setDomainProficiencies] = useState<DomainStatus[]>([]);
  const [statusPayload, setStatusPayload] = useState<SimulationStatusEligibilityInput>({ needs_training: true });
  const [resultProgress, setResultProgress] = useState<{
    completed_scenarios?: number;
    max_scenarios?: number;
    scenario_order_number?: number;
    training_level?: TrainingDifficultyLevel;
  }>({});
  const [linkedThreads, setLinkedThreads] = useState<any[]>([]);
  const [threadsLoading, setThreadsLoading] = useState(false);
  const [backfillingTranslation, setBackfillingTranslation] = useState(false);
  const [historySteps, setHistorySteps] = useState<ProficiencyHistoryStep[]>([]);
  const [historyThreshold, setHistoryThreshold] = useState(70);

  const localeRef = useRef(locale);
  useEffect(() => {
    localeRef.current = locale;
  }, [locale]);
  const attemptedThSessionRef = useRef<string | null>(null);

  const navigate = useNavigate();

  useEffect(() => {
    const fetchResults = async () => {
      try {
        const token = localStorage.getItem("token");
        if (!token) {
          navigate("/login");
          return;
        }

        const requestLocale = localeRef.current;
        // 1. Fetch result payload and proficiency timeline in parallel
        const [res, historySettled] = await Promise.all([
          axios.get(`/api/simulation/result/${id}`, {
            headers: { Authorization: `Bearer ${token}` }
          }),
          axios.get<ProficiencyHistoryResponse>("/api/simulation/proficiency-history", {
            headers: { Authorization: `Bearer ${token}` }
          }).catch(() => null),
        ]);
        if (historySettled?.data) {
          setHistorySteps(Array.isArray(historySettled.data.steps) ? historySettled.data.steps : []);
          if (typeof historySettled.data.threshold === "number") {
            setHistoryThreshold(historySettled.data.threshold);
          }
        }

        if (requestLocale === "th" && id) {
          attemptedThSessionRef.current = id;
        }
        setSession(res.data.session);
        setScenario(res.data.scenario);
        const rawDeltas: DomainProficiencyDelta[] | undefined = Array.isArray(res.data.domain_deltas)
          ? res.data.domain_deltas
          : undefined;
        if (rawDeltas && rawDeltas.length > 0) {
          setDomainProficiencies(
            rawDeltas.map((d) => ({
              domain_id: d.domain_id,
              domain_name: d.domain_name,
              proficiency_score: d.score_after,
              threshold: d.threshold,
              passed: d.passed,
              score_before: d.score_before,
              delta: d.delta,
            })),
          );
        } else {
          setDomainProficiencies(res.data.domain_proficiencies || []);
        }
        setResult(res.data.result);
        setResultProgress({
          completed_scenarios:
            typeof res.data.completed_scenarios === "number"
              ? res.data.completed_scenarios
              : undefined,
          max_scenarios:
            typeof res.data.max_scenarios === "number"
              ? res.data.max_scenarios
              : undefined,
          scenario_order_number:
            typeof res.data.scenario_order_number === "number"
              ? res.data.scenario_order_number
              : undefined,
          training_level:
            res.data.training_level === "beginner" ||
            res.data.training_level === "intermediate" ||
            res.data.training_level === "advanced"
              ? res.data.training_level
              : res.data.session?.difficulty_level === "beginner" ||
                  res.data.session?.difficulty_level === "intermediate" ||
                  res.data.session?.difficulty_level === "advanced"
                ? res.data.session.difficulty_level
                : undefined,
        });

        // 2. Fetch the simulation status to see if training is still needed
        const statusRes = await axios.get("/api/simulation/status", {
          headers: { Authorization: `Bearer ${token}` }
        });
        setStatusPayload(statusRes.data || {});

        // 3. Fetch linked analysis threads if scenario exists
        if (res.data.session?.scenario_id) {
          setThreadsLoading(true);
          try {
            const threadRes = await axios.get(`/api/threads?scenario_id=${res.data.session.scenario_id}`, {
              headers: { Authorization: `Bearer ${token}` },
            });
            setLinkedThreads(threadRes.data.threads || []);
          } catch (tErr) {
            console.error("Failed to load linked threads:", tErr);
          } finally {
            setThreadsLoading(false);
          }
        }

      } catch (err) {
        console.error("Failed to load scenario results:", err);
      } finally {
        setLoading(false);
      }
    };

    fetchResults();
  }, [id, navigate]);

  useEffect(() => {
    if (locale !== "th" || !id || !scenario || scenario.translations?.th?.description) {
      return;
    }
    if (attemptedThSessionRef.current === id) {
      return;
    }
    attemptedThSessionRef.current = id;

    const token = localStorage.getItem("token");
    if (!token) return;

    let cancelled = false;
    Promise.resolve()
      .then(() => {
        if (cancelled) return null;
        setBackfillingTranslation(true);
        return axios.get(`/api/simulation/result/${id}`, {
          headers: { Authorization: `Bearer ${token}` },
        });
      })
      .then((res) => {
        if (!cancelled && res?.data?.scenario) {
          setScenario(res.data.scenario);
        }
      })
      .catch((err) => {
        console.error("Failed to backfill Thai result translation:", err);
      })
      .finally(() => {
        if (!cancelled) {
          setBackfillingTranslation(false);
        }
      });

    return () => {
      cancelled = true;
    };
  }, [locale, id, scenario]);

  const completedScenarios =
    resultProgress.completed_scenarios ?? statusPayload.completed_scenarios ?? 0;
  const maxScenarios =
    resultProgress.max_scenarios ?? statusPayload.max_scenarios ?? null;
  const scenarioOrderNumber = resultProgress.scenario_order_number ?? null;
  const needsTraining = Boolean(statusPayload.needs_training);
  const eligibility = resolvePostTestEligibility({
    ...statusPayload,
    completed_scenarios: completedScenarios,
    max_scenarios: maxScenarios ?? undefined,
  });

  const handleNext = () => {
    if (id) {
      localStorage.setItem(`ack_session_${id}`, "true");
    }
    if (!eligibility.eligible && needsTraining) {
      navigate("/simulation");
    } else {
      navigate("/simulation/complete");
    }
  };

  if (loading) {
    return (
      <div className="min-h-[60vh] flex flex-col items-center justify-center gap-3">
        <Loader2 className="w-6 h-6 text-white animate-spin" />
        <p className="text-sm font-mono text-graphite-400">{t("result.loadingText")}</p>
      </div>
    );
  }

  if (!session || !scenario || !result) {
    return (
      <div className="text-center py-12 text-graphite-400 font-mono text-sm">
        {t("result.loadFailed")}
      </div>
    );
  }

  const localizedScenario = resolveScenarioLocale(
    {
      title: scenario.title,
      description: scenario.description,
      tp_fp_explanation: scenario.tp_fp_explanation || result.tp_fp_explanation,
      initial_logs: scenario.initial_logs ?? undefined,
      translations: scenario.translations,
    },
    locale,
  );
  const localizedTpFpExplanation =
    localizedScenario.tp_fp_explanation || result.tp_fp_explanation;

  const activeHistoryStep = historySteps.find((s) => s.session_id === session.session_id);
  const highlightedDomains =
    activeHistoryStep?.affected_domain_ids && activeHistoryStep.affected_domain_ids.length > 0
      ? activeHistoryStep.affected_domain_ids
      : scenario.domain_id
        ? [scenario.domain_id]
        : [];

  const showEvidenceReview = hasEvidenceReview(result, session);
  const initialLogs: TelemetryLog[] = Array.isArray(scenario.initial_logs)
    ? scenario.initial_logs
    : [];
  const logAt = (index: number): TelemetryLog | undefined => initialLogs[index];
  const selectedLogIndices = showEvidenceReview ? result.selected_log_indices ?? [] : [];
  const noiseLogIndices = showEvidenceReview ? result.noise_log_indices ?? [] : [];
  const findingsDetail = result.findings_detail ?? [];
  // Gross credit is server-owned. Older responses without the field fall back
  // to the server's net findings points plus its evidence penalty; the client
  // never re-derives scoring from per-finding earned values.
  const grossFindingCredit =
    typeof result.gross_findings_points === "number"
      ? result.gross_findings_points
      : typeof result.findings_points === "number" &&
          typeof result.evidence_penalty === "number"
        ? result.findings_points + result.evidence_penalty
        : null;

  const activeTrackLevel: TrainingDifficultyLevel =
    resultProgress.training_level ||
    (session.difficulty_level === "beginner" ||
    session.difficulty_level === "intermediate" ||
    session.difficulty_level === "advanced"
      ? session.difficulty_level
      : "advanced");

  return (
    <div className="space-y-8 animate-fade-in">
      {/* Page Header */}
      <div className="text-center space-y-2 max-w-2xl mx-auto">
        <div className="inline-flex items-center justify-center p-3 rounded-md bg-graphite-900 border border-graphite-800 text-white mb-2">
          <Award className="w-6 h-6" />
        </div>
        <div className="flex justify-center">
          <TrainingLevelBadge level={activeTrackLevel} />
        </div>
        <h1 className="text-3xl font-bold tracking-tight text-white">{t("result.pageTitle")}</h1>
        <p className="text-sm sm:text-base text-graphite-300 font-mono">
          {t("result.incidentAuditFor")} <span className="text-white font-semibold">{localizedScenario.title}</span>
        </p>
        {locale === "th" && !scenario.translations?.th?.description && !backfillingTranslation && (
          <p className="text-xs text-amber-300/90 font-mono">
            {t("simulation.legacyUntranslatedNotice")}
          </p>
        )}
      </div>

      <div className="grid md:grid-cols-3 gap-6">
        {/* Left Side: Score & Profiles */}
        <div className="space-y-6">
          {/* Main Score Panel */}
          <div className="bg-graphite-900 border border-graphite-800/80 p-6 rounded-lg flex flex-col items-center justify-center text-center space-y-3">
            <div className="text-5xl font-extrabold text-white font-mono tracking-tighter">
              {result.total_score.toFixed(0)}
              <span className="text-sm text-graphite-400 font-medium ml-1">/ 100</span>
            </div>
            <div className="text-xs font-semibold text-graphite-300 uppercase tracking-wider font-mono">
              {t("result.performanceScore")}
            </div>
            <div className={cn(
              "px-3 py-1 rounded text-xs font-mono font-semibold border",
              result.total_score >= 70 
                ? "bg-emerald-500/10 text-emerald-400 border-emerald-500/20" 
                : "bg-amber-500/10 text-amber-400 border-amber-500/20"
            )}>
              {result.total_score >= 70 ? t("result.tacticalPass") : t("result.retrainingAdvised")}
            </div>
            <div className="w-full border-t border-graphite-800/80 pt-4 text-left">
              <ScenarioProgress
                variant="card"
                mode="completed"
                summaryTextMode="summary"
                showRemaining
                completedScenarios={completedScenarios}
                maxScenarios={maxScenarios}
                scenarioOrderNumber={scenarioOrderNumber}
                postTestEligible={eligibility.eligible}
                unlockedByMastery={eligibility.unlockedByMastery}
                unlockedByCap={eligibility.unlockedByCap}
              />
            </div>
          </div>

          {/* Domain Breakdown */}
          <DomainBreakdown domains={domainProficiencies} title={t("result.updatedDomainProficiency")} />

          {/* Historical Proficiency Trend Chart */}
          <ProficiencyHistoryChart
            steps={historySteps}
            threshold={historyThreshold}
            highlightDomainIds={highlightedDomains}
            activeStepIndex={activeHistoryStep?.step_index}
          />

          {eligibility.unlockedByCap && (
            <div className="p-3.5 rounded border border-emerald-500/30 bg-emerald-950/20 text-emerald-200 text-xs sm:text-sm leading-relaxed">
              {t("result.capReachedUnlockedHint", {
                completed: completedScenarios,
                max: maxScenarios ?? "—",
              })}
            </div>
          )}

          {/* Action Button */}
          <button
            onClick={handleNext}
            className="w-full py-2.5 bg-white text-black font-semibold text-sm rounded-md hover:bg-white/90 transition-all duration-200 flex items-center justify-center gap-2 cursor-pointer"
          >
            {!eligibility.eligible && needsTraining ? (
              <>
                {t("result.nextTrainingScenario")}
                <ChevronRight className="w-4 h-4" />
              </>
            ) : (
              <>
                {t("result.proceedToPostTestSummary")}
                <CheckCircle2 className="w-4 h-4" />
              </>
            )}
          </button>

          {scenario?.domain_id && (
            <button
              onClick={() => navigate(`/learn?domain=${encodeURIComponent(scenario.domain_id)}`)}
              className="w-full py-2.5 bg-graphite-800 hover:bg-graphite-700 text-graphite-200 border border-graphite-700 font-semibold text-sm rounded-md transition-all duration-200 flex items-center justify-center gap-2 cursor-pointer"
            >
              <BookOpen className="w-4 h-4" />
              {t("result.reviewDomainTheory")}
            </button>
          )}
        </div>

        {/* Right Side: Analysis reviews */}
        <div className="md:col-span-2 space-y-6">
          {/* Triage Decision */}
          <div className="bg-graphite-900 border border-graphite-800/80 p-6 rounded-lg space-y-4">
            <div className="flex items-center justify-between border-b border-graphite-800 pb-3">
              <h3 className="font-semibold text-lg text-white flex items-center gap-2">
                {t("result.triageClassification")}
              </h3>
              {result.tp_fp_correct ? (
                <span className="flex items-center gap-1.5 text-sm font-semibold text-emerald-400">
                  <ShieldCheck className="w-4 h-4" /> {t("result.correctBadge")}
                </span>
              ) : (
                <span className="flex items-center gap-1.5 text-sm font-semibold text-red-400">
                  <ShieldAlert className="w-4 h-4" /> {t("result.incorrectBadge")}
                </span>
              )}
            </div>

            <div className={cn(
              "p-4 rounded border",
              result.tp_fp_correct 
                ? "bg-emerald-950/10 border-emerald-500/15 text-emerald-200" 
                : "bg-red-950/10 border-red-500/15 text-red-200"
            )}>
              <div className="font-semibold text-xs mb-2 uppercase tracking-wider font-mono text-white">
                {t("result.explanationLabel")}
              </div>
              <p className="text-base leading-relaxed font-normal">
                {localizedTpFpExplanation}
              </p>
            </div>
          </div>

          {/* Key Findings */}
          <div className="bg-graphite-900 border border-graphite-800/80 p-6 rounded-lg space-y-4">
            <h3 className="font-semibold text-lg text-white border-b border-graphite-800 pb-3">
              {t("result.detectFindingsTitle")}
            </h3>
            
            <div className="space-y-4">
              {findingsDetail.map((finding) => {
                const matched =
                  Array.isArray(finding.matched_log_indices) ? finding.matched_log_indices : [];
                const acceptable =
                  Array.isArray(finding.evidence_log_indices) ? finding.evidence_log_indices : [];
                const earned = finding.earned ?? (finding.found ? finding.points : 0);
                const findingDesc = localizedScenario.findingDescription(finding.id, finding.description);
                const findingExp = localizedScenario.findingExplanation(finding.id, finding.explanation);

                return (
                  <div
                    key={finding.id}
                    className={cn(
                      "p-4 sm:p-5 rounded border flex gap-3 items-start transition-all text-base font-normal",
                      finding.found
                        ? "bg-emerald-950/5 border-emerald-500/15"
                        : "bg-graphite-950/40 border-graphite-800/80"
                    )}
                  >
                    {finding.found ? (
                      <CheckCircle2 className="w-5 h-5 text-emerald-400 shrink-0 mt-0.5" />
                    ) : (
                      <XCircle className="w-5 h-5 text-graphite-500 shrink-0 mt-0.5" />
                    )}
                    {showEvidenceReview ? (
                      <div className="min-w-0 flex-1 space-y-2.5">
                        <div className="flex flex-wrap items-center gap-2">
                          <span className="font-semibold text-white text-base leading-snug">{findingDesc}</span>
                          <span className="px-2 py-0.5 rounded bg-graphite-950 border border-graphite-800 text-xs font-mono text-graphite-300 uppercase">
                            {finding.domain_id}
                          </span>
                          <span
                            className={cn(
                              "text-xs font-mono font-bold uppercase tracking-wider",
                              finding.found ? "text-emerald-400" : "text-graphite-400"
                            )}
                          >
                            {finding.found ? t("result.foundBadge") : t("result.missedBadge")}
                          </span>
                          <span className="text-xs font-mono text-graphite-300">
                            {earned} / {finding.points} {t("result.ptsUnit")}
                          </span>
                        </div>
                        <p className="text-base text-graphite-300 leading-relaxed">
                          {findingExp}
                        </p>

                        {finding.found && matched.length > 0 && (
                          <div className="space-y-2 pt-1">
                            <div className="text-xs font-mono uppercase tracking-wider text-emerald-400">
                              {t("result.matchedEvidenceLabel")}
                            </div>
                            {matched.map((index) => (
                              <EvidenceLogRow
                                key={`matched-${finding.id}-${index}`}
                                index={index}
                                log={logAt(index)}
                                tone="matched"
                              />
                            ))}
                          </div>
                        )}

                        {!finding.found && acceptable.length > 0 && (
                          <div className="space-y-2 pt-1">
                            <div className="text-xs font-mono uppercase tracking-wider text-graphite-400">
                              {t("result.acceptableEvidenceLabel")}
                            </div>
                            {acceptable.map((index) => (
                              <EvidenceLogRow
                                key={`acceptable-${finding.id}-${index}`}
                                index={index}
                                log={logAt(index)}
                                tone="missed"
                              />
                            ))}
                          </div>
                        )}
                      </div>
                    ) : (
                      <div className="space-y-1.5">
                        <div className="flex flex-wrap items-center gap-2">
                          <span className="font-semibold text-white text-base leading-snug">{findingDesc}</span>
                          <span className="px-2 py-0.5 rounded bg-graphite-950 border border-graphite-800 text-xs font-mono text-graphite-300 uppercase">
                            {finding.domain_id}
                          </span>
                        </div>
                        <p className="text-base text-graphite-300 leading-relaxed">
                          {findingExp}
                        </p>
                      </div>
                    )}
                  </div>
                );
              })}
            </div>
          </div>

          {/* Evidence Review */}
          {showEvidenceReview && (
            <div className="bg-graphite-900 border border-graphite-800/80 p-6 rounded-lg space-y-4">
              <div className="flex flex-wrap items-center justify-between gap-2 border-b border-graphite-800 pb-3">
                <h3 className="font-semibold text-lg text-white flex items-center gap-2">
                  <Search className="w-4 h-4 text-cyan-300" />
                  {t("result.evidenceReviewTitle")}
                </h3>
                <span className="text-xs font-mono text-graphite-300">
                  {t(
                    selectedLogIndices.length === 1
                      ? "result.selectedEvidenceOne"
                      : "result.selectedEvidenceMany",
                    { count: selectedLogIndices.length },
                  )}
                </span>
              </div>

              {locale === "th" && (
                <p className="text-xs font-mono text-sky-300 bg-sky-950/20 border border-sky-500/20 rounded px-3.5 py-2">
                  {t("result.rawLogsEnglishNotice")}
                </p>
              )}

              <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
                <div className="rounded border border-graphite-800/80 bg-graphite-950/40 p-3.5">
                  <div className="text-xs font-mono uppercase tracking-wider text-graphite-400">
                    {t("result.grossFindingCredit")}
                  </div>
                  <div className="mt-1 text-xl font-mono font-bold text-white">
                    {grossFindingCredit ?? "—"} {t("result.ptsUnit")}
                  </div>
                </div>
                <div className="rounded border border-graphite-800/80 bg-graphite-950/40 p-3.5">
                  <div className="text-xs font-mono uppercase tracking-wider text-graphite-400">
                    {t("result.evidencePenalty")}
                  </div>
                  <div
                    className={cn(
                      "mt-1 text-xl font-mono font-bold",
                      result.evidence_penalty && result.evidence_penalty > 0
                        ? "text-red-400"
                        : "text-white"
                    )}
                  >
                    {result.evidence_penalty && result.evidence_penalty > 0
                      ? `-${result.evidence_penalty}`
                      : "0"}{" "}
                    {t("result.ptsUnit")}
                  </div>
                </div>
                <div className="rounded border border-graphite-800/80 bg-graphite-950/40 p-3.5">
                  <div className="text-xs font-mono uppercase tracking-wider text-graphite-400">
                    {t("result.netFindingsPoints")}
                  </div>
                  <div className="mt-1 text-xl font-mono font-bold text-emerald-400">
                    {result.findings_points} {t("result.ptsUnit")}
                  </div>
                </div>
              </div>

              {selectedLogIndices.length === 0 ? (
                <div className="rounded border border-dashed border-graphite-800/80 bg-graphite-950/30 px-4 py-6 text-center space-y-1.5">
                  <p className="text-sm text-graphite-200">
                    {t("result.noEvidenceTitle")}
                  </p>
                  <p className="text-xs font-mono text-graphite-400">
                    {t("result.noEvidenceDesc")}
                  </p>
                </div>
              ) : (
                <div className="space-y-3">
                  {selectedLogIndices.map((index) => {
                    const proven = findingsDetail.filter(
                      (finding) =>
                        Array.isArray(finding.matched_log_indices) &&
                        finding.matched_log_indices.includes(index)
                    );
                    const isNoise = noiseLogIndices.includes(index);

                    return (
                      <div key={`selected-${index}`} className="space-y-1.5">
                        <EvidenceLogRow
                          index={index}
                          log={logAt(index)}
                          tone={proven.length > 0 ? "matched" : isNoise ? "noise" : "default"}
                        />
                        {proven.length > 0 ? (
                          <div className="flex flex-wrap items-center gap-1.5 pl-1">
                            <span className="text-xs font-mono uppercase tracking-wider text-emerald-400">
                              {t("result.provedLabel")}
                            </span>
                            {proven.map((finding) => (
                              <span
                                key={`proven-${index}-${finding.id}`}
                                className="px-2 py-0.5 rounded bg-emerald-500/10 border border-emerald-500/20 text-xs font-mono text-emerald-300"
                              >
                                {localizedScenario.findingDescription(finding.id, finding.description)}
                              </span>
                            ))}
                          </div>
                        ) : (
                          <div className="pl-1 text-xs font-mono text-red-400">
                            {t("result.notEvidencePenalty")}
                          </div>
                        )}
                      </div>
                    );
                  })}
                </div>
              )}
            </div>
          )}

          {/* Response Plan */}
          <div className="bg-graphite-900 border border-graphite-800/80 p-6 rounded-lg space-y-4">
            <h3 className="font-semibold text-lg text-white border-b border-graphite-800 pb-3">
              {t("result.responsePlanTitle")}
            </h3>
            
            <div className="space-y-3">
              {result.response_detail.map((action) => {
                const actionLabel = localizedScenario.playbookLabel(action.id, action.label);
                const actionExp = localizedScenario.playbookExplanation(action.id, action.explanation);
                return (
                  <div 
                    key={action.id}
                    className={cn(
                      "p-4 rounded border flex gap-3 items-start transition-all text-base font-normal",
                      action.selected 
                        ? action.is_correct
                          ? "bg-emerald-950/5 border-emerald-500/15"
                          : "bg-red-950/5 border-red-500/15"
                        : "bg-graphite-950/40 border-graphite-800/80"
                    )}
                  >
                    {action.selected ? (
                      action.is_correct ? (
                        <CheckCircle2 className="w-5 h-5 text-emerald-400 shrink-0 mt-0.5" />
                      ) : (
                        <XCircle className="w-5 h-5 text-red-400 shrink-0 mt-0.5" />
                      )
                    ) : (
                      <div className="w-5 h-5 rounded-full border border-graphite-700 shrink-0 mt-0.5 flex items-center justify-center text-xs font-bold text-graphite-400 font-mono">
                        -
                      </div>
                    )}
                    
                    <div className="space-y-1.5">
                      <div className="flex flex-wrap items-center gap-2">
                        <span className="font-semibold text-white text-base leading-snug">{actionLabel}</span>
                        <span className="px-2 py-0.5 rounded bg-graphite-950 border border-graphite-800 text-xs font-mono text-graphite-300 uppercase">
                          {action.phase} · {action.domain_id}
                        </span>
                        {action.selected && (
                          <span className={cn(
                            "text-xs font-mono font-bold",
                            action.is_correct ? "text-emerald-400" : "text-red-400"
                          )}>
                            ({action.points > 0 ? `+${action.points}` : action.points} {t("result.ptsUnit")})
                          </span>
                        )}
                      </div>
                      <p className="text-base text-graphite-300 leading-relaxed">
                        {actionExp}
                      </p>
                    </div>
                  </div>
                );
              })}
            </div>
          </div>

          {/* Specialist Insights & Community Discussions */}
          <div className="p-5 sm:p-6 rounded-lg bg-graphite-900/40 border border-graphite-800 space-y-4">
            <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-2 border-b border-graphite-800 pb-3">
              <div className="flex items-center gap-2">
                <MessageSquare className="w-5 h-5 text-indigo-400" />
                <h3 className="font-bold text-lg text-white">{t("result.debriefsTitle")}</h3>
              </div>

              {(localStorage.getItem("userRole") === "specialist" || localStorage.getItem("userRole") === "admin") && (
                <button
                  onClick={() =>
                    navigate(
                      `/discussions/new?scenario_id=${session?.scenario_id}&scenario_title=${encodeURIComponent(
                        scenario?.title || ""
                      )}`
                    )
                  }
                  className="flex items-center gap-1.5 px-3.5 py-1.5 rounded bg-indigo-600 hover:bg-indigo-500 text-white text-sm font-semibold transition-colors cursor-pointer self-start sm:self-auto"
                >
                  <Plus className="w-4 h-4" />
                  <span>{t("result.writeAnalysis")}</span>
                </button>
              )}
            </div>

            {threadsLoading ? (
              <div className="py-6 text-center text-graphite-400 font-mono text-sm">
                {t("result.loadingThreads")}
              </div>
            ) : linkedThreads.length === 0 ? (
              <div className="py-8 text-center space-y-2 border border-dashed border-graphite-800/80 rounded-lg">
                <p className="text-sm text-graphite-300">
                  {t("result.noThreadsYet")}
                </p>
                {localStorage.getItem("userRole") === "specialist" || localStorage.getItem("userRole") === "admin" ? (
                  <button
                    onClick={() =>
                      navigate(
                        `/discussions/new?scenario_id=${session?.scenario_id}&scenario_title=${encodeURIComponent(
                          scenario?.title || ""
                        )}`
                      )
                    }
                    className="text-sm text-indigo-400 hover:text-indigo-300 font-semibold underline underline-offset-2 cursor-pointer"
                  >
                    {t("result.beFirstSpecialist")}
                  </button>
                ) : (
                  <Link
                    to="/discussions"
                    className="text-sm text-graphite-300 hover:text-white underline underline-offset-2 inline-block"
                  >
                    {t("result.browseDiscussions")}
                  </Link>
                )}
              </div>
            ) : (
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                {linkedThreads.map((tItem) => (
                  <div
                    key={tItem.thread_id}
                    onClick={() => navigate(`/discussions/${tItem.thread_id}`)}
                    className="p-4 rounded-lg bg-graphite-950 border border-graphite-800 hover:border-graphite-700 transition-all cursor-pointer space-y-2"
                  >
                    <div className="flex items-center justify-between text-xs">
                      <span className="font-mono text-xs text-graphite-300">
                        {t("result.byAuthor", { author: tItem.author.nickname })}
                      </span>
                      <span className="px-2 py-0.5 rounded text-xs font-mono font-bold bg-indigo-500/10 text-indigo-400 border border-indigo-500/20">
                        {tItem.author.role.toUpperCase()}
                      </span>
                    </div>

                    <h4 className="font-semibold text-white text-sm hover:text-indigo-300 transition-colors line-clamp-1">
                      {tItem.title}
                    </h4>

                    <p className="text-xs sm:text-sm text-graphite-300 line-clamp-2 leading-relaxed">
                      {tItem.content.replace(/[#*`>|]/g, "").slice(0, 100)}...
                    </p>

                    <div className="flex items-center justify-between text-xs font-mono text-graphite-400 pt-2 border-t border-graphite-800/60">
                      <span>{t("result.helpfulCount", { count: tItem.upvote_count })}</span>
                      <span className="text-indigo-400 flex items-center gap-0.5">
                        {t("result.readFull")}
                      </span>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
