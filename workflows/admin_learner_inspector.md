# Workflow: Admin Learner History & Progress Inspector (Issue #105)

## Objective
Provide Advisors, Instructors, and Admins with a strictly **read-only** individual learner inspector inside the Admin Portal (`/admin/learners` and `/admin/learners/:id`) backed by three RBAC-protected REST endpoints (`GET /api/admin/learners`, `GET /api/admin/learners/:id/history`, `GET /api/admin/learners/export?format=csv|json`), exposing each learner's track configuration (`difficulty_level`, `selected_max_scenarios`), deterministic progression stage, Pre/Post scores & Learning Gain ($\Delta$), 5-domain proficiency status, full historical proficiency timeline (reusing `services.GetUserProficiencyHistory` and `ProficiencyHistoryChart`), scenario-by-scenario history with TP/FP verdict accuracy, and a pseudonymized research-ready CSV/JSON dataset export — with **Zero-DDL** (no schema migrations) and full preservation of `/admin/evaluations/statistics` pseudonymization.

Delivery: **one focused PR** running **autonomously** with zero blocking mid-flight human checkpoints, verified by Go unit tests + compilation, Swagger/OpenAPI sync, and frontend Vitest (including `typography.test.ts` + i18n parity) + production build.

---

## 1. Loop Profile

- **Loop Name**: Admin Learner Progress Inspection & Research Export Loop
- **Trigger (events)**:
  - **Admin Cohort Review** (`/admin/learners`): Admin searches, filters (level, stage, selected max scenarios range), sorts, and paginates active learners (`role = 'learner' AND is_active = true`) while monitoring filtered KPIs (`Total Learners`, `Filtered Count`, `Avg Learning Gain`, `Avg Completed Scenarios`).
  - **Individual Learner Dossier Inspection** (`/admin/learners/:id`): Admin clicks any learner row to open a full-width read-only dossier displaying track config, Pre vs Post exam breakdown & Learning Gain ($\Delta$), current 5-domain `DomainBreakdown`, shared `ProficiencyHistoryChart`, and chronological completed Scenario History table.
  - **Research Dataset Export** (`GET /api/admin/learners/export?format=csv|json`): Admin exports the entire filtered cohort (unpaginated, pseudonymized via `participant_code`, omitting `email` PII) into Excel-ready UTF-8 BOM CSV or structured JSON to analyze whether choosing more scenarios improves learning gain across difficulty levels.
- **Checkpoint**: **None (autonomous)** — execute all automated verification gates and present a concise Completion Brief with test/build evidence.
- **Read-Only Invariance**: No `POST`, `PUT`, `PATCH`, or `DELETE` endpoints and zero edit/reset/delete UI actions may be introduced anywhere in `/api/admin/learners*` or `/admin/learners*`.
- **Pseudonymization Invariance**: `/admin/evaluations`, `/admin/evaluations/statistics`, and `/admin/evaluations/export` remain completely untouched; `/api/admin/learners/export` omits `email` PII by default and identifies learners via `participant_code` (`P-XXXXXXXX`) + `nickname`.
- **Roadmap Alignment**: Fifth item in the active execution sequence `#102 → #103 → #104 → #107 → #105 → #108 → #109 → #110 → #106 → #111`. Directly reuses `services.GetUserProficiencyHistory` + `ProficiencyHistoryChart` (`#104`), `services.ResolveMaxScenariosFromState` + `users.training_level` (`#107`), `exam_sessions.post_test_unlock_reason` (`#102`), and `services.SummarizeExamResults` / `BuildPreComparison`.

---

## 2. Database Schema & Source-of-Truth Mapping (Zero-DDL)

**No schema changes (`init.sql` or `models/migrate.go`) are required.** All data is read from existing tables:

