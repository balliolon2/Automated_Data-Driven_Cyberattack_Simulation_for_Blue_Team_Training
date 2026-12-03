# Domain Notes & Terminology (NOTES.md)

## Core Roles & Terminology

- **Learner (คนเรียนรู้)**: The primary training user undergoing pre-test, scenario simulation loops, and post-test.
- **Specialist (ผู้เชี่ยวชาญ)**: An approved domain expert who reviews learner scenario answers, provides deep technical analysis, and publishes analysis threads (กระทู้).
- **Admin**: Platform administrator who verifies and approves Specialist candidate applications (evaluating resumes, certificates, and credentials) and oversees platform operations.
- **Nickname (ชื่อเล่น)**: Public display name for users across discussions, leaderboards, and reviews, preserving privacy while allowing friendly identification.
- **Specialist Application (การสมัครเป็น Specialist)**: Onboarding process requiring extra qualification artifacts (resume file/URL, professional certificates, security experience summary).
- **Analysis Thread (กระทู้การวิเคราะห์)**: A post authored by a Specialist breaking down scenario solutions, common learner mistakes, triage techniques, and key finding analysis.
- **Discussion / Comment (คอมเมนต์ / ตอบกระทู้)**: Collaborative replies and questions on an analysis thread between Learners, Specialists, and Admins.

## Settled Decisions (Round 1)

1. **Role Architecture**:
   - Roles: `learner`, `specialist`, `admin` (migrating `expert` to `specialist`).
   - Registration flow: Candidates register as `learner` by default. If applying as Specialist, an application record is created in `specialist_applications` with status `pending`.
   - Admin approves the application to promote the user role to `specialist`.
   - Existing Learners can also submit an application to upgrade to `specialist`.

2. **Credentials & Artifacts**:
   - Hybrid mode: Supports uploading resume and certificate files (PDF/Image) stored on server + optional URL links (LinkedIn, portfolio, Credly).

3. **Learner Answers Visibility**:
   - Specialists have a review dashboard to inspect completed simulation sessions filtered by Scenario, Domain, or Score.
   - Learner identity is displayed via **Nickname** to protect email privacy.
   - Specialist views: TP/FP triage decision, discovered key findings, response actions executed, log query attempts, and final score.

4. **Analysis Threads (กระทู้) & Discussion**:
   - Authoring: Restricted to `specialist` and `admin` roles.
   - Scope: Can be linked directly to a `scenario_id` or written as general blue-team analysis.
   - Interaction: 2-level comment hierarchy (top-level comment + direct reply). All roles (`learner`, `specialist`, `admin`) can participate in discussions.

5. **Nickname**:
   - Mandatory for all users at registration.
   - Must be unique across the platform.
   - Serves as the public display name in community discussions and learner review records.

## Settled Decisions (Round 2)

6. **Admin Checkpoint & Rejection Handling**:
   - Rejection requires an Admin to enter an explanation note (`rejection_reason`).
   - The applicant sees the `rejected` status with the reason on their Profile.
   - The applicant can re-apply by updating their profile details and re-uploading documents without creating a new account.

7. **Artifact Storage & File Security**:
   - Resumes and certificates stored under protected storage `/uploads/applications/{application_id}/`.
   - Accessible only to Admins and the application owner via JWT-authenticated endpoint `GET /api/admin/applications/:id/files/:file_type`.
   - Prevent public static directory exposure and enforce UUID naming.

8. **Linking Scenario Results to Analysis Threads**:
   - `ScenarioResultPage` embeds a "Specialist Insights & Discussions" section below evaluation metrics.
   - Directly links to threads tagged with that `scenario_id` so learners can immediately review expert analysis and common mistakes.

9. **Role Badges & Thread Pinning**:
   - Visual badges next to Nickname: `[Specialist]`, `[Admin]`, `[Learner]`.
   - Thread authors (`specialist`) and `admin` can pin key takeaway comments to the top of the thread.

10. **In-App Notification Loop**:
    - Navbar includes an in-app notification indicator (bell) showing:
      - Specialist application approval / rejection status updates.
      - Replies to user comments in analysis threads.

## Settled Decisions (Round 3)

11. **Rich Content & Scenario Log Embedding**:
    - Markdown editor with syntax highlighting for KQL queries, syslog/JSON dumps.
    - Quick-embed widget allowing Specialists to inject scenario summaries (alert details, key findings checklist, expected actions) into their thread.

12. **Moderation & Permissions**:
    - Authors can edit and delete their own threads and comments.
    - Thread authors (Specialists) can hide or delete inappropriate comments on their threads.
    - Admins have master moderation privileges (edit, delete, pin, lock) across all community content.

13. **Existing Account Migration**:
    - Migration script backfills `nickname` using email prefix (with random suffix if duplicate).
    - Users can update their nickname anytime in their Profile.

14. **Helpful / Upvoting System**:
    - 1-upvote per user on threads and comments to highlight quality analyses.

## Settled Decisions (CI/CD & DevSecOps Pipeline)

15. **Zero-Cost Hosting Architecture**:
    - Frontend SPA: Cloudflare Pages (Free tier, fast edge CDN, unlimited bandwidth).
    - Backend Go API: Render.com (Free Web Service tier, Docker runtime).
    - Database: Neon Serverless PostgreSQL (Free tier with pgvector extension support).

16. **Pipeline Stages & DevSecOps Gates**:
    - **Trigger Gate**: PRs to `main` trigger CI only (Linting, DevSecOps scanning, Test Harness, Build). Direct push/merge to `main` triggers CD.
    - **DevSecOps Scans**: Gitleaks (secret sniffing) + `govulncheck` (Go CVEs) + `npm audit` (Frontend dependencies).
    - **Integration Verification**: GitHub Actions spins up `pgvector/pgvector:pg16` service container, initializes `init.sql`, runs `load_exams_to_db.py`, launches Go backend, and runs `test_integration.py` to assert exam 30-question distribution & zero-overlap integrity.

17. **Continuous Delivery & Cold-Start Optimization**:
    - **Backend Deploy**: Triggered via Render Deploy Hook Webhook upon green merge to `main`.
    - **Frontend Deploy**: Automated deploy to Cloudflare Pages.
    - **Keep-Alive Worker**: Scheduled cron every 14 minutes pings the health endpoint to prevent Render Free Tier container hibernation.

## Settled Decisions (Issue #1: Adaptive Scenario Playbook & Anti-Predictability Loop)

