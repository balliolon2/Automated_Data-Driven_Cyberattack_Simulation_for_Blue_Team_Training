# Workflow: Reference Registry & Cited Bilingual Question Banks — Beginner & Intermediate (Issue #108)

**GitHub Issue:** [#108 — [Multi-Level 2/4] Reference Registry, Web-Sourced & Cited Bilingual Question Banks (Beginner & Intermediate)](https://github.com/balliolon2/Automated_Data-Driven_Cyberattack_Simulation_for_Blue_Team_Training/issues/108)  
**Status:** `/loop-me` Grilling Rounds 1–2 Settled (`Q1`–`Q10` Resolved, 2026-12-02) — Ready for Implementation  
**Depends On:**
- `#107` (`workflows/training_track_setup_and_bounds.md`) — CLOSED: provides `difficulty_level` enum, `questions.difficulty_level`, and dynamic `available_levels` auto-unlocking once `beginner` and `intermediate` pass `4/7/5/8/6` pool readiness.
- `#71` (`workflows/bilingual_exam_questions_th.md`) — provides `questions.translations` JSONB (`{"th": {question_text, options, explanation}}`), `resolveLocalizedQuestion`, per-question `"Show EN / ดูต้นฉบับ EN"` toggle, and bilingual `parseExamExplanation` Distractor Breakdown.
- `AGENTS.md` Mandatory Rule: **Register New Content Sources First** (`docs/REFERENCES.md` + `docs/references.bib` before parsing/ingestion).

---

## Objective

Establish verifiable, website-backed authoritative references (`R11–R16`) and deliver **300 new bilingual (EN + TH), citation-backed multiple-choice questions** (**150 Beginner + 150 Intermediate**) across all 5 unified security domains, complete with clickable reference website links on post-submission review surfaces and zero pre-submission answer/citation leakage:

1. Register **6 official, public/open-license website reference families (`R11–R16`)** in `docs/REFERENCES.md` and `docs/references.bib` **before** authoring or ingestion.
2. Add `source_ref TEXT` and `source_url TEXT` to `questions` (`init.sql`, `models/migrate.go`, `models/exam.go`), backfilling all 540 legacy SY0-701 (`advanced`) questions to `"[R1] CompTIA Security+ SY0-701 Practice Tests (Gorgotsias, 2024)"` with `source_url = NULL`.
3. Build a reproducible, resumable authoring & validation pipeline (`scripts/author_level_questions.py`, `scripts/validate_question_banks.py`) producing committed offline-seedable JSON banks under `examination/beginner/domain{1..5}.json` and `examination/intermediate/domain{1..5}.json` (`20 / 35 / 25 / 40 / 30` = **150 questions per level**), with **live HTTP URL verification** during authoring and **offline deterministic allowlist validation** in CI.
4. Upgrade `scripts/load_exams_to_db.py` to idempotently seed all 3 difficulty levels (`advanced`, `beginner`, `intermediate`) without UUID churn, keeping `sub_topic_id = NULL` for `beginner`/`intermediate` until `#109` defines their sub-topic taxonomy.
5. Surface `source_ref` + clickable `source_url` (new tab, `ExternalLink` icon, hostname badge) on `ExamReviewPage.tsx` and post-attempt `/learn` Sample Questions (both EN and TH) while strictly omitting both fields before submission.

---

## 1. Loop Profile

- **Loop Name**: Reference-Grounded Bilingual Question Bank Authoring, Verification & Seeding Loop
- **Trigger**:
  - **Authoring / Registry (manual/batch)**: Register `R11–R16` → run `scripts/author_level_questions.py --pilot` → human review → run `scripts/author_level_questions.py --all` → run `scripts/validate_question_banks.py --check-urls` → commit `examination/{beginner,intermediate}/domain{1..5}.json`.
  - **Seeding (automated/idempotent)**: `scripts/load_exams_to_db.py` (run locally and inside Docker `seed` service) seeds `advanced`, `beginner`, and `intermediate` offline with zero LLM or network calls.
  - **Runtime (event)**: Learner completes Pre-Test/Post-Test (`GET /api/exams/sessions/:sessionId/review`, `POST /api/exams/sessions/:sessionId/finalize`, `POST /api/exams/submit-answer`) or attempts a `/learn` sample question (`POST /api/learn/subtopics/:subTopicId/sample-questions/:questionId/attempt`), rendering the verified website citation.
- **Checkpoint (1 Push-Right Human Gate)**:
  - **Pilot Batch Calibration Checkpoint** (after Phase 1 Registry + 10-question Pilot generation, **before** scaling to all 300 questions):
    - Present a tight, decision-ready **Pilot Brief** containing:
      1. Confirmation of `R11–R16` entries in `docs/REFERENCES.md` & `docs/references.bib` with verified live URLs.
      2. **10 Pilot Questions** (5 Beginner + 5 Intermediate, 1 per domain `domain1`–`domain5`) showing EN stem/options/explanation, TH stem/options/explanation, `source_ref`, and clickable `source_url`.
      3. Verification that Distractor Breakdown parsing (`parseExamExplanation`) passes 10/10 in both EN and TH.
    - Once approved by the user, scale to all **300 questions** (150 Beginner + 150 Intermediate), run full validation, implement schema/backend/frontend changes, run all tests, and finish autonomously without further mid-flight checkpoints.
- **Roadmap Alignment**: Positioned in `102 > 103 > 104 > 107 > 105 > 108 > 109 > 110 > 106 > 111`.
  - Automatically unlocks `beginner` and `intermediate` on `TrainingTrackSetupGate` (`GET /api/training/config` `available_levels`) built in `#107`.
  - Unblocks `#109` (Beginner & Intermediate Theory Sub-Topics & Sample Question Classification) and `#110` (Level-Tailored Simulation Prompts & Fallback Scenarios).

---

## 2. Settled Design Decisions (`Q1`–`Q10`)

| Q# | Decision | Settled Rule |
| --- | --- | --- |
| `Q1` | Authoritative Source Strategy | Register 6 official public/open-license web source families (`R11–R16`) before authoring/ingestion. Use **100% Reference-Grounded Original Authoring** (`provenance_type: "authored_from_source"`, schema also supports `"public_qa"`) anchored strictly to `R11–R16` documents with zero copyrighted exam-dump scraping. |
| `Q2` | Bank Size & Domain Distribution | **150 active questions per level** (**300 total**: 150 Beginner + 150 Intermediate), scaled `×5` from the `4/7/5/8/6` blueprint: **D1: 20, D2: 35, D3: 25, D4: 40, D5: 30** (exceeds minimum `20/30/22/34/26` and guarantees Zero-Overlap for Pre + Post + `/learn`). |
| `Q3` | `sub_topic_id` Alignment with `#109` | Keep `sub_topic_id = NULL` for `beginner` and `intermediate` questions in `#108`. Retain strict `sub_topic_id` (`1.1`–`5.6`) validation for `advanced` (SY0-701) only. |
| `Q4` | Repo Storage & Legacy Backfill | Store versioned JSON files at `examination/beginner/domain{1..5}.json` and `examination/intermediate/domain{1..5}.json` with inline EN, `translations.th`, `source_ref`, `source_url`, `provenance_type`, and `source_question_key`. Backfill all 540 legacy `advanced` SY0-701 rows to `source_ref = "[R1] CompTIA Security+ SY0-701 Practice Tests (Gorgotsias, 2024)"` (`source_url = NULL`). |
| `Q5` | Citation Display Surfaces & Anti-Leak | Expose `source_ref` and `source_url` **strictly post-submission**: `DetailedExamResultDTO` (`ExamReviewPage.tsx`, `FinalizeExamSession`, `SubmitAnswer`) and `/learn` Sample Questions **only when attempted** (`LearnSubtopicSampleQuestionDTO` when `submitted_answer != nil`, `AttemptSampleQuestionResponse`). **Never** include `source_ref` or `source_url` in active `QuestionDTO` (`POST /api/exams/pre-test`, `POST /api/exams/post-test`, `GET /api/exams/session`) or unattempted sample questions. |
| `Q6` | Human Review Checkpoint | **1 Push-Right Pilot Checkpoint**: Register `R11–R16` and present a **10-question Pilot Brief** (5 Beginner + 5 Intermediate, 1/domain) for difficulty, Thai tone, and citation format approval before generating all 300 questions and completing implementation autonomously. |
| `Q7` | Explicit Website URL Column & Clickable UI | Add **both** `source_ref TEXT` and `source_url TEXT` to `questions`. Render Beginner/Intermediate citations as clickable external links (`target="_blank" rel="noopener noreferrer"`) with `ExternalLink` icon and hostname badge (`cisa.gov`, `owasp.org`, `ncsa.or.th`, etc.) alongside localized label (`Source:` / `แหล่งอ้างอิง:`). Render legacy `[R1]` book citations (`source_url = NULL`) as plain text. |
| `Q8` | Official Website Allowlist & URL Liveness | Ground `R11–R16` strictly on official websites (`cisa.gov`, `nist.gov`/`csrc.nist.gov`, `ncsa.or.th`, `isc2.org`, `owasp.org`/`cheatsheetseries.owasp.org`, `attack.mitre.org`). Authoring runs **live HTTP liveness verification** (`--check-urls`) so every unique `source_url` is a real, reachable page (no 404/hallucinated URLs); CI `--validate-only` validates offline deterministically against the registered `R-ID` → allowed-hostnames map. |
| `Q9` | Difficulty & Thai Tone Calibration | **Beginner (High School / Non-Technical)**: everyday scenarios (SMS/LINE/email phishing, passwords/2FA, public Wi-Fi, fake apps/updates, backups, basic PDPA/privacy) in accessible everyday Thai with simple English terms in parentheses. **Intermediate (CS/CPE Undergrad / Junior SOC)**: applied technical security (HTTP/TLS, SQLi/XSS/CSRF/IDOR, IAM/RBAC, SIEM/syslog/firewall/IDS triage, IR phases, risk/vulnerability management) in Hybrid Bilingual Thai matching SY0-701. Both levels MUST follow strict EN + TH **Distractor Breakdown** format (`Correct Answer: X. ... Option Y is incorrect ...` / `คำตอบที่ถูกต้อง: X. ... ตัวเลือก Y ไม่ถูกต้อง ...`). |
| `Q10` | Reproducible Authoring & Offline Seeding | `scripts/author_level_questions.py` (`--pilot` / `--all`, resumable, using `.env` LLM config grounded in verified `R11–R16` pages) + `scripts/validate_question_banks.py` (`--check-urls` / offline CI). Commit validated `examination/{beginner,intermediate}/domain{1..5}.json` to Git so `scripts/load_exams_to_db.py` and Docker `seed` run 100% offline. |

---

## 3. Phase 1: Reference Registry & Explicit Website Provenance (`R11–R16`)

**MANDATORY ORDER:** Complete this phase **before** running any authoring or ingestion script.

### 3.1 `docs/REFERENCES.md`
Add entries `R11` through `R16` to Section 4 (Reference Registry table) and add a dedicated section (**Beginner & Intermediate Question Bank Provenance — R11–R16**) with full APA 7th citations, explicit clickable `https://` website URLs, domain mappings, provenance type (`authored_from_source` vs. `public_qa`), and usage/copyright constraints:

| R-ID | Track | Official Source | Allowed Website Hostnames | Primary Official URLs | License / Usage |
| --- | --- | --- | --- | --- | --- |
| `R11` | Beginner | CISA — *Secure Our World* & *Cyber Essentials* | `www.cisa.gov`, `cisa.gov` | `https://www.cisa.gov/secure-our-world`, `https://www.cisa.gov/resources-tools/resources/cyber-essentials` (+ verified topic subpages: strong passwords, MFA, phishing, software updates, ransomware) | U.S. Federal Public Domain |
| `R12` | Beginner | NIST — *Small Business Cybersecurity Corner* & *CSF 2.0 Quick-Start Guides* | `www.nist.gov`, `csrc.nist.gov` | `https://www.nist.gov/itl/smallbusinesscyber`, `https://www.nist.gov/cyberframework`, `https://csrc.nist.gov/glossary` | U.S. Federal Public Domain |
| `R13` | Beginner | NCSA Thailand (สกมช.) — *Basic Cyber Hygiene & Public Cybersecurity Awareness Guides* | `www.ncsa.or.th`, `ncsa.or.th`, `www.thaicert.or.th`, `thaicert.or.th` | Verified live public awareness / hygiene guide URLs on `https://www.ncsa.or.th/` (and `https://www.thaicert.or.th/` if needed) | Thai Public Agency Educational Resource (original questions authored with attribution) |
| `R14` | Intermediate | ISC2 — *Certified in Cybersecurity (CC) Official Certification & Exam Outline* | `www.isc2.org`, `isc2.org` | `https://www.isc2.org/certifications/cc` (+ verified CC exam outline / study resource page) | Official public exam outline & taxonomy (original questions authored from syllabus concepts, zero copyrighted exam items copied) |
| `R15` | Intermediate | OWASP Foundation — *OWASP Top 10:2021* & *OWASP Cheat Sheet Series* | `owasp.org`, `www.owasp.org`, `cheatsheetseries.owasp.org` | `https://owasp.org/Top10/`, `https://cheatsheetseries.owasp.org/` (+ specific verified cheat sheet URLs: Authentication, SQL Injection Prevention, XSS Prevention, Session Management, Logging, Access Control, CSRF Prevention, Cryptographic Storage) | CC BY-SA 4.0 Open Web Standard |
| `R16` | Intermediate | NIST CSRC & NICE Framework + MITRE ATT&CK® Enterprise | `csrc.nist.gov`, `www.nist.gov`, `attack.mitre.org` | `https://csrc.nist.gov/pubs/sp/800/61/r3/final`, `https://csrc.nist.gov/pubs/sp/800/53/r5/final`, `https://www.nist.gov/itl/applied-cybersecurity/nice/nice-framework-resource-center`, `https://attack.mitre.org/` | U.S. Federal Public Domain / MITRE ATT&CK Terms of Use with attribution |

### 3.2 `docs/references.bib`
Add matching BibTeX entries for all 6 new references (`cisa2024secureourworld`, `nist2024smallbusinesscyber`, `ncsa2024cyberhygiene`, `isc22024cc`, `owasp2024cheatsheets`, `nist2024niceframework`) including `url = {...}` and `urldate` fields.

### 3.3 Live URL Pre-Verification
Before authoring questions, verify every candidate `source_url` via HTTP HEAD/GET (respecting `robots.txt` and standard `User-Agent`) and store the verified curated URL catalog in `scripts/reference_sources.json` (mapping each `R-ID` + domain/topic to verified HTTP-200 URLs and short authoritative titles). No unverified or dead URL may enter `scripts/reference_sources.json`.

---

## 4. Phase 2: Database Schema, Migrations & Go Models

### 4.1 `init.sql`
Add two nullable columns to `questions`:
```sql
source_ref TEXT,
source_url TEXT,
```
(Placed alongside `mitre_ref` / `difficulty_level` in `CREATE TABLE questions`.)

### 4.2 Idempotent Startup Migration (`models/migrate.go`)
Inside `RunMigrations(db)`:
1. Add columns idempotently:
   ```sql
   ALTER TABLE questions ADD COLUMN IF NOT EXISTS source_ref TEXT;
   ALTER TABLE questions ADD COLUMN IF NOT EXISTS source_url TEXT;
   ```
2. Backfill existing legacy `advanced` (SY0-701) questions that have `source_ref IS NULL OR btrim(source_ref) = ''`:
   ```sql
   UPDATE questions
   SET source_ref = '[R1] CompTIA Security+ SY0-701 Practice Tests (Gorgotsias, 2024)'
   WHERE difficulty_level = 'advanced'
     AND (source_ref IS NULL OR btrim(source_ref) = '');
   ```

### 4.3 GORM Model (`models/exam.go`)
Add to `models.Question`:
```go
SourceRef *string `gorm:"column:source_ref;type:text" json:"source_ref,omitempty"`
SourceURL *string `gorm:"column:source_url;type:text" json:"source_url,omitempty"`
```

---

## 5. Phase 3: Question Bank File Contract & Authoring/Validation Pipeline

### 5.1 Versioned Source Files (`examination/{beginner,intermediate}/domain{1..5}.json`)
Create 10 JSON files committed to Git:
- `examination/beginner/domain1.json` (20 questions)
- `examination/beginner/domain2.json` (35 questions)
- `examination/beginner/domain3.json` (25 questions)
- `examination/beginner/domain4.json` (40 questions)
- `examination/beginner/domain5.json` (30 questions)
- `examination/intermediate/domain1.json` (20 questions)
- `examination/intermediate/domain2.json` (35 questions)
- `examination/intermediate/domain3.json` (25 questions)
- `examination/intermediate/domain4.json` (40 questions)
- `examination/intermediate/domain5.json` (30 questions)

### 5.2 Per-Question JSON Schema
Every entry in `examination/{beginner,intermediate}/domain{1..5}.json` MUST conform to:
```json
{
  "source_question_key": "beginner:domain1:001",
  "difficulty_level": "beginner",
  "domain_id": "domain1",
  "sub_topic_id": null,
  "type": "multiple_choice",
  "difficulty": 1,
  "provenance_type": "authored_from_source",
  "source_id": "R11",
  "source_ref": "[R11] CISA Secure Our World — Turn On Multifactor Authentication",
  "source_url": "https://www.cisa.gov/secure-our-world/turn-mfa",
  "question_text": "You receive a text message asking you to approve a login to your school email account that you did not initiate. What security feature just protected your account, and what should you do next?",
  "options": {
    "A": "Multifactor authentication (MFA); deny the request and change your password immediately.",
    "B": "Antivirus software; approve the request to clear the notification.",
    "C": "A browser cookie; ignore the message because nobody can log in without your phone.",
    "D": "A firewall rule; share the verification code with a friend to test if it is real."
  },
  "correct_answer": "A",
  "explanation": "Correct Answer: A. Multifactor authentication (MFA) requires a second verification factor beyond a password, blocking an attacker who already has your password; you should deny the prompt and change your password immediately. Option B is incorrect because antivirus scans for malware rather than blocking remote logins, and approving the prompt grants the attacker access. Option C is incorrect because browser cookies do not stop credential theft and an unsolicited prompt means someone already knows your password. Option D is incorrect because firewalls filter network traffic and verification codes must never be shared.",
  "translations": {
    "th": {
      "question_text": "คุณได้รับข้อความแจ้งเตือนให้กดยืนยันการเข้าสู่ระบบอีเมลโรงเรียน ทั้งที่คุณไม่ได้กำลังล็อกอิน ฟีเจอร์ความปลอดภัยใดที่ช่วยปกป้องบัญชีของคุณไว้ และคุณควรทำอย่างไรต่อ?",
      "options": {
        "A": "การยืนยันตัวตนสองชั้น (MFA); กดปฏิเสธคำขอและรีบเปลี่ยนรหัสผ่านทันที",
        "B": "โปรแกรมแอนติไวรัส; กดอนุมัติคำขอเพื่อให้การแจ้งเตือนหายไป",
        "C": "คุกกี้ของเบราว์เซอร์ (Cookie); ไม่ต้องทำอะไรเพราะคนอื่นเข้าไม่ได้ถ้าไม่มีมือถือเรา",
        "D": "ไฟร์วอลล์ (Firewall); ส่งรหัสยืนยันให้เพื่อนช่วยตรวจสอบว่าเป็นของจริงไหม"
      },
      "explanation": "คำตอบที่ถูกต้อง: A. การยืนยันตัวตนสองชั้น (MFA) ช่วยป้องกันไม่ให้ผู้ไม่หวังดีเข้าบัญชีได้แม้จะรู้รหัสผ่านของเราแล้ว เราจึงควรกดปฏิเสธและรีบเปลี่ยนรหัสผ่านทันที ตัวเลือก B ไม่ถูกต้อง เพราะแอนติไวรัสไม่ได้ทำหน้าที่ยืนยันการล็อกอิน และการกดอนุมัติจะเปิดทางให้คนร้ายเข้าบัญชีได้ ตัวเลือก C ไม่ถูกต้อง เพราะการมีแจ้งเตือนแปลว่ารหัสผ่านอาจหลุดไปแล้วจึงต้องรีบเปลี่ยน ตัวเลือก D ไม่ถูกต้อง เพราะไฟร์วอลล์ทำหน้าที่กรองทราฟฟิกเครือข่ายและห้ามแชร์รหัสยืนยันให้ผู้อื่น"
    }
  }
}
```

### 5.3 Difficulty Numeric Scale (`difficulty` INT)
- `beginner`: `1`–`2`
- `intermediate`: `2`–`3`
- `advanced` (legacy SY0-701): unchanged (`1`–`5`)

### 5.4 Authoring Script (`scripts/author_level_questions.py`)
- Reads verified URLs and topic briefs from `scripts/reference_sources.json` (which maps `R11–R16` across Domains 1–5).
- Uses `.env` LLM configuration (`LLM_API_KEY`, `LLM_BASE_URL`, `LLM_MODEL`), writing incrementally per domain so runs are resumable.
- Modes:
  - `--pilot`: generates **10 Pilot Questions** (5 Beginner + 5 Intermediate, 1 per domain) and writes `scripts/pilot_questions_brief.md` for the Push-Right Pilot Checkpoint.
  - `--all`: generates remaining questions up to the exact `20 / 35 / 25 / 40 / 30` target per level, deduplicating stems and auto-validating each batch against `scripts/validate_question_banks.py`.

### 5.5 Automated Validation Script (`scripts/validate_question_banks.py`)
Must run deterministically offline in CI (default) and optionally verify live HTTP reachability (`--check-urls` during authoring). Fails with non-zero exit code if ANY check fails:
1. **Exact Per-Level & Per-Domain Counts**:
   - `beginner`: D1 == 20, D2 == 35, D3 == 25, D4 == 40, D5 == 30 (Total == 150).
   - `intermediate`: D1 == 20, D2 == 35, D3 == 25, D4 == 40, D5 == 30 (Total == 150).
2. **Zero Duplicates**: No duplicate `source_question_key`, no duplicate normalized EN `question_text` within or across levels/domains, and no overlap with `parsed_questions.json` (`advanced`).
3. **Reference Registry & Website Citation Integrity**:
   - Parses registered `R-ID`s directly from `docs/REFERENCES.md`.
   - Every Beginner question references `R11`, `R12`, or `R13`; every Intermediate question references `R14`, `R15`, or `R16`.
   - `source_ref` is non-empty and starts with `[<source_id>] `.
   - `source_url` is a valid `https://` URL whose hostname is in the registered allowlist for `source_id` (`R11–R16`).
   - With `--check-urls`: verifies every unique `source_url` returns HTTP `2xx`/`3xx` (no 404/connection errors).
4. **Canonical EN Purity (NFR Safety Invariant)**:
   - Zero Thai Unicode characters (`[\u0E00-\u0E7F]`) in canonical EN `question_text`, `options`, `explanation`, `source_ref`, or `source_url`.
5. **Options & Answer Integrity**:
   - Exactly 4 non-empty options (`A`, `B`, `C`, `D`), all distinct, and `correct_answer` in `{"A", "B", "C", "D"}`.
6. **Bilingual EN + TH Distractor Breakdown Completeness**:
   - EN `explanation` starts with `Correct Answer: <correct_answer>.` and includes `Option <K> is incorrect` for all 3 distractor keys.
   - `translations.th.question_text` and `translations.th.explanation` are non-empty and contain Thai Unicode (`[\u0E00-\u0E7F]`).
   - `translations.th.options` has exact keys `{"A", "B", "C", "D"}`, all non-empty.
   - `translations.th.explanation` starts with `คำตอบที่ถูกต้อง: <correct_answer>.` and includes `ตัวเลือก <K> ไม่ถูกต้อง` for all 3 distractor keys.
7. **`sub_topic_id` & `provenance_type` Integrity**:
   - `sub_topic_id` is `None` (`null`) for Beginner/Intermediate in `#108`.
   - `provenance_type` is in `{"authored_from_source", "public_qa"}`.

---

## 6. Phase 4: Idempotent Multi-Level Seeding (`scripts/load_exams_to_db.py`)

Upgrade `scripts/load_exams_to_db.py` so a single invocation seeds all 3 levels cleanly on both host and Docker `seed` (`working_dir = /work`, repo mounted read-only at `/app`):
1. Ensure DDL columns exist idempotently (`sub_topic_id`, `translations`, `difficulty_level`, `source_ref`, `source_url`).
2. **Advanced (`parsed_questions.json`)**:
   - Preserves existing strict `sub_topic_id` validation (`1.1`–`5.6`), `question_translations_th.json` merge, and UUID-preserving upsert matching `(domain_id, normalized question_text)` scoped to `difficulty_level = 'advanced'`.
   - Sets `source_ref = "[R1] CompTIA Security+ SY0-701 Practice Tests (Gorgotsias, 2024)"` and `source_url = NULL`.
3. **Beginner & Intermediate (`examination/beginner/domain{1..5}.json` & `examination/intermediate/domain{1..5}.json`)**:
   - Locates `examination/` relative to repo root (`Path(__file__).resolve().parent.parent / "examination"`) so it works identically from repo root or `/work` in Docker `seed` without modifying `docker-compose.yml` volumes.
   - Runs `validate_question_banks.py` checks before opening DB transactions (fail-closed on any malformed bank).
   - Upserts idempotently by matching `(difficulty_level, domain_id, normalized question_text)` so re-running `load_exams_to_db.py` updates in place with `0` new inserts and preserves all existing `question_id` UUIDs (never breaking `exam_session_questions` or `user_theory_sample_questions` FKs).
   - Writes `difficulty_level`, `sub_topic_id = NULL`, `source_ref`, `source_url`, `translations = {"th": ...}`, `difficulty`, `is_active = true`.

---

## 7. Phase 5: Backend DTOs, Controllers & Anti-Leakage Guardrails

### 7.1 DTO Updates (`dto/exam.go`, `dto/learn.go`)
- **`dto.QuestionDTO`** (active Pre-Test / Post-Test / `GET /api/exams/session`): **DO NOT ADD** `source_ref` or `source_url` (zero pre-submission leakage).
- **`dto.DetailedExamResultDTO`** (`dto/exam.go`): Add:
  ```go
  SourceRef *string `json:"source_ref,omitempty" example:"[R11] CISA Secure Our World — Turn On Multifactor Authentication"`
  SourceURL *string `json:"source_url,omitempty" example:"https://www.cisa.gov/secure-our-world/turn-mfa"`
  ```
- **`dto.LearnSubtopicSampleQuestionDTO`** & **`dto.AttemptSampleQuestionResponse`** (`dto/learn.go`): Add `SourceRef *string` and `SourceURL *string` with `omitempty`. Populate them **ONLY** when the learner has already submitted an attempt (`submitted_answer != nil` / on attempt response); leave `nil` on unattempted sample questions.

### 7.2 Controller Wiring (`controllers/exam_controller.go`, `controllers/learn_controller.go`)
- Populate `SourceRef` and `SourceURL` in `DetailedExamResultDTO` across `GetExamSessionReview`, `FinalizeExamSession`, and `SubmitAnswer` (final completed summary).
- Populate `SourceRef` and `SourceURL` in `LearnSubtopicSampleQuestionDTO` (only when `attempted == true`) and `AttemptSampleQuestionResponse`.
- Regenerate OpenAPI/Swagger docs (`scripts/generate_docs.ps1` / `scripts/generate_docs.sh`) so `docs/swagger.json` & `docs/swagger.yaml` stay synchronized.

---

## 8. Phase 6: Frontend Citation Display (`ExamReviewPage.tsx` & `/learn` Sample Questions)

### 8.1 Shared Type & Helper (`frontend/src/lib/examReview.ts`, `frontend/src/components/QuestionCitationBadge.tsx`)
Create a small reusable Graphite component `QuestionCitationBadge.tsx`:
- Accepts `sourceRef?: string | null` and `sourceUrl?: string | null`.
- Returns `null` if `sourceRef` is empty.
- Uses `text-xs` (12px hard floor, `rem`-only) with high-contrast Graphite styling (`bg-graphite-950/70 border border-graphite-800 rounded-md px-3 py-2 text-graphite-300`).
- Displays localized label: `Source:` (EN) / `แหล่งอ้างอิง:` (TH).
- When `sourceUrl` is a valid `https://` URL:
  - Renders `sourceRef` as a clickable `<a href={sourceUrl} target="_blank" rel="noopener noreferrer">` with an `ExternalLink` icon (`h-3.5 w-3.5`) and a compact `font-mono` hostname pill (e.g., `cisa.gov`, `owasp.org`, `ncsa.or.th`, parsed via `new URL(sourceUrl).hostname.replace(/^www\./, "")`).
- When `sourceUrl` is absent (legacy `[R1]` book questions):
  - Renders `sourceRef` as plain text (no broken link).

### 8.2 Surfaces & i18n (`frontend/src/i18n/en.ts`, `th.ts`)
- Embed `QuestionCitationBadge` at the bottom of the Explanation block on:
  1. **`ExamReviewPage.tsx`** (every reviewed question card in EN and TH).
  2. **`LearnPage.tsx`** (each `/learn` Sample Question card, strictly after the learner has submitted an answer).
- Add typed i18n keys (`examReview.sourceLabel`, `examReview.openSourceAria`) in both `en.ts` and `th.ts`.
- Never render `source_ref` or `source_url` on `ExamPage.tsx` during an active test.

---

## 9. Phase 7: Verification Plan

1. **Question Bank Validation**:
   - `python scripts/validate_question_banks.py --check-urls` (authoring verification: counts `150/150`, `20/35/25/40/30`, zero duplicates, valid `R11–R16` citations, live HTTP URLs, EN-only canonical purity, EN+TH Distractor Breakdown).
   - `python scripts/validate_question_banks.py` (offline deterministic CI gate, also wired into `.github/workflows/ci.yml`).
2. **Idempotent Database Seeding**:
   - Run `python scripts/load_exams_to_db.py` twice consecutively against PostgreSQL; verify first run inserts 300 new questions (`beginner` 150 + `intermediate` 150) and backfills `advanced` `[R1]`, and second run reports `0 inserted` with unchanged UUIDs.
3. **Backend Tests & Build**:
   - `go test ./controllers/... ./services/... ./models/...` — add unit tests verifying:
     - Independent `4/7/5/8/6` Pre-Test & Post-Test generation and **Zero Overlap** for `beginner`, `intermediate`, and `advanced`.
     - `GET /api/training/config` dynamically unlocks `available_levels` for all 3 tracks once seeded.
     - `GET /api/exams/session` & `POST /api/exams/pre-test` **never** leak `source_ref` or `source_url`, while `GET /api/exams/sessions/:id/review` returns both.
     - `NFR` Safety probe (`ThaiViolationInExams`) remains `0` across all 840 canonical EN questions (`540 + 150 + 150`).
   - `go build -o /dev/null main.go` (or Windows equivalent `go build -o NUL main.go`) + Swagger sync check.
4. **Frontend Tests & Build**:
   - Add unit test covering `QuestionCitationBadge` / hostname formatting & `examReview` citation fields.
   - Run `cd frontend && npm test && npm run build` (including `typography.test.ts` and `i18n` parity).
5. **Integration Harness**:
   - Run `python scripts/test_integration.py` against the running stack to confirm end-to-end Pre-Test, recovery, submission, and Zero-Overlap Post-Test pass.
