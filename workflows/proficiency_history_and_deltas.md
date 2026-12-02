# Workflow: Domain Proficiency History, Post-Scenario Delta Bars & Historical Trend Graph (Issue #104)

## Objective
Persist a complete, chronological, per-domain proficiency ledger (`user_proficiency_history`) across Pre-Test baseline (`step_index = 0`) and every completed Simulation Scenario (`step_index = 1..N`), expose point-in-time `domain_deltas` on `GET /api/simulation/result/:sessionId` and a reusable bilingual timeline via `GET /api/simulation/proficiency-history` (`services.GetUserProficiencyHistory`), and render segmented Before → After Delta Progress Bars (`DomainBreakdown`) plus an interactive multi-series `ProficiencyHistoryChart` on `ScenarioResultPage` and `EvaluationPage` (reusable in Issue `#105` `/admin/learners`).

Delivery: **one focused PR** running **autonomously** with zero blocking mid-flight human checkpoints, verified by Go unit tests + compilation, Swagger/OpenAPI sync, and frontend Vitest (including `typography.test.ts` + i18n parity) + production build.

---

## 1. Loop Profile

- **Loop Name**: Proficiency Progression & Delta Feedback Loop
- **Trigger (events)**:
  - **Pre-Test Finalization** (`controllers/exam_controller.go`): writes 5 baseline rows (`step_index = 0`, `event_type = 'pre_test'`) inside the finalization transaction.
  - **Scenario Submission** (`controllers/simulation_controller.go`): captures pre-update `score_before`, computes `score_after` + `delta`, and writes 5 snapshot rows (`step_index = N`, `event_type = 'scenario'`) inside the submission transaction.
  - **Backend Startup** (`main.go` after `models.RunMigrations`): runs an idempotent historical backfill reconstructing missing `user_proficiency_history` rows for existing completed Pre-Tests and `simulation_sessions` without modifying `user_skill_profiles`.
  - **Learner Inspection**:
    - `GET /api/simulation/result/:sessionId` → `ScenarioResultPage` (point-in-time Delta Bars + full `ProficiencyHistoryChart` with vertical marker at the viewed step and highlighted affected domains).
    - `GET /api/simulation/proficiency-history` → `EvaluationPage` and `ScenarioResultPage` (and later `#105` `/admin/learners` via shared `services.GetUserProficiencyHistory`).
- **Checkpoint**: **None (autonomous)** — execute all automated verification gates and present a concise Completion Brief with test/build evidence.
- **Proficiency Invariance (ADR-0004)**: Post-Test (`exam_type = 'post'`) **MUST NEVER** write to `user_proficiency_history` or modify `user_skill_profiles`.
- **Roadmap Alignment**: Third item in the active execution sequence `#102 → #103 → #104 → #107 → #105 → #108 → #109 → #110 → #106 → #111`.
  - `#105` (`/admin/learners`) directly reuses `services.GetUserProficiencyHistory(db, userID)` and `ProficiencyHistoryChart` with zero contract changes.

---

## 2. Database Schema & GORM Model

### 2.1 PostgreSQL Schema (`init.sql` + Idempotent DDL in `models/migrate.go`)
Add the `user_proficiency_history` table to `init.sql` and mirror it as idempotent `CREATE TABLE IF NOT EXISTS` + `CREATE INDEX IF NOT EXISTS` statements inside `models.RunMigrations(db)`:

```sql
CREATE TABLE IF NOT EXISTS user_proficiency_history (
    history_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    domain_id VARCHAR(32) NOT NULL REFERENCES security_domains(domain_id),
    event_type VARCHAR(16) NOT NULL CHECK (event_type IN ('pre_test', 'scenario')),
    session_id UUID NOT NULL,
    step_index INT NOT NULL CHECK (step_index >= 0),
    score_before DOUBLE PRECISION,
    score_after DOUBLE PRECISION NOT NULL,
    delta DOUBLE PRECISION NOT NULL DEFAULT 0,
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_user_proficiency_history_user_session_domain UNIQUE (user_id, session_id, domain_id)
);

CREATE INDEX IF NOT EXISTS idx_user_proficiency_history_user_step
    ON user_proficiency_history (user_id, step_index, domain_id);

CREATE INDEX IF NOT EXISTS idx_user_proficiency_history_session
    ON user_proficiency_history (session_id);
```

