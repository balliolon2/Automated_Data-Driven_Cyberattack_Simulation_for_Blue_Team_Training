# Workflow: Scenario Progress Counter Across Simulation Workflow (Issue #103)

## Objective
Give learners clear, consistent visibility into their scenario training quota (`Completed / Max` and active `Scenario X / Max`) across all four learner simulation workflow screens (`EvaluationPage`, `SimulationPage`, `ScenarioResultPage`, and `SimulationCompletePage`) — sourced deterministically from canonical backend endpoints with zero database DDL, zero hardcoded `15` UI fallbacks, and a single backend seam ready for per-learner `selected_max_scenarios` in Issue `#107`.

Delivery: **one focused PR** running **autonomously** with zero blocking mid-flight human checkpoints, verified by Go unit tests + compilation, frontend unit/typography/i18n tests + production build, Swagger/OpenAPI sync, and live-stack integration tests (when available).

---

## 1. Loop Profile

- **Loop Name**: Scenario Progress Visibility Loop
- **Trigger (event)**:
  - Learner views overall readiness (`GET /api/simulation/status` → `EvaluationPage`, `SimulationCompletePage`)
  - Learner starts or resumes an active scenario (`POST /api/simulation/start`, `GET /api/simulation/session` → `SimulationPage`)
  - Learner reviews a submitted or historical scenario result (`GET /api/simulation/result/:sessionId` → `ScenarioResultPage`)
- **Checkpoint**: **None (autonomous)** — deterministic automated verification suite; emit a concise Completion Brief at finish.
- **Database Schema**: **Zero-DDL** (`init.sql` and `models/migrate.go` untouched). All counters and `scenario_order_number` are computed deterministically from existing `simulation_sessions` rows.
- **Roadmap Alignment**: Second item in the active execution sequence `#102 → #103 → #104 → #107 → #105 → #108 → #109 → #110 → #106 → #111`.
  - `#107` swaps the single backend helper `services.ResolveEffectiveMaxScenarios` (currently returning `services.ResolveMaxScenariosCap()`) to read per-learner `selected_max_scenarios` without touching endpoint contracts or UI components.

---

## 2. Backend Contract & Implementation

### 2.1 Single Pure Progress Helper (`services/evaluator.go` or `services/scenario_progress.go`)
Introduce a single pure seam so every simulation endpoint produces identical progress fields and `#107` has one swap point:

```go
type ScenarioProgress struct {
	CompletedScenarios    int `json:"completed_scenarios"`
	MaxScenarios          int `json:"max_scenarios"`
	CurrentScenarioNumber int `json:"current_scenario_number,omitempty"`
	ScenarioOrderNumber   int `json:"scenario_order_number,omitempty"`
}

// ResolveEffectiveMaxScenarios returns the learner's active scenario cap.
// Today it delegates to ResolveMaxScenariosCap(); Issue #107 will substitute
// per-learner selected_max_scenarios here.
func ResolveEffectiveMaxScenarios() int {
	return ResolveMaxScenariosCap()
}

// BuildActiveScenarioProgress computes progress metadata for an in-progress
// simulation session. CurrentScenarioNumber is truthful (completed + 1) and
// never clamped downward if max_scenarios was lowered mid-run.
func BuildActiveScenarioProgress(completedScenarios, maxScenarios int) ScenarioProgress {
	if completedScenarios < 0 {
		completedScenarios = 0
	}
	return ScenarioProgress{
		CompletedScenarios:    completedScenarios,
		MaxScenarios:          maxScenarios,
		CurrentScenarioNumber: completedScenarios + 1,
	}
}

// ResolveScenarioOrderNumber returns the deterministic 1-based chronological
// rank of targetSessionID within a user's completed simulation sessions
// (already ordered by COALESCE(completed_at, started_at) ASC, started_at ASC, session_id ASC).
// Returns 0 if targetSessionID is not found.
func ResolveScenarioOrderNumber(orderedCompletedSessionIDs []string, targetSessionID string) int
```

