# Workflow: Post-Test Unlock on Max Scenarios Cap (Issue #102)

## Objective
Eliminate the dead-end trap where a learner completes the effective `max_scenarios` simulation quota (currently `MAX_SCENARIOS_CAP`, default `15`; later per-learner `selected_max_scenarios` in `#107`) without reaching `>= 70%` across all 5 security domains and gets permanently blocked from taking the Post-Test (`403 EXAM_POSTTEST_LOCKED` on backend + disabled CTA button on frontend).

Simultaneously:
1. Persist `post_test_unlock_reason` (`"all_domains_passed"` | `"max_scenarios_reached"`) on Post-Test `exam_sessions` rows for downstream research analytics (`GET /api/analytics/research-summary` now, and `/api/admin/learners*` in `#105`).
2. Extract a single pure eligibility evaluator (`services.EvaluatePostTestEligibility`) so `#107` can later substitute per-learner `selected_max_scenarios` in one seam with zero duplicated gate logic.
3. Surface a reusable, non-blocking bilingual **"Level Up Training Track (Coming Soon)"** callout (`PreTestLevelUpCallout`) when a learner already passes `>= 70%` across all 5 domains on their Pre-Test (`completed_scenarios === 0`), laying clean groundwork for **Issue #111** (Training Level-Up / Multi-Run flow planned after `#106`–`#110`).

Delivery: **one P0 hotfix PR** running autonomously with zero blocking mid-flight human checkpoints, verified by Go tests, Vitest + production build, Swagger/OpenAPI sync, and live-stack `scripts/test_integration.py`.

---

## 1. Loop Profile

- **Loop Name**: Post-Test Eligibility & Cap-Unlock Loop
- **Trigger (event)**:
  - Learner completes a simulation scenario (`POST /api/simulation/submit`)
  - Learner inspects progress/eligibility (`GET /api/simulation/status`, `GET /api/analytics/research-summary`)
  - Learner starts Post-Test (`POST /api/exams/post-test`)
- **Checkpoint**: **None (autonomous)** — P0 hotfix with deterministic automated verification; emit a concise Verification Brief at completion.
- **Roadmap Alignment**: First item in the active execution sequence `102 > 103 > 104 > 107 > 105 > 108 > 109 > 110 > 106 > 111`.
  - `#103` reuses `completed_scenarios` / `max_scenarios` from `GET /api/simulation/status`.
  - `#105` directly queries and exports `exam_sessions.post_test_unlock_reason`.
  - `#107` swaps global `services.ResolveMaxScenariosCap()` for per-learner `selected_max_scenarios` at the single `services.EvaluatePostTestEligibility` seam.
  - `#111` (blocked by `#102`, `#106`) upgrades `PreTestLevelUpCallout` from Coming Soon to interactive `Beginner → Intermediate → Advanced` track promotion.

---

## 2. Database Schema & Migration

### 2.1 `init.sql`
Add nullable column with `CHECK` constraint to `exam_sessions`:

```sql
post_test_unlock_reason VARCHAR(32) CHECK (post_test_unlock_reason IN ('all_domains_passed', 'max_scenarios_reached'))
```

### 2.2 `models/migrate.go`
Add idempotent startup DDL inside `RunMigrations` so existing local/cloud PostgreSQL instances upgrade safely without data loss:

```sql
ALTER TABLE exam_sessions ADD COLUMN IF NOT EXISTS post_test_unlock_reason VARCHAR(32)
```
```sql
DO $$ BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint WHERE conname = 'chk_exam_sessions_post_test_unlock_reason'
  ) THEN
    ALTER TABLE exam_sessions
      ADD CONSTRAINT chk_exam_sessions_post_test_unlock_reason
      CHECK (post_test_unlock_reason IS NULL OR post_test_unlock_reason IN ('all_domains_passed', 'max_scenarios_reached'));
  END IF;
END $$
```

- **No backfill**: existing historical `exam_sessions` rows (both `pre` and `post`) and all new `pre` rows remain `NULL`.