Rules:
- `event_type`: strictly `'pre_test'` or `'scenario'`.
- `score_before`: `NULL` for `'pre_test'`, non-null `DOUBLE PRECISION` for `'scenario'`.
- `delta`: `0` for `'pre_test'`; `math.Round((score_after - score_before) * 100) / 100` for `'scenario'`.
- Every recorded step MUST persist **all 5 canonical domains (`domain1`–`domain5`)** so the timeline has complete points at every step (untouched domains in a scenario record `score_before = currentScore`, `score_after = currentScore`, `delta = 0`).

### 2.2 GORM Model (`models/proficiency_history.go`)
```go
package models

import "time"

type UserProficiencyHistory struct {
	HistoryID   string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"history_id"`
	UserID      string    `gorm:"type:uuid;not null;index:idx_user_proficiency_history_user_step,priority:1;uniqueIndex:uq_user_proficiency_history_user_session_domain,priority:1" json:"user_id"`
	DomainID    string    `gorm:"type:varchar(32);not null;index:idx_user_proficiency_history_user_step,priority:3;uniqueIndex:uq_user_proficiency_history_user_session_domain,priority:3" json:"domain_id"`
	EventType   string    `gorm:"type:varchar(16);not null" json:"event_type"`
	SessionID   string    `gorm:"type:uuid;not null;index:idx_user_proficiency_history_session;uniqueIndex:uq_user_proficiency_history_user_session_domain,priority:2" json:"session_id"`
	StepIndex   int       `gorm:"not null;index:idx_user_proficiency_history_user_step,priority:2" json:"step_index"`
	ScoreBefore *float64  `gorm:"type:double precision" json:"score_before"`
	ScoreAfter  float64   `gorm:"type:double precision;not null" json:"score_after"`
	Delta       float64   `gorm:"type:double precision;not null;default:0" json:"delta"`
	RecordedAt  time.Time `gorm:"type:timestamptz;not null;default:now()" json:"recorded_at"`
}