| Logical Field | Source Table / Column | Notes & Edge Cases |
|---|---|---|
| Learner Identity | `users` (`user_id`, `nickname`, `email`, `email_verified`, `created_at`, `last_login`) | Scoped strictly to `role = 'learner' AND is_active = true`. Includes both `email_verified = true` and `false`. |
| `participant_code` | Derived via `services.PseudonymizedParticipantCode(user_id)` | `P-` + first 8 uppercase hex chars of UUID (hyphens stripped). Used in Export (and optionally in Dossier header). |
| `difficulty_level` | `users.training_level` (fallback: latest `exam_sessions.difficulty_level` where `exam_type = 'pre'`, else `null`) | Note: `users` column is `training_level` (`*string`), not `difficulty_level`. |
| `selected_max_scenarios` | `services.ResolveMaxScenariosFromState(user, settings, envCap)` | Exact effective cap enforced for this learner (respects locked cap vs admin default). |
| `completed_scenarios` | `COUNT(*)` on `simulation_sessions` where `status = 'completed'` | Integer `>= 0`. |
| `total_simulation_elapsed_sec` | `COALESCE(SUM(elapsed_seconds), 0)` on `simulation_sessions` where `status = 'completed'` | Counts **completed** sessions only (`0` if none). |
| `pre_test_score` / `post_test_score` | Latest `completed` `exam_sessions` for `exam_type = 'pre'` / `'post'` via `services.ComputeSessionScore` | `0–100` rounded to 2 decimals (`services.RoundExamScore`), or **`null`** if not completed. |
| `learning_gain` | `RoundExamScore(post_test_score - pre_test_score)` | **`null`** unless both `pre_test_score` and `post_test_score` are non-null. |
| `post_test_unlock_reason` | Latest `exam_sessions.post_test_unlock_reason` where `exam_type = 'post'` | Persisted value (`'all_domains_passed'` or `'max_scenarios_reached'`), or **`null`** if Post-Test not yet started. Never speculatively computed. |
| `questionnaire_submitted` | `EXISTS` row in `evaluation_metrics` for `user_id` | Boolean (`true` / `false`). |
| Current 5-Domain Scores (`domain1`–`domain5`) | `user_skill_profiles.proficiency_score` | Map/struct of `domain1..domain5` (`*float64`, `0–100`, **`null`** if no row exists). |
| `average_proficiency` | Mean of present `user_skill_profiles.proficiency_score` across `domain1..domain5` | Rounded to 2 decimals (`services.RoundExamScore`), or **`null`** if learner has 0 rows in `user_skill_profiles`. |
| Pre / Post Per-Domain Scores | `exam_session_questions` JOIN `questions` aggregated via `services.SummarizeExamResults` | `0–100` rounded to 2 decimals per `domain1..domain5`, or **`null`** if that exam is not completed. |
| Proficiency Timeline | `user_proficiency_history` via `services.GetUserProficiencyHistory(db, userID)` | Reused verbatim (`step_index = 0` Pre-Test, `1..N` completed Scenarios). |
| Scenario History & TP/FP Verdict | `simulation_sessions` (`status = 'completed'`) JOIN `scenarios` | Ordered `COALESCE(completed_at, started_at) ASC, started_at ASC, session_id ASC` (`S1..SN`, matching `ProficiencyHistoryChart`). TP/FP parsed from `skill_gap` JSONB (`tp_fp_correct`) + `scenarios.is_true_positive`. |

---

## 3. Deterministic Stage Derivation & Service Layer

Create `services/admin_learner_inspector.go` containing pure, unit-testable helper functions:

### 3.1 `DeriveLearnerStage` (Deterministic 5-Stage Precedence)
Evaluate highest completed milestone in strict descending priority:
1. **`questionnaire_done`**: `questionnaireSubmitted == true` (row exists in `evaluation_metrics`)
2. **`post_test_done`**: has a `completed` `exam_sessions` row with `exam_type = 'post'`
3. **`training`**: has at least 1 `simulation_sessions` row (any status: `in_progress`, `completed`, or `abandoned` — i.e., learner entered simulation training) and no completed Post-Test
4. **`pre_test_done`**: has a `completed` `exam_sessions` row with `exam_type = 'pre'` and 0 `simulation_sessions` rows (includes learners who passed all 5 domains on Pre-Test and unlocked Post-Test with 0 scenarios, until they complete Post-Test)
5. **`not_started`**: no completed Pre-Test yet (newly registered, track configured, or Pre-Test still `in_progress`)

### 3.2 TP/FP Verdict Extraction (`ParseScenarioTPFPVerdict`)
Given `simulation_sessions.skill_gap` (JSONB) and `scenarios.is_true_positive` (`*bool` / `bool`):
- Unmarshal `skill_gap` into a struct checking `tp_fp_correct *bool`.
- If `tp_fp_correct == nil`: return `tp_fp_correct: null`, `expected_is_true_positive: isTruePositive`, `tp_fp_verdict: ""` (UI renders `—`).
- If `tp_fp_correct != nil`:
  - `true` + `is_true_positive == true` → `tp_fp_verdict: "correct_tp"` (UI: `Correct (TP)` / `ถูกต้อง (TP)`)
  - `true` + `is_true_positive == false` → `tp_fp_verdict: "correct_fp"` (UI: `Correct (FP)` / `ถูกต้อง (FP)`)
  - `false` + `is_true_positive == true` → `tp_fp_verdict: "incorrect_expected_tp"` (UI: `Incorrect (Expected TP)` / `ไม่ถูกต้อง (ควรเป็น TP)`)
  - `false` + `is_true_positive == false` → `tp_fp_verdict: "incorrect_expected_fp"` (UI: `Incorrect (Expected FP)` / `ไม่ถูกต้อง (ควรเป็น FP)`)

### 3.3 Sorting & Null Ordering (`SortAdminLearnerRows`)
Allowed `sort_by` whitelist (exact strings):
- `created_at` (default)
- `last_login`
- `nickname`
- `difficulty_level`
- `selected_max_scenarios`
- `completed_scenarios`
- `pre_test_score`
- `post_test_score`
- `learning_gain`
- `average_proficiency`
- `total_simulation_elapsed_sec`

Rules:
- `sort_dir`: `desc` (default) or `asc`.
- **Nulls Always Last (`NULLS LAST`)**: For any nullable column (`last_login`, `difficulty_level`, `pre_test_score`, `post_test_score`, `learning_gain`, `average_proficiency`), `nil` values MUST always sort after non-nil values regardless of `asc` or `desc`.
- Deterministic tie-breaker: `created_at DESC`, then `user_id ASC`.

### 3.4 KPI Summary Aggregation (`ComputeAdminLearnerSummary`)
Computed over the **full filtered dataset (across all pages, before pagination)**:
- `total_learners`: total count of all `role = 'learner' AND is_active = true` users (unfiltered)
- `filtered_count`: count of learners matching active filters
- `avg_learning_gain`: `*float64` — mean of non-null `learning_gain` across the filtered set, rounded to 2 decimals (`nil` if 0 filtered learners have both Pre and Post scores)
- `learning_gain_sample_size`: `int` — number of filtered learners with non-null `learning_gain`
- `avg_completed_scenarios`: `float64` — mean of `completed_scenarios` across the filtered set, rounded to 2 decimals (`0` if `filtered_count == 0`)