### 2.2 Controller DB Helpers (`controllers/simulation_controller.go`)
Add two small controller helpers used across `GetStatus`, `StartScenario`, `GetActiveSession`, and `GetResult`:

1. `sc.countCompletedScenarios(userID any) int`:
   - `SELECT COUNT(*) FROM simulation_sessions WHERE user_id = ? AND status = 'completed'`.
2. `sc.resolveScenarioOrderNumber(userID any, sessionID string) (completedCount int, orderNumber int)`:
   - Query `session_id` of all `completed` rows for `user_id` ordered deterministically:
     ```sql
     SELECT session_id
     FROM simulation_sessions
     WHERE user_id = ? AND status = 'completed'
     ORDER BY COALESCE(completed_at, started_at) ASC, started_at ASC, session_id ASC
     ```
   - `completedCount = len(ids)` and `orderNumber = services.ResolveScenarioOrderNumber(ids, sessionID)` (1-based index; always accurate even when revisiting historical sessions or when two sessions share identical timestamps).

### 2.3 Canonical Endpoints (No `/api/simulation/active` Alias)
Do **not** create a duplicate `GET /api/simulation/active` route. Keep existing canonical routes in `main.go` and enrich their responses consistently:

1. **`GET /api/simulation/status`** (`GetStatus`):
   - Already returns `completed_scenarios` and `max_scenarios` (via `services.ResolveEffectiveMaxScenarios()`).
   - Also include `"completed_scenarios": 0` and `"max_scenarios": services.ResolveEffectiveMaxScenarios()` in the `len(profiles) == 0` early-return JSON for structural consistency.
2. **`GET /api/simulation/session`** (`GetActiveSession`):
   - When `type == "in_progress"` (`200 OK`): add:
     - `"completed_scenarios": progress.CompletedScenarios`
     - `"max_scenarios": progress.MaxScenarios`
     - `"current_scenario_number": progress.CurrentScenarioNumber` (`completed_scenarios + 1`)
   - When `type == "completed"` (`200 OK`): add:
     - `"completed_scenarios": completedCount`
     - `"max_scenarios": maxScenarios`
3. **`POST /api/simulation/start`** (`StartScenario`):
   - Existing `in_progress` recovery (`200 OK`) AND newly created `in_progress` session (`201 Created`): add:
     - `"completed_scenarios": progress.CompletedScenarios`
     - `"max_scenarios": progress.MaxScenarios`
     - `"current_scenario_number": progress.CurrentScenarioNumber`
   - Cap-reached / training-complete early returns (`200 OK` with `"completed": true`): also include `"completed_scenarios"` and `"max_scenarios"` defensively.
4. **`GET /api/simulation/result/:sessionId`** (`GetResult`):
   - Compute `completedCount, orderNumber := sc.resolveScenarioOrderNumber(userID, session.SessionID)` and `maxScenarios := services.ResolveEffectiveMaxScenarios()`.
   - Add to the `200 OK` response:
     - `"completed_scenarios": completedCount`
     - `"max_scenarios": maxScenarios`
     - `"scenario_order_number": orderNumber`

### 2.4 Swagger / OpenAPI DTO Synchronization
1. Update `dto/simulation.go`:
   - `dto.ActiveSimulationResponse`: add:
     ```go
     CompletedScenarios    int `json:"completed_scenarios" example:"4"`
     MaxScenarios          int `json:"max_scenarios" example:"15"`
     CurrentScenarioNumber int `json:"current_scenario_number" example:"5"`
     ```
   - `dto.SimulationResultResponse`: add:
     ```go
     CompletedScenarios  int `json:"completed_scenarios" example:"5"`
     MaxScenarios        int `json:"max_scenarios" example:"15"`
     ScenarioOrderNumber int `json:"scenario_order_number" example:"5"`
     ```
2. Update `docs/docs.go`, `docs/swagger.json`, and `docs/swagger.yaml` to match the updated DTO structs.

---

## 3. Frontend Architecture, Component & Placement