func (UserProficiencyHistory) TableName() string {
	return "user_proficiency_history"
}
```

---

## 3. Transactional Recording & Idempotent Startup Backfill

### 3.1 Pre-Test Finalization (`controllers/exam_controller.go`)
Inside `finalizeSessionInternal`'s DB transaction, when `locked.ExamType == "pre"`:
1. After updating `user_skill_profiles`, build a `map[string]float64` of the 5 canonical domain scores (`domain1`–`domain5`, defaulting to `0` if absent).
2. Insert 5 `models.UserProficiencyHistory` rows with:
   - `UserID: userID`, `SessionID: locked.SessionID`, `EventType: "pre_test"`, `StepIndex: 0`, `ScoreBefore: nil`, `ScoreAfter: round2(pct)`, `Delta: 0`, `RecordedAt: now`.
3. Use `clause.OnConflict{DoNothing: true}` so repeated/idempotent finalization never fails or duplicates rows.
4. When `locked.ExamType == "post"`, do **not** insert any `user_proficiency_history` rows.

### 3.2 Scenario Submission (`controllers/simulation_controller.go`)
Inside `SubmitScenario`'s DB transaction (`tx`):
1. **Before** updating `user_skill_profiles`, load all existing `user_skill_profiles` for `userID` into `beforeScores[domainID]` (tracking which domains already had a profile row).
2. Execute the existing weighted-average update loop (`services.CalculateUpdatedProficiency(old, newScore)` when profile exists; `newScore` when creating a missing profile).
3. Compute `nextStepIndex`:
   ```sql
   SELECT COALESCE(MAX(step_index), 0) + 1 FROM user_proficiency_history WHERE user_id = ?
   ```
   (If a user has Pre-Test at `step_index = 0`, the first scenario is `1`; if a user had no Pre-Test, `MAX` is `NULL` → `0 + 1 = 1`.)
4. For all 5 canonical domains (`domain1`–`domain5`):
   - `scoreBefore := round2(beforeScores[d])` (0 if profile did not exist before this scenario).
   - `scoreAfter := round2(afterScores[d])` (updated score if domain was in `result.DomainScoreMap`, else `scoreBefore`).
   - `delta := round2(scoreAfter - scoreBefore)`.
   - Insert `UserProficiencyHistory{EventType: "scenario", SessionID: session.SessionID, StepIndex: nextStepIndex, ScoreBefore: &scoreBefore, ScoreAfter: scoreAfter, Delta: delta, RecordedAt: now}` with `clause.OnConflict{DoNothing: true}`.
5. Commit transaction atomically with `session` and `user_skill_profiles`.

### 3.3 Idempotent Startup Backfill (`services/proficiency_history.go`)
Expose `services.BackfillProficiencyHistory(db *gorm.DB) error` and invoke it from `main.go` right after `models.RunMigrations(db)` (logging non-fatal counts of backfilled users/rows):
1. Discover all distinct `user_id`s having at least one completed Pre-Test (`exam_sessions WHERE exam_type = 'pre' AND status = 'completed'`) OR at least one completed simulation session (`simulation_sessions WHERE status = 'completed'`).
2. For each `user_id`, run inside a per-user transaction:
   - Query all completed `simulation_sessions` ordered deterministically (matching Issue `#103`):
     ```sql
     ORDER BY COALESCE(completed_at, started_at) ASC, started_at ASC, session_id ASC
     ```
   - Find the baseline Pre-Test:
     - If the user has completed scenarios, pick the **latest completed `pre` `exam_sessions`** with `COALESCE(completed_at, started_at) <= firstScenarioTime`; if none precedes the first scenario, pick the latest completed `pre` `exam_sessions` overall (if any).
   - Initialize running state `scores := map[string]float64{}` and `hasProfile := map[string]bool{}`:
     - **If baseline Pre-Test exists**: compute its 5 domain percentages from `exam_session_questions` joined with `questions` (reusing `services.SummarizeExamResults`), seed `scores[d]` and `hasProfile[d] = true`, and insert 5 `step_index = 0` (`event_type = 'pre_test'`) rows using `ON CONFLICT (user_id, session_id, domain_id) DO NOTHING`.
   - **For each completed `simulation_sessions` row** (`stepIndex = 1, 2, ...`):
     - Extract per-domain scenario score percentages (`domainScoreMap`):
       1. Primary: unmarshal `session.SkillGap` into `models.ScenarioResult` and read `DomainScores[d].Percentage` for every key in `DomainScores`.
       2. Fallback (legacy sessions with empty `skill_gap` / `domain_scores`): load session scenario (`scenario_snapshots` → `scenarios`) + `session_actions` and call `services.ReconstructFromActions(scenario, actions)` to obtain `DomainScoreMap`.
     - For each of `domain1`–`domain5`:
       - `scoreBefore := round2(scores[d])`
       - If `newScore, touched := domainScoreMap[d]; touched`:
         - If `!hasProfile[d]`: `scoreAfter = round2(newScore)`, `hasProfile[d] = true` (matching `SubmitScenario` live behavior when profile is created for the first time).
         - Else: `scoreAfter = services.CalculateUpdatedProficiency(scores[d], newScore)` (`0.70 * old + 0.30 * new`, rounded to 2 decimals per ADR-0004).
       - Else:
         - `scoreAfter = scoreBefore`
       - `scores[d] = scoreAfter`
       - `delta := round2(scoreAfter - scoreBefore)`
       - Insert row with `ON CONFLICT (user_id, session_id, domain_id) DO NOTHING`.
   - **Never modify `user_skill_profiles`** during backfill.
   - Running `BackfillProficiencyHistory(db)` twice MUST produce zero duplicate rows and identical row counts.

---

## 4. Backend Service & API Contracts

### 4.1 Reusable Service Helper (`services/proficiency_history.go`)
Define canonical domain order `CanonicalDomainOrder = []string{"domain1", "domain2", "domain3", "domain4", "domain5"}` and export:
- `services.GetUserProficiencyHistory(db *gorm.DB, userID string) (*dto.ProficiencyHistoryResponse, error)`
- `services.GetSessionDomainDeltas(db *gorm.DB, userID, sessionID string) ([]dto.DomainProficiencyDeltaDTO, error)`

#### Contract: `dto.DomainProficiencyDeltaDTO` (`dto/simulation.go`)
```go
type DomainProficiencyDeltaDTO struct {
	DomainID    string   `json:"domain_id" example:"domain1"`
	DomainName  string   `json:"domain_name" example:"General Security Concepts"`
	ScoreBefore *float64 `json:"score_before" example:"45.0"`
	ScoreAfter  float64  `json:"score_after" example:"52.0"`
	Delta       float64  `json:"delta" example:"7.0"`
	Threshold   float64  `json:"threshold" example:"70"`
	Passed      bool     `json:"passed" example:"false"`
}
```