### 3.5 CSV & JSON Export Formatting (`BuildAdminLearnerCSV`)
- Prepends UTF-8 BOM (`0xEF, 0xBB, 0xBF`) for Thai Excel compatibility.
- Uses `encoding/csv` (RFC 4180) and applies `services.NeutralizeCSVFormula` to `nickname`.
- **Omits `email`** (PDPA / IRB pseudonymization parity with `/admin/evaluations/export`).
- Exact 31 flat CSV columns in canonical order:
  1. `participant_code`
  2. `nickname`
  3. `email_verified`
  4. `difficulty_level`
  5. `selected_max_scenarios`
  6. `completed_scenarios`
  7. `current_stage`
  8. `post_test_unlock_reason`
  9. `questionnaire_submitted`
  10. `pre_score`
  11. `post_score`
  12. `learning_gain`
  13. `average_proficiency`
  14. `total_simulation_elapsed_sec`
  15. `pre_domain1`
  16. `pre_domain2`
  17. `pre_domain3`
  18. `pre_domain4`
  19. `pre_domain5`
  20. `current_domain1`
  21. `current_domain2`
  22. `current_domain3`
  23. `current_domain4`
  24. `current_domain5`
  25. `post_domain1`
  26. `post_domain2`
  27. `post_domain3`
  28. `post_domain4`
  29. `post_domain5`
  30. `created_at` (RFC3339 UTC)
  31. `last_login` (RFC3339 UTC, or `""` if null)
  *(31 columns total including `created_at` and `last_login`.)*
- Missing/null numeric or string fields render as `""` in CSV (and `null` in JSON) — **never `0`** for missing exams or proficiency profiles.

---

## 4. Backend API Contracts & Store Architecture

### 4.1 Route Registration (`main.go`)
Inside existing `admin := api.Group("/admin", middlewares.AuthMiddleware(), middlewares.RequireAdmin())`:
- `admin.GET("/learners", adminLearnerCtrl.ListLearners)`
- `admin.GET("/learners/export", adminLearnerCtrl.ExportLearners)` *(registered before `/:id/history` or non-conflicting static route)*
- `admin.GET("/learners/:id/history", adminLearnerCtrl.GetLearnerHistory)`

RBAC:
- Missing/invalid JWT → `401 AUTH_UNAUTHORIZED`
- Authenticated non-admin (`learner`, `specialist`) → `403 AUTH_FORBIDDEN`

### 4.2 Controller & Injectable Store (`controllers/admin_learner_controller.go`, `dto/admin_learner.go`)
Define an injectable `AdminLearnerStore` interface (matching `AdminStore` / `EvaluationStore` / `NFRStore` patterns) so unit tests run cleanly without a live PostgreSQL instance.

### 4.3 `GET /api/admin/learners`
**Query Parameters**:
- `search` (`string`, optional): case-insensitive substring match against `nickname` OR `email` (trimmed).
- `level` (`string`, optional): `beginner` | `intermediate` | `advanced` (invalid → `400 VALIDATION_ERROR`).
- `stage` (`string`, optional): `not_started` | `pre_test_done` | `training` | `post_test_done` | `questionnaire_done` (invalid → `400 VALIDATION_ERROR`).
- `min_scenarios` (`int`, optional, `>= 0`): filters `selected_max_scenarios >= min_scenarios`.
- `max_scenarios` (`int`, optional, `>= 0`): filters `selected_max_scenarios <= max_scenarios`. If both provided and `min_scenarios > max_scenarios` → `400 VALIDATION_ERROR`.
- `sort_by` (`string`, optional, default `created_at`): validated against Section 3.3 whitelist (invalid → `400 VALIDATION_ERROR`).
- `sort_dir` (`string`, optional, default `desc`): `asc` | `desc` (invalid → `400 VALIDATION_ERROR`).
- `page` (`int`, optional, default `1`, min `1`).
- `page_size` (`int`, optional, default `20`, clamped `1..100`).

