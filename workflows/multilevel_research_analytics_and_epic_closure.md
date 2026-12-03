# Workflow: Multi-Level & Scenario-Volume Research Analytics and Epic #106 Closure

**GitHub Issue:** [#106 — [Epic] Multi-Level Training Tracks (Beginner / Intermediate / Advanced) & Configurable Max Scenarios](https://github.com/balliolon2/Automated_Data-Driven_Cyberattack_Simulation_for_Blue_Team_Training/issues/106)  
**Status:** `/loop-me` Grilling Rounds 1–3 Settled (`R1 Q1–Q2`, `R2 Q1–Q5`, `R3 Q1–Q3` Resolved, 2026-12-03) — Ready for Implementation  
**Depends On (All CLOSED):**
- `#107` (`workflows/training_track_setup_and_bounds.md`) — CLOSED: provides `difficulty_level` enum, `users.training_level`, `users.max_scenarios`, `system_training_settings`, and Admin Training Config.
- `#108` (`workflows/multilevel_cited_question_banks.md`) — CLOSED: provides `R11–R16` registry and 300 bilingual Beginner/Intermediate questions.
- `#109` (`workflows/multilevel_learning_theory_hub.md`) — CLOSED: provides Beginner/Intermediate Learning Theory Hub (`/learn`) and level-scoped Stage 2 Theory Gate (`5/5` Domain Essentials).
- `#110` (`workflows/multilevel_adaptive_simulation.md`) — CLOSED: provides level-calibrated simulation engine, validators, 20 bilingual Beginner/Intermediate static fallback scenarios, and strict level isolation.
- `workflows/post_test_questionnaire.md` & `workflows/questionnaire_visualizations.md` — define `GET /api/admin/evaluations`, `GET /api/admin/evaluations/statistics`, `GET /api/admin/evaluations/export`, Recharts `ChartExportCard` SVG exports, and publication-ready LaTeX/Markdown/Academic Results generation.
- `workflows/ui_typography_readability.md` — enforces `rem`-only typography (`text-base leading-relaxed`, `text-sm`, `text-log`, `text-xs` 12px floor) via `frontend/tests/typography.test.ts`.

**Out of Scope (Tracked Separately):**
- `#111` (`[Feature] Training Level-Up Prompt when learner passes all 5 domains on Pre-Test`) remains an independent follow-up issue and does **not** block Epic `#106` closure.

---

## Objective

Complete the final research analytics deliverable promised in the Epic `#106` overview — **analyzing cross-track outcomes (`Beginner` / `Intermediate` / `Advanced`) and whether higher scenario volume (`completed_scenarios` / `selected_max_scenarios`) correlates with higher Pre → Post learning gain** — and execute the **Epic `#106` 3-Track Acceptance & Closure Gate**:

1. **Zero-DDL Track & Cap Snapshot (`controllers/evaluation_controller.go`, `dto/evaluation.go`, `services/evaluation_admin.go`)**:
   - Snapshot `training_level` and `selected_max_scenarios` inside `evaluation_metrics.skill_gap_summary` JSONB upon Post-Test questionnaire submission (zero `init.sql` / DDL changes).
   - For legacy `evaluation_metrics` rows where those JSONB fields are empty, fall back deterministically to the joined `users` record (`users.training_level` defaulting to `"advanced"`, and `services.ResolveMaxScenariosFromState(user, settings, envCap)`).
2. **Consistent `?level=` Filtering Across All 3 Admin Evaluation Endpoints (`controllers/evaluation_controller.go`)**:
   - Support `?level=all|beginner|intermediate|advanced` (omitted or `all` = all tracks; invalid value returns `400 Bad Request` with `EVALUATION_INVALID_TRAINING_LEVEL`) across:
     - `GET /api/admin/evaluations/statistics?level=...` (filters both statistical aggregations and `cohort` funnel)
     - `GET /api/admin/evaluations?level=...` (filters operational dashboard rows, summary KPIs, and `cohort` funnel)
     - `GET /api/admin/evaluations/export?format=csv|json&level=...` (exports filtered or full dataset with `training_level` and `selected_max_scenarios` columns)
3. **Multi-Level & Scenario-Volume Research Statistics (`services/evaluation_stats.go`, `dto/evaluation.go`)**:
   - Stay strictly aligned to the **Evaluated Cohort** (`evaluation_metrics` respondents) so `n` is 100% consistent across Tables 1–4, Spearman correlations, scatter plots, and the Academic Results Paragraph.
   - Add **Table 4: Track Comparison Summary (`track_comparison`)** (always 3 rows: `beginner`, `intermediate`, `advanced`) reporting `n`, Pre Mean±SD, Post Mean±SD, Learning Gain Mean±SD, Avg Completed Scenarios, CSUQ Overall, and NASA-TLX Workload.
   - Add **2 Spearman Rank Correlations** (`n >= 5` and zero-variance guards matching existing correlations):
     - Primary: `completed_scenarios_vs_learning_gain`
     - Secondary: `selected_max_scenarios_vs_learning_gain`
   - Add **Scenario Volume Bucket Summary (`volume_buckets`)** across **4 research-clean buckets**:
     - `0` (*No Simulation / Early-Pass*)
     - `1_5` (`1–5`, *Short Volume*)
     - `6_10` (`6–10`, *Standard Volume*)
     - `11_15` (`11–15`, *Extended Volume*)
   - Extend `ParticipantPlotPointDTO` with `training_level`, `completed_scenarios`, and `selected_max_scenarios` (strictly pseudonymized, zero email PII).
4. **Frontend Workbench, Charts & Publication Exporters (`AdminStatisticsPage.tsx`, `AdminEvaluationsPage.tsx`, `paperStatistics.ts`, `evaluationCharts.ts`, `en.ts`, `th.ts`)**:
   - Add Track Filter Pills (`All Tracks` | `Beginner` | `Intermediate` | `Advanced`) on `AdminStatisticsPage.tsx` and `AdminEvaluationsPage.tsx`, plus a compact Track Badge on every row in `AdminEvaluationsPage.tsx`.
   - Render **Table 4 (Track Comparison)** (visible in `All Tracks` mode), **Scenario Volume Bucket Table**, and **Scatter Plot: Completed Scenarios vs. Learning Gain** (inside `ChartExportCard` with 1-click SVG export, obeying `n >= 5` scatter guard).
   - Update **Copy LaTeX / Copy Markdown / Copy All Tables** and **Academic Results Paragraph (EN & TH)** to include Table 4 and Scenario Volume Spearman $\rho$ statistics.
5. **Epic `#106` 3-Track Acceptance & Push-Right Closure Gate**:
   - Run full Go + Frontend unit/build tests, all 3-track content/seed validators, and a live 3-track E2E sweep (`Beginner`, `Intermediate`, `Advanced` from Setup Gate → Pre-Test → `/learn` → Simulation → Post-Test → Questionnaire → Admin Paper Statistics).
   - Present **1 Push-Right Human Review Brief** before closing Epic `#106`.

---

## 1. Loop Profile

- **Loop Name**: Multi-Level Research Analytics & Epic #106 Closure Loop
- **Trigger**:
  - **Runtime (event)**: Admin opens `/admin/evaluations/statistics` or `/admin/evaluations`, switches Track Filter (`All | Beginner | Intermediate | Advanced`), or triggers CSV/JSON/SVG/LaTeX/Markdown export.
  - **Verification & Closure (manual/PR)**: Upon completing implementation, automated test + 3-track validation + E2E sweep runs end-to-end, producing one decision-ready Brief for Epic `#106` closure.
- **Checkpoint**: **1 Push-Right Human Checkpoint** at the very end (after all code, unit tests, 3-track validators, and E2E verification are green) presenting the compact Epic `#106` Closure Brief for approval before closing GitHub Issue `#106`.

---

## 2. Settled Design Decisions (`R1 Q1–Q2`, `R2 Q1–Q5`, `R3 Q1–Q3`)

| Ref | Decision | Settled Rule |
| --- | --- | --- |
| `R1 Q1` | Epic `#106` Remaining Scope | Implement Multi-Level & Scenario-Volume Research Analytics on Admin Statistics/Evaluations + execute Full 3-Track E2E Acceptance Verification, then close Epic `#106`. |
| `R1 Q2` | Boundary with Issue `#111` | Keep `#111` (`Training Level-Up Prompt`) strictly separate as a follow-up feature; do not block Epic `#106` closure on `#111`. |
| `R2 Q1` | Track Filter & Comparison Table | Support both `?level=` filtering (`All Tracks / Beginner / Intermediate / Advanced`) on Paper Statistics AND a 3-row **Track Comparison Summary Table (Table 4)** when viewing `All Tracks`, with Copy LaTeX & Copy Markdown buttons. |
| `R2 Q2` | Scenario Volume X-Variables | Compute Spearman Rank Correlation ($\rho$, $p$-value, $n \ge 5$ guard) for **both** (1) `completed_scenarios` vs. `Learning Gain` (primary: rendered as Scatter Plot with SVG export + Volume Buckets) and (2) `selected_max_scenarios` vs. `Learning Gain` (secondary: included in Correlations table & exports). |
| `R2 Q3` | Cohort Boundary | Strictly use the **Evaluated Cohort** (`evaluation_metrics` respondents) for Track Comparison, Volume Buckets, and Scenario Volume correlations so `n` matches Tables 1–3 and Academic Results 100%. |
| `R2 Q4` | Export & Academic Narrative | Add `training_level` and `selected_max_scenarios` to CSV & JSON exports (`GET /api/admin/evaluations/export`); extend Copy All LaTeX/Markdown Tables and EN/TH Academic Results Paragraph with Table 4 and Scenario Volume correlations. |
| `R2 Q5` | Closure Gate & Checkpoint | Enforce 3 automated gates (Go/Frontend unit+build, 3-track validators, live 3-track E2E sweep) followed by **1 Push-Right Human Checkpoint Brief** before closing `#106`. |
| `R3 Q1` | Zero-DDL Persistence | Snapshot `training_level` and `selected_max_scenarios` into `evaluation_metrics.skill_gap_summary` JSONB on new submissions (zero `init.sql` changes); fall back to joined `users` + `ResolveMaxScenariosFromState` for legacy rows. |
| `R3 Q2` | Uniform `?level=` Query Contract | Support `?level=all\|beginner\|intermediate\|advanced` (invalid → `400 EVALUATION_INVALID_TRAINING_LEVEL`) consistently across `/statistics`, `/evaluations`, and `/export`; add Track Filter & Track Badges to `AdminEvaluationsPage.tsx`. |
| `R3 Q3` | 4 Volume Buckets & Small-$n$ Rules | Split `completed_scenarios` into 4 buckets: `0` (*Early-Pass*), `1–5` (*Short*), `6–10` (*Standard*), `11–15` (*Extended*). Always render all 3 Track rows and all 4 Bucket rows; show `—` when `n = 0` and `Requires n ≥ 2` for SD when `n = 1`. |

---

## 3. Data & API Contract (Zero-DDL)

### 3.1 JSONB Snapshot Extension (`dto/evaluation.go`)

Add two optional fields to `EvaluationSkillGapSnapshotDTO` (stored inside existing `evaluation_metrics.skill_gap_summary` JSONB; `init.sql` untouched):

```go
type EvaluationSkillGapSnapshotDTO struct {
    SnapshotVersion      string                 `json:"snapshot_version"`
    SubmittedLocale      string                 `json:"submitted_locale"`
    TrainingLevel        string                 `json:"training_level,omitempty"`
    SelectedMaxScenarios int                    `json:"selected_max_scenarios,omitempty"`
    PreSessionID         *string                `json:"pre_session_id,omitempty"`
    PostSessionID        string                 `json:"post_session_id"`
    CompletedScenarios   int                    `json:"completed_scenarios"`
    AverageProficiency   float64                `json:"average_proficiency"`
    Domains              []DomainStatusDTO      `json:"domains"`
    QualitativeFeedback  QualitativeFeedbackDTO `json:"qualitative_feedback"`
}
```

- **On `SubmitQuestionnaire` (`controllers/evaluation_controller.go`)**:
  - Load caller's `models.User` and `system_training_settings` (reusing `services.ResolveMaxScenariosFromState(user, settings, services.ResolveMaxScenariosCap())`).
  - Normalize `training_level` (`beginner` | `intermediate` | `advanced`; fallback `"advanced"` if nil/empty).
  - Write `TrainingLevel` and `SelectedMaxScenarios` into `snapshot`.
- **On `GetAdminLearnerEvaluations()` (`controllers/evaluation_controller.go`)**:
  - Expand the `users` query from `Select("user_id, nickname")` to `Select("user_id, nickname, training_level, max_scenarios")`.
  - Load `system_training_settings` once per request and resolve each record's effective values:
    - `TrainingLevel`: prefer `metric.SkillGapSummary.TrainingLevel` if non-empty; else `user.TrainingLevel` if non-empty; else `"advanced"`.
    - `SelectedMaxScenarios`: prefer `metric.SkillGapSummary.SelectedMaxScenarios` if `> 0`; else `services.ResolveMaxScenariosFromState(user, settings, envCap)`.
  - Attach `TrainingLevel string` and `SelectedMaxScenarios int` to `services.AdminLearnerEvaluationRecord`.

### 3.2 `?level=` Query Parameter Contract

Helper `parseAdminLevelFilter(raw string) (string, bool)` in `controllers/evaluation_controller.go`:
- `""` or `"all"` (case-insensitive, trimmed) → returns `("", true)` (no filter; all tracks).
- `"beginner"`, `"intermediate"`, `"advanced"` → returns `(normalized, true)`.
- Any other value → responds `400 Bad Request` via `respondAPIError(c, http.StatusBadRequest, "EVALUATION_INVALID_TRAINING_LEVEL", "Invalid training level filter. Expected 'all', 'beginner', 'intermediate', or 'advanced'.")`.

Applied uniformly to:
1. `GET /api/admin/evaluations/statistics?level=...`
2. `GET /api/admin/evaluations?level=...`
3. `GET /api/admin/evaluations/export?format=csv|json&level=...`

When `level != ""`:
- Filter `records` to `r.TrainingLevel == level`.
- Filter `GetLearnerCohortFunnel(level)` by `COALESCE(NULLIF(users.training_level, ''), 'advanced') = ?` (or exact `users.training_level = ?` matching how legacy rows were backfilled to `'advanced'` in `#107` — using `COALESCE(NULLIF(users.training_level, ''), 'advanced') = ?` guarantees 100% consistency with the record fallback).
- For `GET /api/admin/evaluations/export`, append `_${level}` to the download filename when filtered (e.g., `soc_trainer_evaluations_beginner_20261203.csv`).

### 3.3 Extended DTOs (`dto/evaluation.go`)

1. **`AdminEvaluationRowDTO`** (powers `AdminEvaluationsPage` + CSV/JSON Export):
   - Add `TrainingLevel string` (`json:"training_level"`) and `SelectedMaxScenarios int` (`json:"selected_max_scenarios"`).
2. **`ParticipantPlotPointDTO`** (zero PII — pseudonymized `ParticipantCode` only):
   - Add:
     ```go
     TrainingLevel        string `json:"training_level" example:"beginner"`
     CompletedScenarios   int    `json:"completed_scenarios" example:"8"`
     SelectedMaxScenarios int    `json:"selected_max_scenarios" example:"10"`
     ```
3. **`TrackComparisonRowDTO`** (Table 4):
   ```go
   type TrackComparisonRowDTO struct {
       TrainingLevel      string             `json:"training_level" example:"beginner"`
       N                  int                `json:"n" example:"12"`
       PreScore           DescriptiveStatDTO `json:"pre_score"`
       PostScore          DescriptiveStatDTO `json:"post_score"`
       LearningGain       DescriptiveStatDTO `json:"learning_gain"`
       CompletedScenarios DescriptiveStatDTO `json:"completed_scenarios"`
       CSUQOverall        DescriptiveStatDTO `json:"csuq_overall"`
       NASATLXWorkload    DescriptiveStatDTO `json:"nasa_tlx_workload"`
   }
   ```
4. **`ScenarioVolumeBucketDTO`** (4 fixed buckets):
   ```go
   type ScenarioVolumeBucketDTO struct {
       BucketKey          string             `json:"bucket_key" example:"6_10"` // "0" | "1_5" | "6_10" | "11_15"
       MinScenarios       int                `json:"min_scenarios" example:"6"`
       MaxScenarios       int                `json:"max_scenarios" example:"10"`
       N                  int                `json:"n" example:"10"`
       PreScore           DescriptiveStatDTO `json:"pre_score"`
       PostScore          DescriptiveStatDTO `json:"post_score"`
       LearningGain       DescriptiveStatDTO `json:"learning_gain"`
       CompletedScenarios DescriptiveStatDTO `json:"completed_scenarios"`
   }
   ```
5. **`AdminPaperStatisticsResponse`**:
   - Add:
     ```go
     ActiveLevel     string                    `json:"active_level" example:"all"`
     TrackComparison []TrackComparisonRowDTO   `json:"track_comparison"`
     VolumeBuckets   []ScenarioVolumeBucketDTO `json:"volume_buckets"`
     ```
   - `Correlations []SpearmanCorrelationDTO` expands from 3 pairs to **5 pairs** (appending in fixed deterministic order so existing keys/tests stay backward-compatible):
     1. `learning_gain_vs_csuq_overall` (existing)
     2. `learning_gain_vs_nasa_tlx_workload` (existing)
     3. `csuq_overall_vs_nasa_tlx_workload` (existing)
     4. `completed_scenarios_vs_learning_gain` (**new primary**)
     5. `selected_max_scenarios_vs_learning_gain` (**new secondary**)

### 3.4 Statistical & Edge-Case Rules (`services/evaluation_stats.go`)

- **`TrackComparison`**: Always returns exactly 3 rows in fixed order `["beginner", "intermediate", "advanced"]`.
  - When `active_level == "all"`, each row aggregates records for that track.
  - When `active_level != "all"`, `TrackComparison` still returns the 3 canonical keys (with non-selected tracks having `n = 0` or computed from the filtered slice) and the UI hides Table 4 when a single track is active.
- **`VolumeBuckets`**: Always returns exactly 4 rows in fixed order:
  - `"0"`: `completed_scenarios == 0` (`MinScenarios: 0, MaxScenarios: 0`)
  - `"1_5"`: `1 <= completed_scenarios <= 5` (`MinScenarios: 1, MaxScenarios: 5`)
  - `"6_10"`: `6 <= completed_scenarios <= 10` (`MinScenarios: 6, MaxScenarios: 10`)
  - `"11_15"`: `completed_scenarios >= 11` (`MinScenarios: 11, MaxScenarios: 15`)
- **Small-$n$ Guardrails**:
  - Descriptive stats reuse `computeDescriptiveStat`: `n = 0` → `status = "insufficient_n"`, nil Mean/SD/CI/Median/IQR; `n = 1` → Mean/Median/Min/Max populated, SD/CI nil (`status = "insufficient_n"`).
  - Spearman correlations reuse `computeSpearmanCorrelation`: `n < 5` → `status = "insufficient_n"`; constant X or constant Y (e.g., all respondents selected `max_scenarios = 10`) → `status = "zero_variance"`, nil `rho` and `p_value`.
- **CSV Export (`services/evaluation_admin.go` `BuildEvaluationsCSV`)**:
  - Insert `training_level` and `selected_max_scenarios` immediately after `submitted_locale` (or `completed_scenarios`), neutralizing formula injection via existing CSV sanitizer and updating `services/evaluation_admin_test.go`.

---

## 4. Frontend Workbench & Visualization Contract

### 4.1 `AdminStatisticsPage.tsx` (`/admin/evaluations/statistics`)

1. **Track Filter Bar**:
   - Segmented pill selector (`All Tracks` | `Beginner` | `Intermediate` | `Advanced`) synced with URL query `?level=` (`useSearchParams`), triggering `GET /api/admin/evaluations/statistics?level=...`.
   - Active filter badge also reflected in Print header and Academic Results Paragraph context.
2. **Table 4 — Cross-Track Performance & Usability Comparison** (shown when `active_level === "all"`):
   - Columns: `Training Track`, `n`, `Pre-Test (Mean ± SD)`, `Post-Test (Mean ± SD)`, `Learning Gain (Mean ± SD)`, `Completed Scenarios (Mean ± SD)`, `CSUQ Overall (Mean ± SD)`, `NASA-TLX Workload (Mean ± SD)`.
   - Includes **Copy LaTeX** and **Copy Markdown** buttons (`buildLatexTable4`, `buildMarkdownTable4`).
   - Empty rows (`n = 0`) show `—`; `n = 1` shows `Mean` with `Requires n ≥ 2` for SD.
3. **Scenario Volume vs. Learning Gain Section**:
   - **Figure 3 Scatter Plot** (`ChartExportCard` with 1-click SVG export): X-axis = `Completed Scenarios`, Y-axis = `Learning Gain (%)`, points colored/tagged by `training_level` in tooltip (`ParticipantCode`, `Track`, `Completed / Cap`, `Pre → Post`, `Gain`), badge displaying `ρ` and `p`, guarded by `isCorrelationChartUnlocked` (`n >= 5` & non-zero variance).
   - **Volume Bucket Breakdown Table**: 4 rows (`0 — Early-Pass`, `1–5 — Short`, `6–10 — Standard`, `11–15 — Extended`) showing `n`, `Pre Mean ± SD`, `Post Mean ± SD`, `Learning Gain Mean ± SD`, plus Copy LaTeX & Copy Markdown buttons (`buildLatexVolumeBuckets`, `buildMarkdownVolumeBuckets`).
4. **Table 3 Correlations Update**:
   - Automatically renders the 2 new Spearman rows (`Completed Scenarios × Learning Gain` and `Selected Max Scenarios × Learning Gain`) via `admin.statistics.correlationPairs.*` i18n keys.
5. **Copy All Tables & Academic Results Paragraph (`frontend/src/lib/paperStatistics.ts`)**:
   - `buildAllLatexTables` includes Table 4 (when `active_level === "all"`) and the Scenario Volume Bucket table.
   - `buildAcademicResultsParagraph(data, paperLang)` appends a concise sentence (EN & TH) reporting the active track scope (or cross-track counts) and the `completed_scenarios` vs. `Learning Gain` Spearman correlation (`ρ`, `p`, or small-$n$/zero-variance note).

### 4.2 `AdminEvaluationsPage.tsx` (`/admin/evaluations`)

- Add matching Track Filter Pills (`All Tracks` | `Beginner` | `Intermediate` | `Advanced`) wired to `GET /api/admin/evaluations?level=...` and passed through to the CSV/JSON Export buttons (`GET /api/admin/evaluations/export?format=...&level=...`).
- Display a color-coded **Track Badge** (`Beginner` / `Intermediate` / `Advanced`) and `Completed / Cap` (e.g., `8 / 10`) on each learner evaluation row.

### 4.3 Bilingual i18n & Typography Compliance

- Add all new keys to both `frontend/src/i18n/en.ts` and `frontend/src/i18n/th.ts` with 100% key and `{{param}}` parity.
- Strictly enforce `rem`-only typography (`text-xs` 12px floor, zero `text-[...px]`, Graphite dark theme).

---

## 5. Implementation & Verification Plan

### Step 1 — Backend Zero-DDL Snapshot, `?level=` Filtering & Statistics Engine
- Update `dto/evaluation.go`, `controllers/evaluation_controller.go`, `services/evaluation_admin.go`, `services/evaluation_stats.go`.
- Regenerate Swagger docs if annotations change (`swag init` or update doc comments cleanly).
- Add/update unit tests in:
  - `controllers/evaluation_controller_test.go` (`?level=` valid/invalid/all, cohort funnel filtering, JSONB snapshot + legacy fallback, export filename & columns)
  - `services/evaluation_stats_test.go` (Table 4 Track Comparison, 4 Volume Buckets `0 / 1–5 / 6–10 / 11–15`, `completed_scenarios` & `selected_max_scenarios` Spearman correlations, `n = 0`, `n = 1`, `n < 5`, and `zero_variance` edge cases)
  - `services/evaluation_admin_test.go` (CSV columns `training_level` & `selected_max_scenarios`)

### Step 2 — Frontend Paper Statistics, Evaluations Filter & Unit Tests
- Update `frontend/src/lib/paperStatistics.ts`, `frontend/src/lib/evaluationCharts.ts`, `frontend/src/pages/AdminStatisticsPage.tsx`, `frontend/src/pages/AdminEvaluationsPage.tsx`, `frontend/src/i18n/en.ts`, `frontend/src/i18n/th.ts`.
- Add/update Vitest suites (`frontend/tests/paperStatistics.test.ts`, `frontend/tests/evaluationCharts.test.ts`, `frontend/tests/typography.test.ts`, i18n parity check).

### Step 3 — Automated Verification Gate (All 3 Checks Required)
1. **Backend & Frontend Build + Unit Tests**:
   ```bash
   go build -o /dev/null main.go
   go test ./...
   cd frontend && npm test && npm run build
   ```
2. **Full 3-Track Content & Seed Validators**:
   ```bash
   python scripts/validate_question_banks.py
   python scripts/load_theory_to_db.py --validate-only --require-all-th
   python scripts/validate_scenario_banks.py
   python scripts/validate_evidence_mapping.py
   ```
3. **Full 3-Track Live E2E Acceptance Sweep** (Docker stack running):
   - Seed all 3 tracks (`load_exams_to_db.py`, `load_theory_to_db.py`, `load_scenarios_to_db.py`).
   - Run `python scripts/test_integration.py`.
   - Execute 3-track end-to-end verification (`Beginner`, `Intermediate`, `Advanced` test learners with varied `max_scenarios` e.g. `5`, `10`, `15`):
     `Setup Gate → 30-Q Pre-Test → 5/5 Stage 2 Theory Gate (/learn) → Level-Isolated Simulation → 30-Q Zero-Overlap Post-Test → Post-Test Questionnaire → Admin Paper Statistics (?level=all/beginner/intermediate/advanced, Table 4, Volume Buckets, Spearman Correlations, CSV/JSON Export)`.

### Step 4 — Push-Right Human Checkpoint & Epic `#106` Closure
Present a single compact **Epic `#106` Closure Brief** to the user containing:
1. Summary of all 5 completed parts (`#107`, `#108`, `#109`, `#110`, and Multi-Level Research Analytics).
2. Automated test, 3-track validator, and live E2E pass/fail matrix.
3. Preview/verification of Admin Paper Statistics (Track Filter, Table 4, Volume Buckets, Scatter Plot, EN/TH) and CSV/JSON Export.
4. Confirmation link to close GitHub Issue `#106` (keeping `#111` open as independent follow-up).

---

## Definition of Done

- [ ] `evaluation_metrics.skill_gap_summary` snapshots `training_level` and `selected_max_scenarios` on new submissions (zero DDL changes) with deterministic fallback from `users` for legacy records.
- [ ] `?level=all|beginner|intermediate|advanced` works consistently on `/api/admin/evaluations/statistics`, `/api/admin/evaluations`, and `/api/admin/evaluations/export` (`400 EVALUATION_INVALID_TRAINING_LEVEL` on invalid input).
- [ ] `GET /api/admin/evaluations/statistics` returns `active_level`, 3-row `track_comparison`, 4-row `volume_buckets` (`0`, `1_5`, `6_10`, `11_15`), both Scenario Volume Spearman correlations, and extended pseudonymized `participant_points`.
- [ ] `AdminStatisticsPage.tsx` renders Track Filter, Table 4, Volume Bucket Table, Completed Scenarios vs. Learning Gain Scatter Plot (with SVG export), updated LaTeX/Markdown/Academic Results Paragraph (EN & TH).
- [ ] `AdminEvaluationsPage.tsx` renders Track Filter, Track Badges, and passes `?level=` to CSV/JSON exports containing `training_level` and `selected_max_scenarios`.
- [ ] `go build`, `go test ./...`, `npm test`, `npm run build`, all 3-track validators, and live 3-track E2E sweep pass.
- [ ] Push-Right Closure Brief approved by user and Epic `#106` closed on GitHub.