All UI must strictly follow the Graphite dark theme (`bg-graphite-900`, `border-graphite-800`, `text-graphite-50`) and the `rem`-only semantic typography scale (`text-xs` 12px hard floor, `font-mono` for numeric counters — verified by `frontend/tests/typography.test.ts`).

### 3.1 Pure Progress Math Utility (`frontend/src/lib/scenarioProgress.ts`)
Create a pure, testable helper module with zero hardcoded `15` defaults:

```ts
export interface ScenarioProgressInput {
  completedScenarios: number;
  maxScenarios?: number | null;
  currentScenarioNumber?: number | null;
  scenarioOrderNumber?: number | null;
}

export interface ComputedScenarioProgress {
  completed: number;
  max: number | null;
  hasValidMax: boolean;
  currentNumber: number;           // explicit currentScenarioNumber (> 0) or completed + 1
  remaining: number | null;        // max !== null ? Math.max(0, max - completed) : null
  completedPercent: number;        // clamped 0..100 (0 when !hasValidMax)
  activeSegmentPercent: number;    // 1/max slice clamped to remaining space (0..100 - completedPercent), 0 when !hasValidMax or completed >= max
  isOverCap: boolean;              // hasValidMax && completed > max
  isQuotaReached: boolean;         // hasValidMax && completed >= max
  isHistoricalReview: boolean;     // scenarioOrderNumber > 0 && scenarioOrderNumber !== completed
  orderNumber: number | null;
}
```

Exact rules:
- `completed`: sanitize non-finite/negative values to `0` (`Math.max(0, Math.floor(completed))`).
- `max`: valid only when `typeof maxScenarios === "number" && Number.isFinite(maxScenarios) && maxScenarios > 0`; otherwise `null` (`hasValidMax = false`). Never invent `15`.
- Truthful counter display: even when `completed >= max` (e.g., cap lowered mid-run while an `in_progress` session exists), `currentNumber` stays truthful (`completed + 1`, e.g., `11 / 10`), while bar percentages always clamp cleanly to `[0, 100]`.
- Active segment width: when `mode === "active"` and `hasValidMax` and `completed < max`:
  - `completedPercent = clamp((completed / max) * 100, 0, 100)`
  - `activeSegmentPercent = Math.min(100 - completedPercent, (1 / max) * 100)`
  - Example (`Scenario 1 / 10`, `completed = 0`): `0%` solid emerald fill + `10%` subtle pulsing/translucent active segment.
  - Example (`Scenario 5 / 10`, `completed = 4`): `40%` solid emerald fill + `10%` subtle active segment.
  - When `completed >= max`: `completedPercent = 100`, `activeSegmentPercent = 0`.
- `isHistoricalReview`: `true` strictly when `orderNumber !== null && orderNumber > 0 && orderNumber !== completed`.

### 3.2 Remove Every Hardcoded `15` Fallback
Eliminate `?? 15` across all frontend files:
1. `frontend/src/lib/postTestUnlock.ts`:
   - Change `const maxScenarios = status.max_scenarios ?? 15;` →
     ```ts
     const maxScenarios =
       typeof status.max_scenarios === "number" &&
       Number.isFinite(status.max_scenarios) &&
       status.max_scenarios > 0
         ? status.max_scenarios
         : 0;
     ```
   - `capReached = maxScenarios > 0 && completed >= maxScenarios` remains safe and never assumes `15` when omitted.
2. `frontend/src/pages/EvaluationPage.tsx`: replace `statusPayload.max_scenarios ?? 15` with `statusPayload.max_scenarios ?? null`.
3. `frontend/src/pages/ScenarioResultPage.tsx`: source `completedScenarios`, `maxScenarios`, and `scenarioOrderNumber` primarily from `GET /api/simulation/result/:id` (with `statusPayload` fallback if older payload lacks them), using `null` (never `15`) if absent.
4. `frontend/src/pages/SimulationCompletePage.tsx`: replace `statusPayload.max_scenarios ?? 15` with `statusPayload.max_scenarios ?? null`. When `maxScenarios === null`, render `"—"` in place of the denominator (and pass `max: "—"` into `capReachedNotice` / `descCapUnlocked` / `postTestLockedNotice` only as a defensive guard).