### 2.3 `models/exam.go` & `dto/exam.go`
- In `models.ExamSession`:
  ```go
  PostTestUnlockReason *string `gorm:"type:varchar(32)" json:"post_test_unlock_reason,omitempty"`
  ```
- In `dto.ExamSessionDTO`:
  ```go
  PostTestUnlockReason *string `json:"post_test_unlock_reason,omitempty" example:"all_domains_passed"`
  ```

---

## 3. Backend Eligibility Rule & API Contracts

### 3.1 Single Pure Evaluator (`services/evaluator.go`)
Add constants and a pure helper so every controller shares identical gate and precedence logic:

```go
const (
    PostTestUnlockReasonAllDomainsPassed    = "all_domains_passed"
    PostTestUnlockReasonMaxScenariosReached = "max_scenarios_reached"
)

type PostTestEligibility struct {
    AllDomainsPassed      bool
    CapReached            bool
    NeedsTraining         bool
    PostTestEligible      bool   // UI / status eligibility: (AllDomainsPassed && completed >= minScenarios) || CapReached
    PostTestUnlockReason  string // "" | "all_domains_passed" | "max_scenarios_reached" (for GetStatus / ResearchSummary)
    StartGateAllowed      bool   // StartPostTest gate: bypass || threshold <= 0 || AllDomainsPassed || CapReached
    StartGateUnlockReason string // "" (only on env bypass) | "all_domains_passed" | "max_scenarios_reached"
    FirstFailingDomainID  string
    FirstFailingScore     float64
}
```

Exact rules inside `EvaluatePostTestEligibility(profiles []models.UserSkillProfile, completedScenarios, maxScenarios, minScenarios int, threshold float64, bypassThreshold bool) PostTestEligibility`:
1. `allDomainsPassed`: `len(profiles) >= 5` AND every profile has `ProficiencyScore >= threshold` (when `threshold <= 0`, compare against `ProficiencyThreshold` for `allDomainsPassed` mastery detection while allowing `StartGateAllowed = true`). Record the first failing profile (`FirstFailingDomainID`, `FirstFailingScore`) when `len(profiles) >= 5` and a domain is `< threshold`.
2. `capReached`: `maxScenarios > 0 && completedScenarios >= maxScenarios`.
3. `needsTraining`: `(!allDomainsPassed || completedScenarios < minScenarios) && !capReached`.
4. **Status / UI Eligibility (`PostTestEligible` & `PostTestUnlockReason`)** — 100% consistent with `!needsTraining`:
   - If `allDomainsPassed && completedScenarios >= minScenarios` → `PostTestEligible = true`, `PostTestUnlockReason = "all_domains_passed"` (wins over cap even when both hold on the final scenario).
   - Else if `capReached` → `PostTestEligible = true`, `PostTestUnlockReason = "max_scenarios_reached"`.
   - Else → `PostTestEligible = false`, `PostTestUnlockReason = ""`.
5. **StartPostTest Gate (`StartGateAllowed` & `StartGateUnlockReason`)** — preserves existing behavior where 0-scenario Pre-Test mastery (`allDomainsPassed` with `completedScenarios == 0`) is permitted if calling `POST /api/exams/post-test` directly:
   - Precedence for `StartGateUnlockReason`:
     1. If `allDomainsPassed` → `"all_domains_passed"` (wins over cap and recorded even when `BYPASS_POST_TEST_THRESHOLD=true`).
     2. Else if `capReached` → `"max_scenarios_reached"`.
     3. Else → `""` (persisted as SQL `NULL`; only allowed when `bypassThreshold || threshold <= 0`).
   - `StartGateAllowed = bypassThreshold || threshold <= 0 || allDomainsPassed || capReached`.