**Response (`200 OK`)**:
```json
{
  "summary": {
    "total_learners": 42,
    "filtered_count": 18,
    "avg_learning_gain": 18.45,
    "learning_gain_sample_size": 12,
    "avg_completed_scenarios": 6.22
  },
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total_items": 18,
    "total_pages": 1
  },
  "items": [
    {
      "user_id": "uuid",
      "participant_code": "P-A1B2C3D4",
      "nickname": "alice_soc",
      "email": "alice@example.com",
      "email_verified": true,
      "created_at": "2026-12-01T10:00:00Z",
      "last_login": "2026-12-02T09:15:00Z",
      "difficulty_level": "advanced",
      "selected_max_scenarios": 10,
      "completed_scenarios": 7,
      "current_stage": "post_test_done",
      "post_test_unlock_reason": "all_domains_passed",
      "questionnaire_submitted": false,
      "pre_test_score": 56.67,
      "post_test_score": 83.33,
      "learning_gain": 26.66,
      "average_proficiency": 78.4,
      "domain_scores": {
        "domain1": 80.0,
        "domain2": 75.5,
        "domain3": 72.0,
        "domain4": 84.5,
        "domain5": 80.0
      },
      "total_simulation_elapsed_sec": 3120
    }
  ]
}
```

### 4.4 `GET /api/admin/learners/:id/history`
**Path Param**: `:id` (UUID).
- Invalid UUID format → `400 VALIDATION_ERROR`.
- User not found, `role != 'learner'`, or `is_active == false` → `404 NOT_FOUND`.

**Response (`200 OK`)**:
```json
{
  "learner": {
    "user_id": "uuid",
    "participant_code": "P-A1B2C3D4",
    "nickname": "alice_soc",
    "email": "alice@example.com",
    "email_verified": true,
    "created_at": "2026-12-01T10:00:00Z",
    "last_login": "2026-12-02T09:15:00Z",
    "difficulty_level": "advanced",
    "selected_max_scenarios": 10,
    "completed_scenarios": 7,
    "current_stage": "post_test_done",
    "post_test_unlock_reason": "all_domains_passed",
    "questionnaire_submitted": false,
    "total_simulation_elapsed_sec": 3120
  },
  "exams": {
    "pre_test": {
      "session_id": "uuid",
      "score": 56.67,
      "correct_count": 17,
      "total_questions": 30,
      "time_spent_seconds": 1420,
      "completed_at": "2026-12-01T10:30:00Z",
      "domain_scores": [
        { "domain_id": "domain1", "domain_name": "General Security Concepts", "correct_count": 3, "total_count": 4, "percentage": 75.0, "threshold": 70, "passed": true }
      ]
    },
    "post_test": {
      "session_id": "uuid",
      "score": 83.33,
      "correct_count": 25,
      "total_questions": 30,
      "time_spent_seconds": 1280,
      "completed_at": "2026-12-02T09:10:00Z",
      "unlock_reason": "all_domains_passed",
      "domain_scores": []
    },
    "learning_gain": 26.66,
    "domain_deltas": [
      { "domain_id": "domain1", "domain_name": "General Security Concepts", "pre_percentage": 75.0, "post_percentage": 100.0, "delta": 25.0 }
    ]
  },
  "current_proficiency": [
    { "domain_id": "domain1", "domain_name": "General Security Concepts", "proficiency_score": 80.0, "threshold": 70, "passed": true, "scenarios_completed": 2 }
  ],
  "proficiency_history": {
    "user_id": "uuid",
    "threshold": 70,
    "steps": []
  },
  "scenario_history": [
    {
      "step_index": 1,
      "session_id": "uuid",
      "scenario_id": "uuid",
      "scenario_title": "Suspicious PowerShell Lateral Movement",
      "scenario_title_th": "การเคลื่อนไหวด้านข้างด้วย PowerShell ที่น่าสงสัย",
      "domain_id": "domain4",
      "domain_name": "Security Operations",
      "difficulty_level": "advanced",
      "final_score": 85.0,
      "tp_fp_correct": true,
      "expected_is_true_positive": true,
      "tp_fp_verdict": "correct_tp",
      "total_actions": 6,
      "elapsed_seconds": 480,
      "completion_reason": "learner_completed",
      "completed_at": "2026-12-01T11:05:00Z"
    }
  ]
}
```
- When `pre_test` or `post_test` has not been completed: that field is `null`, `learning_gain` is `null`, `domain_deltas` is `[]`.
- When learner has no proficiency history yet: `proficiency_history` returns `{ user_id, threshold: 70, steps: [] }`, `current_proficiency` returns `[]`, and `scenario_history` returns `[]`.