### 3.3 Reusable Component (`frontend/src/components/ScenarioProgress.tsx`)
Single reusable component with two variants and two modes:

- **Props**:
  - `variant: "compact" | "card"`
  - `mode: "active" | "completed"`
  - `completedScenarios: number`
  - `maxScenarios?: number | null`
  - `currentScenarioNumber?: number | null` (used when `mode === "active"`)
  - `scenarioOrderNumber?: number | null` (used on `ScenarioResultPage`)
  - `postTestEligible?: boolean`
  - `unlockedByMastery?: boolean`
  - `unlockedByCap?: boolean`
  - `showRemaining?: boolean` (for `ScenarioResultPage`)
  - `className?: string`
- **Visual Spec**:
  - Track: `h-1.5` (`compact`) or `h-2` (`card`) `w-full rounded-full bg-graphite-800 overflow-hidden flex`.
  - Solid completed bar: `bg-emerald-500 transition-all duration-300` (width = `${completedPercent}%`).
  - Active-step segment (rendered only when `mode === "active"` and `activeSegmentPercent > 0`): `bg-cyan-400/50 animate-pulse transition-all duration-300` (width = `${activeSegmentPercent}%`).
  - Typography: `text-xs` (12px floor) for labels/captions, `text-sm` for card counter headers, `font-mono tabular-nums` for all numeric fractions (`5 / 10`), zero `text-[...px]` classes.
  - ARIA: include `role="progressbar"`, `aria-valuenow`, `aria-valuemin={0}`, `aria-valuemax={max ?? undefined}`, and localized `aria-label`.
  - Missing `maxScenarios` (`!hasValidMax`): display `completed` count cleanly (or `Scenario {{current}}` / `{{completed}} / —`) without rendering a fabricated `15` or broken bar width.

### 3.4 Exact Placement Across All 4 Workflow Screens

1. **`frontend/src/pages/SimulationPage.tsx`** (`variant="compact"`, `mode="active"`):
   - **Data Hydration**:
     - Read `completed_scenarios`, `max_scenarios`, and `current_scenario_number` directly from `GET /api/simulation/session` (`type === "in_progress"`) AND `POST /api/simulation/start` responses (keeping `statusRes.data` as initial fallback before `start` resolves).
     - Remove the redundant fail-open `GET /api/simulation/status` fetch inside the `type === "in_progress"` branch since `GET /api/simulation/session` now delivers `completed_scenarios` directly (preserving `SimulationBeginnerGuide` accuracy on Scenario 1 refreshes).
   - **Placement**: Right side of the top Simulation Header (`flex-col md:flex-row justify-between items-start md:items-center gap-4`), stacking cleanly below the title on mobile without crowding the left badge strip (`ACTIVE INCIDENT` / `AI` / `SESSION`).
   - **Display**: `Scenario {{current}} / {{max}}` (TH: `สถานการณ์ที่ {{current}} / {{max}}`) + compact two-segment progress bar (`completed` solid emerald + `current` subtle pulsing cyan segment) + optional micro-caption `{{completed}} completed` (`ทำเสร็จแล้ว {{completed}}`) in `text-xs font-mono text-graphite-400`.

2. **`frontend/src/pages/EvaluationPage.tsx`** (`variant="card"`, `mode="completed"`):
   - **Placement**: Embedded inside the **left Overview / Summary Card** directly beneath `Average Proficiency %` and the domain count text (separated by a subtle `border-t border-graphite-800/80 pt-4 w-full`).
   - **Display**: Label (`Scenarios Completed` / `สถานการณ์ที่ทำไปแล้ว`), counter `{{completed}} / {{max}}` (or `{{completed}} / —`), and full-width progress bar.
   - **CTA Declutter**: Update `evaluation.startRecommendedScenarios` so the button reads concisely without duplicating `(4/15)` (e.g., EN: `"Start Recommended Scenarios"` when `completed === 0` or `"Continue Incident Simulation"` when `completed > 0`; TH: `"เริ่มทำสถานการณ์จำลองแนะนำ"` / `"ทำสถานการณ์จำลองต่อ"`).

