# Workflow: Multi-Level Adaptive Simulation Prompts, Scoring Rubrics & Bilingual Static Fallback Scenarios (Issue #110)

**GitHub Issue:** [#110 — [Multi-Level 4/4] Multi-Level Adaptive Simulation Prompts, Scoring Rubrics & Bilingual Static Fallback Scenarios](https://github.com/balliolon2/Automated_Data-Driven_Cyberattack_Simulation_for_Blue_Team_Training/issues/110)  
**Status:** `/loop-me` Grilling Rounds 1–2 Settled (`Q1`–`Q11` Resolved, 2026-12-03) — Ready for Implementation  
**Depends On:**
- `#107` (`workflows/training_track_setup_and_bounds.md`) — CLOSED: provides `difficulty_level` enum, `users.training_level`, `users.selected_max_scenarios`, `scenarios.difficulty_level`, `simulation_sessions.difficulty_level`, and Admin Bounds Config.
- `#108` (`workflows/multilevel_cited_question_banks.md`) — CLOSED: provides registered web references `R11–R16` (`docs/REFERENCES.md`, `docs/references.bib`, `scripts/reference_sources.json`) and bilingual Beginner/Intermediate question banks.
- `#109` (`workflows/multilevel_learning_theory_hub.md`) — CLOSED: provides Beginner/Intermediate Learning Theory Hub (`/learn`), level-scoped Stage 2 Theory Gate (`5/5` Domain Essentials), and the Active Track Badge visual pattern (`LearnTheoryPage.tsx`).
- `workflows/evidence_log_selection_scoring.md` — defines `rubric-v2-evidence-click` (`20%` TP/FP + `40%` Key Findings + `40%` Response Actions, `-2 pts` noise-click penalty).
- `workflows/tp_fp_verdict_integrity.md` — enforces strict TP/FP verdict consistency across logs, findings, and playbook options.
- `workflows/ui_typography_readability.md` — enforces `rem`-only typography (`text-base leading-relaxed`, `text-log` 13px for SIEM telemetry, `text-xs` 12px floor, `IBM Plex Sans Thai` fallback) via `frontend/tests/typography.test.ts`.
- `docs/adr/0004-adaptive-proficiency-scoring.md` — canonical proficiency update math (`WeightOld = 0.70`, `WeightNew = 0.30`, `ProficiencyThreshold = 70.0%`).

---

## Objective

Differentiate the adaptive cyberattack simulation engine — including **LLM scenario generation prompts, telemetry synthesis, output validators, bilingual (EN + TH) Static Fallback Scenarios, level-scoped controller selection, and simulation UI helpers** — across **Beginner**, **Intermediate**, and **Advanced** tracks so scenarios match each learner's skill level and **never leak Advanced SY0-701 content into Beginner or Intermediate runs** even when LLM capacity is disabled or shed:

1. **Level-Calibrated LLM Prompts, Telemetry Synthesis & Validators (`services/llm_service.go`, `services/scenario_evidence.go`)**:
   - Branch prompt blueprints, persona, vocabulary, log assembly, and output validation cleanly on `difficulty_level` (`beginner` | `intermediate` | `advanced`).
   - Preserve the canonical SIEM JSON log schema (`timestamp`, `source`, `severity`, `message`) and **Zero-Thai-in-Logs** invariant across all 3 levels while calibrating log volume, noise ratio, decoy warnings, and playbook vocabulary per level.
   - Preserve the uniform 3-phase (`containment`, `eradication`, `recovery`), 3-option-per-phase (1 correct + 2 distractors) playbook contract and identical `rubric-v2-evidence-click` scoring weights (`20/40/40`, `-2 pts` noise penalty) + ADR-0004 proficiency math (`0.70 / 0.30`, `70.0%`).
2. **Bilingual Static Fallback Scenarios (`>= 10` Beginner + `>= 10` Intermediate) & Provenance**:
   - Add nullable `source_ref TEXT` and `source_url TEXT` columns to `scenarios` (`init.sql`, `models/scenario.go`, `models/migrate.go`, `scripts/load_scenarios_to_db.py`).
   - Author **10 Beginner** (`scripts/scenarios_beginner.json`, citing `R11–R13`) and **10 Intermediate** (`scripts/scenarios_intermediate.json`, citing `R14–R16`) bilingual (EN + TH) Static Fallback Scenarios: **2 per domain** across Domains 1–5, **6 TP + 4 FP** per track.
   - Merge all 3 tracks into the single unified `scenarios_seed.json` via `scripts/generate_scenarios.py`, update `scripts/load_scenarios_to_db.py` to upsert idempotently by `(title, domain_id, difficulty_level)`, and wire `scripts/validate_scenario_banks.py` into `.github/workflows/ci.yml`.
3. **Hard Level Isolation & Safety Net (`controllers/simulation_controller.go`, `services/llm_service.go`)**:
   - Pass `trainingLevel` into `attemptDynamicScenarioGeneration`, `GenerateLLMScenarioWithContext`, `GenerateFallbackScenario`, and `loadScenarioDiversityHistory`.
   - Upgrade `GenerateFallbackScenario` with level-appropriate Beginner and Intermediate templates (+ `translations.th`) so pool exhaustion can never leak Advanced templates.
   - Stamp `difficulty_level = trainingLevel`, `prompt_version = "prompt-v2-multilevel"`, and `blueprint_version = "blueprint-v2-" + trainingLevel` on new `Scenario`, `SimulationSession`, and `ScenarioSnapshot` records.
   - Scope `EnsureScenarioPlaybookQuality` cleanly across all 3 levels without regressing Advanced scenarios.
4. **Frontend Track Indicator & Beginner Inline Glossary (`SimulationPage.tsx`, `ScenarioResultPage.tsx`)**:
   - Display a read-only **Active Track Badge** (reusing the visual badge tokens and i18n keys from `/learn`) in the headers of `SimulationPage.tsx` and `ScenarioResultPage.tsx`.
   - Keep `SimulationBeginnerGuide` accessible across **all** Beginner scenarios (expanded by default on Scenario 1, collapsible toggle thereafter).
   - Add lightweight, client-side, zero-spoiler **EN + TH inline term tooltips** for Beginner learners (`training_level === 'beginner'`) covering core everyday security terms in briefings/logs.

---

## 1. Loop Profile

- **Loop Name**: Multi-Level Adaptive Simulation Authoring, Validation & Execution Loop
- **Trigger**:
  - **Authoring & CI Validation (batch/PR)**: Author `scripts/scenarios_beginner.json` and `scripts/scenarios_intermediate.json` → run `python scripts/generate_scenarios.py` → validate unified `scenarios_seed.json` via `python scripts/validate_scenario_banks.py` in CI.
  - **Database Seeding (automated/idempotent)**: `python scripts/load_scenarios_to_db.py` upserts all 3 tracks (`advanced` + `beginner` + `intermediate`) keyed by `(title, domain_id, difficulty_level)` without disturbing existing session rows.
  - **Runtime (event)**: Learner completes Pre-Test + 5/5 `/learn` Stage 2 Theory Gate → clicks Start Scenario (`POST /api/simulation/start`) → engine resolves `users.training_level` → attempts level-calibrated LLM generation (falling back strictly to same-level static DB pool, then same-level in-memory synthesized fallback) → learner investigates SIEM logs, submits TP/FP + findings + playbook responses → ADR-0004 updates domain proficiency → unlocks Post-Test when all 5 domains >= 70% or `completed >= selected_max_scenarios`.
- **Checkpoint**: None required during implementation — all 11 design decisions (`Q1`–`Q11`) are settled and verified by automated Go unit tests, Python bank validator, Vitest, and live-stack E2E tests.

---

## 2. Settled Design Decisions (`Q1`–`Q11`)

| Q# | Decision | Settled Rule |
| --- | --- | --- |
| `Q1` | Telemetry Log Bounds & Zero-Thai-in-Logs | Keep the exact same SIEM JSON log schema (`timestamp`, `source`, `severity`, `message`) and **Zero-Thai-in-Logs** invariant across all 3 levels. Branch log counts and noise bounds by `difficulty_level`: **Beginner** = `5–7` logs total (`2–3` evidence, `2–4` plain-language noise, `0` decoy warnings); **Intermediate** = `8–12` logs total (`3–4` evidence, `4–8` moderate noise, `0–1` decoy warning); **Advanced** = `>= 10` logs (unchanged). |
| `Q2` | Scoring Rubric & Difficulty Calibration | Keep **`rubric-v2-evidence-click`** weights (`20%` TP/FP, `40%` Key Findings, `40%` Response Actions), noise-click penalty (`-2 pts`), and **ADR-0004** proficiency math (`0.70 old + 0.30 new`, `70.0%` threshold) identical across all 3 tracks for apples-to-apples cross-track research comparison. Calibrate difficulty strictly through scenario complexity (log count, noise clarity, finding count, option vocabulary). |
| `Q3` | Static Fallback Pool & `R-ID` Provenance | Add nullable `source_ref TEXT` and `source_url TEXT` to `scenarios` (`init.sql`, `models/scenario.go`, `models/migrate.go`, `load_scenarios_to_db.py`). Author **10 Beginner** (`R11–R13`) and **10 Intermediate** (`R14–R16`) bilingual EN+TH scenarios (**2/domain** across D1–D5, **6 TP + 4 FP** per track). Update `docs/REFERENCES.md` provenance notes and change `load_scenarios_to_db.py` upsert key to `(title, domain_id, difficulty_level)`. |
| `Q4` | Hard Level Isolation & In-Memory Fallback | Guarantee zero cross-level leakage at every layer: pass `difficultyLevel` into LLM generation, static DB queries, `loadScenarioDiversityHistory`, `EnsureScenarioPlaybookQuality`, and `GenerateFallbackScenario` (add dedicated Beginner & Intermediate in-memory templates with full `translations.th`). |
| `Q5` | Frontend Track Indicator & Beginner Helpers | Render read-only Active Track Badge on `SimulationPage.tsx` and `ScenarioResultPage.tsx`. For `beginner` learners, keep `SimulationBeginnerGuide` toggleable across all scenarios (expanded on Scenario 1, collapsible thereafter) and add lightweight client-side EN+TH inline term tooltips (zero spoilers, no LLM dependency). |
| `Q6` | Workflow Spec Scope | Produce this implementer-ready spec at `workflows/multilevel_adaptive_simulation.md` and update `NOTES.md`, pausing for user confirmation before code implementation. |
| `Q7` | Playbook Structure & Vocabulary | Preserve the uniform **3 phases** (`containment`, `eradication`, `recovery`) and **3 options per phase** (`1` correct + `2` distractors) across all 3 levels. Differentiate strictly via persona and language: **Beginner** (`8–18` words, everyday IT/cyber-hygiene actions); **Intermediate** (`12–25` words, Junior SOC / OWASP / IAM actions referencing host/IP/account); **Advanced** (`15–30` words, unchanged SY0-701 SOC procedures). |
| `Q8` | MITRE ATT&CK Tagging (`mitre_technique`) | **`beginner`**: `mitre_technique` is **optional / nullable** (may be `NULL`, or set only when a basic technique like `T1566` Phishing naturally fits; never required by Beginner validator). **`intermediate` & `advanced`**: `mitre_technique` must be populated with a valid `mitre_techniques.technique_id`. |
| `Q9` | Seed File Layout & CI Gate | Store authored pools in `scripts/scenarios_beginner.json` (10) and `scripts/scenarios_intermediate.json` (10). Merge Advanced + Beginner + Intermediate into a single unified **`scenarios_seed.json`** via `scripts/generate_scenarios.py`. Add **`scripts/validate_scenario_banks.py`** and run it in `.github/workflows/ci.yml` as a blocking gate. |
| `Q10` | Versioning Metadata & Session Stamping | Stamp `scenarios.difficulty_level = trainingLevel` and `simulation_sessions.difficulty_level = trainingLevel` on every new session/scenario. Record `prompt_version = "prompt-v2-multilevel"` and `blueprint_version = "blueprint-v2-" + trainingLevel` on new `simulation_sessions` and `scenario_snapshots` while keeping backward compatibility with legacy `advanced` records. |
| `Q11` | Read-Only Track Badge Policy | Show a **read-only Active Track Badge** (matching `/learn`'s badge styling and i18n keys) on `SimulationPage.tsx` and `ScenarioResultPage.tsx` for all roles; do **not** add a mid-simulation track switcher (prevents mutating track state mid-session). |

---

## 3. Database & Model Contract

### 3.1 Additive Schema Updates (`init.sql`, `models/scenario.go`, `models/migrate.go`, `scripts/load_scenarios_to_db.py`)

Add two nullable provenance columns to `scenarios` (mirroring `questions.source_ref` and `questions.source_url` from Issue #108):

```sql
ALTER TABLE scenarios
  ADD COLUMN IF NOT EXISTS source_ref TEXT,
  ADD COLUMN IF NOT EXISTS source_url TEXT;
```

- **`models/scenario.go`**: Add to `Scenario` struct:
  ```go
  SourceRef *string `gorm:"type:text" json:"source_ref,omitempty"`
  SourceURL *string `gorm:"type:text" json:"source_url,omitempty"`
  ```
- **`init.sql`**: Include `source_ref TEXT` and `source_url TEXT` in `CREATE TABLE scenarios (...)`.
- **`models/migrate.go`**: Run idempotent `ALTER TABLE scenarios ADD COLUMN IF NOT EXISTS source_ref TEXT, ADD COLUMN IF NOT EXISTS source_url TEXT` on startup so existing PostgreSQL volumes migrate safely.
- **`scripts/load_scenarios_to_db.py`**:
  - Ensure `ALTER TABLE scenarios ADD COLUMN IF NOT EXISTS difficulty_level difficulty_level NOT NULL DEFAULT 'advanced'`, `source_ref TEXT`, `source_url TEXT`.
  - Change upsert lookup from `WHERE title = %s AND domain_id = %s` to:
    ```sql
    SELECT scenario_id FROM scenarios
    WHERE title = %s AND domain_id = %s AND difficulty_level = %s
    ```
  - Persist `difficulty_level`, `mitre_technique`, `source_ref`, and `source_url` on both `INSERT` and `UPDATE`.

### 3.2 Reference Provenance (`docs/REFERENCES.md`)

Reuse already-registered `R-ID`s (zero new `R-ID`s required):
- **Beginner Static Fallback Scenarios**: `R11` (CISA Secure Our World / Cyber Essentials), `R12` (NIST Small Business Cybersecurity Corner / CSF 2.0), `R13` (NCSA Thailand / ThaiCERT Cyber Hygiene Guides).
- **Intermediate Static Fallback Scenarios**: `R14` (ISC2 Certified in Cybersecurity), `R15` (OWASP Top 10:2021 / Cheat Sheet Series), `R16` (NIST CSRC SP 800-53r5/61r3/207/30r1, NICE Framework, MITRE ATT&CK®).
- Update the "Used in project" column of `R11–R16` in `docs/REFERENCES.md` to explicitly include Static Fallback Scenarios (`scripts/scenarios_beginner.json` and `scripts/scenarios_intermediate.json`).
- Every `source_url` in `scripts/scenarios_beginner.json` and `scripts/scenarios_intermediate.json` must match a registered URL in `scripts/reference_sources.json`.

---

## 4. Level-Calibrated LLM Generation, Telemetry Synthesis & Validation

### 4.1 Level Profile Matrix (`services/llm_service.go`, `services/scenario_evidence.go`)

| Property | `beginner` | `intermediate` | `advanced` (Unchanged) |
| --- | --- | --- | --- |
| **Target Audience** | High school / non-technical learner | Junior SOC Analyst / CS-CPE undergrad | CompTIA Security+ SY0-701 / Pro SOC |
| **Persona & Voice** | Everyday IT / digital safety helper ("You..." / "คุณ...") | Junior SOC Analyst ("You..." / "คุณ...") | Enterprise SOC Analyst (existing) |
| **Total `initial_logs` Count** | **5–7** | **8–12** | **>= 10** (existing) |
| **Evidence Logs** | 2–3 clear, plain-language English SIEM lines | 3–4 realistic technical SIEM lines | Existing synthesizer |
| **Noise Logs** | 2–4 simple benign baseline lines | 4–8 moderate enterprise noise lines | Existing noise packs |
| **Decoy Warnings** | **0** (no red-herring warnings) | **0–1** | Existing decoy logic |
| **Zero-Thai-in-Logs** | Enforced (EN-only logs) | Enforced (EN-only logs) | Enforced (EN-only logs) |
| **Key Findings Count** | **2** findings | **2–3** findings | Existing (2–4 findings) |
| **Playbook Phases** | 3 (`containment`, `eradication`, `recovery`) | 3 (`containment`, `eradication`, `recovery`) | 3 (unchanged) |
| **Options per Phase** | 3 (1 correct, 2 clear distractors; 8–18 words) | 3 (1 correct, 2 technical distractors; 12–25 words) | 3–4 (1–2 correct, >=2 distractors; 15–30 words) |
| **`mitre_technique`** | Optional (`NULL` allowed) | Required (valid `mitre_techniques` ID) | Required (valid `mitre_techniques` ID) |
| **`Difficulty` int** | `1` | `2` | `3` (unchanged) |
| **`prompt_version`** | `prompt-v2-multilevel` | `prompt-v2-multilevel` | `prompt-v2-multilevel` |
| **`blueprint_version`** | `blueprint-v2-beginner` | `blueprint-v2-intermediate` | `blueprint-v2-advanced` |

### 4.2 Function Signatures & Branching

1. **Normalize Level Helper**: Reuse canonical normalization (`beginner` / `intermediate` / `advanced`, defaulting empty/unknown to `advanced` for backward compatibility with existing callers/tests).
2. **`GenerateLLMScenarioWithContext`** (or add `DifficultyLevel string` field to `ScenarioDiversityContext` so existing function signatures remain backward-compatible for all existing unit tests):
   - Add `DifficultyLevel string` to `ScenarioDiversityContext` (defaults to `"advanced"` when empty).
   - Branch `systemPrompt`, `userPrompt`, and `archetypeForSubtopic` / domain scenario themes on `divCtx.DifficultyLevel`:
     - **`beginner`**: Everyday security alerts — suspicious phishing email/link, leaked password login alert, fake software/malware download warning, unauthorized USB/account access, misconfigured privacy/file-sharing setting, plus benign false-positive equivalents (e.g., legitimate school/company IT password reset notice, authorized family/student login from known device, scheduled OS update).
     - **`intermediate`**: Junior SOC alerts across Domains 1–5 — brute-force + suspicious SSH/RDP login, web SQLi/XSS alert, anomalous outbound DNS/HTTP traffic, IAM/cloud policy misconfiguration, plus routine maintenance / authorized scanner false positives.
     - **`advanced`**: Exact existing CompTIA Security+ SY0-701 prompt and archetypes unchanged.
3. **Telemetry Assembly (`services/scenario_evidence.go`)**:
   - Pass `difficultyLevel` into `synthesizeFullScenarioWithErrors` and `assembleInterleavedScenarioLogs`:
     - For `beginner`: target **5–7 total logs** (`2–3` incident events + `2–4` plain-language benign noise logs, **0 decoy warnings**). Set `scenario.Difficulty = 1` and `scenario.DifficultyLevel = "beginner"`.
     - For `intermediate`: target **8–12 total logs** (`3–4` incident events + `4–8` moderate noise logs, **0–1 decoy warning**). Set `scenario.Difficulty = 2` and `scenario.DifficultyLevel = "intermediate"`.
     - For `advanced`: preserve existing log assembly logic verbatim (`Difficulty = 3`, `DifficultyLevel = "advanced"`).
4. **Validator Branching (`ValidateScenarioBaseCandidate`)**:
   - Resolve `level := normalizeDifficultyLevel(s.DifficultyLevel)` (default `"advanced"` if empty).
   - Check log bounds by level:
     - `beginner`: `logCount < 5 || logCount > 7` → `content_validation_failed`
     - `intermediate`: `logCount < 8 || logCount > 12` → `content_validation_failed`
     - `advanced`: `logCount < 10` → `content_validation_failed` (unchanged)
   - Keep Zero-Thai-in-Logs, anti-repetition, `validateScenarioEvidenceContract`, 3-phase playbook validation, and `ValidateScenarioTranslationsTh` active for **all 3 levels**.
   - Keep `mitre_technique` optional for `beginner`, required for `intermediate` (when non-legacy) and `advanced`.
5. **In-Memory Fallback Safety Net (`GenerateFallbackScenario`)**:
   - Add `GenerateFallbackScenarioForLevel(weakestDomain, domainName, difficultyLevel string) *models.Scenario` (keep `GenerateFallbackScenario(weakestDomain, domainName)` delegating to `"advanced"` for backward compatibility).
   - Implement clean, validator-passing bilingual (EN + TH) fallback templates for `beginner` (6 logs, `Difficulty: 1`, `DifficultyLevel: "beginner"`) and `intermediate` (10 logs, `Difficulty: 2`, `DifficultyLevel: "intermediate"`), covering Domains 1–5 so even complete LLM outage + static pool exhaustion never leaks Advanced scenarios.

---

## 5. Bilingual Static Fallback Scenarios Blueprint (`10 Beginner + 10 Intermediate`)

### 5.1 Beginner Static Fallback Pool (`scripts/scenarios_beginner.json` — 10 Scenarios)

Every scenario has **5–7 English SIEM logs**, **2 Key Findings** with exact `evidence_log_indices` + `noise_log_indices`, **3 phases × 3 plain-language options**, full `translations.th` (title, description, tp_fp_explanation, findings, playbook_steps), `difficulty = 1`, `difficulty_level = "beginner"`, and `source_ref` in `R11–R13` with matching `source_url` from `scripts/reference_sources.json`.

| # | Domain | Verdict | Scenario Theme (EN) | Source Ref |
| :---: | --- | :---: | --- | :---: |
| B1 | `domain1` | **TP** | Leaked Password Login Alert from Unknown Country (Missing MFA) | `R11` |
| B2 | `domain1` | **FP** | Authorized Password Reset & MFA Enrollment from Known Device | `R12` |
| B3 | `domain2` | **TP** | Suspicious Phishing Email Link & Credential Harvest Attempt | `R13` |
| B4 | `domain2` | **TP** | Fake Free-Game / PDF Installer Malware Download Warning | `R11` |
| B5 | `domain3` | **TP** | Unsecured Public Wi-Fi Login & Misconfigured Cloud Folder Sharing | `R12` |
| B6 | `domain3` | **FP** | Scheduled Automated System Update & Verified Cloud Backup | `R11` |
| B7 | `domain4` | **TP** | Unauthorized USB Drive Inserted & Sensitive Files Copied | `R12` |
| B8 | `domain4` | **FP** | Legitimate IT Helpdesk Routine Antivirus Scan Alert | `R13` |
| B9 | `domain5` | **TP** | Publicly Exposed Student/Customer Personal Data Sheet (PDPA Risk) | `R13` |
| B10 | `domain5` | **FP** | Approved Internal Privacy Policy Compliance Audit Check | `R12` |

*(Balance: 2 per domain D1–D5; 6 True Positives + 4 False Positives.)*

### 5.2 Intermediate Static Fallback Pool (`scripts/scenarios_intermediate.json` — 10 Scenarios)

Every scenario has **8–12 English SIEM logs**, **2–3 Key Findings** with exact `evidence_log_indices` + `noise_log_indices`, **3 phases × 3 Junior SOC options**, valid `mitre_technique`, full `translations.th`, `difficulty = 2`, `difficulty_level = "intermediate"`, and `source_ref` in `R14–R16` with matching `source_url` from `scripts/reference_sources.json`.

| # | Domain | Verdict | Scenario Theme (EN) | MITRE | Source Ref |
| :---: | --- | :---: | --- | --- | :---: |
| I1 | `domain1` | **TP** | Privileged IAM Role Escalation Without Change Ticket | `T1078` | `R14` |
| I2 | `domain1` | **FP** | Scheduled Service Account Key Rotation & TLS Certificate Renewal | `T1078` | `R16` |
| I3 | `domain2` | **TP** | Web Application SQL Injection (SQLi) Probe & Database Dump Attempt | `T1190` | `R15` |
| I4 | `domain2` | **TP** | SSH/RDP Brute-Force Spray Followed by Successful Root/Admin Login | `T1110` | `R16` |
| I5 | `domain3` | **TP** | Misconfigured Cloud Storage Bucket & Over-Permissive Security Group | `T1530` | `R14` |
| I6 | `domain3` | **FP** | Authorized Internal Vulnerability Scanner Probing Staging Subnet | `T1595` | `R16` |
| I7 | `domain4` | **TP** | Anomalous Outbound DNS Tunneling & Periodic HTTP C2 Beaconing | `T1071` | `R16` |
| I8 | `domain4` | **FP** | Planned Patch-Tuesday Maintenance Reboot & Log Forwarding Burst | `T1562` | `R14` |
| I9 | `domain5` | **TP** | Unauthorized Bulk Export of PII Records Violating Data Retention Policy | `T1005` | `R15` |
| I10 | `domain5` | **FP** | Scheduled Compliance SIEM Archive & Approved DPO Audit Query | `T1087` | `R14` |

*(Balance: 2 per domain D1–D5; 6 True Positives + 4 False Positives. Verify every `mitre_technique` ID exists in `init.sql` / seeded `mitre_techniques` table during implementation.)*

### 5.3 Unified Seeding & CI Validator (`scripts/generate_scenarios.py`, `scripts/validate_scenario_banks.py`)

- `scripts/generate_scenarios.py` loads the existing Advanced scenarios, appends `scripts/scenarios_beginner.json` and `scripts/scenarios_intermediate.json`, stamps `difficulty_level = "advanced"` on any legacy Advanced entry missing it, and writes the unified `scenarios_seed.json`.
- `scripts/validate_scenario_banks.py` validates `scenarios_seed.json` offline (wired into `.github/workflows/ci.yml`):
  1. Per-level counts: `beginner >= 10`, `intermediate >= 10`, `advanced >= 10` (no regression).
  2. Per-domain coverage for `beginner` and `intermediate`: `>= 2` scenarios per domain (`domain1`–`domain5`) and both `is_true_positive = true` and `false` present in each level.
  3. Log count bounds: `5 <= len(initial_logs) <= 7` (`beginner`), `8 <= len(initial_logs) <= 12` (`intermediate`), `len(initial_logs) >= 10` (`advanced`).
  4. Strict **Zero-Thai-in-Logs** regex (`[\u0E00-\u0E7F]`) check on every `initial_logs` entry across all levels.
  5. Complete `translations.th` coverage (`title`, `description`, `tp_fp_explanation`, all `expected_outcomes.findings` IDs, all `playbook_steps` action IDs) with non-empty Thai text.
  6. Evidence contract integrity: every finding has valid in-bounds `evidence_log_indices`; `noise_log_indices` disjoint from evidence indices; 3 playbook phases with 3–4 options (1–2 correct, >=2 distractors), zero duplicate labels.
  7. Reference provenance: every `beginner` scenario cites `R11–R13` and every `intermediate` scenario cites `R14–R16` with a `source_url` present in `scripts/reference_sources.json`.

---

## 6. Controller Level Scoping & Scoring Continuity (`controllers/simulation_controller.go`)

1. **`StartScenario`**:
   - Resolve `trainingLevel := sc.userTrainingLevel(userID)` once and propagate it everywhere:
     - Pass `trainingLevel` into `sc.loadScenarioDiversityHistory(userID, trainingLevel)` (filters `simulation_sessions` by `user_id = ? AND difficulty_level = ?`).
     - Set `divCtx.DifficultyLevel = trainingLevel` before calling `attemptDynamicScenarioGeneration(...)`.
     - Static DB fallback queries already filter `difficulty_level = trainingLevel`; ensure `completedSubquery` also scopes to `user_id = ? AND difficulty_level = ?`.
     - If both LLM and static pool are exhausted, call `services.GenerateFallbackScenarioForLevel(weakestDomain, domainName, trainingLevel)` (never the bare Advanced fallback).
     - Stamp `DifficultyLevel: trainingLevel`, `BlueprintVersion: "blueprint-v2-" + trainingLevel` on `models.SimulationSession`, and `PromptVersion: "prompt-v2-multilevel"`, `BlueprintVersion: "blueprint-v2-" + trainingLevel` on `models.ScenarioSnapshot`.
2. **Scoring & Post-Test Unlock Continuity**:
   - `SubmitDecision` and `services/evaluator.go` remain unchanged in numeric math: `20%` TP/FP + `40%` Key Findings (`-2 pts` per noise log) + `40%` Response Actions, `WeightOld = 0.70`, `WeightNew = 0.30`, `ProficiencyThreshold = 70.0%`, per-learner `selected_max_scenarios` cap enforcement, and unified `EvaluatePostTestEligibility`.
3. **Startup Playbook Quality Check (`EnsureScenarioPlaybookQuality`)**:
   - Ensure `EnsureScenarioPlaybookQuality(db, seedPath)` matches seed entries by `(title, domain_id, difficulty_level)` and validates each scenario with its own `difficulty_level` so Beginner (5–7 logs) and Intermediate (8–12 logs) seeded scenarios are never mistakenly flagged as "invalid (< 10 logs)" or overwritten with Advanced templates.
4. **Payload Metadata**:
   - Include `training_level` (and `scenario.difficulty_level`) in `buildActiveSimulationPayload` and `buildSimulationResultPayload` so both `SimulationPage.tsx` and `ScenarioResultPage.tsx` can render the Active Track Badge directly without extra API roundtrips.

---

## 7. Frontend UX: Active Track Badge & Beginner Inline Glossary (`frontend/`)

1. **Read-Only Active Track Badge (`SimulationPage.tsx`, `ScenarioResultPage.tsx`)**:
   - Extract or share the Active Track Badge visual styling from `LearnTheoryPage.tsx` (e.g., reusable `frontend/src/components/ActiveTrackBadge.tsx` with `beginner` / `intermediate` / `advanced` color tokens and existing EN/TH i18n keys) and render it read-only in the top header of both `SimulationPage.tsx` and `ScenarioResultPage.tsx`.
2. **`SimulationBeginnerGuide` Persistence for Beginner Track**:
   - For `training_level === 'beginner'`: render `SimulationBeginnerGuide` on **all** Beginner scenarios (expanded by default on Scenario 1, collapsed with a clear toggle button on Scenarios 2+), while preserving existing Scenario-1-only behavior for `intermediate` and `advanced` learners.
3. **Beginner Inline Term Tooltips (Zero Spoilers, Client-Side EN + TH)**:
   - Add a lightweight static glossary helper (`frontend/src/components/BeginnerGlossaryText.tsx` or utility) active only when `training_level === 'beginner'`.
   - Highlights and provides accessible hover/focus/click tooltips (with plain EN + TH definitions) for ~12–15 foundational terms when they appear in the scenario briefing (`description`) or guidance panels (e.g., `Phishing`, `MFA`, `2FA`, `IP`, `SIEM`, `Malware`, `Firewall`, `Hash`, `URL`, `VPN`, `HTTPS`, `PDPA`, `Brute Force`, `Ransomware`).
   - Strictly **zero spoilers** (static dictionary definitions only; never reveals whether the current alert is TP or FP).
   - Must pass `frontend/tests/typography.test.ts` (`rem`-only classes, `text-xs` 12px floor, `IBM Plex Sans Thai` fallback).

---

## 8. Verification Plan

1. **Backend Unit Tests**:
   - `go test ./controllers/... ./services/... ./models/...`
   - New unit tests covering:
     - `ValidateScenarioBaseCandidate` log-count boundaries for `beginner` (4 fail, 5–7 pass, 8 fail), `intermediate` (7 fail, 8–12 pass, 13 fail), and `advanced` (9 fail, >=10 pass).
     - Level-calibrated LLM prompt builder & telemetry synthesizer (`beginner`, `intermediate`, `advanced`) + Zero-Thai-in-Logs invariant.
     - `GenerateFallbackScenarioForLevel` produces validator-passing bilingual scenarios for all 3 levels.
     - Controller strict static fallback isolation: Beginner never receives Intermediate/Advanced static scenarios; Intermediate never receives Beginner/Advanced static scenarios; `loadScenarioDiversityHistory` is scoped by `difficulty_level`.
     - Scoring continuity: ADR-0004 (`0.70 / 0.30`, `70.0%`) and `20/40/40` rubric produce identical math across all 3 levels.
     - `EnsureScenarioPlaybookQuality` preserves Beginner/Intermediate seeded scenarios without falsely flagging `< 10` logs.
2. **Backend Build**:
   - `go build -o /dev/null main.go` (or `go build -o NUL main.go` on Windows).
3. **Static Scenario Bank Validator & Seeding**:
   - `python scripts/generate_scenarios.py`
   - `python scripts/validate_scenario_banks.py` (also wired into `.github/workflows/ci.yml`)
   - `python scripts/load_scenarios_to_db.py` (idempotency verified by running twice).
4. **Frontend Tests & Build**:
   - `cd frontend && npm test && npm run build` (including `typography.test.ts` and new tests for `ActiveTrackBadge` + `BeginnerGlossaryText`).
5. **Live-Stack E2E Verification (EN + TH)**:
   - Run full training loop (`Setup Gate -> Pre-Test -> 5/5 /learn Gate -> Simulation (LLM & static fallback) -> Post-Test`) across **Beginner**, **Intermediate**, and **Advanced** learner accounts in both **EN** and **TH**, confirming zero cross-level leakage and clean Post-Test unlock.