### 4.5 `GET /api/admin/learners/export`
**Query Parameters**: Same filter & sort params as `GET /api/admin/learners` (`search`, `level`, `stage`, `min_scenarios`, `max_scenarios`, `sort_by`, `sort_dir`), **ignoring `page`/`page_size`** (exports all matching rows), plus:
- `format`: `csv` (default) | `json` (invalid → `400 VALIDATION_ERROR`).

**Headers & Body**:
- `format=csv`:
  - `Content-Type: text/csv; charset=utf-8`
  - `Content-Disposition: attachment; filename="learner_progress_YYYYMMDD.csv"`
  - UTF-8 BOM + 31-column flat CSV (Section 3.5).
- `format=json`:
  - `Content-Type: application/json; charset=utf-8`
  - `Content-Disposition: attachment; filename="learner_progress_YYYYMMDD.json"`
  - Payload: `{ exported_at, filters, total_count, items }` with the same 31 pseudonymized fields (no `email`).

### 4.6 Swagger / OpenAPI Sync
Add full `swaggo` annotations (`// @Tags Admin`, `// @Security BearerAuth`, `// @Router /admin/learners ...`) to all 3 handlers and regenerate `docs/docs.go`, `docs/swagger.json`, and `docs/swagger.yaml` via `swag init -g main.go --parseDependency --parseInternal`.

---

## 5. Frontend UX, Components & Localization (EN / TH)

### 5.1 Navigation & Routing
- **`frontend/src/components/AdminPortalTabs.tsx`**:
  - Extend `active` prop union with `"learners"`.
  - Insert **`Learners`** tab (`to="/admin/learners"`, icon `Users` from `lucide-react`, label `t("admin.portalTabs.learners")`) as the **2nd tab** right after `Specialists`.
  - Keep `"learners"` active on both `/admin/learners` and `/admin/learners/:id`.
- **`frontend/src/App.tsx`**:
  - Register `<Route path="admin/learners" element={<AdminLearnersPage />} />`
  - Register `<Route path="admin/learners/:id" element={<AdminLearnerDetailPage />} />`
- Access guard: Mirror `AdminEvaluationsPage` (non-admin sees localized 403 / access-denied state without triggering mutations).

### 5.2 Overview Page (`frontend/src/pages/AdminLearnersPage.tsx`)
- **Header + Export Controls**: Title, subtitle, and **Export CSV** / **Export JSON** buttons (downloading via `axios.get(..., { responseType: "blob" })` with current active filters and honoring `content-disposition` filename).
- **KPI Strip** (4 compact Graphite cards from `response.summary`):
  1. `Total Learners` (`summary.total_learners`)
  2. `Filtered Count` (`summary.filtered_count`)
  3. `Avg Learning Gain` (`summary.avg_learning_gain` formatted `+XX.X%` / `-XX.X%` with sample size caption `(n=X)`, or `—` if null)
  4. `Avg Completed Scenarios` (`summary.avg_completed_scenarios`)
- **Filter Bar** (synced with URL search params so Back navigation from `/admin/learners/:id` restores exact filters):
  - Search input (`nickname` / `email`, debounced ~300ms)
  - Level dropdown (`All Levels`, `Beginner`, `Intermediate`, `Advanced`)
  - Stage dropdown (`All Stages`, `Not Started`, `Pre-Test Done`, `Training`, `Post-Test Done`, `Questionnaire Done`)
  - Max Scenarios range inputs (`Min` / `Max` numeric inputs, with inline validation if `min > max`)
  - Clear Filters button when any filter is active