#### Contract: `dto.ProficiencyHistoryStepDTO` & `dto.ProficiencyHistoryResponse` (`dto/simulation.go`)
```go
type ProficiencyHistoryStepDTO struct {
	StepIndex         int                         `json:"step_index" example:"1"`
	EventType         string                      `json:"event_type" example:"scenario"`
	Label             string                      `json:"label" example:"S1"`
	SessionID         string                      `json:"session_id"`
	ScenarioID        string                      `json:"scenario_id,omitempty"`
	ScenarioTitle     string                      `json:"scenario_title,omitempty"`
	ScenarioTitleTH   string                      `json:"scenario_title_th,omitempty"`
	TargetedDomainID  string                      `json:"targeted_domain_id,omitempty"`
	AffectedDomainIDs []string                    `json:"affected_domain_ids,omitempty"`
	RecordedAt        time.Time                   `json:"recorded_at"`
	Domains           []DomainProficiencyDeltaDTO `json:"domains"`
}

type ProficiencyHistoryResponse struct {
	UserID    string                      `json:"user_id"`
	Threshold float64                     `json:"threshold" example:"70"`
	Steps     []ProficiencyHistoryStepDTO `json:"steps"`
}
```

Step construction rules in `GetUserProficiencyHistory`:
- Sort steps by `step_index ASC` (within each step, sort `domains` strictly in `domain1` → `domain5` order).
- `label`: `"Pre-Test"` when `event_type == "pre_test"`, `"S{step_index}"` (e.g., `"S1"`, `"S2"`, ...) when `event_type == "scenario"`.
- For `scenario` steps:
  - Resolve `scenario_id`, `scenario_title` (EN), `scenario_title_th` (TH from `translations.th.title` on `scenario_snapshots` first, falling back to `scenarios`), and `targeted_domain_id` (`scenario.domain_id`).
  - `affected_domain_ids`: deduplicated, canonically ordered (`domain1`–`domain5`) union of `{targeted_domain_id}` (if non-empty) and every `domain_id` in that step with `delta != 0`.
- **Empty State**: If `userID` has zero rows in `user_proficiency_history`, return `200 OK` with `ProficiencyHistoryResponse{UserID: userID, Threshold: 70, Steps: []ProficiencyHistoryStepDTO{}}` (never `404` or `400`).

### 4.2 Endpoints & Swagger Sync (`controllers/simulation_controller.go`, `main.go`)
1. **`GET /api/simulation/result/:sessionId`** (`GetResult`):
   - Add `"domain_deltas"` (`[]dto.DomainProficiencyDeltaDTO`) populated from `services.GetSessionDomainDeltas(sc.DB, userIDStr, session.SessionID)` (point-in-time snapshot for **that** `sessionId`, sorted `domain1`–`domain5`).
   - Preserve existing `"domain_proficiencies"` unchanged for full backward compatibility.
   - Update `dto.SimulationResultResponse` with `DomainDeltas []DomainProficiencyDeltaDTO json:"domain_deltas,omitempty"`.
2. **`GET /api/simulation/proficiency-history`** (`GetProficiencyHistory`):
   - Register under JWT-protected `/api/simulation` group in `main.go`.
   - Calls `services.GetUserProficiencyHistory(sc.DB, userIDStr)` and returns `200 OK` with `dto.ProficiencyHistoryResponse`.
   - Annotate with full Swaggo godoc (`@Router /simulation/proficiency-history [get]`) and regenerate Swagger/OpenAPI docs (`docs/swagger.json`, `docs/swagger.yaml`, `docs/docs.go`).

---

## 5. Frontend Visualizations & UX Specification

### 5.1 Shared Helpers & Types (`frontend/src/lib/proficiencyHistory.ts`)
Define pure, testable helpers and TypeScript interfaces:
- `DomainProficiencyDelta`, `ProficiencyHistoryStep`, `ProficiencyHistoryResponse`.
- Fixed 5-domain Graphite-dark palette (`DOMAIN_CHART_COLORS`):
  - `domain1`: `#38bdf8` (Sky)
  - `domain2`: `#a78bfa` (Violet)
  - `domain3`: `#fbbf24` (Amber)
  - `domain4`: `#34d399` (Emerald)
  - `domain5`: `#fb7185` (Rose)
- Pure helper `computeDeltaBarSegments(scoreBefore: number | null, scoreAfter: number)`:
  - Clamps scores to `[0, 100]` and computes `{ direction: "up" | "down" | "flat", baseWidthPct, deltaLeftPct, deltaWidthPct, formattedTransition }` (e.g., `45.0% → 52.0% (+7.0%)` or `60.0% → 56.5% (-3.5%)`).