18. **Playbook Option Density & Balance**:
    - Every incident response phase (`containment`, `eradication`, `recovery`) MUST contain **3 to 4 options**:
      - **1–2 Correct Actions** (`is_correct: true`, `+5` points each).
      - **2 Contextual Plausible Distractors** (`is_correct: false`, `-2` to `-3` points each).
    - **Length & Tone Parity**: Distractor labels must match the technical specificity, sentence structure, and length of correct actions (referencing the scenario's `target_host`, `attacker_ip`, affected accounts, or services) rather than short, obviously absurd actions.
    - **Forbidden Legacy Distractors**: Hardcoded boilerplate distractors (`"Power off all domain controllers immediately"`, `"Reformat all network switches in the subnet"`, `"Disable MFA enforcement for affected users"`) are banned across all scenarios.

19. **Contextual Distractor Synthesis & Fallback Pool**:
    - **LLM Generation**: `aiMicroScenario` schema and prompt are expanded so the LLM generates contextual distractors and explanations per phase alongside correct actions.
    - **Domain-Aware Contextual Backfill**: If the LLM omits distractors or when `GenerateFallbackScenario` is invoked, a domain-and-context-interpolated distractor generator synthesizes realistic distractors dynamically parameterized with the scenario's `target_host` and `attacker_ip`.
    - **False Positive Alignment**: For False Positive (`is_true_positive: false`) scenarios, correct playbook steps represent non-destructive verification, alert tuning, and baseline documentation, while distractors represent premature host isolation, account lockouts, or destructive remediation.

20. **Deterministic Session-Scoped Option Shuffling**:
    - `sanitizePlaybookSteps(steps, seed)` deterministically shuffles the option slice within each phase (`containment`, `eradication`, `recovery`) using a hash seeded by `session_id + ":" + phase`.
    - Ensures correct answers never predictably appear at index 0, while guaranteeing order stability across browser refreshes (`GET /api/simulation/session` and `POST /api/simulation/start`).

21. **Validation Gate & Legacy Scenario Auto-Remediation**:
    - **Validation Gate (`ValidateScenarioCandidate`)**: Enforces that every phase has `>= 3` options, at least `1` correct option, at least `2` incorrect options, unique option labels, and zero banned boilerplate strings.
    - **Static Seed & DB Auto-Upgrade**: `scripts/generate_scenarios.py` and `scenarios_seed.json` are updated so all 15 static scenarios have 3–4 balanced options per phase; on backend startup or scenario load, any legacy DB scenarios containing < 3 options per phase or banned boilerplate labels are automatically upgraded with contextual distractors.

## Settled Decisions (Deployment Hardening & Container Security)

22. **Fail-Closed Secrets**:
    - `docker-compose.yml` no longer ships default credentials. `POSTGRES_PASSWORD`, `JWT_SECRET`, and `PGADMIN_DEFAULT_PASSWORD` use the `${VAR:?}` form, so Compose aborts instead of silently starting with `password`/`secret_jwt_key_default`.
    - `.env` is the single source of local secrets (git-ignored); `.env.example` documents every required key. `ENABLE_SWAGGER` defaults to `false`.

23. **Least-Privilege Containers**:
    - **Backend**: runs as `nobody` (`65534:65534`), `read_only: true` root FS with a `tmpfs /tmp`, `cap_drop: [ALL]`, and `no-new-privileges`. It binds `8080` (>1024) so no capability is required.
    - **All services**: `security_opt: no-new-privileges:true`, bounded `json-file` logs (10MB x 3), and `deploy.resources.limits` (CPU/memory) to contain runaway processes.

24. **Network Segmentation & Minimal Host Exposure**:
    - Two bridges: `frontend_net` (frontend + backend) and `backend_net` (backend + db + seed + pgadmin). The database is never on `frontend_net`.
    - The Postgres port is **not** published to the host; the backend and the one-shot `seed` container reach it over `backend_net`. The API (`8080`) and pgAdmin (`5050`) bind to `127.0.0.1` only; only the frontend (`80`) is exposed on all interfaces.

25. **Automated One-Shot Seeding & Health Gates**:
   - A `seed` service (Python 3.11-slim) runs `parse_exams.py` -> `load_exams_to_db.py` -> `generate_scenarios.py` -> `load_scenarios_to_db.py`, mounting the repo read-only (`./:/app:ro`) and writing ephemeral artifacts to `/work`.
   - Start order is gated by health/completion: `db (healthy)` -> `seed (completed successfully)` -> `backend (healthy)` -> `frontend`. pgAdmin is opt-in via `--profile tools`.

## Canonical Terms (Issue #11)

- **Evidence log (log หลักฐาน)**: a row in a scenario's `initial_logs` that proves one key finding; identified by its 0-based index in the original array.
- **Selected log (log ที่ถูกเลือก)**: a log the learner explicitly toggled on. It is a claim of relevance, not a TP/FP verdict.
- **Noise log (log ขยะ/ไม่เกี่ยว)**: a log not present in any key finding's evidence set. Selecting one is a false lead.
- **Finding credit (คะแนน finding)**: full finding points awarded when the selected set intersects that finding's authored evidence set. No partial credit inside a finding.
- **Evidence penalty (โทษเลือกผิด)**: `−2` per unique selected noise log.
- **Benign context log (log ยืนยันว่า benign)**: a change ticket, HR travel confirmation, scheduled maintenance, or authorized scanner range that proves a False Positive verdict.
- **Evidence mapping report (รายงาน mapping)**: the compact human-review brief produced during scenario evidence authoring.
- **Evidence selection (การเลือกหลักฐาน)**: the learner's click-to-select action in Detect & Analyze, persisted as `select_evidence` session actions.

## Settled Decisions (Issue #11: Detect & Analyze Findings Cannot Get Score)

26. **Root Cause**:
   - Findings were credited only when the learner's transient KQL-filtered view contained **all** of a finding's evidence indices. Seeing the right log but not querying every index produced 0.
   - `assign_evidence_indices()` distributed indices by positional chunking (`15..N-16`), not by what each log proves.

27. **New Scoring Unit**:
   - A finding is credited in full when the learner selects **any one** of its authored evidence logs.
   - Selecting multiple logs from the same finding does not double-credit.
   - No partial credit within a finding.

28. **Noise Penalty**:
   - `−2` per unique selected log that belongs to no finding's evidence set.
   - Deducted from the findings component only, floored at 0.
   - Attributed to `scenario.domain_id`; finding credit remains attributed to each `finding.domain_id`.

29. **Evidence Authoring**:
   - `evidence_log_indices` is authored, never positionally chunked.
   - No per-finding count cap; the count depends on the scenario. False Positive findings may need several logs to establish the benign explanation.
   - The union of all evidence sets must be ≤ 50% of `initial_logs`.
   - Overlap between findings is allowed freely; a shared log credits every finding it supports.
   - True Positive scenarios require at least one `malicious` verdict-supporting finding; False Positive scenarios require at least one `benign` verdict-supporting finding with a benign context log.

30. **Authoring Workflow**:
   - Static seeds: LLM drafts mappings → deterministic validation → one blocking user approval of a compact report → apply and seed.
   - Runtime AI scenarios: 1–4 findings; exact `evidence_log_messages`; backend maps messages to indices; False Positive cases get a synthesized benign context log if the LLM omits one.
   - Mapping JSON, report, and seed are committed; CI validates both mapping and seed.
   - See `workflows/scenario_evidence_authoring.md`.

31. **Selection Persistence & Audit**:
   - New `select_evidence` action type with `toggle` and `clear` payloads.
   - `POST /api/simulation/select-log` and `POST /api/simulation/select-log/clear`.
   - `GET /api/simulation/session` returns `selected_log_indices`; selections survive refresh and filter changes.
   - Submit replays server-recorded actions as the source of truth; client/server mismatch is logged, and the server wins.
   - Step-order allocation is serialized per session to avoid `(session_id, step_order)` collisions.

32. **Feedback & Payload Hygiene**:
   - No correctness feedback during selection; only selected state and count.
   - Learner payload exposes only `total_findings`; all evidence indices, finding IDs, and descriptions are removed.
   - KQL query history and query count are audit-only and never scored.

33. **TP/FP Independence**:
   - TP/FP classification remains a separate 20-point component.
   - Finding credit does not require a correct verdict; evidence identification and classification are measured separately.

34. **Result & Specialist Review**:
   - Result page shows found/missed findings, matched evidence rows, missed acceptable evidence, noise picks, and the `−2` penalty.
   - Specialist review shows selected logs, matched/missed findings, noise picks, and net findings points.
   - Completed sessions are immutable and retain their original rubric version (`rubric-v1`); new sessions use `rubric-v2-evidence-click`.

## Proposed / Deferred Loops

- **Missed-Finding Remediation Loop**: after a scenario, use the missed finding (not only the weakest domain) to select or generate the next scenario targeting that specific technique. Deferred; revisit after Issue #11 ships.




## Canonical Terms (Issue #26)

- **Theory Module (บทเรียนทฤษฎีรายโดเมน)**: the structured English curriculum document for one of the 5 CompTIA Security+ SY0-701 domains (`domain1`–`domain5`), stored under `theory/domain{1..5}_*.md` and seeded into PostgreSQL.
- **Theory Gate (เกตปลดล็อกการเรียนทฤษฎี)**: the two-stage progression gate where (1) completing the 30-question Pre-Test unlocks `/learn`, and (2) completing all 5 Theory Modules (`5/5`) unlocks starting Simulation Scenarios (`POST /api/simulation/start`).
- **Domain Theory Completion (การเรียนจบรายโดเมน)**: a persisted record in `user_theory_progress (user_id, domain_id, completed_at)` indicating a learner has completed a domain's Theory Module.
- **Recommended Focus Domain (โดเมนที่แนะนำให้เน้น)**: any domain where the learner's `proficiency_score < 70.0%` (or the lowest-scoring domain), highlighted on `/learn` and `/evaluation`.

## Settled Decisions (Issue #26: Learning Theory Hub)

35. **Role in the Learner Loop & Two-Stage Gate**:
   - Progression order: `Pre-Test (30 questions)` → unlocks `Learn (/learn)` → completing all `5/5` domains in `Learn` unlocks `Adaptive Simulation (/simulation)` → `Post-Test`.
   - Once unlocked after the Pre-Test, `/learn` remains permanently accessible at any time (via Navbar, `/evaluation`, and `/simulation/result/:id`).
   - `specialist` and `admin` roles can view `/learn` at any time without taking the Pre-Test.

36. **Content Structure, Language & Provenance**:
   - Written in **English** across 5 Markdown files in `theory/`:
     - `theory/domain1_security_concepts.md`
     - `theory/domain2_threats_vulnerabilities.md`
     - `theory/domain3_security_architecture.md`
     - `theory/domain4_security_operations.md`
     - `theory/domain5_security_management.md`
   - Combines **CompTIA Security+ (SY0-701) Core Theory** (for Pre/Post-test alignment) and **SOC Blue-Team Operational Theory** (SIEM/EDR telemetry & KQL indicators, MITRE ATT&CK mapping, TP vs. FP triage with benign context logs, and 3-phase Containment/Eradication/Recovery playbook selection).
   - Compiled from authoritative public references (CompTIA SY0-701 Objectives, NIST SP 800-53 / 800-61r2, MITRE ATT&CK, OWASP, Wikipedia) and registered in `docs/REFERENCES.md` (`R2`–`R5`) and `docs/references.bib` before seeding.

37. **Storage, Progress Tracking & Scoring Invariance**:
   - Seeded into PostgreSQL (`rag_documents`) via `scripts/load_theory_to_db.py` (wired into `docker-compose.yml` `seed` service) with embedded Go fallback.
   - Domain-level completion (`5/5` checkpoints via **"Mark Domain as Completed"**) persisted in `user_theory_progress`.
   - Displays learner's current `proficiency_score` per domain and flags weak domains (`< 70%`) as **Recommended Focus**, without directly altering `proficiency_score`.
   - Exposed in `GET /api/simulation/status` and `GET /api/analytics/research-summary` (`theory_completed`, `completed_theory_domains`, `theory_completed_at`).
   - See `workflows/learning_theory_hub.md`.

## Canonical Terms (Issue #30)

- **Domain Overview (ภาพรวมโดเมน)**: the 5 high-level curriculum summaries retained in `theory/domain{1..5}_*.md` (`rag_documents`), acting as informational landing pages and sub-topic roadmaps for each Security+ domain.
- **Theory Sub-Topic (หัวข้อย่อยตามแนว SY0-701)**: one of the **28 official CompTIA Security+ (SY0-701) objective modules** (`1.1`–`5.6`), stored under `theory/domain{1..5}/*.md`, embedded in Go, and seeded into `theory_subtopics`.
- **Formative Sample Questions (ข้อสอบตัวอย่างระหว่างเรียน)**: the **2 unused `multiple_choice` questions** locked per `(user_id, sub_topic_id)` in `user_theory_sample_questions` upon first viewing a Sub-topic, with immediate graded feedback, locked first attempt, and domain-level fallback (`is_fallback`) when a Sub-topic pool is exhausted.
- **Learn Seen Pool (กลุ่มข้อสอบที่เคยเห็นในบทเรียน)**: all `question_id`s assigned to a learner in `user_theory_sample_questions`, which are permanently excluded alongside `Pre-Test` questions when generating `StartPostTest` (`Zero-Overlap: Pre-Test ∪ Learn ∪ Post-Test = ∅`).

## Settled Decisions (Issue #30: Domain Overviews, Sub-Topics & Sample Questions)

38. **Exact 28-Sub-Topic Granularity & Stage 2 Gate**:
    - 1:1 alignment with CompTIA Security+ (SY0-701): Domain 1 (`1.1`–`1.4`), Domain 2 (`2.1`–`2.5`), Domain 3 (`3.1`–`3.4`), Domain 4 (`4.1`–`4.9`), Domain 5 (`5.1`–`5.6`) = **28 Sub-topics**.
    - Domain Overviews are informational only (no manual `"Mark Domain Completed"` button); completing all Sub-topics in a domain automatically marks the parent domain completed in `user_theory_progress`, and legacy `POST /api/learn/domains/:id/complete` rejects (`403 subtopics_incomplete`) until all child Sub-topics are done.
    - Stage 2 Gate (`POST /api/simulation/start`) requires **28/28 Sub-topics completed** in `user_theory_subtopic_progress` (pre-existing learner accounts must complete the 28 Sub-topics; `specialist`/`admin` keep preview access without writing Learner completion rows).

39. **Formative Sample Question Allocation, Fallback & Zero Overlap**:
    - All 540 `examination/` questions (`parsed_questions.json`) are classified into `questions.sub_topic_id` (`1.1`–`5.6`) and safely upserted via `scripts/load_exams_to_db.py` preserving existing `question_id` UUIDs.
    - Opening a Sub-topic locks 2 unused questions for `(user_id, sub_topic_id)` excluding `Pre-Test ∪ Learn Seen`; if fewer than 2 remain in `sub_topic_id`, remaining slots draw from the parent `domain_id` (`is_fallback = true`). `UNIQUE(user_id, question_id)` prevents assigning the same question twice.
    - Submitting an answer immediately grades, reveals `explanation` + `correct_answer`, and locks the first submitted attempt (`submitted_answer`, `is_correct`) without altering `user_skill_profiles.proficiency_score` (`ADR-0004`).
    - Attempting both (`2/2`) sample questions unlocks `"Mark Sub-topic as Completed"` regardless of whether the answers were right or wrong.
    - `StartPostTest` excludes **both** `Pre-Test` questions and all rows in `user_theory_sample_questions` for that user.

40. **Web-Only Trustworthy Sourcing, UI Tree & Research Analytics**:
    - Sub-topic prose draws strictly from trustworthy public websites (Wikipedia, NIST, CISA, MITRE ATT&CK, OWASP, CMU ISO, Stanford UIT, Microsoft Learn — no textbooks) with clickable `https://` links and registration in `docs/REFERENCES.md` + `docs/references.bib`.
    - `/learn` uses an expandable **Nested Sidebar Tree** with deep-linking (`/learn?domain=domain1&topic=1.2`) and `Previous / Next Sub-topic` navigation.
    - `GET /api/analytics/research-summary` exposes `learn_subtopic_telemetry` (`completed_subtopics_count`, `sample_questions_assigned`, `sample_questions_attempted`, `sample_questions_correct`, `sample_accuracy_percent`, and `domain_breakdown`).
    - See `workflows/learning_subtopics_sample_questions.md`.


## Canonical Terms (Issue #25)

- **Incident Event Chain (ชุดล็อกเหตุการณ์หลัก)**: the **4 to 8 contextual telemetry log entries** (`incident_logs[]`) generated for a specific scenario's narrative, replacing the legacy hardcoded 5-row block (`firewall` → `edr` → `ids` → `web_app` → `siem_correlator` `[CORR-9901]`).
- **Environment Noise Pack (ชุดล็อกพื้นหลังตามสภาพแวดล้อม)**: a domain/archetype-matched generator producing diverse operational background telemetry (`identity_directory`, `endpoint_workstation`, `cloud_infrastructure`, `network_perimeter`, `application_data`, `governance_itsm`) without repetitive identical `for-loop` messages.
- **Decoy Warning Log (ล็อกแจ้งเตือนตัวหลอกที่ไม่มีพิษภัย)**: a non-evidence background noise log carrying `warning` or `medium` severity (e.g., transient auth retry, health-check timeout, routine scanner block, certificate expiry notice) included (`2–4` per scenario) so learners cannot solve Detect & Analyze merely by filtering `High/Critical` or `Warning`.
- **Chronological Interleaving (การคละลำดับเวลาตามจริง)**: dispersing the scenario's Incident Event Chain across a variable-length (`28–46` rows) timeline with background noise before, between, and after key events, eliminating the fixed `15..19` middle-block sandwich.
- **Scenario Archetype & Briefing Style (ต้นแบบสถานการณ์และสไตล์การบรีฟเคส)**: the combination of a CompTIA SY0-701 Sub-topic (`1.1`–`5.6`), an operational incident archetype, and one of 5 SOC briefing formats (`siem_escalation_ticket`, `shift_handover_brief`, `threat_hunting_lead`, `helpdesk_user_report`, `cloud_guardrail_alert`) rotated across a learner's sessions.
- **Context-Aware SIEM Shortcuts (ปุ่มลัด SIEM ตามบริบทโจทย์)**: dynamic investigation filter chips on `SimulationPage.tsx` derived from the scenario's actual target host, actor IP/user, and primary telemetry sources rather than `initial_logs[0].host` or hardcoded `Firewall Logs`.

## Settled Decisions (Issue #25: Scenario Telemetry, Archetype & Briefing Style Diversity)

41. **Multi-Event AI Incident Chain & Contextual Noise Synthesis (Hybrid)**:
    - `aiMicroScenario` (`services/llm_service.go`) is expanded with `incident_logs` (`4–8` structured log events `{source, severity, host, src_ip, dst_ip, user, message}`), `sub_topic_id`, `archetype`, and `briefing_style`, while retaining `attack_log_message` fallback compatibility for legacy unit tests.
    - The hardcoded 5-log block (`Perimeter Firewall: Connection request initiated...`, `IDS Alert: Malicious attack payload signature matched...`, `HTTP 500 Internal Server Error...`, `SIEM Alert Rule [CORR-9901]...`) and the fixed 45-log Kerberos/Routine sandwich in `buildScenarioLogs` (`services/scenario_evidence.go`) are retired.
    - `GenerateFallbackScenario` uses multi-event, domain-distinct incident chains rather than the legacy 5-row wrapper.

42. **Variable Log Count, Multi-Severity Decoy Noise & Chronological Interleaving**:
    - Total log count per scenario varies deterministically in the range **28–46 logs** (never fixed at 45).
    - Background noise is synthesized from 6 environment-matched Noise Packs with unique messages and realistic host/IP/user variety (no `for-loop` repeating the exact same message 15–25 times).
    - Every scenario includes **2–4 Decoy Warning/Medium noise logs** that are not part of any finding's evidence set, alongside informational/warning/high/critical incident logs, preventing severity-only clicking shortcuts.
    - Incident events are interleaved chronologically across the log array (with noise separating multi-stage events) rather than clustered contiguously at indices `15..19`, and `evidence_log_indices` are resolved after final timeline ordering.

43. **Sub-Topic / Archetype Rotation, History Exclusion & Controlled TP/FP Cadence**:
    - Before calling `GenerateLLMScenario`, the backend inspects the learner's recent `simulation_sessions` (titles, hosts, IPs, sub-topics, and verdicts) to select the next unvisited (or least-visited) SY0-701 Sub-topic (`1.1`–`5.6`) within the weakest domain and a matching Scenario Archetype + Briefing Style.
    - Recent scenario titles, hosts, and IPs are passed into the LLM prompt's exclusion list to prevent consecutive plot/entity repetition.
    - The backend deterministically targets a **~70% True Positive / ~30% False Positive cadence** (injecting a False Positive target roughly every 3rd–4th scenario and preventing >2 consecutive False Positives) and passes `target_is_true_positive` to the LLM prompt.

44. **Varied Narrative Briefing Styles & Dynamic SIEM Shortcuts**:
    - Replaces the uniform `INVESTIGATION CLUES:\n- Target Host: ...\n- Suspected Attacker IP: ...\n- Alert Vector: ...` footer with 5 realistic SOC briefing styles (`siem_escalation_ticket`, `shift_handover_brief`, `threat_hunting_lead`, `helpdesk_user_report`, `cloud_guardrail_alert`).
    - Fixes the `SimulationPage.tsx` `Host:` shortcut bug (which grabbed `initial_logs[0].host` = `WS-WORKSTATION1`) and replaces static `Firewall Logs` / `High Severity Alerts` buttons with 4 dynamic, context-aware shortcuts derived from the scenario's primary entities (`host`, `ip` or `user`, primary `source`, and relevant `severity`).

45. **Static Seed Re-Authoring, Anti-Repetition Gate & Legacy DB Archival**:
    - All 15 static scenarios in `scripts/generate_scenarios.py` are upgraded with interleaved timelines, diverse multi-source/multi-severity background noise (`28–46` rows), and zero repetitive `for-loop` message blocks; `scripts/evidence_mapping.json`, `scripts/evidence_mapping_report.md`, and `scenarios_seed.json` are updated in lockstep.
    - Both `scripts/validate_evidence_mapping.py` and `services.ValidateScenarioCandidate` enforce anti-repetition rules: banning legacy boilerplate log strings (`SIEM Alert Rule [CORR-9901]`, `Routine network telemetry event `, `Kerberos ticket TGT requested for user account user`) and capping identical `message` repetition (`<= 3` occurrences per scenario).
    - On startup (`EnsureScenarioEvidenceQualityFromSeed`), active non-seed scenarios in PostgreSQL that still contain the legacy `CORR-9901` / 45-log sandwich boilerplate are automatically marked `status = 'archived'` without altering completed `simulation_sessions` or `scenario_snapshots`.
    - See `workflows/scenario_telemetry_and_style_diversity.md`.

## Canonical Terms (Issue #39)

- **UI Locale (`en` / `th`) (ภาษาแสดงผลของระบบ)**: The user's active interface language (`en` default, `th` supported, extensible via locale codes) synced across `localStorage` (`cybersim_lang`) and `users.preferred_language`, without changing URL paths.
- **English-Only Realism Invariant (ข้อกำหนดคงภาษาอังกฤษเพื่อความสมจริง)**: The hard rule that CompTIA Security+ assessment items (Pre-Test, Post-Test, and `/learn` Formative Sample Questions), Simulation `initial_logs`, KQL syntax, IOCs, and MITRE ATT&CK IDs MUST remain 100% English (zero Thai Unicode `\u0E00–\u0E7F`) regardless of active UI Locale.
- **Hybrid Bilingual Terminology (คำศัพท์เทคนิคไทยควบคู่อังกฤษ)**: Thai prose localization style that retains standard CompTIA Security+ and SOC technical terms/acronyms (`SIEM`, `KQL`, `True Positive`, `False Positive`, `Containment`, `Eradication`, `Recovery`, `MITRE ATT&CK`) alongside natural Thai explanations.
- **Scenario Translation Payload (`translations.th`) (ข้อมูลคำแปลสถานการณ์สองภาษา)**: The structured JSONB translation map stored alongside canonical English fields in `scenarios` and immutable `scenario_snapshots`, covering `title`, `description`, `tp_fp_explanation`, `playbook_steps[action_id]`, and `findings[finding_id]` (sanitized pre-submission to prevent answer leaks).
- **Theory Translation Mirror (`theory/th/` & `theory_translations`) (คลังบทเรียนทฤษฎีภาษาไทยคู่ขนาน)**: The 33 Thai Markdown files mirroring `theory/` (5 Domain Overviews + 28 Sub-topics), embedded in Go and seeded into the dedicated `theory_translations` table so `rag_documents` vector embeddings remain untouched.
- **Additive Localization Contract (สัญญา API แบบเพิ่มฟิลด์ไม่กระทบของเดิม)**: Adding `code` + `params` to `dto.ErrorResponse` and `template_key` + `template_params` to `user_notifications` while keeping English `error`/`title`/`message` intact as backward-compatible fallbacks.

## Settled Decisions (Issue #39: Bilingual Language Switching & Localization)

46. **Locales, Strict Content Boundaries & Terminology**:
    - Supports `en` (default) and `th` with zero URL prefix changes (`/learn`, `/simulation` stay unchanged).
    - **Translated (`en`/`th`)**: Frontend UI chrome (all 16 pages & shared components), 33 Learning Theory Markdown files (5 Domain Overviews + 28 Sub-topics), Simulation Scenario non-log fields (Title, Narrative/Briefing, Playbook Options, Findings, Explanations across static & AI scenarios), API Errors, and In-App Notifications.
    - **Strictly English-Only**: Pre-Test, Post-Test, `/learn` Formative Sample Questions, Simulation `initial_logs`, KQL syntax/queries, IOCs, and MITRE IDs — accompanied by a subtle explanatory info notice when `locale === "th"`.
    - **Author-Language Preserved**: Analysis Threads, Comments, and Admin free-text rejection reasons are never auto-translated.
    - Uses Hybrid Bilingual Terminology (Thai prose + standard English CompTIA/SOC terms) and Gregorian (ค.ศ.) Thai dates (`th-TH-u-ca-gregory`) for UI timestamps while keeping SIEM timestamps RFC3339/ISO.

47. **Preference Persistence, Switcher UX & Zero-Dependency Frontend i18n**:
    - Persisted in `localStorage` (`cybersim_lang`) + `users.preferred_language VARCHAR(10) NOT NULL DEFAULT 'en'`.
    - Register inherits guest `localStorage` locale; Login adopts DB `users.preferred_language`; explicit toggle while logged in updates `localStorage` optimistically and persists via `PUT /api/user/language`.
    - Compact `EN | TH` toggle in Top Navbar on every route + synced selector on ProfilePage; switches instantly without reload and preserves all active Exam, Simulation, Learn, and Discussion state.
    - Zero-dependency typed TS dictionaries (`frontend/src/i18n/en.ts`, `th.ts`) enforced at compile time via `tsc -b`, paired with `IBM Plex Sans Thai` + `Geist` (`font-sans`) while keeping `Geist Mono` (`font-mono`) for SIEM/KQL.

48. **Multilingual Theory, Bilingual Single-Call AI Scenarios & Additive Backend Contracts**:
    - 33 Thai theory files live in `theory/th/`, embedded via `//go:embed`, validated & seeded into `theory_translations` (`entity_type`, `entity_id`, `locale`, `title`, `content`), and delivered via `GET /api/learn/domains?lang=` and `GET /api/learn/subtopics/:id?lang=`.
    - 15 static scenario translations live in `scripts/scenario_translations_th.json` merged into `scenarios_seed.json` without touching `initial_logs` or `evidence_mapping.json`.
    - Runtime AI scenarios use **Bilingual Single-Call** generation (`en` + `th` non-log fields, EN-only `incident_logs`) stored in `scenarios.translations` and immutable `scenario_snapshots`, delivered inline on Simulation/Result/Specialist Review endpoints for 0 ms toggling (with strict pre-submission sanitization omitting `tp_fp_explanation`, `findings`, and playbook `explanation`); `buildInvestigationShortcuts` always consumes canonical EN `title`/`description`.
    - `ValidateScenarioCandidate` enforces **Strict Reject & Fallback** if `initial_logs` contain Thai Unicode or `translations.th` is incomplete; `EnsureScenarioEvidenceQualityFromSeed` archives legacy active non-seed AI scenarios missing valid `translations.th` on startup.
    - Backend errors add `code` + `params` (preserving EN `error`); `user_notifications` adds `template_key` + `template_params` (preserving EN `title`/`message`).

49. **Push-Right Translation Checkpoint & 3-Gate CI Verification**:
    - Initial static translation uses **1 push-right Human Review Checkpoint**: author Pilot Batch (Domain 1 Theory [5 files] + 3 sample Static Scenarios) and present a compact Brief for tone/glossary approval before scaling to Domains 2–5 (28 files) and remaining 12 Static Scenarios.
    - Full 3-gate CI verification: (1) Frontend `tsc -b` + dictionary key/`{{param}}` parity check, (2) 33 TH theory files + 15 static seeds `translations.th` completeness check, (3) Go & Python strict English-only invariant tests (zero `\u0E00–\u0E7F` in exams, sample questions, and `initial_logs`).
    - See `workflows/language_switching_and_localization.md`.

## Canonical Terms (Scenario Storytelling Narrative)

- **4-Beat Incident Narrative (`story`)**: Structured narrative metadata (`role_context`, `current_activity`, `what_happened`, `potential_impact`) stored under `translations.{en,th}.story` inside existing JSONB without altering PostgreSQL DDL.
- **Friendly Guided Prose (ภาษาเล่าเรื่องที่เข้าใจง่าย)**: Explaining specialized components inline in plain terms while retaining 2–3 canonical English entities (`Host`, `User`, `IP`) so `siemShortcuts.ts` extracts SIEM shortcuts identically and removing abrupt analyst tool commands from the story.
- **Balanced Dual-Stakes Impact (ผลกระทบสมดุลสองด้าน)**: Conditional Beat 4 framing describing both security/operational harm if malicious *and* business disruption if legitimate work is mistakenly blocked, preventing True Positive / False Positive spoilers.

## Settled Decisions (Scenario Storytelling Narrative — `/loop-me` Q1–Q13)

50. **SOC Analyst Persona, Second-Person Voice & Smooth 3-Paragraph Flow**:
    - Every scenario frames the learner as an organizational **SOC Analyst (`นักวิเคราะห์ SOC`)** in second-person voice (`"You..."` / `"คุณ..."`), rotating workplace duty and trigger scene across all 5 `BriefingStyles`.
    - Structured `story` (4 beats) composes cleanly into **3 short badge-free paragraphs** (`[role_context + current_activity]\n\n[what_happened]\n\n[potential_impact]`) in both canonical `description` and `translations.th.description`.
    - UI displays spaced narrative paragraphs cleanly with zero step tags, numbered beat headers, or spoiler hints.

51. **Zero-DDL Coverage Across AI, Fallback, 15 Seeds & Lazy Legacy Local Upgrade**:
    - Stored inside existing `scenarios.translations.{en,th}.story` JSONB (`init.sql` unchanged).
    - Upgraded uniformly across runtime AI prompts, `GenerateFallbackScenario`, all 15 static seeds (`scripts/generate_scenarios.py`, `scripts/scenario_translations_th.json`, keeping `evidence_mapping.json` SHA-256 hashes valid), and lazy on-demand `UpgradeScenarioStoryBilingual` when existing local sessions/snapshots lack `translations.{en,th}.story` (overlaying narrative only onto legacy snapshots without altering `initial_logs`, `playbook_steps`, or scoring, failing open if `LLM_API_KEY` is unset).
    - See `workflows/scenario_storytelling_narrative.md`.

## Canonical Terms (Issue #38: UI Typography & Readability)

- **Semantic Typography Scale (สเกลตัวอักษรตามบทบาท)**: Role-based `rem` font-size hierarchy across the frontend (`text-base` 16px primary reading prose, `text-sm` 14px standard UI/controls, `text-log` 13px / `0.8125rem` dense SIEM logs & code, `text-xs` 12px absolute hard floor).
- **Hard Floor (`text-xs` / 12px / `0.75rem`)**: Minimum permissible font size anywhere in `frontend/src/`; all `text-[8px]`–`text-[11px]` and arbitrary `px` font-size classes are banned.
- **SIEM Log Token (`text-log`)**: Named Tailwind `rem` fontSize token (`0.8125rem`, line-height `1.5`) giving `LogTable`, code blocks, and evidence snippets readable compact density while scaling cleanly with browser zoom.
- **Automated Typography Guard (`frontend/tests/typography.test.ts`)**: Static unit test run in `npm test` and GitHub Actions CI that fails builds introducing arbitrary `text-[...px]`, sub-`0.75rem` font sizes, invalid `text-graphite-550`, or missing Thai monospace fallback / `text-log` token.

## Settled Decisions (Issue #38: App-Wide UI Typography & Readability — `/loop-me` Q1–Q12)

52. **App-Wide Semantic Typography Scale & `rem`-Only Architecture**:
    - Refactors all 16 pages and 10 shared components to the Balanced Modern Web Scale (`16px` reading prose, `14px` UI/controls, `13px` `text-log` SIEM telemetry/code, `12px` `text-xs` hard floor) with zero user font-size switcher in Navbar (native browser zoom preserved via 100% `rem` units).
    - Adds `fontSize.log: ['0.8125rem', { lineHeight: '1.5' }]` and appends `"IBM Plex Sans Thai"` fallback to `fontFamily.mono` in `frontend/tailwind.config.js`; sets `body` default to `text-base leading-relaxed` in `frontend/src/index.css`.
    - Keeps unified scale across `EN` and `TH` (no layout jump on toggle) with Thai-friendly `leading-relaxed` / `leading-snug`.

53. **Targeted Anti-Truncation, Contrast Hygiene & CI Typography Guard**:
    - Applies targeted layout polish where larger fonts could clip or crowd: un-truncates long domain names in `DomainBreakdown` (`leading-snug` wrap), preserves single-row Navbar at `>= 1280px` across all roles (`EN`/`TH`), sizes checkboxes/icons proportionally (`h-4 w-4`), and increases `LogTable` scroll height (`max-h-[560px]`).
    - Fixes invalid `text-graphite-550` (`LandingPage.tsx`) and lifts readable muted/hint copy from `text-graphite-500` → `text-graphite-400`.
    - Enforces regressions via `frontend/tests/typography.test.ts` wired into `npm test` & `.github/workflows/ci.yml`, with 1 Push-Right Visual Review Checkpoint (Before/After screenshots in `EN` & `TH` on 5 flagship screens) before closing Issue #38.
    - See `workflows/ui_typography_readability.md`.

## Canonical Terms (Issue #14: Post-Exam Q&A Review & Learning Alignment)

- **Exam Q&A Review (`/exams/review/:sessionId`)**: Dedicated, bookmarkable, refresh-safe post-completion review page for both Pre-Test and Post-Test showing overall score, domain scores, structured explanations, and direct Learning Hub links.
- **Smart Expand (กางเฉพาะข้อผิด/เว้นว่างอัตโนมัติ)**: Default card state on `ExamReviewPage` where `Incorrect` and `Unanswered` cards open automatically for immediate study while `Correct` cards start collapsed to 1-line summaries (toggleable individually or via `Expand All / Collapse All`).
- **Distractor Breakdown (การแยกอธิบายตัวเลือกที่ผิด)**: Deterministic client-side parsing of the 540/540 uniform `explanation` format into `Why <Correct> is Correct` + per-option incorrect rationales, pinning and highlighting the learner's mistaken pick (`Your pick`) first (with graceful raw fallback).
- **Pre→Post Learning Gain Card (การ์ดพัฒนาการ Pre→Post)**: Comparison banner shown on completed Post-Test reviews comparing overall % and all 5 Security Domains against the learner's latest completed Pre-Test (`ORDER BY completed_at DESC LIMIT 1`, aligned with `GetResearchSummary`) while strictly preserving `user_skill_profiles` Proficiency Invariance.
- **Explicit Exam Finalization (`POST /api/exams/sessions/:sessionId/finalize`)**: Idempotent completion endpoint that marks blank answers as `unanswered` (`user_answer = ""`, `is_correct = false`), records real `time_spent_seconds`, transitions the session to `completed`, and supports both confirmed partial submission and single-shot `00:00:00` auto-finalize.

## Settled Decisions (Issue #14: Post-Exam Q&A Review — `/loop-me` Q1–Q10)

54. **Dedicated Review Route, Revisit Entry Points & Strict Completion Guard (Zero-DDL)**:
    - Completing either Pre-Test or Post-Test redirects immediately to `/exams/review/:sessionId`; persistent revisit links live on `/evaluation` ("Exam Answer Reviews" card) and `/profile` ("Exam History & Reviews" section).
    - Backend adds `POST /api/exams/sessions/:sessionId/finalize`, `GET /api/exams/history`, and `GET /api/exams/sessions/:sessionId/review` with zero DB schema changes (`init.sql` untouched).
    - Strict access guard: learners can view only their own `completed` sessions (`403 EXAM_NOT_COMPLETED` for `in_progress`, `404` for foreign/missing), ensuring zero answer leakage.

55. **Learning-Aligned Review UX, Structured Explanations & Post-Test Gain**:
    - Default view: `All` filter + `Grouped by Security Domain` (`domain1`–`domain5`) + **Smart Expand** (`Incorrect`/`Unanswered` expanded, `Correct` collapsed), with toggle to `Exam Order (1–30)`, status & domain filters, and a color-coded `01–30` Jump Grid.
    - Deterministic `parseExamExplanation` utility splits explanations into main rationale + per-option distractor notes (pinning the learner's wrong pick with a `Your pick` badge) and every card deep-links directly to `/learn?domain=<id>&topic=<sub_topic_id>`.
    - Post-Test review renders an Overall + 5-Domain Pre→Post Learning Gain card against the latest completed Pre-Test; `FinalizeExamSession` computes `domain_scores` for both `pre` and `post` while keeping `user_skill_profiles` untouched on `post` (Proficiency Invariance).

56. **Real Time Tracking, Timeout Auto-Finalize & Visual Checkpoint**:
    - `ExamPage` records real `time_spent_seconds` and performs a single-shot auto-submit + finalize when the 30-minute timer reaches `00:00:00`, routing cleanly to `/exams/review/:sessionId`.
    - Verified via Go unit tests, Vitest parser/i18n/typography suites, `scripts/test_integration.py`, and 1 Push-Right Visual Review Checkpoint (EN/TH screenshots of Pre-Test Review, Post-Test Review + Gain Card, `/evaluation`, and `/profile`) before closing Issue #14.
    - See `workflows/exam_qa_review.md`.

## Canonical Terms (Issue #13: Post-Test Evaluation Questionnaire & Paper-Ready Statistics)

- **Post-Test Evaluation Questionnaire (`/questionnaire`)**: The bilingual (`EN`/`TH`) 3-step subjective evaluation completed once per `learner` after finishing the 30-question Post-Test, combining **CSUQ v3 (16 items)**, **Raw NASA-TLX (6 dimensions)**, and **3 optional qualitative impression prompts**, persisted into the existing `evaluation_metrics` table (Zero-DDL).
- **CSUQ v3 Ascending Scale (`1–7`, Higher = Better + `N/A`)**: Standardized 16-item usability instrument (`[R8]` Lewis, 1995; 2018) scored `1 = Strongly Disagree` → `7 = Strongly Agree` across `SYSUSE` (`Q1–Q6`), `INFOQUAL` (`Q7–Q12`), `INTERQUAL` (`Q13–Q15`), and `OVERALL` (`Q1–Q16`), excluding `N/A` items from subscale means while forbidding all-16 `N/A`.
- **Raw NASA-TLX with Polarity Normalization (RTLX `0–100`, step `5`)**: Unweighted 6-dimension cognitive workload instrument (`[R9]` Hart & Staveland, 1988; Hart, 2006); UI renders `Performance` intuitively (`0 = Failure` → `100 = Perfect`) while the backend stores both `performance_rating` and inverted `performance_workload = 100 - performance_rating` to compute `overall_workload = mean(6 workloads)`.
- **Server Auto-Snapshot (`evaluation_metrics`)**: Authoritative server-side capture of latest completed `pre_score`, `post_score`, `improvement_pct = post - pre`, and `user_skill_profiles` (`skill_gap_summary`) executed inside a `pg_advisory_xact_lock` transaction on submission so client scores are never trusted and duplicate rows per user are prevented without schema changes.
- **Paper-Ready Statistical Report (`/admin/evaluations/statistics`)**: Admin-only publication workbench powered by a pure-Go statistical engine computing descriptive stats (`n`, `M`, `SD`, Student-$t$ `95% CI`, `Median`, `IQR`, `Min–Max`), **Cronbach's $\alpha$**, **Paired $t$-test + Cohen's $d_z$**, **Wilcoxon signed-rank + $r_{rb}$**, and **Spearman $\rho$**, paired with `Copy LaTeX (IEEEtran)`, `Copy Markdown`, an Auto-Generated Academic Results Paragraph (`EN` default / `TH` thesis option), a bilingual Methodology & Formula Guide, Print/PDF mode, and Small-$n$ Guardrails (`n < 2/3/5/30`).

## Settled Decisions (Issue #13: Post-Test Evaluation Questionnaire & Paper Statistics — `/loop-me` Q1–Q16)

57. **Standard Research Bundle, Non-Blocking Flow & Zero-DDL Server Snapshot**:
    - Uses **CSUQ v3 (16 items, ascending `1–7` + `N/A`) + Raw NASA-TLX (6 dims, `0–100` step `5`, UI `Performance` inverted server-side) + 3 Optional Qualitative Impression Prompts** (stored as structured JSONB and readable sectioned `notes TEXT`), bilingual (`EN`/`TH`) with `localStorage` auto-draft persistence.
    - Finishing Post-Test still routes to `/exams/review/:sessionId` with a prominent non-blocking CTA banner to `/questionnaire` (plus persistent reminders on `/evaluation` and `/profile` until submitted).
    - Strictly 1 submission per `learner` gated on having a completed Post-Test (`403` before Post-Test, `409` on duplicate via `pg_advisory_xact_lock`); `specialist`/`admin` see interactive Preview Mode only; Zero-DDL using existing `evaluation_metrics` with server auto-snapshot + additive fields on `GET /api/analytics/research-summary`.
    - Registers `R8` (CSUQ v3 — Lewis, 1995; 2018) and `R9` (NASA-TLX / RTLX — Hart & Staveland, 1988; Hart, 2006) in `docs/REFERENCES.md` and `docs/references.bib`.

58. **Admin Evaluations Dashboard, Paper-Ready Statistics & Verification**:
    - Adds shared `AdminPortalTabs` (`Specialist Applications` | `Post-Test Evaluations` | `Paper Statistics`) across `/admin/specialists`, `/admin/evaluations`, and `/admin/evaluations/statistics` with zero Top Navbar bloat (keeping Issue #15 scoped strictly to technical NFR benchmarks).
    - `/admin/evaluations` provides KPI cards, Recharts CSUQ & NASA-TLX bar charts, a pseudonymized response table (`P-XXXXXXXX` + `nickname`, expandable qualitative notes), and UTF-8 BOM CSV (with formula-injection neutralization) + JSON export.
    - `/admin/evaluations/statistics` provides the full pure-Go IEEE statistical suite (`Descriptive + 95% CI`, `Cronbach's α`, `Paired t-test + Cohen's d_z`, `Wilcoxon + r_rb`, `Spearman ρ`), `Copy LaTeX (IEEEtran)` & `Copy Markdown`, Auto-Generated Academic Results Paragraph (`EN` default + `TH` thesis toggle), bilingual Statistical Methodology & Formula Guide, `@media print` PDF layout, and strict Small-$n$ Guardrails (`n < 2/3/5`, Pilot Caveat when `n < 30`).
    - Verified via Go unit tests (including SciPy/textbook-checked math), Node frontend tests (questionnaire, paper generators, i18n parity, typography guard), OpenAPI Swagger sync, `scripts/test_integration.py`, and 1 Push-Right Visual Review Checkpoint (EN & TH screenshots) before closing Issue #13.
    - See `workflows/post_test_questionnaire.md`.

## Canonical Terms (Issue #15: System-Level NFR Evaluation Portal)

- **NFR Evaluation Workbench (`/admin/nfr`)**: The Admin-only 4th tab inside `AdminPortalTabs` evaluating the platform across all **10 ISO/IEC 25010 (`[R10]`) dimensions** (`Performance`, `Availability`, `Scalability`, `Reliability`, `Security`, `Data Integrity`, `Reproducibility`, `Usability`, `Maintainability`, `Safety`), strictly separated from Learner subjective surveys (Issue #13) while bridging live CSUQ/NASA-TLX scores into `Usability`.
- **3-Layer Hybrid NFR Measurement (การวัดผล NFR จริง 3 ชั้น)**: Combines (1) Passive Runtime Telemetry (bounded in-memory ring buffer + LLM attempt/latency recorder + DB-backed `/api/health`), (2) Live DB/Security/Safety/Usability Audit Probes, and (3) Reproducible Concurrency & CI Benchmarks (Safe In-App Probe + `scripts/run_nfr_benchmark.py` / UI JSON Import).
- **NFR Rubric (`nfr-rubric-v1`)**: The canonical numeric `Pass` / `Warn` / `Fail` cutoff ruleset with explicit `not_measured` and `insufficient_data` states (never masquerading as fake pass or fail) and Transparent Separate Rollup (`overall_status`: `fail` → `partial_pending` → `pass_with_warnings` → `all_passed`, `measured_pass_rate = passed / measured`).
- **NFR Evaluation Run (`nfr_evaluation_runs`)**: An immutable PostgreSQL snapshot storing a complete `NFRReportResponse` JSONB payload (`live_snapshot`, `in_app_probe`, `cli_benchmark`, or `imported_json`) for Run History selection, side-by-side Baseline Delta Comparison, and reproducible Paper/Thesis exports across server restarts.
- **Internal Probe Telemetry Isolation (การแยกทราฟฟิกทดสอบออกจาก Telemetry จริง)**: Per-process secret header (`X-SOC-Internal-NFR-Probe`) injected exclusively by in-process `httptest` Security and Safe Concurrency Probes so synthetic admin audit traffic never pollutes real user HTTP latency/availability metrics.

## Settled Decisions (Issue #15: System-Level NFR Evaluation — `/loop-me` Q1–Q16)

59. **10-Dimension ISO/IEC 25010 Matrix, 3-Layer Measurement & Single-Table Persistence**:
    - Evaluates all 10 advisor/ISO/IEC 25010 dimensions (`Performance`, `Availability`, `Scalability`, `Reliability`, `Security`, `Data Integrity`, `Reproducibility`, `Usability`, `Maintainability`, `Safety`) and registers ISO/IEC 25010:2023/2011 as permanent reference **`[R10]`** in `docs/REFERENCES.md` & `docs/references.bib`.
    - Passive HTTP telemetry (`10,000`-sample bounded ring buffer, `c.FullPath()` route normalization, separating `non_llm_api` vs `POST /api/simulation/start`, zero PII) + LLM call recorder run in memory with zero per-request DB write overhead (Render/Neon free-tier friendly); `GET /api/health` upgraded to run a real 2s PostgreSQL `SELECT 1` ping (`200 healthy` / `503 degraded`).
    - Adds 1 PostgreSQL table `nfr_evaluation_runs` (`init.sql` + idempotent `models/migrate.go`) to store immutable evaluation snapshots (`live_snapshot`, `in_app_probe`, `cli_benchmark`, `imported_json`), enabling Run History, Baseline Delta Comparison, per-run export, and test-run deletion (`DELETE /api/admin/nfr/runs/:runId`).

60. **Dual-Mode Benchmarks, Probe Safety, Telemetry Isolation & Strict Admin RBAC**:
    - Mounted exclusively as the 4th tab in `AdminPortalTabs` (`/admin/nfr`, zero Top Navbar changes) and under `/api/admin/nfr/*` protected by `AuthMiddleware() + RequireAdmin()` (`403` for `learner`/`specialist`), enforcing a strict **Zero-Secret Exposure Rule** (boolean posture checks only, never leaking secrets/DSNs/keys).
    - **Scalability** supports both a Safe In-App Concurrency Probe (`POST /api/admin/nfr/probe/scalability`, presets `5/50`, `10/100`, `20/200`, hard-capped at `20` workers / `200` read-only requests / `15s` + mutex `409`) and external CLI `scripts/run_nfr_benchmark.py` (`10/25/50` concurrent users + optional CI/test/coverage & security scan collector supporting `--push` and `--out` + UI `"Import Benchmark / CI JSON"` upload `<= 1 MB`).
    - **Security** runs a read-only in-process `httptest` Auth/RBAC/Input probe (6 checks) + 6 runtime posture checks; **Safety** runs live DB checks (English-only invariant, zero secret leaks in snapshots, zero banned boilerplate, evidence `<= 50%`); **Usability** bridges live `#13` CSUQ/NASA-TLX scores + objective completion metrics; all in-process probes are excluded from live passive telemetry via an internal per-process secret header, and Admins can cleanly reset the in-memory telemetry window (`POST /api/admin/nfr/telemetry/reset`).

61. **Bilingual Single-Page Report, Recharts Visualizations, Paper Export Suite & Checkpoint**:
    - `/admin/nfr` uses a 6-section print-friendly single-page layout (`rem`-only typography, `EN`/`TH` chrome with English technical identifiers): Control & Run Bar → Executive KPI Strip (+ Baseline Delta) → 10-Dimension ISO/IEC 25010 Scorecard Grid → 3 Recharts Charts (Endpoint Latency `p50/p95/p99`, Scalability Curve, AI vs Static Fallback Reliability) → Run History Table → Paper-Ready Export & `[R10]` Methodology Panel (`Copy LaTeX IEEEtran`, `Copy Markdown`, UTF-8 BOM CSV / JSON download, EN/TH Auto-Generated NFR Paragraph, `@media print` PDF).
    - Verified via Go unit tests, OpenAPI Swagger sync (`dto/nfr.go`), Node frontend tests (`nfrReport.test.ts`, `i18n.test.ts`, `typography.test.ts`), `scripts/test_integration.py`, `scripts/run_nfr_benchmark.py`, and 1 Push-Right Visual Review Checkpoint (EN & TH screenshots) before closing Issue #15.
    - See `workflows/nfr_evaluation.md`.

## Canonical Terms (Cross-Platform Setup & Cloud Bootstrap)

- **Cross-Platform Installer Harness (`install.sh` & `install.ps1`)**: Symmetric Linux Bash and Windows PowerShell CLIs (paired with `install.bat` ExecutionPolicy bypass wrapper) orchestrating preflight checks, `.env` provisioning, containerized `db → seed → backend → frontend` startup, smoke verification, and `backup` / `restore` / `update` / `uninstall` without requiring host Python, Go, or Node.js.
- **Clean-VM Bootstrapper (`scripts/bootstrap.sh` & `scripts/bootstrap.ps1`)**: Standalone entrypoints for bare Linux/Windows hosts that install `git` if missing, clone or fast-forward this repository, and hand off directly to `install.sh` / `install.ps1`.
- **Cloud TLS Compose Overlay (`docker-compose.cloud.yml` + `Caddyfile`)**: Optional Compose override persisted via `COMPOSE_FILE` and `COMPOSE_PATH_SEPARATOR=:` in `.env` whenever a Cloud `DOMAIN` is configured, resetting `frontend` host ports (`!reset []`) so `caddy:2-alpine` terminates `:80/:443` with automatic Let's Encrypt TLS cleanly.
- **Secret Resolution Precedence (`ENV → <KEY>_FILE → .env → Prompt/CSPRNG`)**: Fail-closed credential lookup preserving existing `.env` secrets on re-runs, generating CSPRNG `POSTGRES_PASSWORD`/`JWT_SECRET` (no weak `"password"` fallback), locking `.env` file permissions (`chmod 600` / `icacls`), and suppressing secrets in stdout/logs.
- **Non-Polluting Smoke Verification**: Post-install readiness checks asserting `5` domains, `540` questions, `28` subtopics, `33` Thai theory docs, `15` scenarios, `/api/health` (`db_status=up`), frontend HTTP `200`, and Admin login verification without inserting synthetic test/learner records into research tables.

## Settled Decisions (Cross-Platform Setup & Cloud Bootstrap — `/loop-me` Q1–Q17)

62. **Unified Self-Hosted Docker Stack, Clean-Machine Bootstrapping & Full OS Parity**:
    - Standardizes Local and Cloud deployments on the Spec 6 Docker Compose stack across **Linux (`install.sh`: Ubuntu/Debian `apt`, RHEL/Alma/Rocky/Fedora `dnf`/`yum`, Amazon Linux 2023 + macOS Docker Desktop check)** and **Windows (`install.ps1` + `install.bat` wrapper: Windows 10/11 Docker Desktop WSL2 & Windows Server)**, plus bare-metal `scripts/bootstrap.{sh,ps1}` repo cloners.
    - Offers confirmed (`--auto-deps`) host dependency installation (`git`, Docker Engine/Compose on Linux; WSL2/`winget` Git + Docker Desktop with clear reboot resume guidance on Windows) and adds `.gitattributes` enforcing `eol=lf` on shell/Docker/Caddy scripts and `eol=crlf` on `.ps1`/`.bat`.
    - Supports full lifecycle parity (`install`, `check`, `status`, `seed`, `check-seed`, `update`, `backup`, `restore`, `logs`, `uninstall`, `reset-dev-data`), interactive menu when invoked bare, and `--non-interactive` flags.

63. **Cloud Auto-HTTPS (`Caddy`), Low-RAM Protection & Safe Firewall Posture**:
    - `--mode cloud` sets `APP_ENVIRONMENT=cloud`; providing a Domain runs optional DNS A-record check, generates `Caddyfile` + activates `docker-compose.cloud.yml` (`ports: !reset []` on `frontend`, Caddy `:80/:443`), and persists `FRONTEND_URL=https://<domain>` + `COMPOSE_FILE` + `COMPOSE_PATH_SEPARATOR=:` inside `.env`. IP-only Cloud mode stays on HTTP `:80` with an explicit TLS warning.
    - Source build (`--build`) is default, supplemented by a 2 GB Linux Cloud swap helper when RAM < 2 GB (no swap) and optional `--image-tag`; host firewall rules (`ufw` / Windows Firewall) are audited and listed cleanly by default and altered only on explicit `--configure-firewall` opt-in.

64. **Fail-Closed Secrets, 100% Containerized Seeding, Guarded Ops & Doc Consolidation**:
    - Removes host Python requirement by running seeding inside Docker `seed` cleanly; post-install smoke checks verify DB counts, health, HTTP, and Admin login without generating synthetic learner rows (`--verify-e2e` optional in `--mode local` only).
    - `backup` writes timestamped `.sql.gz` + `uploads` volume `.tar.gz` (retaining last 10 sets) using actual `.env` credentials; `update` auto-backs up before rebuild & safe re-seed; `restore` enforces typed `RESTORE` + pre-restore safety backup; `reset-dev-data` is strictly forbidden in Cloud mode; `uninstall --volumes` requires typed `DELETE DATA`.
    - Consolidates setup documentation into `workflows/cross_platform_setup.md`, updates `.env.example` & `README.md`, and marks legacy setup drafts superseded.
    - See `workflows/cross_platform_setup.md`.




## Canonical Terms (Issues #70–#74: 2-Hour High School Pilot Readiness — Dec 1)

- **3-Minute Domain Essential (บทสรุปแก่นสาระรายโดเมน 3 นาที)**: The condensed, novice-friendly curriculum cheat sheet stored in each of the 5 `theory/domain{1..5}_*.md` (`EN`) and `theory/th/domain{1..5}_*.md` (`TH`) files (`~1,800–2,600` Thai chars / `~350–500` English words each) serving as the streamlined Stage 2 **Theory Gate** (`5/5` domains in ~15–20 min).
- **Optional Deep Dive (เนื้อหาเจาะลึกเสริม 28 หัวข้อย่อย)**: The 28 existing CompTIA SY0-701 Sub-topics (`1.1`–`5.6`) and their formative sample questions, retained intact in PostgreSQL and `/learn` as collapsible non-blocking reference material beneath each Domain Essential.
- **Bilingual Exam Translation Payload (`questions.translations.th`)**: The versioned JSONB translation map stored alongside canonical English `questions` columns (`question_text`, `options`, `explanation`) for all 540 questions, seeded from `scripts/question_translations_th.json`, sanitized pre-submission (omitting `explanation`), and toggleable per question via **"ดูต้นฉบับ EN / Show EN"**.
- **30-Second Cyber Detective Mini-Case (มินิเคสสืบสวนไซเบอร์ 30 วินาที)**: The zero-login interactive beginner teaser on `LandingPage.tsx` replacing jargon-heavy developer tabs so high school novices experience TP/FP log investigation immediately on arrival.
- **First-Scenario Quick-Guide & SOC Glossary (`SimulationBeginnerGuide`)**: The collapsible, spoiler-free 30-second play guide and 10-term bilingual SOC glossary on `SimulationPage.tsx` that auto-expands only on a learner's first Scenario (`completed_scenarios === 0`).
- **LLM Concurrency Shedding (`llm_concurrency_shed`)**: Non-blocking semaphore protection (`SIMULATION_LLM_MAX_CONCURRENCY`, default `8`) that instantaneously routes excess concurrent `POST /api/simulation/start` callers during 60-student surges to the 15 bilingual static scenarios without queueing or `429` cascades.

## Settled Decisions (Issues #70–#74: High School 2-Hour Pilot Sprint — `/loop-me` Q1–Q15)

65. **Sprint Execution Priority & Target Deadline (`Q1`, `Q6`, `Q13`)**:
    - Hard deadline: **Tuesday, Dec 1, 2026 afternoon** on **Azure Cloud VM + Caddy Auto-HTTPS** supporting **≤ 60 concurrent high school learners** with `LLM_API_KEY` active.
    - Execution order: `#70` (Compact Learning & 2-Hour Budget) + `#71` (540 Bilingual Thai Exam Questions) → `#73` (3-Surface Questionnaire Visualizations) → `#72` (Beginner Onboarding UX + Runbook; user builds their own slides) → `#74` (Azure 60-User Hardening & Timed Dry-Run).
    - Uses 2 Push-Right Checkpoints: (1) Domain 1 Essentials EN+TH + 10 sample Thai exam questions tone check; (2) Pre-Flight EN/TH visual, test suite, concurrency, and timed dry-run sign-off.

66. **Stage 2 Theory Gate Condensing & 2-Hour Budget Calibration (Amends Decision #38 — `Q2`, `Q3`, `Q7`, `Q8`, `Q14`)**:
    - Condenses the 5 Domain Overviews (`theory/domain{1..5}_*.md` & `theory/th/domain{1..5}_*.md`) into 3-Minute Domain Essentials (~15–20 min total); re-enables direct Learner completion on `POST /api/learn/domains/:domainId/complete` with 0 mandatory quiz gate on `/learn`; switches Stage 2 Theory Gate to `5/5` Domain Essentials while retaining all 28 Sub-topics as Optional Deep Dive (Zero-DDL, NFR `Sub>=28, TH>=33` stays green).
    - Keeps Pre-Test & Post-Test at 30 questions (`4/7/5/8/6`, 30-min hard auto-submit timer + `~20 min` recommended pacing pill) and preserves `WeightOld = 0.70`, `WeightNew = 0.30`, `ProficiencyThreshold = 70.0%` (deleting unused stale `0.4/0.6` constants in `controllers/simulation_controller.go`).
    - Wires existing `.env.example` key `MAX_SCENARIOS_CAP` with new default **`15`** across `docker-compose.yml`, `services/evaluator.go`, and `controllers/simulation_controller.go` (matching observed ~1–2 min/Scenario pace so novices can close all 5 domains inside ~30–40 min).
    - See `workflows/compact_learning_and_two_hour_budget.md`.

67. **All-540 Bilingual Hybrid Thai Exam Localization (Amends Decision #46 — `Q4=B`, `Q9`, `Q10`)**:
    - Narrows the English-Only Realism Invariant strictly to canonical English exam columns (`questions.question_text`, `options`, `explanation`) and SIEM `initial_logs`, KQL syntax, IOCs, and MITRE ATT&CK IDs (updating `services/nfr_evaluator.go` target label cleanly).
    - Adds `questions.translations JSONB NOT NULL DEFAULT '{}'::jsonb` (`init.sql` + `models/migrate.go`), seeded idempotently from committed `scripts/question_translations_th.json` (all 540/540 questions, validated via `scripts/translate_questions_th.py --validate-only`), preserving UUIDs and uniform 540-question random sampling (no `EXAM_MAX_DIFFICULTY` filter).
    - Delivers Thai across all 4 surfaces (Pre/Post Exam, Exam Q&A Review, Learn Sample Questions, Landing Sample Quiz) with strict pre-submission `explanation` sanitization, per-question 1-click **"ดูต้นฉบับ EN / Show EN"** toggle, and bilingual EN+TH Distractor Breakdown parsing in `examReview.ts`.
    - See `workflows/bilingual_exam_questions_th.md`.

68. **High School Beginner Onboarding, Interactive Hook & Presenter Runbook (`Q6`, `Q11`, `Q15`)**:
    - Configures guest default locale via `VITE_DEFAULT_LOCALE` (default `th` in `frontend/Dockerfile` & `docker-compose.yml`), keeping `EN | TH` toggle and DB user preference intact.
    - Upgrades `LandingPage.tsx` with a 30-Second Interactive Cyber Detective Mini-Case default tab and 4-stage 2-hour Mission Roadmap; adds Pre-Test anxiety-free reassurance banner on `ExamPage.tsx`; adds collapsible spoiler-free `SimulationBeginnerGuide` (30s How-to-Play + 10-term SOC Glossary, auto-expanded only when `completed_scenarios === 0`) on `SimulationPage.tsx`.
    - Authors concise Thai `docs/HIGHSCHOOL_2HR_SESSION_RUNBOOK.md` (10-min opening hook ideas for user's own slides, minute-by-minute 120-min schedule, Azure pre-flight & classroom troubleshooting; no HTML slide deck built).
    - See `workflows/highschool_beginner_onboarding_hook.md`.

69. **3-Surface Recharts Questionnaire Visualizations & SVG Export (`Q5`, `Q12`)**:
    - Adds additive pseudonymized `participant_points` (`P-XXXXXXXX`, zero PII, Zero-DDL) to `GET /api/admin/evaluations/statistics`.
    - Upgrades `/admin/evaluations` with 4 Recharts charts (Cohort Funnel, CSUQ Stacked Likert `1–7` + `N/A` with Subscales/16-Item toggle, NASA-TLX 6-Axis Radar, Pre→Post Paired Learning Gain), `/admin/evaluations/statistics` with Pre→Post Paired Comparison + 3 Spearman Correlation Scatter Plots, and Learner `/questionnaire` Submitted View with Personal Pre→Post Bar + Usability/Workload Visuals — plus reusable `ChartExportCard` with 1-click **Download SVG** and `@media print` styling.
    - See `workflows/questionnaire_visualizations.md`.

70. **Azure 60-Concurrent-User Hardening & Dec 1 Release Readiness (`Q6`, `Q14`, `Q15`)**:
    - Configures Go `sql.DB` pooling in `main.go` (`DB_MAX_OPEN_CONNS=50`, `DB_MAX_IDLE_CONNS=20`), adds non-blocking LLM concurrency shedding (`SIMULATION_LLM_MAX_CONCURRENCY=8` → `fallback_reason = "llm_concurrency_shed"` into static pool), and wires overridable Compose resource limits (`BACKEND_CPU_LIMIT=2.0`, `BACKEND_MEM_LIMIT=1g`, `DB_CPU_LIMIT=2.0`, `DB_MEM_LIMIT=2g`).
    - Verified via 60-user burst smoke check, full CI/integration test harness, and timed ≤ 120-min novice dry-run before Tuesday Dec 1 afternoon.
    - See `workflows/azure_two_hour_live_run_readiness.md`.

## Canonical Terms (Issue #69: Registration Email Verification Loop)

- **Registration Verification Link (`<APP_BASE_URL>/verify-email?token=...`)**: A single-use `24h` cryptographic verification token issued at `/register` or `/register-specialist`, stored in `users.verification_token_hash` as SHA-256 hex, and confirmed by the Frontend via `POST /api/verify-email` (preventing email link scanners from pre-consuming `GET` links).
- **Pending Email Verification Gate (`403 AUTH_EMAIL_NOT_VERIFIED`)**: Login restriction enforced after valid `bcrypt` password check when `REQUIRE_EMAIL_VERIFICATION=true` and `email_verified = false`.
- **Atomic Specialist Registration (`POST /api/register-specialist`)**: Multipart endpoint saving `users` (`email_verified = false`), application files, and `specialist_applications` (`status = 'pending'`) in one transaction with file cleanup on failure, hiding the application from `/admin/specialists` until email verification succeeds.

## Settled Decisions (Issue #69: Registration Email Verification — `/loop-me` Q1–Q12)

71. **Registration Email Verification, Dual-Language Async SMTP & Specialist Coexistence (`Q1=A`, `Q2–Q12`)**:
    - Requires new registrants (`POST /api/register` and atomic `POST /api/register-specialist`) to verify email ownership before login when `REQUIRE_EMAIL_VERIFICATION=true` (default), rejecting unverified logins with `403 AUTH_EMAIL_NOT_VERIFIED` after validating credentials; pre-existing users and seeded Admin default to `email_verified = true`.
    - Dispatches a **single dual-language (TH + EN) email** asynchronously via standard SMTP (`SMTP_HOST/PORT/USER/PASSWORD/FROM/TLS_MODE`, `APP_BASE_URL`), safely skipping without logging raw tokens when `SMTP_HOST` is unconfigured, with opt-in Docker Compose `mailpit` (`profiles: ["dev-email"]`, `127.0.0.1:8025`) for local visual testing.
    - Supports `POST /api/verify-email` (`24h` single-use SHA-256 token), `POST /api/resend-verification` (`60s` cooldown + neutral enumeration-safe responses), Frontend `/verify-email` + inline resend UI on `/register` and `/login`, Admin queue filtering (`users.email_verified = true`), and CI overrides via `REQUIRE_EMAIL_VERIFICATION=false`. Admin Approve/Reject outbound emails remain out of scope for `#69`.
    - See `workflows/registration_email_verification.md`.

## Canonical Terms (Issue #100: TP/FP Verdict Integrity)

- **Target Verdict (`ScenarioDiversityContext.TargetIsTruePositive`)**: The TP/FP verdict chosen by the ~70/30 cadence before generation; authoritative over whatever `is_true_positive` the LLM returns.
- **Verdict Mismatch**: A Scenario whose stored `is_true_positive` disagrees with its content (findings' `verdict_support`). Caused by the GORM `default:true` zero-value skip on `models.Scenario.IsTruePositive`.
- **Ambiguous Verdict (repair)**: A stored Scenario whose findings carry both `benign` and `malicious`, or no `verdict_support`; never auto-repaired.

## Settled Decisions (Issue #100: TP/FP Verdict Integrity — `/loop-me` Q1–Q9)

72. **TP/FP Verdict Integrity & One-off Repair (`Q1–Q9`, all recommended)**:
    - Removes `default:true` from the `models.Scenario.IsTruePositive` GORM tag (`gorm:"not null"`), keeping the `init.sql` DB default untouched.
    - Forces `micro.IsTruePositive = TargetIsTruePositive` after every LLM parse; FP scenarios must have zero `malicious` findings (new validator rule), violations flow through existing retry → fallback.
    - `scripts/repair_tp_fp_verdicts.py` (default `--dry-run`, single-transaction `--apply`) infers verdicts from `verdict_support`, repairs `scenarios` + `scenario_snapshots`, reports ambiguous rows and affected completed sessions without rescoring; user runs it on GCP after deploy (checkpoint).
    - Single PR before Tue Dec 1 morning; `IsActive default:true` bug class tracked as a separate issue.
    - See `workflows/tp_fp_verdict_integrity.md`.

## Active Feature Roadmap Order

- Planned implementation order across remaining issues: **`#102` → `#103` → `#104` → `#107` → `#105` → `#108` → `#109` → `#110` → `#106` (Epic) → `#111` (Training Level-Up Prompt)**.

## Canonical Terms (Issue #102: Post-Test Unlock on Max Scenarios Cap)

- **Post-Test Unlock Reason (`post_test_unlock_reason`)**: Nullable `VARCHAR(32)` audit column on `exam_sessions` (`'all_domains_passed'` | `'max_scenarios_reached'`, `NULL` for Pre-Tests, legacy rows, or env-bypass starts) enabling research analytics (`GET /api/analytics/research-summary`, `#105` Admin Learner Inspector/Exports) to separate mastery unlocks from scenario-cap unlocks.
- **Post-Test Eligibility Evaluator (`services.EvaluatePostTestEligibility`)**: Pure Go seam computing `AllDomainsPassed`, `CapReached`, `NeedsTraining`, `PostTestEligible`, `PostTestUnlockReason`, and `StartGateAllowed`/`StartGateUnlockReason` from profiles, completed count, effective `max_scenarios`, `min_scenarios`, threshold, and bypass flag — shared across `StartPostTest`, `GetStatus`, `SubmitScenario`, and `GetResearchSummary`, and ready for `#107` per-learner `selected_max_scenarios`.
- **Early-Pass Pre-Test Level-Up Callout (`PreTestLevelUpCallout`)**: Reusable, non-blocking bilingual Coming Soon banner shown on `ExamReviewPage` (Pre-Test with all 5 domains `>= 70%`) and `EvaluationPage` (`all_domains_passed && completed_scenarios === 0`) asking whether the learner wants to level up to a higher training track (`Beginner → Intermediate → Advanced`), acting as the placeholder hook for **Issue #111**.

## Settled Decisions (Issue #102: Post-Test Cap Unlock — `/loop-me` Q1–Q9)

73. **Backend Post-Test Gate, Precedence, Migration & Endpoint Alignment (`Q1–Q3`)**:
    - Preserves `201 Created` on `POST /api/exams/post-test` (not `200 OK`) for full API/test/Swagger compatibility.
    - Adds nullable `exam_sessions.post_test_unlock_reason VARCHAR(32)` with `CHECK` constraint (`'all_domains_passed'`, `'max_scenarios_reached'`) in both `init.sql` and idempotent `models/migrate.go`; leaves historical rows `NULL` with no backfill.
    - Unifies eligibility in `services.EvaluatePostTestEligibility`:
      - Precedence: `all_domains_passed` wins over `max_scenarios_reached` (even on the final scenario); `NULL` only when unlocked solely via `BYPASS_POST_TEST_THRESHOLD=true` or `threshold <= 0`.
      - `GET /api/simulation/status` uses `examGateThreshold()`, returns `post_test_eligible` (`(allPassed && completed >= MinScenarios) || capReached`, matching `!needs_training`) and `post_test_unlock_reason` (`"all_domains_passed"` | `"max_scenarios_reached"` | `""`).
      - `StartPostTest` keeps permitting 0-scenario Pre-Test mastery (`allPassed` at `0` scenarios) while now also allowing `completed >= maxScenarios`.
    - Aligns `POST /api/simulation/submit` (`eligible`) and `GET /api/analytics/research-summary` (`eligible_for_post` + additive `post_test_unlock_reason`), and keeps Swagger/OpenAPI docs in sync; Admin Evaluation dashboard/CSV remains out of scope for `#102` (handled by `#105`).

74. **Frontend Unlock UX, Early-Pass Level-Up Callout & Autonomous Hotfix Delivery (`Q4–Q9`)**:
    - `SimulationCompletePage.tsx`: removes disabled Post-Test trap when `post_test_eligible === true`; displays encouraging bilingual quota-unlocked notice + enabled primary **"Start Final Post-Test"** CTA + secondary **"Back to Skill Evaluation"**; `handleStartPostTest` navigates to `/post-test` on `201` or `400 EXAM_SESSION_ACTIVE` and renders an inline localized error via `resolveApiError` on any other error.
    - `EvaluationPage.tsx`: shows quota-unlocked message in Skill Gap Analysis when `max_scenarios_reached`; renders primary **"Start Final Post-Test"** (`/post-test`) + secondary **"View Training Summary"** (`/simulation/complete`) when `post_test_eligible && !latestPostExam`, and keeps single **"View Completion Summary"** once `latestPostExam` exists.
    - `ScenarioResultPage.tsx`: keeps routing to `/simulation/complete` when `!needsTraining` with clear Post-Test-ready CTA copy and quota-unlocked hint.
    - `PreTestLevelUpCallout` (shared component): non-blocking bilingual Coming Soon callout rendered on `ExamReviewPage` (Pre-Test passing all 5 domains) and `EvaluationPage` (`all_domains_passed && completed_scenarios === 0`), using Training Level vocabulary aligned with `#106`–`#110` (zero extra DB schema/API).
    - Runs autonomously with zero blocking human checkpoints (P0 hotfix) and reports Verification Brief on completion.
    - See `workflows/post_test_max_scenarios_unlock.md`.

## Canonical Terms (Issue #103: Scenario Progress Counter Across Simulation Workflow)

- **Effective Max Scenarios Seam (`services.ResolveEffectiveMaxScenarios`)**: Single backend lookup currently wrapping `services.ResolveMaxScenariosCap()` (`MAX_SCENARIOS_CAP`), shared across `status`, `session`, `start`, and `result/:sessionId` so `#107` can substitute per-learner `selected_max_scenarios` in one place.
- **Scenario Order Number (`scenario_order_number`)**: Deterministic Zero-DDL 1-based chronological rank of a completed `simulation_sessions` row within the learner's completed sessions (`ORDER BY COALESCE(completed_at, started_at) ASC, started_at ASC, session_id ASC`), surfaced as a secondary `Scenario #N` badge on `ScenarioResultPage` only during historical review (`scenario_order_number !== completed_scenarios`).
- **Two-Segment Active Progress Bar (`ScenarioProgress`)**: Reusable Graphite-themed component (`compact` and `card` variants, `rem`-only typography with `text-xs` 12px floor and `font-mono` numeric counters) where active investigation renders solid emerald fill for `completed / max` plus a subtle translucent/pulsing active-step segment for the in-progress scenario, paired with truthful `Scenario X / Max` text and zero hardcoded `15` fallbacks.

## Settled Decisions (Issue #103: Scenario Progress Counter — `/loop-me` Q1–Q7)

75. **Canonical Backend Endpoints, Zero-DDL Rank & Zero Hardcoded `15` (`Q1–Q3`)**:
    - Enriches existing canonical routes (`GET /api/simulation/status`, `GET /api/simulation/session`, `POST /api/simulation/start`, `GET /api/simulation/result/:sessionId`) via a single `services.ResolveEffectiveMaxScenarios` / `BuildActiveScenarioProgress` seam without adding a duplicate `/api/simulation/active` alias; keeps `dto/simulation.go` and Swagger docs synchronized.
    - Computes `scenario_order_number` dynamically (Zero-DDL) over the learner's `completed` sessions in chronological order; shows a secondary `Scenario #N` badge on `ScenarioResultPage` only when reviewing an older session (`scenario_order_number !== completed_scenarios`).
    - Displays truthful un-clamped counter numbers (`current = completed + 1`, even if cap lowered mid-run) while clamping progress bar widths to `0–100%`; removes every `?? 15` fallback across `EvaluationPage`, `SimulationPage`, `ScenarioResultPage`, `SimulationCompletePage`, and `postTestUnlock.ts` (falling back to `"—"` / omitted denominator instead of inventing `15`).

76. **Reusable `ScenarioProgress` UX, Strict 4-Screen Scope & Autonomous Delivery (`Q4–Q7`)**:
    - Creates `frontend/src/lib/scenarioProgress.ts` + `frontend/src/components/ScenarioProgress.tsx` (`compact` + `card` variants) using solid `completed / max` fill + subtle active-step segment on `SimulationPage` (`Scenario X / Max` / `สถานการณ์ที่ X / Max`).
    - Placed strictly across the 4 learner workflow screens: `SimulationPage` (right top header, removing redundant `/api/simulation/status` fetch on active refresh), `EvaluationPage` (left Summary Card below Average Proficiency % + cleaner non-duplicate CTA copy), `ScenarioResultPage` (left Main Score Card with remaining quota or Post-Test unlocked state + conditional `Scenario #N`), and `SimulationCompletePage` (upgraded `Scenarios Completed` row in Metrics Card). `ProfilePage`, `SpecialistReviewPage`, and `/admin/learners` remain out of scope.
    - Runs autonomously with zero blocking mid-flight human checkpoints and delivers a concise Verification Brief after passing Go tests/build, Vitest (`scenarioProgress`, `postTestUnlock`, `i18n`, `typography`), `npm run build`, Swagger sync, and live `test_integration.py` (when available).
    - See `workflows/scenario_progress_counter.md`.

## Canonical Terms (Issue #104: Domain Proficiency History, Delta Bars & Trend Graph)

- **Proficiency History Ledger (`user_proficiency_history`)**: Append-only per-step snapshot table persisting all 5 CompTIA Security+ domains (`domain1`–`domain5`) at `step_index = 0` (`event_type = 'pre_test'`) and `step_index = 1..N` (`event_type = 'scenario'`), with `score_before`, `score_after`, `delta`, and `UNIQUE (user_id, session_id, domain_id)`; Post-Test never writes to this table (ADR-0004 Proficiency Invariance).
- **Point-in-Time Domain Delta (`domain_deltas`)**: The exact `score_before → score_after (delta)` snapshot recorded for a specific scenario `session_id`, returned by `GET /api/simulation/result/:sessionId` so revisiting older scenarios displays their historical delta rather than live `user_skill_profiles`.
- **Affected Domains (`affected_domain_ids`)**: Canonically sorted (`domain1`–`domain5`) union of a scenario's `targeted_domain_id` and every domain with `delta != 0` at that step, used to emphasize practiced domain lines in `ProficiencyHistoryChart` on `ScenarioResultPage`.
- **Segmented Delta Progress Bar (`DomainBreakdown` delta mode)**: Upgraded Graphite dark-theme progress bar visually splitting base score from positive emerald gains (`0 → before` + emerald `before → after`) or coral/rose drops (`0 → after` + rose `after → before`) with `font-mono` transition badges (`45.0% → 52.0% (+7.0%)`), while leaving `EvaluationPage` bars flat.
- **Historical Proficiency Trend Chart (`ProficiencyHistoryChart`)**: Reusable Recharts multi-series `LineChart` (`Pre-Test → S1 → ... → SN`, 70% dashed threshold, clickable domain legend toggles + Show All, bilingual EN/TH tooltip, vertical `activeStepIndex` marker, and fixed 5-domain palette) embedded on `ScenarioResultPage` and `EvaluationPage` and shared with Issue `#105` (`/admin/learners`).

## Settled Decisions (Issue #104: Proficiency History & Delta Visualizations — `/loop-me` Q1–Q11)

77. **Schema, Transactional Snapshots & Idempotent Startup Backfill (`Q1–Q3, Q11`)**:
    - Adds `user_proficiency_history` in `init.sql` + idempotent `models/migrate.go` (`CHECK (event_type IN ('pre_test', 'scenario'))`, `UNIQUE (user_id, session_id, domain_id)`, index `(user_id, step_index, domain_id)`).
    - Records all 5 domains atomically inside Pre-Test finalization (`step_index = 0`, `score_before = NULL`, `delta = 0`) and Scenario submission (`step_index = MAX(step_index)+1`, `score_before` captured prior to `CalculateUpdatedProficiency`, `delta = round2(score_after - score_before)`); Post-Test never writes rows.
    - `services.BackfillProficiencyHistory(db)` runs automatically and idempotently on backend startup (after `RunMigrations`) using `ON CONFLICT DO NOTHING`, reading `skill_gap.domain_scores` (fallback `ReconstructFromActions`), ordering sessions by `COALESCE(completed_at, started_at) ASC, started_at ASC, session_id ASC`, handling no-Pre-Test legacy users (`step_index = 1`, `score_before = 0`, `score_after = newScore`), and never mutating `user_skill_profiles`.

78. **Shared Service Contract & Point-in-Time Result Deltas (`Q1, Q8–Q10`)**:
    - Extracts `services.GetUserProficiencyHistory(db, userID)` powering `GET /api/simulation/proficiency-history` (and reusable by `#105` `/admin/learners`), returning `200 OK` with `{ user_id, threshold: 70, steps: [] }` on empty history, canonical `domain1`–`domain5` ordering, inline bilingual `scenario_title` + `scenario_title_th`, and `affected_domain_ids`.
    - Adds point-in-time `domain_deltas` to `GET /api/simulation/result/:sessionId` while preserving `domain_proficiencies` for backward compatibility, keeping `dto/simulation.go` and Swagger docs in sync.

79. **Delta Bars, Trend Chart UX & Autonomous Delivery (`Q4–Q9`)**:
    - `DomainBreakdown` renders segmented `+Δ` (emerald) / `-Δ` (rose/coral) / `0` (flat) bars on `ScenarioResultPage`, while `EvaluationPage` keeps flat current-proficiency bars.
    - `ProficiencyHistoryChart` uses a fixed 5-domain palette (`D1 #38bdf8`, `D2 #a78bfa`, `D3 #fbbf24`, `D4 #34d399`, `D5 #fb7185`), renders baseline dots + hint when only `Pre-Test` exists, supports clickable legend toggles + `Show All`, highlights all `affected_domain_ids` and marks `activeStepIndex` on `ScenarioResultPage` (showing the full timeline even when viewing older scenarios), and sits below `DomainBreakdown` on `ScenarioResultPage` and below the Summary + `DomainBreakdown` grid on `EvaluationPage`.
    - Runs autonomously with zero blocking human checkpoints, verified by Go tests/build, Swagger sync, and frontend Vitest (`proficiencyHistory`, `typography`, `i18n`) + `npm run build`.
    - See `workflows/proficiency_history_and_deltas.md`.

## Canonical Terms (Issue #107: Multi-Level Training Track Setup & Admin Bounds)

- **Training Difficulty Level (`difficulty_level`)**: PostgreSQL enum (`beginner`, `intermediate`, `advanced`) tagging `users.training_level`, content tables (`questions`, `theory_subtopics`, `rag_documents`, `scenarios`), and session tables (`exam_sessions`, `simulation_sessions`) across the unified 5-domain architecture.
- **Training Track Setup Gate (`TrainingTrackSetupGate`)**: Pre-Test onboarding screen on `/pre-test` (`ExamPage.tsx`, `mode="pre"`) where unconfigured learners (`training_level IS NULL`) select their Training Level and `selected_max_scenarios` (`5 / 10 / 15` presets or custom `[min, max]`) via `PUT /api/training/config` before starting Pre-Test.
- **Dynamic Level Availability (`available_levels`)**: Runtime check in `GET /api/training/config` verifying whether each `difficulty_level` has enough active questions to form a 30-question Pre-Test (`4/7/5/8/6`); unseeded levels (`beginner`, `intermediate` prior to `#108`) render with a disabled `"Coming Soon"` badge and reject `PUT /api/training/config` with `409 TRAINING_LEVEL_UNAVAILABLE`, unlocking automatically once `#108` seeds them.
- **Training Config Lock (`training_config_locked_at`)**: Immutable timestamp set atomically on `users` when `StartPreTest` creates a Pre-Test session, causing subsequent `PUT /api/training/config` calls to return `409 TRAINING_CONFIG_LOCKED` and preserving the learner's locked `selected_max_scenarios` even if an Admin later narrows cohort bounds.
- **Training Settings Singleton (`training_settings`)**: Typed 1-row (`id = 1`) admin-configurable table storing `default_max_scenarios` (default `10`), `min_allowed_scenarios` (default `3`), `max_allowed_scenarios` (default `15`), `default_training_level`, `updated_by`, and `updated_at`, managed via `/admin/training-config`.

## Settled Decisions (Issue #107: Training Track Schema, Setup Gate & Admin Bounds — `/loop-me` Q1–Q12)

80. **Schema, One-Time Existing-User Migration & Preserved Sub-Topic PK (`Q3, Q5, Q7`)**:
    - Adds enum `difficulty_level` (`'beginner'`, `'intermediate'`, `'advanced'`), nullable `users.training_level`, `users.selected_max_scenarios INT NOT NULL DEFAULT 10`, `users.training_config_locked_at TIMESTAMP`, `difficulty_level NOT NULL DEFAULT 'advanced'` across `questions`, `theory_subtopics`, `rag_documents`, `scenarios`, `exam_sessions`, and `simulation_sessions`, and typed singleton table `training_settings`.
    - Preserves `theory_subtopics.sub_topic_id VARCHAR(16) PRIMARY KEY` unchanged (adding `difficulty_level` + composite index so `#109` can use prefixed IDs like `beg-1.1`/`int-1.1` with zero breaking FK changes).
    - One-time migration backfills all pre-existing users to `training_level = 'advanced'`, preserves prior `simulation_sessions.max_scenarios` where present, backfills `training_config_locked_at = MIN(pre-test started_at)` only for users who already started a Pre-Test (leaving existing users without a Pre-Test unlocked/editable), while newly registered users start with `training_level = NULL`.

81. **Strict Pre-Test Gate, Dynamic Availability, Single Cap Seam & Level-Aware Queries (`Q1, Q2, Q3, Q10, Q11`)**:
    - `POST /api/exams/pre-test` strictly returns `409 TRAINING_CONFIG_REQUIRED` when `users.training_level IS NULL`, and atomically stamps `training_config_locked_at` + `exam_sessions.difficulty_level` on creation.
    - `GET /api/training/config` computes `available_levels` dynamically from DB question pool readiness (`4/7/5/8/6`); `PUT /api/training/config` returns `409 TRAINING_CONFIG_LOCKED` after Pre-Test starts and `409 TRAINING_LEVEL_UNAVAILABLE` for unseeded tracks.
    - Updates `services.DefaultMaxScenarios` and `.env.example` / `docker-compose.yml` `MAX_SCENARIOS_CAP` from `15` to `10`; consolidates all cap lookups (including `StartPostTest`, `SubmitScenario`, `resolveResearchPostTestStatus`, `GetResearchSummary`) onto `services.ResolveUserMaxScenarios(db, userID)` with precedence: locked learner `selected_max_scenarios` (never retroactively shrunk) → Admin DB `training_settings.default_max_scenarios` → env `MAX_SCENARIOS_CAP` → `10`.
    - Scopes Exam question selection, Learn theory/subtopics/sample questions (with optional `?level=` preview for `specialist`/`admin`), dynamic Stage 2 Theory Gate count (`COUNT(*)` on `theory_subtopics` for the learner's level rather than hardcoded `28`), and Simulation static scenario fallback by `difficulty_level`.
    - Admin endpoints `GET/PUT /api/admin/training-config` enforce `1 <= min <= default <= max <= 50` (`400 INVALID_TRAINING_BOUNDS`) and return `updated_at` + `updated_by_nickname`.

82. **2-Step Setup Gate UX, Profile/Evaluation Badges, Admin 5th Tab & Autonomous Delivery (`Q4, Q6, Q8, Q9, Q12`)**:
    - `ExamPage.tsx` (`mode="pre"`) implements a 2-step flow: unconfigured learners see `TrainingTrackSetupGate` (`Save & Continue` via `PUT /api/training/config`) → Pre-Test Intro with summary + `"Edit Selection"` (while `!locked`) + `"Start Pre-Test"`; presets `[5, 10, 15]` outside Admin `[min, max]` are disabled, and `default_max_scenarios` is prefilled with a `"Default"` badge.
    - Exposes `training_level`, `selected_max_scenarios`, `training_config_locked` on `GET /api/user/profile` (and `training_level` on `GET /api/simulation/status` + `GET /api/analytics/research-summary`); displays `TrainingLevelBadge` + `selected_max_scenarios` on `ProfilePage.tsx` (linking to `/pre-test` if unconfigured/unlocked) and `EvaluationPage.tsx`.
    - Adds dedicated 5th Admin Portal tab **Training Config** (`/admin/training-config`) in `AdminPortalTabs.tsx` with live preset preview and audit footer.
    - Runs autonomously with zero blocking mid-flight checkpoints, verified by Go tests/build, Swagger sync, Frontend Vitest (`i18n`, `typography`) + build, and updated `scripts/test_integration.py`.
    - See `workflows/training_track_setup_and_bounds.md`.

## Canonical Terms (Issue #105: Admin Learner History & Progress Inspector)

- **Learner Inspector (`/admin/learners`)**: Strictly read-only 6th Admin Portal tab (placed 2nd after `Specialists`) allowing advisors/instructors to search, filter, sort, and inspect active learners (`role = 'learner' AND is_active = true`, including unverified accounts with an `Unverified` badge).
- **Learner Stage (`current_stage`)**: Deterministic 5-stage progression milestone derived in descending priority: `questionnaire_done` (`evaluation_metrics` exists) → `post_test_done` (completed Post-Test) → `training` (at least 1 `simulation_sessions` row) → `pre_test_done` (completed Pre-Test, 0 scenarios) → `not_started`.
- **Learner Dossier (`/admin/learners/:id`)**: Dedicated full-width read-only route opened on learner row click, displaying profile & track config, Pre vs Post exam breakdown & Learning Gain ($\Delta$), current 5-domain `DomainBreakdown` (without learner Study links), shared `ProficiencyHistoryChart` (`services.GetUserProficiencyHistory`), and chronological completed Scenario History (`S1..SN`) with TP/FP verdict accuracy.
- **Research Learner Export (`GET /api/admin/learners/export?format=csv|json`)**: Unpaginated, filter-respecting 31-column dataset (`learner_progress_YYYYMMDD.csv|json`) pseudonymized via `participant_code` (`P-XXXXXXXX`) + `nickname` (omitting `email` PII for PDPA/IRB safety), with UTF-8 BOM + CSV formula neutralization and `""`/`null` (never `0`) for uncompleted exams/proficiency.

## Settled Decisions (Issue #105: Admin Learner History & Progress Inspector — `/loop-me` Q1–Q12)

83. **Zero-DDL Learner Scope, Stage Precedence & Source-of-Truth Mapping (`Q1, Q2, Q4, Q9`)**:
    - Zero database schema migrations required; all data is read from existing tables (`users`, `exam_sessions`, `exam_session_questions`, `user_skill_profiles`, `user_proficiency_history`, `simulation_sessions`, `scenarios`, `evaluation_metrics`).
    - Scopes strictly to `role = 'learner' AND is_active = true` (includes both verified and unverified learners with an `Unverified` badge; excludes `admin` and `specialist`).
    - Maps `difficulty_level` from `users.training_level` (fallback to latest Pre-Test `exam_sessions.difficulty_level`, else `null`), `selected_max_scenarios` from `services.ResolveMaxScenariosFromState`, and `post_test_unlock_reason` strictly from persisted Post-Test `exam_sessions.post_test_unlock_reason` (`null` until Post-Test starts).
    - Separates `null` (not yet taken) from `0` (scored 0%) across Pre/Post/Gain/Domain scores, computes Pre/Post per-domain scores via `services.SummarizeExamResults` / `BuildPreComparison`, and sums `total_simulation_elapsed_sec` over `completed` `simulation_sessions` only.

84. **Filtering, `NULLS LAST` Sorting, Backend KPIs & Pseudonymized Export (`Q3, Q6, Q8, Q10`)**:
    - `min_scenarios` / `max_scenarios` filters on `selected_max_scenarios`; invalid enum/sort/range params return `400 VALIDATION_ERROR`; all nullable sort columns use `NULLS LAST` in both `asc` and `desc`.
    - `GET /api/admin/learners` returns a backend-computed `summary` object (`total_learners`, `filtered_count`, `avg_learning_gain` over non-null gains + `learning_gain_sample_size`, `avg_completed_scenarios`) across the full filtered set (independent of pagination).
    - Admin UI displays and searches `email` + `nickname`, while `GET /api/admin/learners/export` omits `email` PII and exports 31 flat pseudonymized columns (`participant_code`, `nickname`, track/stage/unlock/questionnaire flags, Pre/Post/Gain/Avg/Elapsed, `pre_domain1..5`, `current_domain1..5`, `post_domain1..5`, `created_at`, `last_login`) with UTF-8 BOM and `services.NeutralizeCSVFormula`.

85. **Dedicated Dossier Route, TP/FP Verdict Parsing, Tab Placement & Read-Only Guardrails (`Q5, Q7, Q11, Q12`)**:
    - Adds `Learners` tab (icon `Users`) as the 2nd tab in `AdminPortalTabs.tsx` right after `Specialists`, highlighted for both `/admin/learners` and `/admin/learners/:id`.
    - Clicking a row navigates to dedicated route `/admin/learners/:id` (preserving filter query string for Back navigation); invalid UUID returns `400`, missing/non-learner/inactive returns `404`; `not_started` learners render clean empty states without broken charts.
    - Scenario History displays `completed` sessions only in chronological order (`completed_at ASC`, `S1..SN` matching `ProficiencyHistoryChart`) with TP/FP verdicts parsed from `skill_gap.tp_fp_correct` + `scenarios.is_true_positive` (`Correct/Incorrect (TP/FP)`, fallback `—`).
    - Strictly read-only (zero mutation endpoints or UI controls), omits `studyDomainHref` on `DomainBreakdown`, preserves `/admin/evaluations/statistics` pseudonymization, and runs autonomously through Go tests/build, Swagger sync, and frontend Vitest + build.
    - See `workflows/admin_learner_inspector.md`.

## Canonical Terms (Issue #108: Reference Registry & Cited Bilingual Question Banks)

- **Reference-Grounded Question Bank (`examination/{beginner,intermediate}/domain{1..5}.json`)**: Versioned, offline-seedable JSON question pools (**150 Beginner + 150 Intermediate = 300 questions**, scaled `20 / 35 / 25 / 40 / 30` across Domains 1–5) authored strictly from official, public/open-license websites registered in `docs/REFERENCES.md` (`R11–R16`) and `docs/references.bib`.
- **Dual Citation Metadata (`source_ref` + `source_url`)**: Two nullable `TEXT` columns on `questions` pairing a human-readable citation (`"[R11] CISA Secure Our World — Turn On Multifactor Authentication"`) with a verified live `https://` official webpage URL (`"https://www.cisa.gov/secure-our-world/turn-mfa"`), rendered as clickable external links (`ExternalLink` + hostname badge) strictly post-submission while legacy SY0-701 (`advanced`) items carry `source_ref = "[R1] ..."` and `source_url = NULL`.
- **Official Website Allowlist & Liveness Gate (`scripts/validate_question_banks.py`)**: Two-mode validator that checks live HTTP reachability (`--check-urls`) during authoring to prevent dead/hallucinated links and enforces offline deterministic `R-ID` → hostname allowlist, EN-only canonical purity, `150/150` counts, zero duplicates, and EN+TH Distractor Breakdown structure in CI.
- **Pilot Batch Calibration Checkpoint**: Single push-right human review gate presenting **10 pilot questions** (5 Beginner + 5 Intermediate, 1 per domain) alongside registered `R11–R16` web sources to calibrate high-school vs. CS/CPE difficulty and Thai tone before scaling to all 300 questions.

## Settled Decisions (Issue #108: Reference Registry & Cited Bilingual Question Banks — `/loop-me` Q1–Q10)

86. **Official Website Registry (`R11–R16`), Reference-Grounded Authoring & Target Volume (`Q1, Q2, Q8`)**:
    - Registers 6 official public/open-license web source families in `docs/REFERENCES.md` and `docs/references.bib` **before** authoring/ingestion: **Beginner** (`R11` CISA `cisa.gov`, `R12` NIST `nist.gov`/`csrc.nist.gov`, `R13` NCSA Thailand สกมช. `ncsa.or.th`) and **Intermediate** (`R14` ISC2 CC `isc2.org`, `R15` OWASP Top 10 & Cheat Sheet Series `owasp.org`/`cheatsheetseries.owasp.org`, `R16` NIST CSRC/NICE & MITRE ATT&CK `csrc.nist.gov`/`nist.gov`/`attack.mitre.org`).
    - Uses 100% Reference-Grounded Original Authoring (`provenance_type: "authored_from_source"`, schema also supports `"public_qa"`) with **150 active questions per level** (`D1: 20, D2: 35, D3: 25, D4: 40, D5: 30` = 300 total) guaranteeing `5×` Zero-Overlap margin across Pre-Test, Post-Test, and `/learn`.
    - Verifies live HTTP reachability for every unique `source_url` during authoring (`--check-urls`) and validates `R-ID` + hostname allowlist offline deterministically in CI.

87. **Schema, Legacy Backfill, `sub_topic_id` Decoupling & Offline Idempotent Seeding (`Q3, Q4, Q7, Q10`)**:
    - Adds `source_ref TEXT` and `source_url TEXT` to `questions` (`init.sql`, `models/migrate.go`, `models/exam.go`), backfilling all 540 legacy `advanced` SY0-701 questions to `"[R1] CompTIA Security+ SY0-701 Practice Tests (Gorgotsias, 2024)"` with `source_url = NULL`.
    - Keeps `sub_topic_id = NULL` for Beginner and Intermediate questions in `#108` (preserving strict `1.1`–`5.6` validation for `advanced` only) so `#109` can classify them into `beg-*`/`int-*` sub-topics cleanly.
    - Commits validated `examination/{beginner,intermediate}/domain{1..5}.json` (authored via resumable `scripts/author_level_questions.py`) so `scripts/load_exams_to_db.py` and Docker `seed` run 100% offline and idempotently without UUID churn.

88. **Difficulty/Tone Calibration, Post-Submission Clickable Citations & Pilot Checkpoint (`Q5, Q6, Q9`)**:
    - Calibrates Beginner to everyday high-school/non-tech scenarios in accessible Thai (with simple English terms in parentheses) and Intermediate to CS/CPE technical security in Hybrid Bilingual Thai, enforcing full EN + TH Distractor Breakdown (`parseExamExplanation`) on all 300 items and zero Thai Unicode in canonical EN columns.
    - Exposes `source_ref` + `source_url` strictly post-submission on `ExamReviewPage.tsx` (`DetailedExamResultDTO`) and attempted `/learn` Sample Questions (`LearnSubtopicSampleQuestionDTO` / `AttemptSampleQuestionResponse`) via a reusable `QuestionCitationBadge` (clickable `target="_blank"` link + `ExternalLink` icon + hostname pill, plain text for `[R1]`), never leaking either field on active `QuestionDTO`.
    - Uses **1 Push-Right Pilot Checkpoint** (10 sample questions: 5 Beginner + 5 Intermediate) for human calibration before generating all 300 questions and completing implementation autonomously.
    - See `workflows/multilevel_cited_question_banks.md`.

## Proposed / Deferred Loops (Updated)

- **Training Level-Up / Multi-Run Loop (Issue #111, blocked by `#102`, `#106`)**: Once Multi-Level Training Tracks (`Beginner` / `Intermediate` / `Advanced`, `#106`–`#110`) are shipped, upgrade `PreTestLevelUpCallout` so learners who pass Pre-Test `>= 70%` across all 5 domains on `beginner` or `intermediate` can opt in to promote to the next training level (`beginner → intermediate → advanced`) and start a fresh level-scoped run while preserving prior run history.

## Canonical Terms (Issue #109: Multi-Level Learning Theory Hub & Stage 2 Theory Gate)

- **Level-Differentiated Theory Track (`theory/{beginner,intermediate}/`)**: Dedicated bilingual (EN + TH) Learning Theory curricula for `beginner` (high school / non-technical, citing `R11–R13`) and `intermediate` (CS/CPE undergraduate, citing `R14–R16`) alongside the preserved `advanced` SY0-701 curriculum (`theory/` & `theory/th/`).
- **Compact Deep-Dive Sub-Topics (`b1.1`–`b5.2`, `i1.1`–`i5.2`)**: The **2 curated Optional Deep Dive sub-topics per domain (`10` per track)** authored for Beginner and Intermediate learners (total **60 new Markdown files** across Essentials + Sub-topics in EN/TH), keeping max Domain 1 sample draw at `4/12` spare questions for Zero-Overlap safety.
- **Level-Scoped Stage 2 Theory Gate (`user_theory_progress.difficulty_level`)**: Uniform `5/5` Domain Essentials completion gate scoped strictly to `(user_id, difficulty_level)` so each learner must complete the 5 Domain Essentials of their own `training_level` before unlocking `/simulation` (and future-proofed for `#111` Level-Up).
- **Namespaced Domain Translation Key (`<level>:domain{1..5}`)**: Zero-DDL keying convention in `theory_translations` (`beginner:domain1`..`beginner:domain5`, `intermediate:domain1`..`intermediate:domain5`, preserving `domain1`..`domain5` for `advanced`) preventing primary-key collisions without altering `theory_translations` DDL.

## Settled Decisions (Issue #109: Multi-Level Learning Theory Hub & Stage 2 Theory Gate — `/loop-me` Q1–Q10)

89. **Curriculum Architecture, Templates & Registered Citations (`Q1, Q3, Q4, Q7`)**:
    - Authors **5 Domain Essentials** (~3-minute reading budget) plus **10 Optional Deep Dive Sub-topics** (`2 per domain`: `b1.1`–`b5.2` Beginner, `i1.1`–`i5.2` Intermediate) in both EN and TH (**60 new Markdown files** under `theory/beginner/{,th/}` and `theory/intermediate/{,th/}`), leaving `advanced` (`theory/` & `theory/th/`) completely untouched.
    - Uses level-tailored Markdown validators: **Beginner** (`<= 550` EN words / `<= 3,500` TH chars, 4 everyday sections, no mandatory KQL/SOC jargon); **Intermediate** (`<= 620` EN words / `<= 4,000` TH chars, 4 applied CS/CPE sections with KQL + TP/FP triage); **Advanced** unchanged.
    - Reuses registered `R11–R13` (Beginner) and `R14–R16` (Intermediate) from `docs/REFERENCES.md` (updating provenance notes, zero new `R-ID`s) and validates all embedded `https://` citations against `scripts/reference_sources.json`.

90. **Database Scoping, Idempotent Seeding & Sample Question Allocation (`Q2, Q8, Q10`)**:
    - Keeps `theory_translations` Zero-DDL via namespaced Domain Overview keys (`beginner:domain1..5`, `intermediate:domain1..5`, `advanced` unchanged) and adds `difficulty_level difficulty_level NOT NULL DEFAULT 'advanced'` to `user_theory_progress` with PK `(user_id, domain_id, difficulty_level)` (`init.sql` + idempotent `models/migrate.go`).
    - Upserts all 3 tracks idempotently in `scripts/load_theory_to_db.py`: `rag_documents` by `(domain_id, difficulty_level)` (`15` rows), `theory_subtopics` (`48` rows), and `theory_translations` (`63` TH rows), verified in CI (`--validate-only --require-all-th` + `scripts/test_theory_seeding.py`).
    - Draws 2 Formative Sample Questions for Beginner/Intermediate sub-topics directly from `(domain_id, difficulty_level)` excluding `Pre-Test ∪ Learn Seen` with `is_fallback = false` (preserving Zero-Overlap per level and `#108` JSON files untouched), while retaining `sub_topic_id` primary + fallback for `advanced`.

91. **Backend Isolation, Embedded FS Fallback, Header UX & Push-Right Checkpoint (`Q5, Q6, Q9`)**:
    - Adds `training_level` to `LearnDomainsResponse` and `LearnSubtopicDetailResponse` (+ Swagger regen), registers `OrderedTheorySubtopicsForLevel(level)` with full embedded FS fallback (`//go:embed theory`) across all 3 tracks (EN + TH), and enforces strict cross-level sub-topic isolation (`404` on foreign track IDs) plus level-scoped Stage 2 Theory Gate (`5/5` Domain Essentials in `GET /api/simulation/status` and `POST /api/simulation/start`).
    - Renders a read-only **Active Track Badge** (`Beginner` / `Intermediate` / `Advanced`) in `/learn` header for Learners and an interactive **Track Switcher (`Beginner | Intermediate | Advanced`)** wired to `?level=` for `specialist` and `admin`.
    - Uses **1 Push-Right Checkpoint** after authoring **Domain 1** (Beginner + Intermediate, EN + TH = 12 files) to confirm tone and depth before scaling to Domains 2–5 and finishing implementation autonomously.
    - See `workflows/multilevel_learning_theory_hub.md`.


## Canonical Terms (Issue #110: Multi-Level Adaptive Simulation & Bilingual Static Fallback Scenarios)

- **Level-Calibrated Telemetry Bounds**: Strict `initial_logs` count and noise envelopes enforced by `ValidateScenarioBaseCandidate` and `assembleInterleavedScenarioLogs` per `difficulty_level`: **Beginner** = `5–7` logs (`2–3` evidence, `2–4` plain-language noise, `0` decoy warnings); **Intermediate** = `8–12` logs (`3–4` evidence, `4–8` moderate noise, `0–1` decoy warning); **Advanced** = `>= 10` logs (unchanged). All 3 tracks share the canonical SIEM JSON schema and enforce **Zero-Thai-in-Logs**.
- **Strict Level Isolation (Simulation Engine)**: End-to-end guarantee that a learner on `beginner`, `intermediate`, or `advanced` can never receive a scenario from another track across LLM generation, static DB fallback queries, `loadScenarioDiversityHistory`, `EnsureScenarioPlaybookQuality`, or in-memory `GenerateFallbackScenarioForLevel` safety-net synthesis.
- **Unified Multi-Level Scenario Seed (`scenarios_seed.json`)**: Single runtime seed artifact generated by `scripts/generate_scenarios.py` merging the existing Advanced pool with `scripts/scenarios_beginner.json` (10 scenarios, `R11–R13`) and `scripts/scenarios_intermediate.json` (10 scenarios, `R14–R16`), upserted idempotently by `(title, domain_id, difficulty_level)` and validated in CI by `scripts/validate_scenario_banks.py`.
- **Beginner Inline Term Tooltips**: Static, client-side, zero-spoiler EN+TH glossary popovers rendered only for `beginner` learners on `SimulationPage.tsx` alongside the toggleable `SimulationBeginnerGuide` and read-only `ActiveTrackBadge`.

## Settled Decisions (Issue #110: Multi-Level Adaptive Simulation — `/loop-me` Q1–Q11)

92. **Level-Calibrated Telemetry, Playbook & Scoring Contract (`Q1, Q2, Q7, Q8`)**:
    - Preserves canonical SIEM JSON schema (`timestamp`, `source`, `severity`, `message`), **Zero-Thai-in-Logs**, 3-phase × 3-option playbook structure (`containment`, `eradication`, `recovery`; 1 correct + 2 distractors), `rubric-v2-evidence-click` weights (`20%` TP/FP, `40%` Findings with `-2 pts` noise penalty, `40%` Response), and ADR-0004 math (`0.70 old + 0.30 new`, `70.0%` threshold) uniformly across all 3 tracks for cross-track research comparability.
    - Calibrates difficulty via telemetry depth and language: **Beginner** (`5–7` logs, `0` decoys, 2 findings, 8–18 word everyday actions, optional/nullable `mitre_technique`, `Difficulty = 1`); **Intermediate** (`8–12` logs, `0–1` decoy, 2–3 findings, 12–25 word Junior SOC actions, required valid `mitre_technique`, `Difficulty = 2`); **Advanced** (`>= 10` logs, unchanged SY0-701 prompts/validators, `Difficulty = 3`).

93. **Bilingual Static Fallback Pool, Provenance Schema & CI Gate (`Q3, Q9`)**:
    - Adds nullable `source_ref TEXT` and `source_url TEXT` to `scenarios` (`init.sql`, `models/scenario.go`, `models/migrate.go`, `scripts/load_scenarios_to_db.py`) and updates `load_scenarios_to_db.py` upsert key to `(title, domain_id, difficulty_level)`.
    - Authors **10 Beginner** (`scripts/scenarios_beginner.json`, citing `R11–R13`) and **10 Intermediate** (`scripts/scenarios_intermediate.json`, citing `R14–R16`) bilingual EN+TH scenarios (`2/domain` across D1–D5, `6 TP + 4 FP` per track), merged into unified `scenarios_seed.json` via `scripts/generate_scenarios.py`, updated in `docs/REFERENCES.md`, and enforced in `.github/workflows/ci.yml` via `scripts/validate_scenario_banks.py`.

94. **Hard Level Isolation, Versioning Metadata & Frontend UX (`Q4, Q5, Q6, Q10, Q11`)**:
    - Propagates `trainingLevel` through `StartScenario`, `attemptDynamicScenarioGeneration`, `loadScenarioDiversityHistory`, `EnsureScenarioPlaybookQuality`, and `GenerateFallbackScenarioForLevel` (with dedicated Beginner & Intermediate bilingual in-memory templates).
    - Stamps `difficulty_level = trainingLevel`, `prompt_version = "prompt-v2-multilevel"`, and `blueprint_version = "blueprint-v2-" + trainingLevel` on new sessions/snapshots.
    - Displays a shared read-only **Active Track Badge** (no mid-simulation track switcher) on `SimulationPage.tsx` and `ScenarioResultPage.tsx`, keeps `SimulationBeginnerGuide` toggleable across all Beginner scenarios (expanded on Scenario 1), and adds zero-spoiler client-side EN+TH inline term tooltips for Beginner learners.
    - See `workflows/multilevel_adaptive_simulation.md`.


## Canonical Terms (Epic #106 Closure: Multi-Level & Scenario-Volume Research Analytics)

- **Track Comparison Table (ตารางเปรียบเทียบข้ามแทร็ก / Table 4)**: Publication-ready 3-row summary (`beginner`, `intermediate`, `advanced`) on `AdminStatisticsPage` comparing `n`, Pre-Test, Post-Test, Learning Gain, Completed Scenarios, CSUQ Overall, and NASA-TLX Workload over the Evaluated Cohort.
- **Scenario Volume Buckets (ช่วงปริมาณสถานการณ์)**: Four fixed `completed_scenarios` strata (`0` Early-Pass / No Simulation, `1–5` Short, `6–10` Standard, `11–15` Extended) isolating early-passers from simulated cohorts when analyzing Pre→Post Learning Gain.
- **Scenario-Volume Spearman Correlations (สหสัมพันธ์สเปียร์แมนปริมาณสถานการณ์กับพัฒนาการ)**: Dual non-parametric rank correlations (`n >= 5` and zero-variance guarded): primary `completed_scenarios_vs_learning_gain` (plotted as an SVG-exportable Scatter Figure) and secondary `selected_max_scenarios_vs_learning_gain` (intent-to-treat cap analysis).

## Settled Decisions (Epic #106 Closure: Multi-Level Research Analytics & 3-Track Acceptance — `/loop-me` R1–R3)

95. **Epic #106 Closure Scope & Boundary with `#111` (`R1 Q1–Q2`)**:
    - All 4 sub-issues (`#107`–`#110`) are already closed; closing Epic `#106` adds the remaining Multi-Level & Scenario-Volume Research Analytics to Admin Paper Statistics/Evaluations and runs a full 3-track E2E acceptance sweep.
    - `#111` (`Training Level-Up Prompt`) remains strictly out of scope as an independent follow-up feature.

96. **Zero-DDL Snapshot, Uniform `?level=` Filter & Evaluated Cohort Alignment (`R2 Q1–Q4`, `R3 Q1–Q3`)**:
    - Snapshots `training_level` and `selected_max_scenarios` inside `evaluation_metrics.skill_gap_summary` JSONB on new submissions (zero `init.sql` changes), falling back to joined `users` + `ResolveMaxScenariosFromState` for legacy records.
    - Supports `?level=all|beginner|intermediate|advanced` (`400 EVALUATION_INVALID_TRAINING_LEVEL` on invalid input) uniformly across `/api/admin/evaluations/statistics`, `/api/admin/evaluations`, and `/api/admin/evaluations/export` (with `training_level` and `selected_max_scenarios` columns in CSV/JSON).
    - Keeps Paper Statistics strictly on the **Evaluated Cohort** for 100% `n` parity across Tables 1–4, 4 Volume Buckets (`0`, `1–5`, `6–10`, `11–15`), Spearman correlations (`completed_scenarios` primary + `selected_max_scenarios` secondary), Scatter SVG export, Copy LaTeX/Markdown, and EN/TH Academic Results Paragraph.

97. **Automated 3-Track Verification & Push-Right Closure Checkpoint (`R2 Q5`)**:
    - Runs Go + Frontend unit/build tests, all 3-track content/seed validators (`validate_question_banks.py`, `load_theory_to_db.py --validate-only --require-all-th`, `validate_scenario_banks.py`, `validate_evidence_mapping.py`), and a live 3-track E2E sweep, then presents **1 Push-Right Closure Brief** for user approval before closing Epic `#106`.
    - See `workflows/multilevel_research_analytics_and_epic_closure.md`.


## Canonical Terms (Issue #111: Training Level-Up Prompt & Multi-Track Continuity)

- **Training Level-Up (การเลื่อนระดับแทร็กการฝึก)**: Strictly one-way upward track promotion (`beginner → intermediate → advanced`) within a single learner account via `POST /api/training/level-up`, preserving all prior track records while initializing a clean run on the target track.
- **Level-Up Eligibility Reasons (`level_up_reason`)**: Dual backend-authoritative triggers evaluated on the learner's active `training_level` (when `next_training_level` is available in `ComputeAvailableLevels`):
  - `pre_test_early_pass`: Learner scored `>= 70%` across all 5 domains on the active track's Pre-Test with `completed_scenarios === 0` and no completed Post-Test yet.
  - `post_test_completed`: Learner completed the active track's Post-Test (any score, highest precedence).
- **1-Verification-Scenario Early-Pass Rule**: When an `advanced` learner (no higher track, Level-Up callout hidden) or a `beginner`/`intermediate` learner who chooses **"Continue in Current Level"** scores `>= 70%` across all 5 domains on Pre-Test, they complete **1 simulation scenario** (`MinScenarios = 1`); if all 5 domains remain `>= 70%` afterward, Post-Test unlocks immediately.
- **Level Transition Audit (`training_level_transitions`)**: Append-only table recording `(user_id, from_level, to_level, reason, previous_max_scenarios, new_max_scenarios, created_at)` for Admin Learner History and Research Analytics.

## Settled Decisions (Issue #111: Training Level-Up Prompt — `/loop-me` R1–R2)

98. **Dual Triggers, One-Way Progression & Target Availability Guard (`R1 Q1, Q4`, `R2 Q6, Q9`)**:
    - Unlocks Level-Up for `beginner` and `intermediate` learners on either **`pre_test_early_pass`** (`>= 70%` all 5 domains on Pre-Test with `0` completed scenarios) or **`post_test_completed`** (any completed Post-Test on the current track), gated by `services.ComputeAvailableLevels(db)`.
    - Strictly one-way upward (`beginner → intermediate → advanced`; no downgrading). Declining ("Continue in Current Level") is non-blocking and leaves Level-Up accessible from `EvaluationPage` and `ProfilePage` while `level_up_eligible === true`.
    - On `advanced` (and declined `beginner`/`intermediate`) with 5/5 Pre-Test early pass, learners follow the **1-Verification-Scenario Early-Pass Rule** (`MinScenarios = 1` → immediate Post-Test unlock if all 5 domains remain `>= 70%`).

99. **Per-Level Skill Profile Scoping, Auto-Abandon & Audit Trail (`R1 Q2, Q3`, `R2 Q7, Q8`)**:
    - Adds `difficulty_level` to `user_skill_profiles` (`UNIQUE (user_id, difficulty_level, domain_id)`) and `user_proficiency_history` with idempotent backfill, adds `training_level_transitions`, and scopes all active-run queries (`GetStatus`, `StartScenario`, `StartPreTest`, `StartPostTest`, `GetLearnerTrainingState`, `GetResearchSummary`) to the learner's active `training_level`.
    - `POST /api/training/level-up` atomically auto-abandons any `in_progress` exam/simulation sessions on the old track, updates `training_level` + optional bounded `selected_max_scenarios`, resets `training_config_locked_at = NULL`, logs `training_level_transitions`, and routes the learner to `/pre-test`.

100. **Multi-Track Analytics Isolation & Interactive Bilingual UX (`R1 Q5`, `R2 Q10`)**:
     - `GET /api/analytics/research-summary` defaults to active `training_level` (with optional `?level=`); Admin Learner Inspector and Paper Analytics enforce strict per-level Pre/Post pairing and display `level_transitions` + level badges in `/admin/learners/:id/history`.
     - Upgrades `PreTestLevelUpCallout` (EN/TH) with confirmation modal + `selected_max_scenarios` confirmation across `ExamReviewPage`, `EvaluationPage`, and `ProfilePage`.
     - See `workflows/training_level_up_prompt.md`.
