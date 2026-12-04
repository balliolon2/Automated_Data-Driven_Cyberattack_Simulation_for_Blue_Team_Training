# Workflow: Training Level-Up Prompt & Multi-Track Continuity (Issue #111)

## Objective
Enable learners on the **Beginner** (`beginner`) or **Intermediate** (`intermediate`) training tracks to seamlessly promote one-way upward (`beginner → intermediate → advanced`) within the same account when they either:
1. Score **`>= 70%` across all 5 security domains on their Pre-Test** (`pre_test_early_pass`, `completed_scenarios === 0`), **or**
2. **Complete their current track's Post-Test** (`post_test_completed`, regardless of Post-Test score).

Preserve 100% of prior track records (`exam_sessions`, `simulation_sessions`, `user_skill_profiles`, `user_proficiency_history`, `user_theory_progress`) with strict per-level isolation so research analytics and Admin Learner History never mix scores across tracks, while recording every promotion in an append-only `training_level_transitions` audit table.

Also preserve and explicitly verify the **1-Verification-Scenario Early-Pass Rule** for learners who stay on their current track — including **`advanced` learners** who score `>= 70%` across all 5 domains on Pre-Test (no higher track, Level-Up callout hidden) and `beginner`/`intermediate` learners who choose **"Continue in Current Level"**: they complete **1 simulation scenario**, and if all 5 domains remain `>= 70%` afterward, **Post-Test unlocks immediately**.

Delivery: **one autonomous PR** after user confirmation of this spec, verified by Go unit tests + build, OpenAPI/Swagger sync, Frontend Vitest + TypeScript + production build, and live-stack `scripts/test_integration.py`.

---

## 1. Loop Profile

- **Loop Name**: Training Level-Up & Multi-Track Progression Loop
- **Trigger (event)**:
  - Learner views Pre-Test or Post-Test results (`ExamReviewPage.tsx`)
  - Learner visits Evaluation (`EvaluationPage.tsx`) or Profile (`ProfilePage.tsx`) (`GET /api/simulation/status`, `GET /api/training/config`)
  - Learner confirms track promotion (`POST /api/training/level-up`)
  - Admin or researcher inspects multi-track learner history / analytics (`GET /api/analytics/research-summary`, `GET /api/admin/learners`, `GET /api/admin/learners/:id/history`)
- **Checkpoint**: **None during implementation (autonomous)** — emit a concise Verification Brief upon PR readiness.
- **Roadmap Alignment**: Positioned directly after Epic `#106` closure (`#102 → #103 → #104 → #107 → #105 → #108 → #109 → #110 → #106 → #111`).

---

## 2. Progression & Eligibility Rules

### 2.1 One-Way Upward Progression
- Allowed transitions (strictly one-way upward; downgrades are forbidden):
  - `beginner` → `intermediate`
  - `intermediate` → `advanced`
  - `advanced` → `""` (top track; never eligible for level-up)

### 2.2 Dual Eligibility Triggers (Active Track Scoped)
For a learner whose active `users.training_level` is `beginner` or `intermediate` (`currentLevel`):
1. **Target Track Readiness Guard**: `nextLevel := ResolveNextTrainingLevel(currentLevel)` MUST be marked available by `services.ComputeAvailableLevels(db)` (i.e., target track has sufficient active questions across all 5 domains `4/7/5/8/6`). If unavailable, `level_up_eligible = false`.
2. **Trigger A — `post_test_completed` (Highest Precedence)**:
   - Learner has at least one `exam_sessions` row with `exam_type = 'post'`, `status = 'completed'`, and `difficulty_level = currentLevel` (any score).
   - Sets `level_up_eligible = true`, `level_up_reason = "post_test_completed"`, `next_training_level = nextLevel`.
