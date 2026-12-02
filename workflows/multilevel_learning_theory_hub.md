# Workflow: Multi-Level Learning Theory Hub (`/learn`) & Stage 2 Theory Gate (Issue #109)

**GitHub Issue:** [#109 — [Multi-Level 3/4] Multi-Level Learning Theory Hub (/learn) & Stage 2 Theory Gate for Beginner & Intermediate](https://github.com/balliolon2/Automated_Data-Driven_Cyberattack_Simulation_for_Blue_Team_Training/issues/109)  
**Status:** `/loop-me` Grilling Rounds 1–2 Settled (`Q1`–`Q10` Resolved, 2026-12-03) — Ready for Implementation  
**Depends On:**
- `#107` (`workflows/training_track_setup_and_bounds.md`) — CLOSED: provides `difficulty_level` enum, `users.training_level`, `rag_documents.difficulty_level`, `theory_subtopics.difficulty_level`, and level-aware `ResolveLearnLevel` / `LoadTheoryModulesForLevel` scaffolding.
- `#108` (`workflows/multilevel_cited_question_banks.md`) — CLOSED: provides registered web references `R11–R16` (`docs/REFERENCES.md`, `docs/references.bib`, `scripts/reference_sources.json`), 300 bilingual Beginner/Intermediate questions (`20/35/25/40/30` per track), and `QuestionCitationBadge` / `QuestionTranslationToggle`.
- `#70` (`workflows/compact_learning_and_two_hour_budget.md`) — defines the 5/5 Domain Essentials Stage 2 Theory Gate (~3 min reading budget per Domain Essential) with Optional Deep Dive Sub-topics.
- `#38` (`workflows/ui_typography_readability.md`) — enforces `rem`-only typography (`text-base leading-relaxed`, `text-xs` 12px floor, `IBM Plex Sans Thai` fallback) via `frontend/tests/typography.test.ts`.
- `docs/adr/0005-openapi-code-first-with-dedicated-dtos.md` — requires Swagger/OpenAPI regeneration after DTO updates.

---

## Objective

Deliver level-appropriate bilingual (EN + TH) Learning Theory curricula in `/learn` for **Beginner** (high school / non-technical) and **Intermediate** (CS/CPE undergraduate) learners across all 5 security domains while preserving existing **Advanced** (CompTIA Security+ SY0-701) content unchanged, and enforce a strictly level-scoped **Stage 2 Theory Gate (`5/5` Domain Essentials)**:

1. **Author 60 concise, reference-cited Markdown files** (`30 Beginner` + `30 Intermediate`):
   - **5 Domain Essentials** (EN + TH = 10 files/track, ~3 min read each) for Stage 2 Theory Gate (`5/5`).
   - **10 Optional Deep Dive Sub-topics** (`2 per domain`, EN + TH = 20 files/track, IDs `b1.1`–`b5.2` and `i1.1`–`i5.2`) for formative practice without risking Zero-Overlap pool exhaustion.
   - Cite strictly registered, URL-verified sources from `docs/REFERENCES.md` (`R11–R13` for Beginner, `R14–R16` for Intermediate) and `scripts/reference_sources.json`.
2. **Scope database persistence cleanly across all 3 tracks**:
   - **Zero-DDL** namespace in `theory_translations` (`beginner:domain1..5`, `intermediate:domain1..5`, keeping `domain1..5` for `advanced`; sub-topic IDs `b1.1..b5.2`, `i1.1..i5.2`, `1.1..5.6` are already globally unique).
   - **Additive migration** on `user_theory_progress`: add `difficulty_level difficulty_level NOT NULL DEFAULT 'advanced'` and update PK to `(user_id, domain_id, difficulty_level)` in `init.sql` and `models/migrate.go` so Stage 2 Gate completion is strictly isolated per track and future-proofed for Issue #111 (Level-Up).
   - Idempotent seeding of all 3 tracks into `rag_documents` (15 rows), `theory_subtopics` (48 rows), and `theory_translations` (63 TH rows) via `scripts/load_theory_to_db.py`.
3. **Complete Backend Learn & Stage 2 Gate Scoping**:
   - Add `training_level` to `LearnDomainsResponse` and `LearnSubtopicDetailResponse` (regenerate Swagger).
   - Register canonical `BeginnerTheorySubtopics` (`b1.1`–`b5.2`) and `IntermediateTheorySubtopics` (`i1.1`–`i5.2`) in `services/theory_service.go` with full embedded FS fallback (`//go:embed theory`) for all 3 tracks (EN + TH).
   - Draw 2 Formative Sample Questions for Beginner/Intermediate sub-topics directly from `(domain_id, difficulty_level)` excluding `Pre-Test ∪ Learn Seen` with `is_fallback = false`, preserving Zero-Overlap per level.
   - Enforce strict cross-level sub-topic isolation (`404` if a Learner accesses a sub-topic outside their `training_level`) and scope `GET /api/simulation/status` + `POST /api/simulation/start` Stage 2 Theory Gate to `(user_id, difficulty_level)`.
4. **Upgrade Frontend `/learn` Header & Track UX (`LearnTheoryPage.tsx`)**:
   - Display a read-only **Active Track Badge** (`Beginner` / `Intermediate` / `Advanced`) for Learners, and an interactive **Track Switcher (`Beginner | Intermediate | Advanced`)** for `specialist` and `admin` roles using `?level=`.
   - Maintain 100% EN/TH i18n parity and Typography Guard compliance.

---

## 1. Loop Profile

- **Loop Name**: Multi-Level Theory Curriculum Authoring, Validation & Level-Scoped Gate Loop
- **Trigger**:
  - **Authoring (batch)**: Update `docs/REFERENCES.md` provenance → author Domain 1 Pilot (Beginner + Intermediate, EN + TH) → Checkpoint 1 Brief → author Domains 2–5 → run `python scripts/load_theory_to_db.py --validate-only --require-all-th`.
  - **Seeding (automated/idempotent)**: `scripts/load_theory_to_db.py` (local, CI, and Docker `seed` service) upserts all 3 tracks offline into `rag_documents`, `theory_subtopics`, and `theory_translations`.
  - **Runtime (event)**: Learner enters `/learn` after Pre-Test → studies 5/5 Domain Essentials for their `training_level` (plus optional Deep Dive sub-topics & bilingual cited sample questions) → unlocks `/simulation` via Stage 2 Theory Gate.
- **Checkpoint (1 Push-Right Human Gate)**:
  - **Checkpoint 1 — Domain 1 Content & Tone Gate (Push-Right, `Q6`)**:
    - Author **Domain 1** first for both **Beginner** (`domain1_security_concepts.md`, `b1_1`, `b1_2` in EN + TH = 6 files) and **Intermediate** (`domain1_security_concepts.md`, `i1_1`, `i1_2` in EN + TH = 6 files) — **12 files total** — and verify them against the level-specific validator.
    - Present a compact, decision-ready **Pilot Brief** summarizing reading length, vocabulary/tone contrast (Beginner everyday analogies vs. Intermediate CS/CPE depth), and verified `R11–R16` links, with clickable file links.
    - Once approved by the user, scale to Domains 2–5 (remaining 48 files), finish schema/backend/seeder/frontend/Swagger changes, and run the full verification suite autonomously.

---

## 2. Settled Design Decisions (`Q1`–`Q10`)

| Q# | Decision | Settled Rule |
| --- | --- | --- |
| `Q1` | Curriculum Structure | **5 Domain Essentials** (~3 min each, satisfies Stage 2 Gate `5/5`) **plus curated Optional Deep Dive Sub-topics** per track, reusing `/learn`'s Deep Dive tree and 2 Formative Sample Questions per sub-topic with Zero-Overlap. |
| `Q2` | Database Scoping (`theory_translations` & `user_theory_progress`) | **`theory_translations` (Zero-DDL)**: namespace Domain Overview `entity_id` as `beginner:domain{1..5}` and `intermediate:domain{1..5}` (keep `domain{1..5}` for `advanced`); sub-topic IDs are globally unique (`b1.1`, `i1.1`, `1.1`). **`user_theory_progress` (Additive Migration)**: add `difficulty_level difficulty_level NOT NULL DEFAULT 'advanced'` and update PK to `(user_id, domain_id, difficulty_level)` in `init.sql` + `models/migrate.go` (future-proof for `#111` Level-Up). |
| `Q3` | Level-Specific Content Templates & Validators | Preserve ~3-min budget across all tracks with level-tailored validation: **Beginner** (`<= 550` EN words / `<= 3,500` TH chars, 4 everyday sections, **no mandatory KQL/SOC jargon**); **Intermediate** (`<= 620` EN words / `<= 4,000` TH chars, 4 applied CS/CPE sections including basic KQL + TP/FP triage); **Advanced** unchanged. |
| `Q4` | Reference Registry (`R11–R16`) | Reuse registered **`R11–R13`** (Beginner) and **`R14–R16`** (Intermediate) from `docs/REFERENCES.md` (zero new `R-ID`s). Update provenance tables in `docs/REFERENCES.md` to include `theory/beginner/` and `theory/intermediate/`. Validate all embedded `https://` URLs against `scripts/reference_sources.json`. |
| `Q5` | Frontend `/learn` Header UX | Display a read-only **Active Track Badge** (`Beginner` / `Intermediate` / `Advanced`) for `learner`, and an interactive **Track Switcher (`Beginner | Intermediate | Advanced`)** for `specialist` and `admin` wired to `?level=`. |
| `Q6` | Human Review Checkpoint | **1 Push-Right Checkpoint** after authoring **Domain 1** (Beginner + Intermediate, EN + TH) to calibrate tone and depth before scaling to Domains 2–5. |
| `Q7` | Folder Layout & Sub-Topic Count | **2 Sub-topics per domain = 10 Sub-topics per track** (`b1.1`–`b5.2` Beginner, `i1.1`–`i5.2` Intermediate; **60 new Markdown files** total). Guarantees `4/12` max sample draw in Domain 1 (`20 total - 4 Pre - 4 Post = 12` spare), preserving Zero-Overlap safety. Stored under `theory/beginner/{,th/}` and `theory/intermediate/{,th/}`; `theory/` and `theory/th/` remain untouched for `advanced`. |
| `Q8` | Formative Sample Question Allocation | For `beginner` and `intermediate` sub-topics, `GetOrAssignSampleQuestions` draws 2 unused questions directly from `(domain_id, difficulty_level)` excluding `Pre-Test ∪ Learn Seen` with `is_fallback = false` (no changes to the 300 `#108` JSON questions). Preserves `sub_topic_id` primary + fallback behavior for `advanced`. Renders bilingual EN/TH + `QuestionCitationBadge` post-attempt. |
| `Q9` | Backend DTO, Embedded FS & Isolation | Add `training_level` to `LearnDomainsResponse` and `LearnSubtopicDetailResponse` (+ Swagger regen); register `OrderedTheorySubtopicsForLevel(level)` with embedded FS fallback (`//go:embed theory`) for all 3 tracks (EN + TH); enforce strict cross-level isolation (`404` on foreign track sub-topic IDs) and level-scoped Stage 2 Gate checks. |
| `Q10` | RAG Seeding & CI Gate | Upsert `rag_documents` idempotently by `(domain_id, difficulty_level)` (`15` rows), `theory_subtopics` (`48` rows), and `theory_translations` (`63` TH rows). Update `scripts/load_theory_to_db.py --validate-only --require-all-th` and `scripts/test_theory_seeding.py` in CI to validate all 3 tracks (length, sections, Thai script, EN-only code blocks, and `reference_sources.json` citations). |

---

## 3. Curriculum Taxonomy & File Contract (`60 New Files`)

### 3.1 Directory Layout (Zero Changes to `advanced`)
```text
theory/
├── domain{1..5}_*.md                     # Advanced EN Essentials (unchanged, 5 files)
├── domain{1..5}/*.md                     # Advanced EN Sub-topics 1.1–5.6 (unchanged, 28 files)
├── th/                                   # Advanced TH Mirror (unchanged, 33 files)
├── beginner/
│   ├── domain1_security_concepts.md      # Beginner EN Essentials (5 files)
│   ├── domain2_threats_vulnerabilities.md
│   ├── domain3_security_architecture.md
│   ├── domain4_security_operations.md
│   ├── domain5_security_management.md
│   ├── domain{1..5}/b{d}_{n}_*.md        # Beginner EN Sub-topics b1.1–b5.2 (10 files)
│   └── th/
│       ├── domain{1..5}_*.md             # Beginner TH Essentials (5 files)
│       └── domain{1..5}/b{d}_{n}_*.md    # Beginner TH Sub-topics b1.1–b5.2 (10 files)
└── intermediate/
    ├── domain1_security_concepts.md      # Intermediate EN Essentials (5 files)
    ├── domain2_threats_vulnerabilities.md
    ├── domain3_security_architecture.md
    ├── domain4_security_operations.md
    ├── domain5_security_management.md
    ├── domain{1..5}/i{d}_{n}_*.md        # Intermediate EN Sub-topics i1.1–i5.2 (10 files)
    └── th/
        ├── domain{1..5}_*.md             # Intermediate TH Essentials (5 files)
        └── domain{1..5}/i{d}_{n}_*.md    # Intermediate TH Sub-topics i1.1–i5.2 (10 files)
```
Because `main.go` already declares `//go:embed theory`, all subdirectories (`theory/beginner/**` and `theory/intermediate/**`) are automatically compiled into the Go binary.

### 3.2 Canonical Beginner Sub-Topics (`b1.1`–`b5.2`, `R11–R13`)
| SubTopicID | Domain | Order | EN Title | Filename |
| --- | --- | :---: | --- | --- |
| `b1.1` | `domain1` | 1 | Everyday Security Basics & The CIA Triad | `domain1/b1_1_cia_and_security_basics.md` |
| `b1.2` | `domain1` | 2 | Strong Passwords, Passkeys & Multi-Factor Authentication (MFA) | `domain1/b1_2_passwords_and_mfa.md` |
| `b2.1` | `domain2` | 1 | Spotting Phishing Emails, Fake SMS & Call-Center Scams | `domain2/b2_1_phishing_and_scams.md` |
| `b2.2` | `domain2` | 2 | Malware Popups, Fake Downloads & Keeping Apps Updated | `domain2/b2_2_malware_and_updates.md` |
| `b3.1` | `domain3` | 1 | Safe Home & Public Wi-Fi, HTTPS & Device Locks | `domain3/b3_1_safe_wifi_and_devices.md` |
| `b3.2` | `domain3` | 2 | Protecting Personal Files & Smart Backups (3-2-1 Rule) | `domain3/b3_2_backups_and_file_safety.md` |
| `b4.1` | `domain4` | 1 | Recognizing Account Takeover & Unusual Device Signs | `domain4/b4_1_spotting_account_takeover.md` |
| `b4.2` | `domain4` | 2 | First Steps When Hacked: Disconnect, Change Passwords & Report | `domain4/b4_2_what_to_do_when_hacked.md` |
| `b5.1` | `domain5` | 1 | Personal Data Privacy, Social Media & Basic PDPA Awareness | `domain5/b5_1_privacy_and_pdpa.md` |
| `b5.2` | `domain5` | 2 | Building Safe Daily Cyber Habits & Reporting Channels | `domain5/b5_2_safe_habits_and_reporting.md` |

### 3.3 Canonical Intermediate Sub-Topics (`i1.1`–`i5.2`, `R14–R16`)
| SubTopicID | Domain | Order | EN Title | Filename |
| --- | --- | :---: | --- | --- |
| `i1.1` | `domain1` | 1 | Security Principles, Access Control Models & Zero Trust | `domain1/i1_1_security_principles_and_access_control.md` |
| `i1.2` | `domain1` | 2 | Applied Cryptography: Hashing, AES/RSA & TLS/PKI | `domain1/i1_2_applied_cryptography_and_tls.md` |
| `i2.1` | `domain2` | 1 | Web & Application Attacks (OWASP Top 10: SQLi, XSS, CSRF, IDOR) | `domain2/i2_1_owasp_web_vulnerabilities.md` |
| `i2.2` | `domain2` | 2 | Threat Vectors, Credential Attacks & ATT&CK Tactics | `domain2/i2_2_threat_vectors_and_attack_tactics.md` |
| `i3.1` | `domain3` | 1 | Network Segmentation, Firewalls, DMZ & Cloud Shared Responsibility | `domain3/i3_1_network_and_cloud_architecture.md` |
| `i3.2` | `domain3` | 2 | Data Protection, Cryptographic Storage & Resilience (RPO/RTO) | `domain3/i3_2_data_protection_and_resilience.md` |
| `i4.1` | `domain4` | 1 | SIEM Log Triage, Basic KQL Filtering & Alert Validation | `domain4/i4_1_siem_triage_and_kql.md` |
| `i4.2` | `domain4` | 2 | Incident Response Lifecycle (NIST SP 800-61) & Containment Basics | `domain4/i4_2_incident_response_lifecycle.md` |
| `i5.1` | `domain5` | 1 | Risk Assessment (NIST SP 800-30), Vulnerability Prioritization & CVSS | `domain5/i5_1_risk_and_vulnerability_management.md` |
| `i5.2` | `domain5` | 2 | Security Governance, Policies, Compliance & Third-Party Risk | `domain5/i5_2_governance_compliance_and_vendor_risk.md` |

### 3.4 Level-Specific Markdown Structure & Validator Rules
All files must have a top-level `# ` heading, non-empty sections, verified `https://` links matching `scripts/reference_sources.json` (same URL set in EN and TH), Thai Unicode runes in TH files, and strictly English inside fenced code blocks (` ``` `):

| Track | Domain Essential Length Budget | Domain Essential 4 Required Sections (`## 1.`–`## 4.`) | Sub-Topic 3 Required Sections (`## 1.`–`## 3.`) | Technical Keyword Requirements |
| --- | --- | --- | --- | --- |
| **Beginner** | `<= 550` EN words / `<= 3,500` TH chars | `1. Core Concepts`, `2. Spotting Red Flags`, `3. Real Threat vs. False Alarm`, `4. Key Takeaways & References` | `1. Concept Explained`, `2. Real-Life Practice`, `3. References` | **No mandatory KQL or SOC jargon**; must cite `R11–R13` URLs |
| **Intermediate** | `<= 620` EN words / `<= 4,000` TH chars | `1. Core Theory & Standards`, `2. Log Telemetry & KQL Indicators`, `3. Alert Triage (TP vs. FP)`, `4. Playbook Principles & References` | `1. Core Technical Theory`, `2. Practical Defense & Triage`, `3. References` | Must include `KQL` + `True Positive` / `False Positive` in Domain Essentials; must cite `R14–R16` URLs |
| **Advanced** | `<= 620` EN words / `<= 4,000` TH chars | Unchanged (`Core Security+ Theory`, `SOC Telemetry`, `Alert Triage`, `Key Takeaways`) | Unchanged (`Core Security+ Theory`, `SOC & Blue-Team`, `References`) | Unchanged |

---

## 4. Database Schema, Migration & Seeding Contract

### 4.1 `user_theory_progress` Migration (`init.sql`, `models/migrate.go`, `models/theory.go`)
1. **`init.sql`**:
   ```sql
   CREATE TABLE user_theory_progress (
     user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
     domain_id VARCHAR REFERENCES security_domains(domain_id) ON DELETE CASCADE,
     difficulty_level difficulty_level NOT NULL DEFAULT 'advanced',
     completed_at TIMESTAMP DEFAULT now(),
     PRIMARY KEY (user_id, domain_id, difficulty_level)
   );
   CREATE INDEX idx_user_theory_progress_user_level ON user_theory_progress(user_id, difficulty_level);
   ```
2. **`models/migrate.go` (`RunMigrations`)**: Idempotent startup migration for existing PostgreSQL databases:
   - `ALTER TABLE user_theory_progress ADD COLUMN IF NOT EXISTS difficulty_level difficulty_level NOT NULL DEFAULT 'advanced';`
   - Backfill existing rows from `users.training_level` where non-null (if migrating an existing dev DB), then drop old `(user_id, domain_id)` PK constraint if it lacks `difficulty_level` and recreate `PRIMARY KEY (user_id, domain_id, difficulty_level)` plus `CREATE INDEX IF NOT EXISTS idx_user_theory_progress_user_level ON user_theory_progress(user_id, difficulty_level);`.
3. **`models/theory.go`**: Add `DifficultyLevel string` (`gorm:"column:difficulty_level;type:difficulty_level;primaryKey;not null;default:'advanced'"`) to `models.UserTheoryProgress`.

### 4.2 `theory_translations` Namespace Convention (Zero-DDL)
- `advanced` Domain Overviews: `entity_type = 'domain_overview'`, `entity_id = 'domain1'..'domain5'` (unchanged).
- `beginner` Domain Overviews: `entity_type = 'domain_overview'`, `entity_id = 'beginner:domain1'..'beginner:domain5'`.
- `intermediate` Domain Overviews: `entity_type = 'domain_overview'`, `entity_id = 'intermediate:domain1'..'intermediate:domain5'`.
- Sub-topics (all tracks): `entity_type = 'subtopic'`, `entity_id = sub_topic_id` (`1.1`..`5.6`, `b1.1`..`b5.2`, `i1.1`..`i5.2`).

### 4.3 Seeder & CI Validation (`scripts/load_theory_to_db.py`, `scripts/test_theory_seeding.py`)
- Validate and seed all 3 tracks (`advanced`, `beginner`, `intermediate`):
  - `rag_documents`: idempotent upsert keyed on `(domain_id, difficulty_level)` where `title LIKE 'Domain %'` → **15 rows** (5 domains × 3 levels).
  - `theory_subtopics`: idempotent upsert setting `difficulty_level` → **48 rows** (`28` advanced + `10` beginner + `10` intermediate).
  - `theory_translations`: idempotent upsert for all Thai modules & sub-topics → **63 rows** (`15` domain overviews + `48` sub-topics).
- Validate Beginner/Intermediate URLs against `scripts/reference_sources.json` allowed hostnames (`R11–R13` for Beginner, `R14–R16` for Intermediate).
- Update `scripts/test_theory_seeding.py` to test validation + length checks + URL allowlist + namespace keying across all 3 tracks.

---

## 5. Backend API & Stage 2 Gate Specification

### 5.1 `services/theory_service.go`
- Add `BeginnerTheorySubtopics` (`b1.1`–`b5.2`) and `IntermediateTheorySubtopics` (`i1.1`–`i5.2`) alongside `OrderedTheorySubtopics` (Advanced).
- Add level-aware helpers:
  - `OrderedTheorySubtopicsForLevel(level string) []TheorySubtopicSpec`
  - `GetSubtopicSpecForLevel(level, subTopicID string) (TheorySubtopicSpec, bool)`
  - `GetSubtopicNeighborsForLevel(level, subTopicID string) (string, string)`
  - `SubtopicsForDomainAndLevel(level, domainID string) []TheorySubtopicSpec`
  - `TranslationDomainOverviewEntityID(level, domainID string) string` (`"domain1"` for `advanced`, `"beginner:domain1"` / `"intermediate:domain1"` otherwise).
- Extend `LoadTheoryModulesForLevel`, `LoadTheorySubtopicsForLevel`, `LoadTheoryModulesByLocaleForLevel`, and `LoadTheorySubtopicsByLocaleForLevel`:
  - Read localized `theory_translations` using `TranslationDomainOverviewEntityID(level, domainID)` for domain overviews and `sub_topic_id` for sub-topics.
  - Fall back to embedded FS (`theory/beginner/...`, `theory/intermediate/...`, and their `th/` mirrors) when DB rows are absent or `db == nil`, matching `advanced` resilience.

### 5.2 `controllers/learn_controller.go` & `dto/learn.go`
- **DTO (`dto/learn.go`)**: Add `TrainingLevel string` (`json:"training_level" example:"beginner"`) to `LearnDomainsResponse` and `LearnSubtopicDetailResponse`. Regenerate Swagger (`swag init` / `scripts/generate_docs.*`).
- **Level-Scoped Progress (`LearnStore`)**:
  - `GetTheoryProgress(userID, difficultyLevel)` filters `WHERE user_id = ? AND difficulty_level = ?`.
  - `MarkTheoryCompleted(userID, domainID, difficultyLevel)` inserts with `DifficultyLevel` and `OnConflict` on `(user_id, domain_id, difficulty_level)`.
  - `CompleteSubtopic(userID, role, subTopicID, domainID, difficultyLevel)` validates `subTopicID` against `GetSubtopicSpecForLevel(level, subTopicID)` and auto-completes the parent domain in `user_theory_progress` with `difficulty_level = level`.
- **Strict Cross-Level Isolation**:
  - `GetSubtopic`, `AttemptSampleQuestion`, and `CompleteSubtopic` resolve `level := lc.Store.ResolveLearnLevel(...)` and look up `GetSubtopicSpecForLevel(level, subTopicID)` — returning `404 Not Found` (`SUBTOPIC_NOT_FOUND`) if a Learner requests a sub-topic belonging to another track.
- **Beginner/Intermediate Formative Sample Questions (`GetOrAssignSampleQuestions`)**:
  - For `level == "beginner" || level == "intermediate"`: query 2 unused active questions from `domain_id = ? AND difficulty_level = ? AND is_active = true AND question_id NOT IN (BuildPostTestExclusionQuery(tx, userID))`, saving `IsFallback: false`.
  - For `level == "advanced"`: keep existing `sub_topic_id` primary + `domain_id` fallback (`IsFallback: true`) unchanged.
  - Same level-aware behavior in `loadStaffPreviewSampleQuestions` for `specialist`/`admin` preview.

### 5.3 Stage 2 Theory Gate (`controllers/simulation_controller.go`)
- Update `getUserTheoryProgressSummary(userID, difficultyLevel)` to query `user_theory_progress` filtered by `user_id = ? AND difficulty_level = ?` and `user_theory_subtopic_progress` filtered against `OrderedTheorySubtopicsForLevel(difficultyLevel)`.
- Both `GET /api/simulation/status` (`theory_completed`, `completed_theory_domains`, `completed_subtopic_count`, `total_subtopics`) and `POST /api/simulation/start` (`evaluateStage2TheoryGate`) evaluate the `5/5` Domain Essentials gate strictly against the learner's active `training_level`.

---

## 6. Frontend Specification (`frontend/src/pages/LearnTheoryPage.tsx` & i18n)

1. **Active Track Badge (Learner) & Track Switcher (Staff)**:
   - Read `training_level` from `GET /api/learn/domains` response (and allow `?level=` query param for `specialist` / `admin`).
   - For **Learners**: render the shared `TrainingLevelBadge` (`Beginner` / `Intermediate` / `Advanced`) prominently in the `/learn` header alongside the `Essentials Completed: X / 5` counter.
   - For **Specialists / Admins**: render a clean segmented **Track Switcher (`Beginner | Intermediate | Advanced`)** in the `/learn` header; switching tracks updates `?level=` and reloads `/api/learn/domains?level=...&lang=...` (resetting selected sub-topic to Domain Overview so stale cross-track IDs are never fetched).
2. **Bilingual Content, Citations & Typography**:
   - Render level-specific Essentials, Optional Deep Dive Sub-topics (`b1.1`–`b5.2` / `i1.1`–`i5.2` / `1.1`–`5.6`), and Formative Sample Questions (with `QuestionTranslationToggle` and post-attempt `QuestionCitationBadge`) seamlessly in EN and TH.
   - Add any new i18n keys in lockstep across `frontend/src/i18n/en.ts` and `frontend/src/i18n/th.ts`.
   - Maintain 100% compliance with `frontend/tests/typography.test.ts` (`text-base leading-relaxed`, `rem`-only, `text-xs` 12px floor, `IBM Plex Sans Thai` fallback).

---

## 7. Verification Plan & Acceptance Criteria

- [ ] **Checkpoint 1 Approved**: Domain 1 Pilot (Beginner + Intermediate, EN + TH = 12 files) reviewed and approved before authoring Domains 2–5.
- [ ] `docs/REFERENCES.md` updated to record `theory/beginner/` (`R11–R13`) and `theory/intermediate/` (`R14–R16`) provenance.
- [ ] All 60 new Markdown files authored and pass `python scripts/load_theory_to_db.py --validate-only --require-all-th` and `python scripts/test_theory_seeding.py`.
- [ ] Database seeding idempotency verified against PostgreSQL (`15` `rag_documents`, `48` `theory_subtopics`, `63` `theory_translations`).
- [ ] Backend unit & gate tests pass: `go test ./...` (including `controllers/learn_controller_test.go`, `controllers/simulation_theory_gate_test.go`, `services/theory_service_test.go` covering Beginner, Intermediate, Advanced isolation, Zero-Overlap, and `5/5` Domain Essentials Stage 2 Gate).
- [ ] Backend compiles cleanly (`go build -o /dev/null main.go`) and Swagger docs are synced.
- [ ] Frontend tests, typecheck, and build pass: `cd frontend && npm test && npm run tsc && npm run build` (including `i18n.test.ts` and `typography.test.ts`).