- **Overview Table** (6 columns, sortable column headers with direction indicators, horizontal scroll on small viewports):
  1. **Learner**: `nickname` + `email` (`font-mono text-xs`) + amber `Unverified` badge if `!email_verified`
  2. **Track**: `difficulty_level` badge (or `Unset`) + `completed / selected_max_scenarios` (`font-mono`)
  3. **Stage**: localized `current_stage` badge + subtle sub-badge for `post_test_unlock_reason` if present
  4. **Pre / Post / Δ**: `pre_test_score`, `post_test_score`, and `learning_gain` (`+` emerald, `-` rose, `—` graphite) in `font-mono`
  5. **Proficiency**: `average_proficiency` + 5 compact `D1..D5` mini-pills (`text-xs font-mono`, emerald if `>= 70`, amber/rose if `< 70`, muted if `null`)
  6. **Activity**: formatted `total_simulation_elapsed_sec` (`Xh Ym` / `Xm Ys`) + formatted `last_login` (or `—`)
- **Row Interaction**: Clicking any row (or keyboard Enter/Space on focused row) navigates to `/admin/learners/${user_id}` while preserving current query string in location state (`{ fromSearch: location.search }`) for the Back button.
- **Pagination Controls**: Previous / Next + page indicator (`Page X of Y`, showing `A–B of N`).

### 5.3 Detail Dossier Page (`frontend/src/pages/AdminLearnerDetailPage.tsx`)
- Renders `<AdminPortalTabs active="learners" />` + `← Back to Learners` button returning to `/admin/learners${fromSearch || ""}`.
- **Read-Only Notice / Profile Header**:
  - `nickname`, `email`, `participant_code` (`font-mono`), `email_verified` badge, `created_at`, `last_login`
  - Track config strip: `difficulty_level` badge, `Completed / Max Scenarios` progress (`completed_scenarios / selected_max_scenarios`), `current_stage` badge, `post_test_unlock_reason` badge (when present), `questionnaire_submitted` badge, total training time
- **Pre-Test vs. Post-Test Comparison Cards**:
  - Pre-Test score + correct/total + duration + completed timestamp (or empty state `"Not completed yet"`)
  - Post-Test score + correct/total + duration + completed timestamp (or empty state `"Not completed yet"`)
  - Learning Gain ($\Delta$) highlight card + per-domain Pre → Post delta summary when both completed
- **Current 5-Domain Breakdown (`DomainBreakdown`)**:
  - Reuses `frontend/src/components/DomainBreakdown.tsx` with `showThresholdLine={true}` and **without** `studyDomainHref` (read-only admin view).
  - Clean empty-state card when `current_proficiency` is empty (`not_started` learner).
- **Historical Trend Line Chart (`ProficiencyHistoryChart`)**:
  - Reuses `frontend/src/components/ProficiencyHistoryChart.tsx` fed directly by `proficiency_history.steps` and `threshold={proficiency_history.threshold}`.
  - Clean empty-state card when `steps.length === 0`.
- **Scenario History Table** (chronological `S1..SN`):
  - Columns: `#` (`S1..SN`), `Scenario` (localized `scenario_title` / `scenario_title_th` + `difficulty_level` badge), `Domain` (via `resolveDomainName`), `Score` (`font-mono`), `TP/FP Verdict` (colored badge: `Correct (TP)`, `Correct (FP)`, `Incorrect (Expected TP)`, `Incorrect (Expected FP)`, or `—`), `Actions & Time` (`total_actions` + formatted `elapsed_seconds`), `Completed At`.
  - Clean empty-state card when `scenario_history` is empty.