3. **Trigger B — `pre_test_early_pass`**:
   - No completed Post-Test exists for `(user_id, currentLevel)`.
   - Learner has a completed Pre-Test (`exam_type = 'pre'`, `status = 'completed'`, `difficulty_level = currentLevel`).
   - All 5 domains in `user_skill_profiles` for `(user_id, difficulty_level = currentLevel)` have `proficiency_score >= 70.0`.
   - Count of completed `simulation_sessions` for `(user_id, difficulty_level = currentLevel)` is `0`.
   - Sets `level_up_eligible = true`, `level_up_reason = "pre_test_early_pass"`, `next_training_level = nextLevel`.
4. Otherwise: `level_up_eligible = false`, `level_up_reason = ""`, `next_training_level = ""`.

### 2.3 Early-Pass 1-Verification-Scenario Rule (`advanced` & Declined `beginner`/`intermediate`)
- When an **`advanced`** learner scores `>= 70%` across all 5 domains on Pre-Test (`completed_scenarios == 0`):
  - `level_up_eligible = false`, `next_training_level = ""` (Level-Up callout is **hidden**).
  - Because `services.MinScenarios == 1`, `EvaluatePostTestEligibility` sets `needs_training = true`, `post_test_eligible = false` at `0` completed scenarios.
  - The learner completes **1 verification scenario** on `advanced`. If all 5 domain proficiencies remain `>= 70.0%` after that scenario, `EvaluatePostTestEligibility` immediately sets `post_test_eligible = true` (`post_test_unlock_reason = "all_domains_passed"`). If any domain drops `< 70.0%`, normal adaptive training continues until all 5 domains reach `>= 70.0%` or `selected_max_scenarios` is reached.
- Identical behavior applies when a **`beginner`** or **`intermediate`** learner declines the Pre-Test Level-Up prompt ("Continue in Current Level"): they remain on their current track, complete 1 verification scenario, and unlock Post-Test immediately if all 5 domains remain `>= 70.0%`.

---

## 3. Database Schema & Idempotent Migration

### 3.1 `init.sql` Changes
1. **`user_skill_profiles`**:
   - Add column `difficulty_level difficulty_level NOT NULL DEFAULT 'advanced'`.
   - Replace `UNIQUE (user_id, domain_id)` with `UNIQUE (user_id, difficulty_level, domain_id)`.
   - Add index `idx_user_skill_profiles_user_level ON user_skill_profiles (user_id, difficulty_level)`.
2. **`user_proficiency_history`**:
   - Add column `difficulty_level difficulty_level NOT NULL DEFAULT 'advanced'`.
   - Add index `idx_user_proficiency_history_user_level ON user_proficiency_history (user_id, difficulty_level, recorded_at)`.
3. **New Table `training_level_transitions`**:
   ```sql
   CREATE TABLE training_level_transitions (
       transition_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
       user_id UUID NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
       from_level difficulty_level NOT NULL,
       to_level difficulty_level NOT NULL,
       reason VARCHAR(40) NOT NULL CHECK (reason IN ('pre_test_early_pass', 'post_test_completed')),
       previous_max_scenarios INT NOT NULL CHECK (previous_max_scenarios BETWEEN 1 AND 50),
       new_max_scenarios INT NOT NULL CHECK (new_max_scenarios BETWEEN 1 AND 50),
       created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
       CONSTRAINT chk_training_level_transitions_upward CHECK (
           (from_level = 'beginner' AND to_level = 'intermediate')
           OR (from_level = 'intermediate' AND to_level = 'advanced')
       )
   );

   CREATE INDEX idx_training_level_transitions_user
       ON training_level_transitions (user_id, created_at DESC);
   ```

### 3.2 Idempotent Startup Migration (`models/migrate.go`)
Inside `RunMigrations(db)`, add idempotent DDL + backfill so existing PostgreSQL instances upgrade with zero data loss:
1. Add `difficulty_level` column to `user_skill_profiles` if missing, backfill from the user's latest `exam_sessions.difficulty_level` or `users.training_level` (fallback `'advanced'`), drop legacy unique constraint `user_skill_profiles_user_id_domain_id_key` if present, and create unique constraint/index `uq_user_skill_profiles_user_level_domain (user_id, difficulty_level, domain_id)` + `idx_user_skill_profiles_user_level`.
2. Add `difficulty_level` column to `user_proficiency_history` if missing, backfill by matching `session_id` against `exam_sessions` and `simulation_sessions` (fallback `users.training_level` / `'advanced'`), and create `idx_user_proficiency_history_user_level`.
3. Create `training_level_transitions` table and `idx_training_level_transitions_user` if not exists.