- Pure helper `transformHistoryToChartRows(steps: ProficiencyHistoryStep[])`: converts API steps into flat Recharts data points (`step_index`, `label`, `domain1`..`domain5`, plus full step metadata for tooltips).

### 5.2 Segmented Delta Progress Bars (`frontend/src/components/DomainBreakdown.tsx`)
Extend `DomainStatus` with optional delta fields (`score_before?: number | null`, `delta?: number`) so existing callers (`EvaluationPage`, `ExamReviewPage`, `SimulationCompletePage`) require zero changes and keep their flat current-proficiency bars:
- When `score_before != null && typeof delta === "number"`:
  - **Positive (`delta > 0`)**:
    - Base bar (`0 → score_before`) in muted slate/status base (`bg-graphite-600` or `bg-emerald-500/45` / `bg-amber-500/45`).
    - Delta gain segment (`score_before → score_after`) in bright emerald (`bg-emerald-400`).
    - Numeric transition in `font-mono`: `45.0% → 52.0%` + emerald pill/badge `(+7.0%)`.
  - **Negative (`delta < 0`)**:
    - Retained base bar (`0 → score_after`) in amber/emerald status color.
    - Lost segment (`score_after → score_before`) in coral/rose highlight (`bg-rose-500/75 border-l border-rose-300/70`) showing the drop from the prior score.
    - Numeric transition in `font-mono`: `60.0% → 56.5%` + rose pill/badge `(-3.5%)`.
  - **Unchanged (`delta === 0`)**:
    - Standard flat bar with current score (`45.0% / 70%`) and subtle `text-graphite-400` unchanged indicator (`0.0%` or omitted arrow) so the learner's eye immediately locks onto the domains moved by the scenario.
- Keep `70%` threshold marker line (`z-20`) visible across all bar states.
- Respect semantic typography rules (`rem`-only, `text-xs` 12px hard floor, `font-mono` for all numeric figures).

### 5.3 Reusable Historical Trend Line Chart (`frontend/src/components/ProficiencyHistoryChart.tsx`)
Props interface (designed for `ScenarioResultPage`, `EvaluationPage`, and Issue `#105` `/admin/learners`):
```ts
export interface ProficiencyHistoryChartProps {
  steps: ProficiencyHistoryStep[];
  threshold?: number;             // default 70
  highlightDomainIds?: string[];  // e.g., affected_domain_ids on ScenarioResultPage
  activeStepIndex?: number;       // renders subtle vertical ReferenceLine on viewed historical step
  title?: string;
  compact?: boolean;              // optional shorter height for admin side-panels (#105)
}
```
Visual & interactive behavior:
- **Recharts `ResponsiveContainer` + `LineChart`**:
  - X-Axis: `label` (`Pre-Test`, `S1`, `S2`, ..., `SN`) in `font-mono` (`12px` / `0.75rem`).
  - Y-Axis: `domain={[0, 100]}`, ticks `[0, 25, 50, 70, 100]` (`%` suffix).
  - Horizontal dashed `ReferenceLine` at `y={threshold}` (`70%`) with subtle Graphite label (`70%`).
  - Optional vertical dashed `ReferenceLine` at `x={activeStepLabel}` when `activeStepIndex` is provided (clearly marking S1 when revisiting S1 after S3).
  - 5 `<Line>` series (`domain1`–`domain5`) using `DOMAIN_CHART_COLORS`:
    - When `highlightDomainIds` is non-empty: highlighted domains use `strokeWidth={3}`, `strokeOpacity={1}`, larger dots (`r: 4`); non-highlighted domains use `strokeWidth={1.75}`, `strokeOpacity={0.42}`, smaller dots (`r: 2.5`) so full context remains visible while practiced domains pop immediately.
    - When `highlightDomainIds` is empty/undefined (e.g., `EvaluationPage`): all visible domains render at equal emphasis (`strokeWidth={2.25}`, `strokeOpacity={0.95}`).
- **Interactive Legend**:
  - Clickable domain pills above or below the chart (`domain1`–`domain5`, localized via `resolveDomainName`) that toggle each series' visibility on/off.
  - When at least 1 domain is hidden, display a compact **"Show All"** (`แสดงทั้งหมด`) reset button.
  - Prevent hiding the last visible domain (or allow re-enabling easily via Show All).