### 5.4 Styling, Typography & Localization Guardrails
- **Graphite Dark Theme**: `bg-graphite-900` / `bg-graphite-950`, `border-graphite-800`, high-contrast `text-graphite-50`.
- **Typography (`frontend/tests/typography.test.ts`)**: `rem`-only classes (`text-base`, `text-sm`, `text-log`, `text-xs` 12px floor), zero `text-[...px]` arbitrary pixel sizes, `font-mono` for emails, participant codes, scores, durations, and timestamps.
- **Bilingual EN / TH**: Add all new keys under `admin.portalTabs.learners` and `admin.learners.*` in `frontend/src/i18n/types.ts`, `frontend/src/i18n/en.ts`, and `frontend/src/i18n/th.ts` with 100% key parity.

---

## 6. Verification Plan & Done Criteria

### Automated Checks (All Must Pass)
1. **Backend Unit Tests**:
   - `go test ./services/... ./controllers/...`
   - Must cover:
     - Admin RBAC (`401` unauthenticated, `403 AUTH_FORBIDDEN` for `learner` and `specialist`, `200` for `admin`) on all 3 endpoints (`/api/admin/learners`, `/api/admin/learners/:id/history`, `/api/admin/learners/export`).
     - Learner scope filtering (excludes `admin`, `specialist`, and `is_active = false`; includes `email_verified = false`).
     - Deterministic `DeriveLearnerStage` across all 5 stages and edge cases (0-scenario Pre-Test pass, in-progress Post-Test).
     - Filters (`search` on nickname/email, `level`, `stage`, `min_scenarios`/`max_scenarios` on `selected_max_scenarios`, invalid params → `400 VALIDATION_ERROR`).
     - Sorting (`sort_by` whitelist, `asc`/`desc`, `NULLS LAST` for nullable fields) & pagination + KPI `summary` accuracy across pages.
     - Detail history payload (`400` bad UUID, `404` non-learner/missing, empty `not_started` learner, Pre/Post domain deltas, `ProficiencyHistory` passthrough, TP/FP verdict parsing + legacy fallback `—`).
     - CSV/JSON export: UTF-8 BOM, formula neutralization on `nickname`, 31 exact columns, `email` omitted, `participant_code` present, empty string `""` / `null` for missing scores (never `0`), unpaginated filtered rows.
2. **Backend Compile Check**:
   - `go build -o /dev/null main.go` (on Windows PowerShell: `go build -o NUL main.go`).
3. **Swagger / OpenAPI Sync**:
   - Regenerate Swagger docs and verify `/admin/learners`, `/admin/learners/{id}/history`, and `/admin/learners/export` appear in `docs/swagger.json`.
4. **Frontend Tests & Production Build**:
   - `cd frontend && npm test` (including `typography.test.ts`, i18n parity tests, and new unit tests for `AdminLearnersPage` / `AdminLearnerDetailPage` formatting & rendering).
   - `cd frontend && npm run build` (TypeScript + Vite production bundle).

### Done Criteria
- [ ] Non-admin users receive `403 AUTH_FORBIDDEN` on all `/api/admin/learners*` endpoints.
- [ ] `/admin/learners` lists active learners (`role = 'learner'`) with working search, level/stage/selected-max-scenarios filters, `NULLS LAST` sorting, pagination, and backend-computed filtered KPIs.
- [ ] Clicking any learner navigates to `/admin/learners/:id` showing read-only profile & track config, Pre/Post comparison cards with Learning Gain ($\Delta$), `DomainBreakdown` (without Study links), `ProficiencyHistoryChart`, and chronological completed Scenario History with TP/FP verdicts.
- [ ] CSV and JSON exports download valid pseudonymized datasets (omitting `email`, using `participant_code`) containing `difficulty_level`, `selected_max_scenarios`, `completed_scenarios`, `pre_score`, `post_score`, `learning_gain`, `post_test_unlock_reason`, per-domain Pre/Current/Post scores, and total training time.
- [ ] Existing `/admin/evaluations/statistics` pseudonymization and all other Admin Portal tabs remain unchanged.
- [ ] Swagger/OpenAPI docs updated, all EN/TH strings present with full parity, and all Go + Vitest + build gates pass cleanly.