### 3.3 Go Models (`models/`)
- `models/scenario.go`: Add `DifficultyLevel string` (`gorm:"type:difficulty_level;not null;default:'advanced';uniqueIndex:uq_user_skill_profiles_user_level_domain"` on `UserSkillProfile`).
- `models/proficiency_history.go`: Add `DifficultyLevel string` (`gorm:"type:difficulty_level;not null;default:'advanced'"` on `UserProficiencyHistory`).
- `models/training.go`: Add `TrainingLevelTransition` struct and reason constants `LevelUpReasonPreTestEarlyPass = "pre_test_early_pass"`, `LevelUpReasonPostTestCompleted = "post_test_completed"`.

---

## 4. Backend Services, Controllers & Level-Scoped Isolation

### 4.1 New Service (`services/training_level_up.go`)
- `ResolveNextTrainingLevel(currentLevel string) string` → `"beginner" -> "intermediate"`, `"intermediate" -> "advanced"`, otherwise `""`.
- `EvaluateLevelUpEligibility(db *gorm.DB, userID uuid.UUID, currentLevel string) (LevelUpEligibility, error)`:
  - Returns `{ LevelUpEligible bool, NextTrainingLevel string, LevelUpReason string }` implementing §2.2 (including `ComputeAvailableLevels(db)` readiness check).

### 4.2 New Endpoint: `POST /api/training/level-up` (`controllers/training_controller.go`, `main.go`)
- **Auth**: JWT-protected (`middlewares.AuthMiddleware()`).
- **Request JSON**:
  ```json
  {
    "target_level": "intermediate",
    "selected_max_scenarios": 10
  }
  ```
  - `target_level` (optional): if provided, must equal `next_training_level` (else `409 LEVEL_UP_TARGET_MISMATCH` — guards against double-submit).
  - `selected_max_scenarios` (optional): if omitted, keeps `users.selected_max_scenarios`; if provided, must fall within admin `[min_allowed_scenarios, max_allowed_scenarios]` bounds (else `400 INVALID_MAX_SCENARIOS`).
- **Validation Errors**:
  - `409 TRAINING_CONFIG_REQUIRED` if user has no `training_level` configured.
  - `409 ALREADY_AT_MAX_LEVEL` if user is already on `advanced`.
  - `409 NEXT_LEVEL_UNAVAILABLE` if `next_training_level` is not ready in `ComputeAvailableLevels(db)`.
  - `409 LEVEL_UP_NOT_ELIGIBLE` if neither trigger (`pre_test_early_pass` nor `post_test_completed`) holds on the active track.
- **Atomic DB Transaction**:
  1. Auto-abandon any `in_progress` `exam_sessions` and `simulation_sessions` for `(user_id, difficulty_level = fromLevel)` (`status = 'abandoned'`), counting `abandoned_sessions`.
  2. Update `users`: `training_level = toLevel`, `selected_max_scenarios = newCap`, `training_config_locked_at = NULL`.
  3. Insert audit record into `training_level_transitions`.
- **Response `200 OK`**:
  ```json
  {
    "previous_level": "beginner",
    "training_level": "intermediate",
    "selected_max_scenarios": 10,
    "reason": "pre_test_early_pass",
    "transition_id": "uuid",
    "transitioned_at": "2026-12-03T10:00:00Z",
    "abandoned_sessions": 0
  }
  ```

### 4.3 Enrich Existing Status/Config Payloads
Add `level_up_eligible` (`bool`), `next_training_level` (`string`), and `level_up_reason` (`string`) to:
- `GET /api/simulation/status` (`SimulationController.GetStatus`)
- `GET /api/training/config` (`TrainingController.GetLearnerTrainingConfig`)