### 3.2 `controllers/exam_controller.go` (`StartPostTest` & `ExamStore`)
- Extend `ExamStore` with:
  ```go
  CountCompletedSimulations(userID string) (int64, error)
  ```
  - `gormExamStore`: `COUNT(*)` on `simulation_sessions WHERE user_id = ? AND status = 'completed'`.
  - `fakeExamStore` (`controllers/exam_controller_test.go`): `completedSims map[string]int64` returning `f.completedSims[userID], nil` (default `0`, so all existing tests keep compiling and passing).
- Inside `StartPostTest`:
  1. Keep active session guard (`400 EXAM_SESSION_ACTIVE`) and Pre-Test completion guard (`403 EXAM_PRETEST_REQUIRED`) unchanged.
  2. Fetch `profiles` (`GetUserSkillProfiles`) and `completedSims` (`CountCompletedSimulations`), resolve `threshold := examGateThreshold()`, `bypassThreshold := os.Getenv("BYPASS_POST_TEST_THRESHOLD") == "true"`, `maxScenarios := services.ResolveMaxScenariosCap()`.
  3. Evaluate via `services.EvaluatePostTestEligibility(...)`.
  4. If `!elig.StartGateAllowed`:
     - Return `403 Forbidden` with `code: "EXAM_POSTTEST_LOCKED"`, `eligible: false`, `reason: "threshold_not_reached"`.
     - Include `params`: `threshold`, `completed_scenarios`, `max_scenarios` (plus `domain_id` and `proficiency_score` when `elig.FirstFailingDomainID != ""` for full compatibility with existing tests and i18n interpolation).
     - Update English fallback `error` string to state that all 5 domains must reach the threshold **or** the learner must complete the maximum scenario quota.
  5. When allowed, set `session.PostTestUnlockReason`:
     - If `elig.StartGateUnlockReason != ""` → pointer to that string (`"all_domains_passed"` or `"max_scenarios_reached"`).
     - Else (`bypass` / `threshold <= 0` with neither mastery nor cap) → `nil` (`NULL` in DB).
  6. Keep HTTP status code **`201 Created`** (never regress to `200 OK`; matches existing Swagger, integration tests, and unit tests).

