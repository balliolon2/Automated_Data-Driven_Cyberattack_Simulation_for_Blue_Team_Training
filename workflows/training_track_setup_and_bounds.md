# Workflow: Training Track Schema, Learner Setup Gate & Admin Bounds Config (Issue #107)

## Objective
Introduce the foundational Multi-Level Training Tracks architecture (**Part 1/4 of Epic #106**) across PostgreSQL, Go backend services/controllers, OpenAPI/Swagger DTOs, and React frontend (EN/TH):
1. Support **3 Training Difficulty Levels** (`beginner`, `intermediate`, `advanced`) across schema, learner configuration, and level-scoped queries (`Pre-Test`, `Post-Test`, `/learn` theory & Stage 2 gate, and `Simulation` static fallback), migrating all existing rows cleanly to `'advanced'`.
2. Support **per-learner configurable `max_scenarios`** (Default `10`, quick presets `5 / 10 / 15`, custom range `3–15` bounded by Admin settings), locking learner configuration permanently when Pre-Test starts (`training_config_locked_at`) to preserve Pre/Post experimental validity.
3. Replace all remaining global `ResolveMaxScenariosCap()` / `ResolveEffectiveMaxScenarios()` call sites with a single per-learner resolver so Simulation cap enforcement, Post-Test unlock eligibility (`#102`), Scenario progress counters (`#103`), and research analytics all honor `selected_max_scenarios`.
4. Provide an **Admin Training Config** tab (`/admin/training-config`) to manage default cap, allowed `[min, max]` bounds (`1..50`), and optional default track highlight.
5. Dynamically compute `available_levels` from live DB question pool readiness so `Beginner` and `Intermediate` appear on the Setup Gate as `"Coming Soon"` until `#108`–`#110` seed their content, unlocking automatically with zero code changes once seeded.

Delivery: **one autonomous PR** with zero mid-flight blocking human checkpoints, verified by Go unit tests + build, OpenAPI/Swagger sync, Frontend Vitest + production build, and live-stack `scripts/test_integration.py`.

---

## 1. Loop Profile

- **Loop Name**: Training Track Setup, Lock & Admin Bounds Loop
- **Trigger (event)**:
  - Learner visits `/pre-test` before starting Pre-Test (`GET /api/training/config`, `PUT /api/training/config`)
  - Learner starts Pre-Test (`POST /api/exams/pre-test` — enforces setup gate & locks config atomically)
  - Learner views profile, evaluation, theory, or runs simulation (`GET /api/user/profile`, `GET /api/simulation/status`, `POST /api/simulation/start`, `POST /api/exams/post-test`, `GET /api/learn/*`)
  - Admin configures cohort defaults & bounds (`GET /api/admin/training-config`, `PUT /api/admin/training-config`)
- **Checkpoint**: **None (autonomous)** — emit a concise Verification Brief upon completion.
- **Roadmap Alignment**: Positioned in `102 > 103 > 104 > 107 > 105 > 108 > 109 > 110 > 106 > 111`.
  - Consumes `#102` (`services.EvaluatePostTestEligibility`) and `#103` (`services.ResolveEffectiveMaxScenarios`, zero hardcoded `15` UI fallbacks).
  - Unblocks `#105` (Admin Learner Inspector reads `training_level`, `selected_max_scenarios`, `difficulty_level` on sessions), `#108` (Beginner/Intermediate question banks auto-unlock `available_levels`), `#109` (Beginner/Intermediate theory subtopics plug directly into `theory_subtopics.difficulty_level` + dynamic Stage 2 gate), `#110` (level-tailored simulation prompts & fallback scenarios), and `#111` (Training Level-Up flow).

---

## 2. Database Schema & Backward-Compatible Migration

### 2.1 `init.sql`
1. Define PostgreSQL enum `difficulty_level` before table definitions:
   ```sql
   CREATE TYPE difficulty_level AS ENUM ('beginner', 'intermediate', 'advanced');
   ```
2. Update `users`:
   ```sql
   training_level difficulty_level,
   selected_max_scenarios INT NOT NULL DEFAULT 10,
   training_config_locked_at TIMESTAMP
   ```
   - `training_level` is **nullable** so newly registered learners start unconfigured (`NULL`) and must pass the Setup Gate before starting Pre-Test.
3. Add `difficulty_level difficulty_level NOT NULL DEFAULT 'advanced'` to:
   - `questions` (add index `idx_questions_level_domain ON questions (difficulty_level, domain_id) WHERE is_active = true`)
   - `theory_subtopics` — **preserve existing `sub_topic_id VARCHAR(16) PRIMARY KEY`** (zero breaking FK changes for `user_theory_subtopic_progress`, `user_theory_sample_questions`, `theory_translations`; future `#109` will use prefixed IDs such as `beg-1.1` / `int-1.1`); add index `idx_theory_subtopics_level_domain ON theory_subtopics (difficulty_level, domain_id, order_index)`
   - `rag_documents` (add index `idx_rag_documents_level_domain ON rag_documents (difficulty_level, domain_id)`)
   - `scenarios` (add index `idx_scenarios_level_domain ON scenarios (difficulty_level, domain_id, status)`)
   - `exam_sessions` (add index `idx_exam_sessions_user_level ON exam_sessions (user_id, difficulty_level, exam_type)`)
   - `simulation_sessions` (add index `idx_simulation_sessions_user_level ON simulation_sessions (user_id, difficulty_level, status)`)
4. Add typed singleton table `training_settings`:
   ```sql
   CREATE TABLE training_settings (
       id INT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
       default_max_scenarios INT NOT NULL DEFAULT 10 CHECK (default_max_scenarios BETWEEN 1 AND 50),
       min_allowed_scenarios INT NOT NULL DEFAULT 3 CHECK (min_allowed_scenarios BETWEEN 1 AND 50),
       max_allowed_scenarios INT NOT NULL DEFAULT 15 CHECK (max_allowed_scenarios BETWEEN 1 AND 50),
       default_training_level difficulty_level,
       updated_by UUID REFERENCES users(user_id) ON DELETE SET NULL,
       updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
       CONSTRAINT chk_training_settings_bounds CHECK (
           min_allowed_scenarios <= default_max_scenarios
           AND default_max_scenarios <= max_allowed_scenarios
       )
   );

   INSERT INTO training_settings (id, default_max_scenarios, min_allowed_scenarios, max_allowed_scenarios)
   VALUES (1, 10, 3, 15)
   ON CONFLICT (id) DO NOTHING;
   ```

### 2.2 Idempotent Startup Migration (`models/migrate.go`)
Inside `RunMigrations(db)`, run idempotent DDL in order so existing local and cloud PostgreSQL instances upgrade with zero data loss:
1. Create enum if missing:
   ```sql
   DO $$ BEGIN
     IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'difficulty_level') THEN
       CREATE TYPE difficulty_level AS ENUM ('beginner', 'intermediate', 'advanced');
     END IF;
   END $$
   ```
2. Add columns with `ADD COLUMN IF NOT EXISTS`:
   - `users`: `training_level difficulty_level`, `selected_max_scenarios INT NOT NULL DEFAULT 10`, `training_config_locked_at TIMESTAMP`
   - `questions`, `theory_subtopics`, `rag_documents`, `scenarios`, `exam_sessions`, `simulation_sessions`: `difficulty_level difficulty_level NOT NULL DEFAULT 'advanced'`
3. Create `training_settings` table (`CREATE TABLE IF NOT EXISTS ...`) and seed singleton row `id = 1` (`INSERT ... VALUES (1, 10, 3, 15) ON CONFLICT (id) DO NOTHING`).
4. Create all supporting indexes (`CREATE INDEX IF NOT EXISTS ...`).
5. **Existing-User Migration & Lock Backfill (run once cleanly via a migration guard or targeted SQL)**:
   - Detect whether the migration just added `users.training_level` (or backfill before any new post-`#107` registrations):
     - Wait: to avoid accidentally auto-setting future newly registered users (`training_level IS NULL`) on subsequent restarts, execute the `users` backfill **only inside the one-time `DO $$ ... END $$` block that adds the `training_level` column** (when `information_schema.columns` shows `users.training_level` did not yet exist):
       1. `ALTER TABLE users ADD COLUMN training_level difficulty_level;`
       2. `ALTER TABLE users ADD COLUMN IF NOT EXISTS selected_max_scenarios INT NOT NULL DEFAULT 10;`
       3. `ALTER TABLE users ADD COLUMN IF NOT EXISTS training_config_locked_at TIMESTAMP;`
       4. `UPDATE users SET training_level = 'advanced' WHERE training_level IS NULL;` (migrates all pre-existing users — `learner`, `specialist`, `admin` — to `'advanced'`; future newly registered users remain `NULL` across restarts!).
       5. Preserve existing `max_scenarios` for any existing user who already has `simulation_sessions` (e.g., `UPDATE users u SET selected_max_scenarios = s.max_scenarios FROM (SELECT DISTINCT ON (user_id) user_id, max_scenarios FROM simulation_sessions WHERE max_scenarios > 0 ORDER BY user_id, started_at DESC) s WHERE u.user_id = s.user_id;`).
       6. Backfill lock timestamp **only** for users who already started or completed a Pre-Test:
          ```sql
          UPDATE users u
          SET training_config_locked_at = p.first_started_at
          FROM (
            SELECT user_id, MIN(started_at) AS first_started_at
            FROM exam_sessions
            WHERE exam_type = 'pre'
            GROUP BY user_id
          ) p
          WHERE u.user_id = p.user_id AND u.training_config_locked_at IS NULL;
          ```
       - Existing users who have **not** yet started a Pre-Test keep `training_level = 'advanced'` and `training_config_locked_at = NULL` (editable before starting Pre-Test).
       - Existing users who **have** started/completed a Pre-Test have `training_level = 'advanced'` and `training_config_locked_at != NULL` (locked).
       - Newly registered users after `#107` start with `training_level = NULL`, `selected_max_scenarios = <current training_settings.default_max_scenarios>`, `training_config_locked_at = NULL`.

### 2.3 GORM Models (`models/`)
- Add `models/training.go`:
  - Constants:
    ```go
    const (
        DifficultyBeginner     = "beginner"
        DifficultyIntermediate = "intermediate"
        DifficultyAdvanced     = "advanced"
    )
    ```
  - Helper `IsValidDifficultyLevel(level string) bool` and `NormalizeDifficultyLevel(level *string) string` (returns `'advanced'` when `nil` or empty).
  - Struct `TrainingSettings` (`TableName() string { return "training_settings" }`) matching the `training_settings` schema.
- Update `models/user.go`:
  - `TrainingLevel *string` (`gorm:"type:difficulty_level" json:"training_level"`)
  - `SelectedMaxScenarios int` (`gorm:"not null;default:10" json:"selected_max_scenarios"`)
  - `TrainingConfigLockedAt *time.Time` (`json:"training_config_locked_at,omitempty"`)
- Update `models/exam.go` (`Question`, `ExamSession`), `models/theory.go` (`RAGDocument`, `TheorySubtopic`), `models/scenario.go` (`Scenario`, `SimulationSession`):
  - `DifficultyLevel string` (`gorm:"type:difficulty_level;not null;default:'advanced'" json:"difficulty_level"`)

### 2.4 Environment Defaults
- Update `services/evaluator.go`: `DefaultMaxScenarios = 10` (was `15`).
- Update `.env.example` and `docker-compose.yml`: change `MAX_SCENARIOS_CAP=15` to `MAX_SCENARIOS_CAP=10`.

---

## 3. Backend Services & Single-Seam Resolvers

### 3.1 Training Config & Max-Scenarios Resolver (`services/training_config.go`)
Create a cohesive service module that owns:
1. **`GetTrainingSettings(db *gorm.DB) (models.TrainingSettings, error)`**:
   - Reads singleton row `id = 1` from `training_settings`.
   - If DB is `nil` or row is absent/unreadable, falls back gracefully to:
     - `DefaultMaxScenarios`: env `MAX_SCENARIOS_CAP` (if valid in `1..50`) else `services.DefaultMaxScenarios` (`10`)
     - `MinAllowedScenarios`: `3` (clamped `<= DefaultMaxScenarios`)
     - `MaxAllowedScenarios`: `15` (clamped `>= DefaultMaxScenarios`)
     - `DefaultTrainingLevel`: `nil`
2. **`ValidateTrainingBounds(minAllowed, defaultMax, maxAllowed int, defaultLevel *string) error`**:
   - Enforces `1 <= minAllowed <= defaultMax <= maxAllowed <= 50`.
   - If `defaultLevel != nil && *defaultLevel != ""`, enforces `models.IsValidDifficultyLevel(*defaultLevel)`.
3. **`ResolveUserMaxScenarios(db *gorm.DB, userID string) int`**:
   - Precedence:
     1. Learner's `users.selected_max_scenarios` (if `> 0`):
        - When `training_config_locked_at != nil` (locked run): return `selected_max_scenarios` verbatim — **never mutate retroactively** if Admin later narrows `[min, max]`.
        - When `training_config_locked_at == nil` and `training_level != nil`: return `selected_max_scenarios` clamped to current Admin `[min, max]` if out of bounds.
        - When `training_level == nil` (unconfigured new learner): return current Admin `training_settings.default_max_scenarios`.
     2. Admin DB `training_settings.default_max_scenarios`.
     3. Env `MAX_SCENARIOS_CAP` / fallback `DefaultMaxScenarios` (`10`).
4. **`ResolveUserTrainingLevel(db *gorm.DB, userID string) (level string, configured bool, locked bool, selectedMax int, err error)`**:
   - Returns effective `level` (falling back to `'advanced'` when `NULL` for read-only/legacy callers), `configured = (user.TrainingLevel != nil)`, `locked = (user.TrainingConfigLockedAt != nil)`, and resolved `selectedMax`.
5. **`ComputeAvailableLevels(db *gorm.DB) ([]LevelAvailability, error)`**:
   - Counts active questions grouped by `(difficulty_level, domain_id)` (`WHERE is_active = true`).
   - Checks against required Pre-Test distribution (`domain1 >= 4`, `domain2 >= 7`, `domain3 >= 5`, `domain4 >= 8`, `domain5 >= 6` — total `>= 30`).
   - Returns ordered slice for `["beginner", "intermediate", "advanced"]` with:
     - `level`: `"beginner" | "intermediate" | "advanced"`
     - `selectable`: `bool` (`true` iff all 5 domains meet Pre-Test minimum counts)
     - `question_count`: `int` (total active questions for that level)
     - `reason`: `""` when selectable, or `"coming_soon"` when not yet seeded.
6. **Consolidate All Remaining `ResolveMaxScenariosCap()` Call Sites**:
   - Replace every controller call to `services.ResolveMaxScenariosCap()` and `services.ResolveEffectiveMaxScenarios()` with `services.ResolveUserMaxScenarios(db, userID)` across:
     - `controllers/exam_controller.go` (`StartPostTest`)
     - `controllers/simulation_controller.go` (`buildSimulationStatusResponse`, `GetStatus`, `StartScenario`, `GetActiveSession`, `SubmitScenario`, `GetResult`, `resolveResearchPostTestStatus`, `GetResearchSummary`)
   - Update `services/scenario_progress.go` so `ResolveEffectiveMaxScenarios` remains available only as a thin fallback or delegates cleanly without breaking existing unit tests.

---

## 4. Backend API Contracts & Level-Aware Queries

### 4.1 New DTOs (`dto/training.go`)
Define Swagger-annotated DTOs:
- `TrainingPresetDTO`: `{ value: int, label_key: string, enabled: bool, is_default: bool }` (for presets `[5, 10, 15]`, `enabled = (value >= min && value <= max)`, `is_default = (value == default_max_scenarios)`).
- `LevelAvailabilityDTO`: `{ level: string, selectable: bool, question_count: int, reason?: string }`.
- `LearnerTrainingConfigResponse`:
  ```json
  {
    "training_level": "advanced",
    "selected_max_scenarios": 10,
    "configured": true,
    "locked": false,
    "locked_at": null,
    "default_max_scenarios": 10,
    "min_allowed_scenarios": 3,
    "max_allowed_scenarios": 15,
    "default_training_level": "advanced",
    "presets": [
      { "value": 5, "label_key": "quick", "enabled": true, "is_default": false },
      { "value": 10, "label_key": "standard", "enabled": true, "is_default": true },
      { "value": 15, "label_key": "intensive", "enabled": true, "is_default": false }
    ],
    "available_levels": [
      { "level": "beginner", "selectable": false, "question_count": 0, "reason": "coming_soon" },
      { "level": "intermediate", "selectable": false, "question_count": 0, "reason": "coming_soon" },
      { "level": "advanced", "selectable": true, "question_count": 540 }
    ]
  }
  ```
  - Note: When `configured == false`, `selected_max_scenarios` returns current `default_max_scenarios` so the Setup Gate always prefills the live Admin default.
  - Note: When `default_training_level` is `null` or points to a level with `selectable == false`, the frontend highlights the first `selectable == true` level (`advanced`).
- `UpdateLearnerTrainingConfigRequest`: `{ training_level: string, selected_max_scenarios: int }`.
- `AdminTrainingConfigResponse`: `{ default_max_scenarios: int, min_allowed_scenarios: int, max_allowed_scenarios: int, default_training_level?: string, updated_at: string, updated_by_nickname?: string }`.
- `UpdateAdminTrainingConfigRequest`: `{ default_max_scenarios: int, min_allowed_scenarios: int, max_allowed_scenarios: int, default_training_level?: string }`.

### 4.2 Learner Training Config Endpoints (`controllers/training_controller.go`, JWT-protected)
Register under `/api/training`:
- **`GET /api/training/config`**: Returns `200 OK` with `dto.LearnerTrainingConfigResponse`.
- **`PUT /api/training/config`**:
  1. If `users.training_config_locked_at != nil` (or learner already has any `exam_sessions` row with `exam_type = 'pre'`): return **`409 Conflict`** with `code: "TRAINING_CONFIG_LOCKED"`.
  2. Validate `training_level` is one of `beginner | intermediate | advanced` -> else `400 INVALID_TRAINING_LEVEL`.
  3. Check `ComputeAvailableLevels(db)`: if requested `training_level` has `selectable == false` -> return **`409 Conflict`** with `code: "TRAINING_LEVEL_UNAVAILABLE"`.
  4. Load `training_settings` and validate `min_allowed_scenarios <= selected_max_scenarios <= max_allowed_scenarios` -> else `400 INVALID_MAX_SCENARIOS` (with `params: { min, max }`).
  5. Update `users.training_level` and `users.selected_max_scenarios`, return `200 OK` with updated `dto.LearnerTrainingConfigResponse`.

### 4.3 Admin Training Config Endpoints (`controllers/training_controller.go`, `RequireAdmin()`)
Register under `/api/admin`:
- **`GET /api/admin/training-config`**: Returns `200 OK` with `dto.AdminTrainingConfigResponse` (joining `users.nickname` for `updated_by_nickname`).
- **`PUT /api/admin/training-config`**:
  1. Validate via `services.ValidateTrainingBounds(...)` (`1 <= min <= default <= max <= 50`, valid `default_training_level` if non-empty) -> else **`400 Bad Request`** with `code: "INVALID_TRAINING_BOUNDS"`.
  2. Upsert `training_settings` row `id = 1` with `updated_by = adminUserID`, `updated_at = NOW()`.
  3. Return `200 OK` with updated `dto.AdminTrainingConfigResponse`.

### 4.4 Additive Fields on Existing Endpoints
- **`POST /api/register`** (`controllers/auth.go`): Initialize `SelectedMaxScenarios` from `services.GetTrainingSettings(db).DefaultMaxScenarios` and leave `TrainingLevel = nil`, `TrainingConfigLockedAt = nil`.
- **`GET /api/user/profile`** (`dto/auth.go`, `controllers/auth.go`): Add `training_level *string`, `selected_max_scenarios int`, `training_config_locked bool`.
- **`GET /api/simulation/status`** (`dto/simulation.go`, `controllers/simulation_controller.go`): Add `training_level string` (resolved effective level) alongside existing `max_scenarios` (now resolved per-learner).
- **`GET /api/analytics/research-summary`** (`controllers/simulation_controller.go`): Add `training_level string` and `selected_max_scenarios int`.

### 4.5 Level-Aware Queries & Atomic Pre-Test Lock
1. **Exams (`controllers/exam_controller.go`)**:
   - Extend `ExamStore` with `GetUserTrainingConfig(userID string)` and `LockUserTrainingConfig(userID string, lockedAt time.Time)` (and add `difficultyLevel string` parameter to `SelectQuestionsByDomains`).
   - In **`StartPreTest`**:
     - Guard active session (`400 EXAM_SESSION_ACTIVE`).
     - Check user's `training_level`: if `nil` / unconfigured, return **`409 Conflict`** with `code: "TRAINING_CONFIG_REQUIRED"`.
     - Select 30 questions (`4/7/5/8/6`) scoped to `WHERE domain_id = ? AND difficulty_level = ? AND is_active = true`.
     - Inside the Pre-Test creation transaction, stamp `DifficultyLevel: level` on `models.ExamSession` AND atomically set `users.training_config_locked_at = COALESCE(training_config_locked_at, NOW())`.
   - In **`StartPostTest`**:
     - Resolve learner's `training_level` (default `'advanced'` if legacy) and `maxScenarios := services.ResolveUserMaxScenarios(db, userID)`.
     - Evaluate eligibility via `services.EvaluatePostTestEligibility` using per-learner `maxScenarios`.
     - Select 30 zero-overlap questions scoped to `difficulty_level = ?`.
     - Stamp `DifficultyLevel: level` on the created Post-Test `models.ExamSession`.
2. **Learn (`controllers/learn_controller.go` & `services/theory_service.go`)**:
   - Resolve learner's `training_level` (default `'advanced'`). For `specialist` and `admin` roles, accept optional `?level=beginner|intermediate|advanced` query param to preview other tracks.
   - Scope `LoadTheoryModules` (`rag_documents WHERE difficulty_level = ?`), `LoadTheorySubtopics` (`theory_subtopics WHERE difficulty_level = ?`), and `GetOrAssignSampleQuestions` (`questions WHERE difficulty_level = ?`) by that level.
   - Update Stage 2 Theory Gate (`evaluateStage2TheoryGate` in `controllers/simulation_controller.go`): count required subtopics dynamically from `SELECT COUNT(*) FROM theory_subtopics WHERE difficulty_level = ?` (28 for `'advanced'`; adapts automatically for `#109`) and count user completions joined against `theory_subtopics.difficulty_level = ?`.
3. **Simulation (`controllers/simulation_controller.go`)**:
   - Resolve learner's `training_level` (default `'advanced'`) and per-learner `maxScenarios`.
   - Filter static fallback queries (`scenarios WHERE domain_id = ? AND difficulty_level = ? AND status = 'active' ...`).
   - Stamp `DifficultyLevel: level` and `MaxScenarios: maxScenarios` on every created `models.SimulationSession`.

### 4.6 OpenAPI / Swagger Sync
- Annotate all new/updated endpoints and DTOs with swaggo comments (`@Summary`, `@Tags`, `@Param`, `@Success`, `@Failure`, `@Router`).
- Regenerate `docs/docs.go`, `docs/swagger.json`, and `docs/swagger.yaml` via `swag init -g main.go --parseDependency --parseInternal` (or `go generate`).

---

## 5. Frontend UX, Components & Localization (EN / TH)

All new UI must follow the Graphite dark theme (`bg-graphite-900`, `text-graphite-50`, `rem`-only typography with `text-xs` 12px floor and `font-mono` numeric values, passing `frontend/tests/typography.test.ts` and `frontend/tests/i18n.test.ts`).

### 5.1 API Client & Shared Types (`frontend/src/services/api.ts`)
- Add typed helpers:
  - `getTrainingConfig()` -> `GET /api/training/config`
  - `updateTrainingConfig(payload)` -> `PUT /api/training/config`
  - `getAdminTrainingConfig()` -> `GET /api/admin/training-config`
  - `updateAdminTrainingConfig(payload)` -> `PUT /api/admin/training-config`
- Extend `UserProfile`, `SimulationStatusResponse`, and `ResearchSummary` interfaces with `training_level`, `selected_max_scenarios`, `training_config_locked`.

### 5.2 Training Track Setup Gate (`frontend/src/components/TrainingTrackSetupGate.tsx` & `frontend/src/pages/ExamPage.tsx`)
- On `ExamPage.tsx` when `mode === "pre"` and no active session exists (`!questions.length`):
  - Fetch `GET /api/training/config` alongside `GET /api/exams/session`.
  - **State 1: Unconfigured (`!config.configured`) OR user clicked "Edit Selection" (`isEditingConfig && !config.locked`)**:
    - Render `TrainingTrackSetupGate`:
      - **3 Track Cards**:
        1. **Beginner (`beginner`)**: High school / non-technical general public — Cyber awareness & basic cyber hygiene.
        2. **Intermediate (`intermediate`)**: CS / CPE undergraduates — Applied cybersecurity & Junior SOC workflow foundations.
        3. **Advanced (`advanced`)**: Working professionals / CompTIA Security+ SY0-701 candidates — Professional Blue Team / SY0-701 readiness.
        - Cards whose `available_levels` entry has `selectable: false` render with a clear `"Coming Soon"` badge (`disabled`, `aria-disabled="true"`), while `selectable: true` cards are interactive.
        - Default highlight: `config.default_training_level` if selectable, otherwise the first selectable level (`advanced`).
      - **Max Scenarios Selector**:
        - 3 quick preset buttons: `5` (`Quick · ~30–45 min`), `10` (`Standard · ~60–90 min`), `15` (`Intensive · ~90–120 min`).
        - Presets outside `[min_allowed_scenarios, max_allowed_scenarios]` are **disabled** (`enabled: false`).
        - Preset matching `default_max_scenarios` displays a `"Default"` pill badge; if `default_max_scenarios` is not one of `[5, 10, 15]`, the custom numeric input is prefilled with `default_max_scenarios` and shows the `"Default"` badge.
        - Custom numeric input bounded by `min={min_allowed_scenarios}` and `max={max_allowed_scenarios}` with live helper caption showing allowed range (`e.g. Allowed: 3–15 scenarios`).
      - **Lock Notice**: Prominent Graphite info/amber banner explaining that Training Level and Max Scenarios will lock once the Pre-Test starts to preserve Pre/Post evaluation validity.
      - **Primary CTA**: **"Save & Continue"** (`PUT /api/training/config`) -> transitions to State 2 (Pre-Test Intro). If `isEditingConfig` on an already-configured unlocked user, also provide a secondary **"Cancel"** button.
  - **State 2: Configured (`config.configured && !isEditingConfig`)**:
    - Render the Pre-Test Intro card displaying a compact summary pill/card of the selected **Training Level badge** + **`selected_max_scenarios` scenarios** + an **"Edit Selection"** button when `!config.locked` (hidden if `config.locked`), plus the existing **"Start Pre-Test"** button (`POST /api/exams/pre-test`).
    - Handle `409 TRAINING_CONFIG_REQUIRED` gracefully by switching back to State 1.

### 5.3 ProfilePage & EvaluationPage Badges
- **`frontend/src/components/TrainingLevelBadge.tsx`**: Reusable Graphite pill badge rendering localized label for `beginner` (sky/cyan), `intermediate` (amber), `advanced` (emerald/violet), or `unconfigured` (neutral muted).
- **`ProfilePage.tsx`**:
  - Add a **Training Track** card/row inside Account Profile displaying `TrainingLevelBadge`, `selected_max_scenarios` (`font-mono`), and lock status (`Locked` with lock icon vs. `Editable before Pre-Test` link to `/pre-test`; when `training_level === null`, show `"Not configured"` + `"Configure on Pre-Test"` link to `/pre-test`).
- **`EvaluationPage.tsx`**:
  - Display `TrainingLevelBadge` in the header/summary area alongside the existing `ScenarioProgress` (`completed_scenarios / max_scenarios`).

### 5.4 Admin Training Config Tab (`frontend/src/pages/AdminTrainingConfigPage.tsx`)
- Add 5th tab `"training-config"` (`Training Config` / `ตั้งค่าการฝึก`) to `frontend/src/components/AdminPortalTabs.tsx` and route `/admin/training-config` (admin-guarded) in `frontend/src/App.tsx`.
- Form fields:
  - `min_allowed_scenarios` (`1–50`)
  - `default_max_scenarios` (`min..max`)
  - `max_allowed_scenarios` (`1–50`)
  - `default_training_level` (`None / Auto`, `Beginner`, `Intermediate`, `Advanced`)
- Live **Learner Preview** strip showing how the `[5, 10, 15]` preset buttons will appear (enabled/disabled + Default badge) under the edited bounds.
- Audit footer displaying `Last updated` timestamp + `updated_by_nickname` (when present).
- Client-side + server-side validation showing localized `INVALID_TRAINING_BOUNDS` error inline and success confirmation toast/banner on save.

### 5.5 Bilingual i18n (`frontend/src/i18n/en.ts`, `frontend/src/i18n/th.ts`)
- Add full EN/TH keys for:
  - Track names, target audiences, learning outcomes, `"Coming Soon"` badge
  - Preset labels (`Quick`, `Standard`, `Intensive`), time estimates, `"Default"` badge, custom input label & bounds hint, lock notice, `"Save & Continue"`, `"Edit Selection"`
  - ProfilePage Training Track section & EvaluationPage level badge
  - Admin Training Config tab, form labels, live preview, audit info
  - API error codes: `TRAINING_CONFIG_REQUIRED`, `TRAINING_CONFIG_LOCKED`, `TRAINING_LEVEL_UNAVAILABLE`, `INVALID_TRAINING_LEVEL`, `INVALID_MAX_SCENARIOS`, `INVALID_TRAINING_BOUNDS`

---

## 6. Verification Plan

1. **Backend Unit Tests**:
   - `services/training_config_test.go`: bounds validation (`1..50`, `min <= default <= max`), per-learner cap resolution precedence (locked cap immutability when Admin narrows bounds, unlocked fallback, DB default, env fallback `10`), `ComputeAvailableLevels` readiness logic.
   - `controllers/training_controller_test.go`: `GET/PUT /api/training/config` (unconfigured, valid update, `409 TRAINING_CONFIG_LOCKED`, `409 TRAINING_LEVEL_UNAVAILABLE`, `400 INVALID_MAX_SCENARIOS`), `GET/PUT /api/admin/training-config` (admin-only guard, bounds validation, audit persistence).
   - `controllers/exam_controller_test.go`: `StartPreTest` returns `409 TRAINING_CONFIG_REQUIRED` when unconfigured, locks `training_config_locked_at` on start, scopes Pre/Post questions by `difficulty_level`, and honors per-learner `selected_max_scenarios` in `StartPostTest`.
   - Run: `go test ./controllers/... ./services/...` and `go build -o /dev/null main.go`.
2. **OpenAPI / Swagger Sync**:
   - Regenerate Swagger docs and confirm clean build.
3. **Frontend Unit Tests & Production Build**:
   - Add Vitest coverage for preset/bounds helpers & level selection logic, plus verify existing `typography.test.ts` and `i18n.test.ts` (key & `{{param}}` parity).
   - Run: `cd frontend && npm test && npm run build`.
4. **Integration Harness (`scripts/test_integration.py`)**:
   - Update `test_integration.py` to:
     1. Assert that calling `POST /api/exams/pre-test` before setup returns `409` (`TRAINING_CONFIG_REQUIRED`).
     2. Call `GET /api/training/config` and `PUT /api/training/config` (`advanced`, `selected_max_scenarios: 10`).
     3. Start Pre-Test and verify calling `PUT /api/training/config` afterward returns `409` (`TRAINING_CONFIG_LOCKED`).
     4. Verify existing 30-question distribution, session recovery, and zero-overlap Post-Test continue passing.
   - Run against live Docker stack (when available) and report results in the Verification Brief.