3. **`frontend/src/pages/ScenarioResultPage.tsx`** (`variant="card"`, `mode="completed"`):
   - **Data Hydration**: Read `completed_scenarios`, `max_scenarios`, and `scenario_order_number` from `GET /api/simulation/result/:id` (retaining `GET /api/simulation/status` for `needs_training`, `post_test_eligible`, and `post_test_unlock_reason`).
   - **Placement**: Embedded inside the **left Main Score / Summary Card** directly beneath the `Tactical Pass / Retraining Advised` badge (separated by `border-t border-graphite-800/80 pt-4 w-full`).
   - **Display**:
     - Main counter: `Completed {{completed}} / {{max}} Scenarios` (TH: `ทำไปแล้ว {{completed}} / {{max}} สถานการณ์`) + progress bar.
     - Historical badge: shown **only** when `isHistoricalReview` (`scenario_order_number > 0 && scenario_order_number !== completed_scenarios`) — compact pill `Scenario #{{order}}` / `สถานการณ์ลำดับที่ #{{order}}`.
     - Bottom status/quota line:
       - If `eligibility.unlockedByMastery`: `"All Domains Passed — Post-Test Unlocked"` / `"ผ่านเกณฑ์ทุกโดเมน — ปลดล็อก Post-Test แล้ว"` (emerald).
       - Else if `eligibility.unlockedByCap` or `remaining === 0`: `"Quota Complete — Post-Test Unlocked"` / `"ครบโควต้าแล้ว — ปลดล็อก Post-Test แล้ว"` (emerald).
       - Else if `remaining !== null`: `"{{remaining}} remaining"` / `"เหลืออีก {{remaining}} สถานการณ์"` (graphite-400).

4. **`frontend/src/pages/SimulationCompletePage.tsx`** (`variant="card"`, `mode="completed"`):
   - **Placement**: Upgrade the `Scenarios Completed` metric row inside the **Metrics Card** to render `<ScenarioProgress variant="card" mode="completed" ... />` with dynamic `completedScenarios` and `maxScenarios` (no hardcoded `15`), cleanly integrated above `Average Proficiency` and `Status`.

### 3.5 Bilingual i18n Keys (`frontend/src/i18n/en.ts` & `frontend/src/i18n/th.ts`)
Add a dedicated `scenarioProgress` namespace (ensuring 100% key and `{{param}}` parity verified by `frontend/tests/i18n.test.ts`):

| Key | EN | TH |
|---|---|---|
| `scenarioProgress.activeCounter` | `Scenario {{current}} / {{max}}` | `สถานการณ์ที่ {{current}} / {{max}}` |
| `scenarioProgress.activeCounterNoMax` | `Scenario {{current}}` | `สถานการณ์ที่ {{current}}` |
| `scenarioProgress.completedSubLabel` | `{{completed}} completed` | `ทำเสร็จแล้ว {{completed}}` |
| `scenarioProgress.completedLabel` | `Scenarios Completed` | `สถานการณ์ที่ทำไปแล้ว` |
| `scenarioProgress.completedSummary` | `Completed {{completed}} / {{max}} Scenarios` | `ทำไปแล้ว {{completed}} / {{max}} สถานการณ์` |
| `scenarioProgress.completedSummaryNoMax` | `Completed {{completed}} Scenarios` | `ทำไปแล้ว {{completed}} สถานการณ์` |
| `scenarioProgress.historicalOrderBadge` | `Scenario #{{order}}` | `สถานการณ์ลำดับที่ #{{order}}` |
| `scenarioProgress.remainingQuota` | `{{remaining}} remaining` | `เหลืออีก {{remaining}} สถานการณ์` |
| `scenarioProgress.quotaCompleteUnlocked` | `Quota Complete — Post-Test Unlocked` | `ครบโควต้าแล้ว — ปลดล็อก Post-Test แล้ว` |
| `scenarioProgress.masteryUnlocked` | `All Domains Passed — Post-Test Unlocked` | `ผ่านเกณฑ์ทุกโดเมน — ปลดล็อก Post-Test แล้ว` |
| `scenarioProgress.ariaLabel` | `Simulation scenario progress` | `ความคืบหน้าสถานการณ์จำลอง` |