### 3.3 `controllers/simulation_controller.go` & `dto/simulation.go`
1. **`GET /api/simulation/status`** (`GetStatus` & `dto.SimulationStatusResponse`):
   - Add fields to `dto.SimulationStatusResponse`:
     ```go
     PostTestEligible     bool   `json:"post_test_eligible" example:"true"`
     PostTestUnlockReason string `json:"post_test_unlock_reason" example:"all_domains_passed"`
     ```
     (Omit `omitempty` on `post_test_unlock_reason` so it always serializes cleanly as `"all_domains_passed"`, `"max_scenarios_reached"`, or `""` per Issue #102).
   - Use `gateThreshold := examGateThreshold()` and `displayThreshold := examDisplayThreshold()` (consistent with `StartPostTest`), and compute `NeedsTraining`, `AllDomainsPassed`, `PostTestEligible`, and `PostTestUnlockReason` through `services.EvaluatePostTestEligibility`.
   - When `len(profiles) == 0` (no Pre-Test yet), also include `"post_test_eligible": false, "post_test_unlock_reason": ""`.
2. **`POST /api/simulation/submit`** (`SubmitScenario`):
   - Align `"eligible"` in the response JSON to `allDomainsAboveThreshold || int(totalCompletedCount) >= maxScenarios` (matching `session.CompletionReason` which already sets `"all_domains_passed"` before `"max_scenarios_reached"`).
3. **`GET /api/analytics/research-summary`** (`GetResearchSummary` & `dto.ResearchSummaryResponse`):
   - Add additive field to `dto.ResearchSummaryResponse`:
     ```go
     PostTestUnlockReason string `json:"post_test_unlock_reason,omitempty" example:"max_scenarios_reached"`
     ```
   - Compute `EligibleForPost` via `services.EvaluatePostTestEligibility` (`(allPassed && completed >= MinScenarios) || completed >= maxScenarios`).
   - Populate `PostTestUnlockReason`: if a completed Post-Test (`postExam`) exists and `postExam.PostTestUnlockReason != nil`, use `*postExam.PostTestUnlockReason`; otherwise if currently eligible, use `elig.PostTestUnlockReason`.

### 3.4 Swagger / OpenAPI Sync
Regenerate or update `docs/docs.go`, `docs/swagger.json`, and `docs/swagger.yaml` to reflect:
- `dto.SimulationStatusResponse` (`post_test_eligible`, `post_test_unlock_reason`)
- `dto.ResearchSummaryResponse` (`post_test_unlock_reason`)
- `dto.ExamSessionDTO` (`post_test_unlock_reason`)

---

## 4. Frontend UX & Bilingual Localization (EN / TH)

All new/updated UI MUST adhere to Graphite dark theme (`bg-graphite-900`, `text-graphite-50`) and `rem`-only semantic typography (`text-base` prose, `text-sm` UI controls, `text-xs` 12px hard floor — verified by `frontend/tests/typography.test.ts`).

### 4.1 `frontend/src/pages/SimulationCompletePage.tsx`
- Read server-owned `post_test_eligible` and `post_test_unlock_reason` from `GET /api/simulation/status` (falling back defensively to `(allPassed && completedScenarios >= 1) || completedScenarios >= maxScenarios` only if a legacy payload omits `post_test_eligible`).
- Derive `unlockedByCap = postTestEligible && postTestUnlockReason === "max_scenarios_reached"` (or `!allPassed && postTestEligible`).
- **Header & Status**:
  - When `allPassed`: keep celebratory completion title/description + `READY FOR POST-TEST` (emerald).
  - When `unlockedByCap`: show encouraging completion title/description + status badge indicating quota reached & Post-Test unlocked (emerald/indigo).
  - When `!postTestEligible`: keep overview/in-progress state.
- **Action Panel (no dead-end trap!)**:
  - When `postTestEligible === true`:
    - If `unlockedByCap`, render an encouraging indigo/emerald notice explaining that the learner completed `{{completed}} / {{max}}` scenarios and has unlocked the Final Post-Test.
    - Render the **enabled primary CTA**: **"Start Final Post-Test"** (`handleStartPostTest`).
    - When `unlockedByCap`, also render a secondary button **"Back to Skill Evaluation"** (`navigate("/evaluation")`).
    - Do **NOT** render `postTestLockedNotice` or any disabled Post-Test button.
  - When `postTestEligible === false` (premature direct visit):
    - Keep **"Continue Incident Simulation"** button, updated `postTestLockedNotice` (mentioning `70%` in all 5 domains **or** completing `{{max}}` scenarios), and disabled locked button.
- **Robust `handleStartPostTest` Error Handling**:
  - Clear any prior inline error and set starting spinner state (do not blank the whole page if an error occurs).
  - On `POST /api/exams/post-test` success (`201`/`200`) → `navigate("/post-test")`.
  - On `400` with `response.data?.code === "EXAM_SESSION_ACTIVE"` → `navigate("/post-test")` (smoothly resumes active Post-Test).
  - On any other error (e.g., `403`, `500`, network) → stay on `/simulation/complete` and render a localized inline error banner via `resolveApiError(err, t, ...)`. Never silently redirect on error.

### 4.2 `frontend/src/pages/EvaluationPage.tsx`
- Capture `postTestEligible` (`res.data.post_test_eligible`), `postTestUnlockReason` (`res.data.post_test_unlock_reason`), and `allDomainsPassed` (`res.data.all_domains_passed`) from `GET /api/simulation/status`.
- **Skill Gap Analysis Card**:
  - When `postTestEligible && postTestUnlockReason === "max_scenarios_reached"`: show an encouraging quota-completed unlock message (explaining that the learner completed `{{completed}} / {{max}}` scenarios, Post-Test is now unlocked, and they can still review weak domains in `/learn` anytime) instead of telling them to keep running more scenarios.
- **Action Bar CTA**:
  - When `needsTraining`: keep existing `"Study Theory First"` (`/learn`) or `"Start Recommended Scenarios"` (`/simulation`) button.
  - When `!needsTraining` (i.e. `postTestEligible === true`):
    - If **`!latestPostExam`** (has not completed Post-Test yet): render **Primary CTA `"Start Final Post-Test"`** (`navigate("/post-test")`) paired with **Secondary CTA `"View Training Summary"`** (`navigate("/simulation/complete")`).
    - If **`latestPostExam` exists** (already finished Post-Test): render single **"View Completion Certificate / Summary"** (`navigate("/simulation/complete")`) as before (no duplicate Post-Test prompt).
- **Early-Pass Pre-Test Level-Up Callout**:
  - When `domains.length >= 5 && failedDomains.length === 0 && completedScenarios === 0`, render `<PreTestLevelUpCallout />` (see §4.4).

### 4.3 `frontend/src/pages/ScenarioResultPage.tsx`
- Read `needs_training`, `post_test_eligible`, and `post_test_unlock_reason` from `GET /api/simulation/status`.
- When `!needsTraining` (or `postTestEligible === true`), clicking the action button still acknowledges `ack_session_${id}` and navigates to `/simulation/complete` so the learner sees their final 5-domain summary before starting Post-Test.
- Update button label/hint when `postTestEligible`: clearly communicate heading to the Training Summary & Post-Test (e.g. `"View Summary & Start Post-Test"` / `"ดูสรุปผลและเริ่มทำ Post-Test"`), and show a compact notice if unlocked via `max_scenarios_reached` so the transition feels intentional and encouraging.

### 4.4 Reusable Early-Pass Level-Up Callout (`frontend/src/components/PreTestLevelUpCallout.tsx`)
- **Trigger Conditions**:
  - On **`ExamReviewPage.tsx`**: `!isPostTest && domain_scores.length >= 5 && domain_scores.every((d) => d.passed)` — placed right below the Header & Summary Card (same slot as `QuestionnairePromptBanner` for Post-Test).
  - On **`EvaluationPage.tsx`**: `domains.length >= 5 && failedDomains.length === 0 && completedScenarios === 0` — placed cleanly above or inside the Skill Gap Analysis section.
- **UX & Copy (Non-Blocking Placeholder for Issue #111)**:
  - Uses **Training Level** vocabulary aligned with `#106`–`#110` (`Beginner / Intermediate / Advanced`), **never** hardcoding `"Tier 2"`.
  - EN: congratulates the learner on passing `>= 70%` across all 5 domains on the Pre-Test and asks *"Interested in leveling up to a higher training level for a greater challenge?"* with a subtle **"Level Up Training Track — Coming Soon"** badge/disabled button (or interactive toggle showing a short coming-soon note).
  - TH: *"คุณผ่านเกณฑ์ 70% ครบทั้ง 5 โดเมนตั้งแต่ Pre-Test แล้ว! สนใจเลื่อนระดับการฝึกสู่ระดับที่สูงขึ้นเพื่อรับความท้าทายใหม่ไหม?"* พร้อมป้าย/ปุ่ม **"เลื่อนระดับการฝึก (เร็วๆ นี้)"**.
  - Zero extra DB schema, zero API calls, zero blocking of normal `/learn`, `/simulation`, or `/post-test` navigation.

### 4.5 Bilingual i18n Updates (`frontend/src/i18n/en.ts` & `frontend/src/i18n/th.ts`)
- Update `apiErrors.EXAM_POSTTEST_LOCKED` (EN & TH) to state that Post-Test unlocks upon reaching `{{threshold}}%` in all 5 domains **or** completing the maximum simulation quota.
- Update `simComplete.postTestLockedNotice` (EN & TH) and `simComplete.capReachedNotice` (EN & TH) to reflect that reaching the scenario cap **unlocks** the Post-Test (remove "consult your instructor regarding next steps").
- Add keys for:
  - `simComplete.titleCapUnlocked`, `simComplete.descCapUnlocked`, `simComplete.capUnlockedStatus`
  - `evaluation.capUnlockedNotice`, `evaluation.startPostTest`, `evaluation.viewTrainingSummary`
  - `result.proceedToPostTestSummary`, `result.capReachedUnlockedHint`
  - `levelUpCallout.badge`, `levelUpCallout.title`, `levelUpCallout.description`, `levelUpCallout.comingSoonAction`
- Ensure 100% key and `{{param}}` parity verified by `frontend/tests/i18n.test.ts`.

---

## 5. Verification Plan

1. **Backend Unit Tests (`go test ./services/... ./controllers/... ./models/...`)**:
   - `services/evaluator_test.go`: unit-test `EvaluatePostTestEligibility` across all combinations:
     - Locked (`< maxScenarios`, `>= 1` domain `< 70%`)
     - Unlocked via `all_domains_passed` (`>= 1` scenario, `< maxScenarios`)
     - Unlocked via `max_scenarios_reached` (`completed >= maxScenarios`, `>= 1` domain `< 70%`)
     - Precedence: both `all_domains_passed` AND `completed >= maxScenarios` on final scenario → `"all_domains_passed"`
     - Early-pass Pre-Test (`all_domains_passed`, `completed == 0`) → `NeedsTraining == true`, `PostTestEligible == false`, `StartGateAllowed == true`, `StartGateUnlockReason == "all_domains_passed"`
     - Env bypass (`BYPASS_POST_TEST_THRESHOLD=true`) with neither mastery nor cap → `StartGateAllowed == true`, `StartGateUnlockReason == ""`
   - `controllers/exam_controller_test.go`: explicit HTTP tests for `StartPostTest` verifying:
     - Locked (`< maxScenarios`, domain `< 70%`) → `403 EXAM_POSTTEST_LOCKED` with `completed_scenarios` & `max_scenarios` params
     - Unlocked via `max_scenarios_reached` → `201 Created` & persisted `session.PostTestUnlockReason == "max_scenarios_reached"`
     - Unlocked via `all_domains_passed` (including on final scenario) → `201 Created` & persisted `session.PostTestUnlockReason == "all_domains_passed"`
     - Unlocked via `BYPASS_POST_TEST_THRESHOLD=true` without mastery or cap → `201 Created` & `session.PostTestUnlockReason == nil`
   - `controllers/simulation_controller_test.go`: unit tests verifying `GetStatus` / `EvaluatePostTestEligibility` outputs for all 3 unlock states (`""`, `"all_domains_passed"`, `"max_scenarios_reached"`).
2. **Backend Compilation**:
   - `go build -o /dev/null main.go` (or `go build -o NUL main.go` on Windows).
3. **Frontend Tests & Build**:
   - `cd frontend && npm test` (passes `i18n.test.ts`, `typography.test.ts`, and all unit tests).
   - `cd frontend && npm run build` (strict TypeScript + Vite bundle).
4. **Live-Stack Integration Verification**:
   - Run `python scripts/test_integration.py` against running Docker stack (if available locally) and confirm zero regressions.
5. **Completion Brief**:
   - Present a compact summary covering files changed, DB migration note, all automated test/build outputs, and Swagger sync confirmation.

---

## 6. Out of Scope (Tracked Separately)
- Per-learner `selected_max_scenarios` (default `10`, range `3–15`) and `difficulty_level` (`beginner | intermediate | advanced`) schema/setup → **Issue #107** (and `#108`–`#110`, Epic `#106`).
- Admin Learner History Inspector & CSV/JSON export consuming `post_test_unlock_reason` → **Issue #105**.
- Interactive **Training Level-Up / Multi-Run** flow replacing the Coming Soon callout in `PreTestLevelUpCallout` → **Issue #111** (blocked by `#102`, `#106`).
- Modifying `/admin/evaluations` or `/admin/evaluations/statistics` CSV/charts.