### 4.4 Mandatory Level-Scoped Runtime Queries
Update all active-run queries to filter by `difficulty_level = activeTrainingLevel` so leveling up starts a completely clean run on the new track without erasing prior tracks:
- **`services/training_config.go` (`GetLearnerTrainingState`)**: Config lock check becomes `training_config_locked_at != nil || EXISTS(exam_sessions WHERE user_id = ? AND exam_type = 'pre' AND difficulty_level = currentLevel)`. After level-up (`training_config_locked_at = NULL` and no Pre-Test on `toLevel` yet), `locked = false` until the learner starts the new track's Pre-Test.
- **`controllers/exam_controller.go`**:
  - `StartPreTest`: check existing `in_progress`/`completed` Pre-Test scoped to `(user_id, exam_type = 'pre', difficulty_level = trainingLevel)`.
  - `StartPostTest`: check `HasCompletedPreTest(userID, trainingLevel)`, `GetUserSkillProfiles(userID, trainingLevel)`, `CountCompletedSimulations(userID, trainingLevel)`, and existing Post-Test scoped to `difficulty_level = trainingLevel`.
  - `GetActiveSession`: filter by `difficulty_level = trainingLevel` (or active session matching current track).
  - `SubmitAnswer` / `finalizeSessionInternal`: upsert `user_skill_profiles` on `(user_id, difficulty_level, domain_id)` and stamp `difficulty_level = session.DifficultyLevel` on `user_proficiency_history`.
- **`controllers/simulation_controller.go`**:
  - `GetStatus`, `StartScenario`, `GetActiveSession`, `SubmitScenario`: scope `user_skill_profiles` and `simulation_sessions` counts/lookups to `difficulty_level = trainingLevel`; stamp `difficulty_level` when writing `user_proficiency_history`.
  - `GetProficiencyHistory`: default to active `training_level`, with optional `?level=beginner|intermediate|advanced` query param (`400` on invalid value).
  - `GetResearchSummary`: default to active `training_level` (pairing Pre-Test, Post-Test, `user_skill_profiles`, and completed `simulation_sessions` strictly within that `difficulty_level`), with optional `?level=beginner|intermediate|advanced` query param to inspect prior completed tracks without mixing scores.
- **`controllers/admin_learner_controller.go` & `services/admin_learner_inspector.go`**:
  - Strict per-level Pre/Post pairing: never pair a Pre-Test from one `difficulty_level` with a Post-Test from another `difficulty_level`.
  - `GET /api/admin/learners/:id/history`: include `level_transitions` (`[]TrainingLevelTransition`), per-session `difficulty_level` badges, and level-scoped skill profiles so Admins see the full chronological multi-track journey clearly.

---

## 5. Frontend Interactive Level-Up UX (EN / TH)

### 5.1 Upgrade `PreTestLevelUpCallout.tsx`
- Evolve `frontend/src/components/PreTestLevelUpCallout.tsx` from the `#102` "Coming Soon" placeholder into an interactive bilingual component accepting:
  - `currentLevel: TrainingLevel`
  - `nextLevel: TrainingLevel`
  - `reason: "pre_test_early_pass" | "post_test_completed"`
  - `selectedMaxScenarios: number`
  - `minAllowedScenarios: number`
  - `maxAllowedScenarios: number`
  - `onLeveledUp?: () => void`
  - `onDismiss?: () => void` (for non-blocking **"Continue in Current Level"**)
- **Visual & Typography Standards**: Graphite Dark Mode (`bg-graphite-900` / `bg-graphite-800`, `text-graphite-50`), `rem`-only semantic typography (`>= 12px` floor, `text-base` prose, `text-sm` controls, `text-xs` badges).
- **Bilingual Copy (`frontend/src/locales/en.ts` & `th.ts`)**:
  - **`pre_test_early_pass`**:
    - **TH**: *"คุณผ่านเกณฑ์ 70% ครบทั้ง 5 โดเมนตั้งแต่ Pre-Test แล้ว! สนใจเลื่อนระดับการฝึกเป็น {{nextLevel}} เพื่อรับความท้าทายที่สูงขึ้นไหม?"*
    - **EN**: *"You passed the 70% threshold across all 5 domains on your Pre-Test! Would you like to level up to {{nextLevel}} for a greater challenge?"*
  - **`post_test_completed`**:
    - **TH**: *"คุณทำ Post-Test ระดับ {{currentLevel}} เสร็จสมบูรณ์แล้ว! สนใจเลื่อนระดับการฝึกเป็น {{nextLevel}} เพื่อฝึกทักษะขั้นสูงขึ้นไหม?"*
    - **EN**: *"You completed the {{currentLevel}} track Post-Test! Would you like to level up to {{nextLevel}} for a greater challenge?"*