And update `evaluation` CTA keys cleanly:
- `evaluation.startRecommendedScenarios`: EN `"Start Recommended Scenarios"` / TH `"เริ่มทำสถานการณ์จำลองแนะนำ"`
- `evaluation.continueRecommendedScenarios`: EN `"Continue Incident Simulation"` / TH `"ทำสถานการณ์จำลองต่อ"`

---

## 4. Verification Plan

1. **Backend Unit Tests (`go test ./services/... ./controllers/...`)**:
   - `services/evaluator_test.go` (or `services/scenario_progress_test.go`):
     - `BuildActiveScenarioProgress`: normal progression (`0/15 -> 1`, `4/10 -> 5`), negative guard, over-cap truthfulness (`10/10 -> 11`, `12/10 -> 13`).
     - `ResolveScenarioOrderNumber`: 1-based rank across ordered session IDs, historical session lookup, missing ID returns `0`.
   - `controllers/simulation_controller_test.go`:
     - Verify `buildSimulationStatusResponse` uses `ResolveEffectiveMaxScenarios()` and honors `MAX_SCENARIOS_CAP` overrides (e.g., `10`, `6`).
     - Verify active session / result progress payload contract (including `current_scenario_number`, `completed_scenarios`, `max_scenarios`, `scenario_order_number`) via unit tests.
2. **Backend Compilation**:
   - `go build -o NUL main.go` (Windows) / `go build -o /dev/null main.go` (Linux/macOS).
3. **Frontend Unit Tests & Production Build (`cd frontend && npm test && npm run build`)**:
   - Add `frontend/tests/scenarioProgress.test.ts` covering:
     - Active mode `Scenario 1 / 10` (`completedPercent = 0`, `activeSegmentPercent = 10`) and `Scenario 5 / 10` (`40%` + `10%`).
     - Over-cap truthfulness (`completed = 11`, `max = 10` → `currentNumber = 12`, `completedPercent = 100`, `activeSegmentPercent = 0`, `remaining = 0`).
     - Missing/invalid `maxScenarios` (`null`, `undefined`, `0`) → `hasValidMax = false`, never fabricates `15`.
     - Historical review detection (`order = 2, completed = 5` → `true`; `order = 5, completed = 5` → `false`).
   - Update `frontend/tests/postTestUnlock.test.ts`: add assertion that omitted `max_scenarios` does not default to `15`.
   - Confirm `frontend/tests/typography.test.ts` and `frontend/tests/i18n.test.ts` pass with 0 violations.
   - Confirm `npm run build` compiles cleanly with zero TypeScript errors.
4. **Swagger / OpenAPI Sync**:
   - Verify `dto/simulation.go`, `docs/docs.go`, `docs/swagger.json`, and `docs/swagger.yaml` reflect the new fields cleanly.
5. **Live-Stack Integration Suite**:
   - Run `python scripts/test_integration.py` if the local Docker stack is running and confirm zero regressions.
6. **Completion Brief**:
   - Present a concise summary covering modified files, backend/frontend contracts, Swagger sync, and exact test/build outputs.

---

## 5. Out of Scope (Tracked Separately)
- Adding a duplicate `/api/simulation/active` alias route (canonical route remains `GET /api/simulation/session`).
- Per-learner `selected_max_scenarios` configuration UI/schema → **Issue #107**.
- Post-scenario domain delta bars & historical proficiency trend graph → **Issue #104**.
- `ProfilePage`, `SpecialistReviewPage`, and Admin Learner Inspector (`/admin/learners`) → **Issue #105**.