- **Custom Bilingual Tooltip (`EN`/`TH`)**:
  - Header: Step label (`Pre-Test` / `S1`) + localized Scenario title (`locale === "th" && step.scenario_title_th ? step.scenario_title_th : step.scenario_title`) + formatted date (`formatDate` Gregorian).
  - Rows: all visible domains (`domain1`–`domain5`) with color dot, localized domain name, `score_after.toFixed(1)%`, and signed delta `(+7.0%)` / `(-3.5%)` in emerald/rose (omitted on `Pre-Test` baseline).
- **Single-Point / Pre-Test-Only State (`steps.length === 1`)**:
  - Still renders the `LineChart` with the 5 baseline dots at `Pre-Test` and the `70%` dashed threshold line, accompanied by a friendly localized caption below the chart: *"Complete simulation scenarios to plot your domain progression over time."* / *"ทำสถานการณ์จำลองเพื่อเริ่มบันทึกเส้นกราฟพัฒนาการรายโดเมน"*
- **Zero-Step Empty State (`steps.length === 0`)**:
  - Renders a clean Graphite placeholder card noting no proficiency history has been recorded yet.

### 5.4 Page Integration & Localization (`frontend/src/i18n/en.ts`, `th.ts`)
1. **`ScenarioResultPage.tsx`**:
   - Fetch `GET /api/simulation/proficiency-history` in parallel with `GET /api/simulation/result/:id`.
   - Pass `domain_deltas` (mapped to `DomainBreakdown` with `score_before`, `proficiency_score: score_after`, `delta`; falling back to `domain_proficiencies` if empty) into `DomainBreakdown`.
   - Render `<ProficiencyHistoryChart />` directly below the `Updated Domain Proficiency` (`DomainBreakdown`) card, passing:
     - `steps={historySteps}`
     - `highlightDomainIds={activeStep?.affected_domain_ids ?? [scenario.domain_id]}`
     - `activeStepIndex={activeStep?.step_index}`
2. **`EvaluationPage.tsx`**:
   - Fetch `GET /api/simulation/proficiency-history` in `Promise.allSettled` alongside `/api/simulation/status`, `/api/exams/history`, and `/api/evaluation/questionnaire/status`.
   - Keep `DomainBreakdown` flat (current proficiency scores, no delta arrows).
   - Render `<ProficiencyHistoryChart steps={historySteps} />` as a full-width card directly below the Summary + `DomainBreakdown` grid and above `Skill Gap Analysis`.
3. **i18n Keys (`en.ts` & `th.ts`)**:
   - Add matching typed keys under `proficiencyHistory.*` (chart title, subtitle, threshold label, `showAll`, `preTestOnlyHint`, `emptyState`, `baselineLabel`, `practicedBadge`, `unchangedLabel`, `deltaTooltip`).

---

## 6. Verification Plan & Done Criteria

An implementer agent MUST pass every gate below before concluding:
1. **Go Backend Unit Tests**:
   - `go test ./services/... ./controllers/... ./models/...`
   - Cover:
     - Pre-Test finalization writes 5 `step_index = 0` rows and Post-Test writes 0 rows (Proficiency Invariance).
     - Scenario submission writes 5 rows with exact `score_before`, `score_after`, `delta` (both positive, negative, and `0` untouched domains).
     - `BackfillProficiencyHistory`: reconstructs Pre-Test + multi-scenario history using ADR-0004 weights (`0.70 / 0.30`), handles no-Pre-Test legacy users, does not mutate `user_skill_profiles`, and is 100% idempotent when run twice.
     - `GetUserProficiencyHistory`: returns empty `steps: []` for new users, returns sorted `domain1`–`domain5`, bilingual `scenario_title` + `scenario_title_th`, and `affected_domain_ids`.
     - `GetResult`: returns point-in-time `domain_deltas` for older scenarios even after newer scenarios have updated `user_skill_profiles`.
2. **Backend Build & Swagger Sync**:
   - `go build -o /dev/null main.go`
   - Regenerate Swagger docs if `swag` is installed (or keep `docs/swagger.json`, `docs/swagger.yaml`, `docs/docs.go` synchronized with `dto/simulation.go` & `controllers/simulation_controller.go`).
3. **Frontend Unit Tests & Build**:
   - Add unit tests in `frontend/tests/proficiencyHistory.test.ts` covering `computeDeltaBarSegments` (positive, negative, zero, clamping) and `transformHistoryToChartRows`.
   - Run `cd frontend && npm test && npm run build` (must pass `typography.test.ts` and `i18n` parity tests with zero arbitrary pixel sizes or sub-12px classes).
4. **Completion Brief**:
   - Report modified files, test results, and any observed caveats concisely.