- **Confirmation Modal**:
  - Displays transition badge (`{{currentLevel}} → {{nextLevel}}`), reassurance note that all prior track scores/sessions remain preserved, and optional `selected_max_scenarios` selector (pre-filled with current value, bounded by admin `[min, max]`, with presets).
  - Primary CTA: **"Confirm Level Up"** → calls `POST /api/training/level-up`, refreshes training/status state, and navigates directly to `/pre-test`.
  - Secondary CTA: **"Continue in Current Level"** → closes modal / collapses callout on the current view without revoking eligibility.

### 5.2 Placement & Visibility Gates
1. **`ExamReviewPage.tsx`**:
   - Fetch/read `level_up_eligible`, `next_training_level`, `level_up_reason`, and training config bounds.
   - Show interactive `PreTestLevelUpCallout` when viewing a completed Pre-Test (`pre_test_early_pass`) or Post-Test (`post_test_completed`) on the active track and `level_up_eligible === true`.
   - When `training_level === "advanced"` (or user declines on `beginner`/`intermediate`) with 5/5 Pre-Test & `0` scenarios, hide the Level-Up callout and display clear guidance that completing **1 verification scenario** while staying `>= 70%` across all 5 domains unlocks the Post-Test immediately.
2. **`EvaluationPage.tsx`**:
   - Show interactive `PreTestLevelUpCallout` whenever `statusPayload.level_up_eligible === true` (replacing the old client-only `shouldShowPreTestLevelUpCallout` heuristic with backend-authoritative eligibility).
   - Hide automatically on `advanced`.
3. **`ProfilePage.tsx`**:
   - Inside the Training Track card, render a compact Level-Up action banner/button whenever `trainingConfig.level_up_eligible === true`, opening the same Confirmation Modal so learners who previously declined can level up anytime while eligible.
4. **Admin Learner History (`AdminLearnersPage` / Learner History Drawer)**:
   - Render `level_transitions` timeline entries (from → to, reason badge, timestamp, cap change) alongside level-badged exam & simulation sessions.

### 5.3 OpenAPI / Swagger Sync
- Annotate `POST /api/training/level-up` and updated DTOs (`level_up_eligible`, `next_training_level`, `level_up_reason`, `level_transitions`), then regenerate Swagger/OpenAPI docs.

---

## 6. Verification Harness & Definition of Done

1. **Go Backend**:
   - `go build -o /dev/null main.go` passes cleanly.
   - Unit tests (`go test ./...`) covering:
     - `EvaluateLevelUpEligibility`: `beginner` / `intermediate` `pre_test_early_pass`, `post_test_completed` (passing & non-passing Post-Test scores), `advanced` always `false`, `completed_scenarios > 0` disables `pre_test_early_pass`, `ComputeAvailableLevels` unavailability guard.
     - `POST /api/training/level-up`: happy path `beginner -> intermediate` & `intermediate -> advanced`, auto-abandoning `in_progress` sessions, `selected_max_scenarios` bounds validation, `409` guards (`ALREADY_AT_MAX_LEVEL`, `LEVEL_UP_NOT_ELIGIBLE`, `LEVEL_UP_TARGET_MISMATCH`, `NEXT_LEVEL_UNAVAILABLE`), `training_level_transitions` audit insert, and config unlock (`training_config_locked_at = NULL`).
     - Per-level isolation in `user_skill_profiles`, `GetStatus`, `StartPreTest`, `StartPostTest`, `GetResearchSummary`, and `AdminLearnerInspector` (zero cross-track Pre/Post pairing).
     - **Advanced 5/5 Pre-Test Early-Pass Rule**: `completed_scenarios == 0` → `needs_training = true, post_test_eligible = false, level_up_eligible = false`; after 1 scenario keeping all 5 domains `>= 70%` → `post_test_eligible = true`.
