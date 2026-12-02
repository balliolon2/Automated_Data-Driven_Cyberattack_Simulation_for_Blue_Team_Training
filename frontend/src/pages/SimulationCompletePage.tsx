import { useState, useEffect } from "react";
import { useNavigate } from "react-router-dom";
import axios from "axios";
import { AlertTriangle, Award, ChevronRight, Loader2 } from "lucide-react";
import DomainBreakdown from "../components/DomainBreakdown";
import ScenarioProgress from "../components/ScenarioProgress";
import { useI18n } from "../i18n";
import { resolveApiError } from "../i18n/format";
import {
  resolvePostTestEligibility,
  resolveStartPostTestErrorAction,
  type SimulationStatusEligibilityInput,
} from "../lib/postTestUnlock";

interface DomainStatus {
  domain_id: string;
  domain_name: string;
  proficiency_score: number;
  threshold: number;
  passed: boolean;
}

export default function SimulationCompletePage() {
  const { t } = useI18n();
  const [loading, setLoading] = useState(true);
  const [startingPostTest, setStartingPostTest] = useState(false);
  const [startError, setStartError] = useState<string | null>(null);
  const [statusError, setStatusError] = useState(false);
  const [domainProficiencies, setDomainProficiencies] = useState<DomainStatus[]>([]);
  const [statusPayload, setStatusPayload] = useState<SimulationStatusEligibilityInput>({});

  const navigate = useNavigate();

  useEffect(() => {
    const fetchStatus = async () => {
      try {
        const token = localStorage.getItem("token");
        if (!token) {
          navigate("/login");
          return;
        }

        const res = await axios.get("/api/simulation/status", {
          headers: { Authorization: `Bearer ${token}` }
        });

        setDomainProficiencies(res.data.domains || []);
        setStatusPayload(res.data || {});
        setStatusError(false);
      } catch (err) {
        console.error("Failed to load simulation status:", err);
        setStatusError(true);
      } finally {
        setLoading(false);
      }
    };

    fetchStatus();
  }, [navigate]);

  const handleStartPostTest = async () => {
    setStartingPostTest(true);
    setStartError(null);
    try {
      const token = localStorage.getItem("token");
      await axios.post("/api/exams/post-test", {}, {
        headers: { Authorization: `Bearer ${token}` }
      });
      navigate("/post-test");
    } catch (err) {
      console.error("Failed to start post-test:", err);
      if (resolveStartPostTestErrorAction(err) === "resume_active") {
        navigate("/post-test");
      } else {
        setStartError(resolveApiError(err, t, t("simComplete.startPostTestFailed")));
      }
    } finally {
      setStartingPostTest(false);
    }
  };

  if (loading) {
    return (
      <div className="min-h-[60vh] flex flex-col items-center justify-center gap-3">
        <Loader2 className="w-6 h-6 text-white animate-spin" />
        <p className="text-sm font-mono text-graphite-400">{t("simComplete.loadingText")}</p>
      </div>
    );
  }

  if (statusError) {
    return (
      <div className="max-w-lg mx-auto mt-12 bg-graphite-900 p-8 rounded-lg border border-graphite-800 text-center space-y-4">
        <AlertTriangle className="w-8 h-8 text-amber-400 mx-auto" />
        <p className="text-sm font-mono text-graphite-200">{t("simComplete.loadError")}</p>
        <button
          onClick={() => navigate("/evaluation")}
          className="px-4 py-2 bg-white text-black font-semibold text-sm rounded-md hover:bg-white/90 transition-all cursor-pointer"
        >
          {t("simComplete.backToEvaluation")}
        </button>
      </div>
    );
  }

  const completedScenarios = statusPayload.completed_scenarios ?? 0;
  const maxScenarios = statusPayload.max_scenarios ?? null;
  const eligibility = resolvePostTestEligibility(statusPayload);
  const postTestEligible = eligibility.eligible;
  const unlockedByMastery = eligibility.unlockedByMastery;
  const unlockedByCap = eligibility.unlockedByCap;

  return (
    <div className="max-w-3xl mx-auto space-y-8 animate-fade-in">
      <div className="text-center space-y-3 max-w-xl mx-auto">
        <div className="inline-flex items-center justify-center p-3 rounded-md bg-graphite-900 border border-graphite-800 text-white mb-2 relative">
          <Award className="w-8 h-8 text-emerald-400" />
        </div>
        <h1 className="text-2xl sm:text-3xl font-bold tracking-tight text-white">
          {unlockedByMastery
            ? t("simComplete.titleComplete")
            : unlockedByCap
            ? t("simComplete.titleCapUnlocked")
            : t("simComplete.titleOverview")}
        </h1>
        <p className="text-base text-graphite-300 leading-relaxed font-normal">
          {unlockedByMastery
            ? t("simComplete.descComplete")
            : unlockedByCap
            ? t("simComplete.descCapUnlocked", {
                completed: completedScenarios,
                max: maxScenarios ?? "—",
              })
            : t("simComplete.descIncomplete")}
        </p>
      </div>

      <div className="grid md:grid-cols-2 gap-6">
        {/* Stats card */}
        <div className="bg-graphite-900 border border-graphite-800/80 p-6 rounded-lg space-y-6 flex flex-col justify-between">
          <div className="space-y-4">
            <h3 className="text-lg font-semibold text-white border-b border-graphite-800 pb-3">
              {t("simComplete.metricsTitle")}
            </h3>
            
            <div className="space-y-4">
              <div className="pb-2 border-b border-graphite-800/60">
                <ScenarioProgress
                  variant="card"
                  mode="completed"
                  completedScenarios={completedScenarios}
                  maxScenarios={maxScenarios}
                  postTestEligible={postTestEligible}
                  unlockedByMastery={unlockedByMastery}
                  unlockedByCap={unlockedByCap}
                />
              </div>
              <div className="space-y-3 font-mono text-sm">
                <div className="flex justify-between py-1.5 border-b border-graphite-800/60">
                  <span className="text-graphite-400">{t("simComplete.averageProficiency")}</span>
                  <span className="text-emerald-400 font-semibold">
                    {(domainProficiencies.reduce((acc, d) => acc + d.proficiency_score, 0) / Math.max(1, domainProficiencies.length)).toFixed(1)}%
                  </span>
                </div>
                <div className="flex justify-between py-1.5 border-b border-graphite-800/60">
                  <span className="text-graphite-400">{t("simComplete.statusLabel")}</span>
                  <span className={postTestEligible ? "text-emerald-400 font-semibold" : "text-amber-400 font-semibold"}>
                    {unlockedByMastery
                      ? t("simComplete.readyForExam")
                      : unlockedByCap
                      ? t("simComplete.capUnlockedStatus")
                      : t("simComplete.trainingInProgress")}
                  </span>
                </div>
              </div>
            </div>
          </div>

          <div className="space-y-2.5">
            {startError && (
              <div className="p-3.5 rounded border border-red-500/40 bg-red-950/30 text-red-200 text-sm leading-relaxed">
                {startError}
              </div>
            )}

            {postTestEligible ? (
              <>
                {unlockedByCap && (
                  <div className="p-3.5 rounded border border-emerald-500/30 bg-emerald-950/20 text-emerald-200 text-xs sm:text-sm leading-relaxed">
                    {t("simComplete.capReachedNotice", {
                      completed: completedScenarios,
                      max: maxScenarios ?? "—",
                    })}
                  </div>
                )}
                <button
                  onClick={handleStartPostTest}
                  disabled={startingPostTest}
                  className="w-full py-2.5 bg-white text-black font-semibold text-sm rounded-md hover:bg-white/90 disabled:opacity-60 transition-all duration-200 flex items-center justify-center gap-2 shadow cursor-pointer disabled:cursor-wait"
                >
                  {startingPostTest ? (
                    <>
                      <Loader2 className="w-4 h-4 animate-spin" />
                      {t("simComplete.startingPostTest")}
                    </>
                  ) : (
                    <>
                      {t("simComplete.startPostTest")}
                      <ChevronRight className="w-4 h-4" />
                    </>
                  )}
                </button>
                {unlockedByCap && (
                  <button
                    onClick={() => navigate("/evaluation")}
                    className="w-full py-2.5 bg-graphite-800 hover:bg-graphite-700 text-graphite-200 border border-graphite-700 font-semibold text-sm rounded-md transition-all duration-200 cursor-pointer"
                  >
                    {t("simComplete.backToEvaluation")}
                  </button>
                )}
              </>
            ) : (
              <>
                <button
                  onClick={() => navigate("/simulation")}
                  className="w-full py-2.5 bg-emerald-500 hover:bg-emerald-600 text-black font-semibold text-sm rounded-md transition-all duration-200 shadow-sm cursor-pointer"
                >
                  {t("simComplete.continueSimulation")}
                </button>
                <div className="p-3.5 rounded border border-amber-900/50 bg-amber-950/20 text-amber-300/90 text-xs sm:text-sm leading-relaxed">
                  {t("simComplete.postTestLockedNotice", { max: maxScenarios ?? "—" })}
                </div>
                <button
                  disabled
                  className="w-full py-2.5 bg-graphite-800 text-graphite-400 font-medium text-sm rounded-md cursor-not-allowed flex items-center justify-center gap-2 border border-graphite-700/50"
                >
                  {t("simComplete.startPostTestLocked")}
                </button>
              </>
            )}
          </div>
        </div>

        {/* Breakdown display */}
        <DomainBreakdown domains={domainProficiencies} title={t("simComplete.finalDomainStatus")} />
      </div>
    </div>
  );
}
