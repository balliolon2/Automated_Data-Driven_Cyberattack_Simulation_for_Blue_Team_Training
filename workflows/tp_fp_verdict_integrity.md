# Workflow: TP/FP Verdict Integrity (Issue #100)

## Objective
Make sure the stored True Positive / False Positive verdict of every Scenario always matches the verdict its content was written for (logs, findings, `tp_fp_explanation`). That way the Triage Classification badge (Correct/Incorrect) and the Explanation on `/simulation/result` never contradict each other. The fix also repairs scenarios that are already corrupted.

Delivery: **one PR** that includes the root-cause fix, the generation guard, regression tests, and the repair script. It must pass CI and `scripts/test_integration.py` **before the morning of Tue Dec 1** (live run that afternoon).

---

## 1. Loop Profile

- **Loop Name**: Scenario Verdict Integrity Loop
- **Trigger (event)**: every AI scenario generation and persistence (`SimulationController` → `services.GenerateLLMScenarioWithContext` → `sc.DB.Create(aiScenario)`).
- **One-off repair run**: run once by the user, after deploy (see §5).
- **Checkpoint**: a single one, the user reviews the repair dry-run summary before `--apply`. Generation itself runs autonomously.

---

## 2. Root Cause (proven)

`models/scenario.go:17`:

```go
IsTruePositive bool `gorm:"not null;default:true" json:"is_true_positive"`
```

GORM skips zero values for fields that have a `default` tag. A GORM DryRun of `Create(&Scenario{IsTruePositive: false})` emits:

```sql
INSERT INTO "scenarios" (..., "is_true_positive", ...) VALUES (..., true, ...)
```

Consequences:
1. Every AI-generated **False Positive** scenario is stored with `is_true_positive = true`. Its content (benign context log, `verdict_support: "benign"` findings, "This is a False Positive…" explanation) is still FP.
2. `services/evaluator.go:79` (`input.IsTruePositive == scenario.IsTruePositive`) therefore marks **TP as Correct** and **FP as Incorrect**, while the explanation says False Positive. Both symptoms in #100 come from this.
3. The TP/FP cadence in `BuildScenarioDiversityContext` (`services/llm_service.go:216-234`) reads history from the DB (`simulation_controller.go:~1979`). It sees only TP, so it requests FP far more often than the intended ~30%.

The static pool is not affected, because `scripts/load_scenarios_to_db.py` inserts with raw SQL.

---

## 3. Changes

### 3.1 Root-cause fix (model tag)
- Change `models.Scenario.IsTruePositive` tag to `gorm:"not null"` (remove `default:true`).
- **Do not** touch `init.sql`. The DB default `is_true_positive BOOLEAN NOT NULL DEFAULT true` stays. No schema change.

### 3.2 Generation guard (defense-in-depth)
In `GenerateLLMScenarioWithContext` (`services/llm_service.go`):
1. Right after **each** `parseAIMicroScenario` call (the initial call and the evidence-retry callback), overwrite `micro.IsTruePositive = divCtx.TargetIsTruePositive`. If the LLM's value differed, `log.Printf("[LLM] verdict mismatch: llm=%t target=%t; forcing target", ...)`.
2. Tighten `validateMappedFindings` (`services/scenario_evidence.go:~841`):
   - TP: requires ≥1 `malicious` finding (existing rule).
   - FP: requires ≥1 `benign` finding plus a benign context log (existing rules), **and must have zero `malicious` findings** (new error: `"False Positive must not contain malicious findings"`).
   - Apply the same new FP rule in the persisted-scenario validator around `scenario_evidence.go:~1641` (`if !s.IsTruePositive { ... }`).
3. Violations go through the existing flow: evidence retry → deterministic fallback → `ValidateScenarioCandidate` failure → static pool. Do not add a new fallback path.
4. Do **not** add text matching on `tp_fp_explanation` as a validation rule.