2. **Frontend**:
   - `npm test` (Vitest, including `typography.test.ts` + new `PreTestLevelUpCallout` unit tests for both triggers, modal confirmation, dismiss, and `advanced` auto-hide).
   - `npm run tsc` (or `npx tsc --noEmit`) & `npm run build` pass with zero errors.
3. **Live Stack Integration (`scripts/test_integration.py`)**:
   - Add end-to-end assertions for:
     - `beginner` Pre-Test 5/5 early pass → `level_up_eligible: true` → `POST /api/training/level-up` to `intermediate` → clean `intermediate` Pre-Test with prior `beginner` history preserved.
     - `advanced` Pre-Test 5/5 early pass → `level_up_eligible: false` → 1 verification scenario → immediate Post-Test unlock when all 5 domains remain `>= 70%`.
     - Zero-overlap policy and 4/7/5/8/6 domain distribution remain intact.

---

## 7. Addendum: Level-Up i18n Label Fix & Static Key Guard (Issue #150)

### 7.1 Root Cause
`frontend/src/i18n/en.ts` and `th.ts` define training track labels under `training.levels.{beginner,intermediate,advanced}.label` (not `.name`). Three call sites referenced the nonexistent ``training.levels.${level}.name`` key, causing raw key fallback strings (e.g., `training.levels.intermediate.name`) to render in the Level-Up CTA button, callout copy, confirmation modal, and 1-verification-scenario hint:
1. `frontend/src/components/PreTestLevelUpCallout.tsx` (`formatTrackLabel`)
2. `frontend/src/pages/EvaluationPage.tsx` (`oneScenarioHint`)
3. `frontend/src/pages/ExamReviewPage.tsx` (`oneScenarioHint`)

### 7.2 Implementation Specification
1. **Shared Typed Helper (`frontend/src/lib/trainingConfig.ts`)**:
   - Export `getTrainingLevelLabel(level: TrainingDifficultyLevel, t: (key: string) => string): string` returning `t(\`training.levels.${level}.label\`)`.
   - Resolves consistently to canonical localized track labels:
     - **EN**: `"Beginner"`, `"Intermediate"`, `"Advanced"` (e.g., button `"Level Up to Intermediate"`).
     - **TH**: `"Beginner (เริ่มต้น)"`, `"Intermediate (ระดับกลาง)"`, `"Advanced (ระดับสูง)"` (e.g., button `"เลื่อนระดับเป็น Intermediate (ระดับกลาง)"`).
2. **Fix All 3 Call Sites**:
   - Replace `formatTrackLabel` in `PreTestLevelUpCallout.tsx` and inline `t(\`training.levels.${...}.name\`)` in `EvaluationPage.tsx` and `ExamReviewPage.tsx` with `getTrainingLevelLabel(...)`.
3. **Static i18n Key Guard & Unit Tests (`frontend/tests/i18n.test.ts`)**:
   - Unit test `getTrainingLevelLabel` for `beginner`, `intermediate`, and `advanced` in both `en` and `th`, asserting resolved labels match `training.levels.*.label` and never leak raw key strings (`training.levels.*`).
   - Static source scan over `frontend/src/**/*.{ts,tsx}` verifying that every literal `t("...")` / `t('...')` key and every dynamic ``t(`training.levels.${...}.<suffix>`)`` key resolves to an existing key in both `en` and `th` dictionaries (failing `npm test` and CI on any missing key).

### 7.3 Verification & Delivery
- **Execution Mode**: Autonomous (no mid-flight checkpoint); report a concise Verification Brief upon completion.
- **Definition of Done**: `npm test`, `npm run tsc` (TypeScript check), and `npm run build` in `frontend/` all pass with zero errors.