### 3.3 Regression tests (Go)
- `models` test: GORM DryRun (`DisableAutomaticPing: true`, `ToSQL`) of `Create(&Scenario{IsTruePositive: false, ...})` must emit `false` for `is_true_positive`.
- `services` tests:
  - LLM returns `is_true_positive: true` while target is FP → resulting scenario has `IsTruePositive == false`.
  - FP scenario with a `malicious` finding → `validateMappedFindings` returns the new error.
  - Existing FP/TP evidence tests still pass.
- `ScoreSubmission` test: FP scenario + learner FP → `TPFPCorrect == true`; learner TP → `false`.

---

## 4. Data Repair Script

`scripts/repair_tp_fp_verdicts.py`, Python + `psycopg2`, connects via `DATABASE_URL` (no hardcoded credentials).

### 4.1 Classification rule
For each row in `scenarios` (and each `scenario_snapshots.scenario_data`), read `expected_outcomes.findings[].verdict_support`:

| Findings contain | Inferred verdict |
|---|---|
| ≥1 `benign` and 0 `malicious` | **FP** (`false`) |
| ≥1 `malicious` and 0 `benign` | **TP** (`true`) |
| both, or no `verdict_support` at all | **ambiguous**: do not modify |

`supporting` findings are ignored. Only rows whose stored value differs from the inferred verdict are mismatches.

### 4.2 Modes
- Default is `--dry-run`, which prints the report and writes nothing.
- `--apply` performs all updates in **one transaction**: `UPDATE scenarios SET is_true_positive = <inferred>` for mismatched scenario rows, and `jsonb_set(scenario_data, '{is_true_positive}', <inferred>)` for mismatched snapshots. Re-running is idempotent (nothing left to change → 0 updates).

### 4.3 Report (stdout, also written as JSON to `scripts/output/repair_tp_fp_report_<timestamp>.json`)
1. **Summary counts**: scanned / mismatched (to fix) / ambiguous / unchanged, for scenarios and snapshots separately.
2. **To fix**: `scenario_id`, title, stored → inferred, first 80 chars of `tp_fp_explanation`.
3. **Ambiguous**: same fields, plus the finding verdict breakdown. Not modified.
4. **Affected completed sessions** (for reference only, **no rescoring**): `session_id`, `user_id`, user nickname, `completed_at`, `final_score`, the learner's recorded `triage_alert.user_choice`, and whether the recorded `is_correct` would flip under the corrected verdict.

Past `simulation_sessions` scores and `user_skill_profiles` are **not** recomputed.

---

## 5. Checkpoint: Repair Run (user, on GCP, after deploy)

1. Deploy the PR.
2. Run `python scripts/repair_tp_fp_verdicts.py` (dry-run).
3. **Brief to review**: the summary counts plus the To-fix and Ambiguous tables. Confirm that the To-fix rows have FP-sounding explanations.
4. Run `python scripts/repair_tp_fp_verdicts.py --apply`.
5. Re-run the dry-run and confirm 0 mismatches.

---

## 6. Acceptance Criteria

- [ ] `go build` passes, `go test ./...` passes, and the new tests in §3.3 are present.
- [ ] A newly generated AI FP scenario is stored with `is_true_positive = false` (check the DB row and the session snapshot).
- [ ] Learner selects FP on an FP scenario → result shows **Correct**. Selecting TP → **Incorrect**. The explanation is consistent in both cases.
- [ ] `scripts/test_integration.py` passes.
- [ ] The repair script's dry-run writes nothing, `--apply` is a single transaction, and a second run reports 0 mismatches.
- [ ] `init.sql` is unchanged.

---

## 7. Out of Scope

- The `IsActive bool gorm:"default:true"` fields in `models/user.go:22` and `models/exam.go:19` have the same bug class. This is tracked in a **separate issue**.
- Rescoring past sessions or recomputing proficiency.
- Validating `tp_fp_explanation` wording.
