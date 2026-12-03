package controllers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"cybersim/dto"
	"cybersim/models"
	"cybersim/services"

	"github.com/gin-gonic/gin"
)

func TestSanitizeScenario_DeterministicSessionScopedShuffleAndScoringInvariance(t *testing.T) {
	scenario := *services.GenerateFallbackScenario("domain4", "Security Operations")
	scenario.ScenarioID = "scen-shuffle-test-01"

	t.Run("strips sensitive fields and preserves id and label", func(t *testing.T) {
		sanitized := sanitizeScenario(scenario, "sess-alpha-001")
		stepsMap, ok := sanitized.PlaybookSteps.(map[string]interface{})
		if !ok {
			t.Fatalf("expected sanitized PlaybookSteps to be map[string]interface{}")
		}

		for _, phase := range []string{"containment", "eradication", "recovery"} {
			actions, ok := stepsMap[phase].([]map[string]interface{})
			if !ok {
				t.Fatalf("expected phase %s to be []map[string]interface{}", phase)
			}
			if len(actions) < 3 {
				t.Fatalf("expected at least 3 actions in phase %s, got %d", phase, len(actions))
			}
			for _, act := range actions {
				if _, hasID := act["id"]; !hasID {
					t.Errorf("missing id in sanitized action: %v", act)
				}
				if _, hasLabel := act["label"]; !hasLabel {
					t.Errorf("missing label in sanitized action: %v", act)
				}
				if _, hasCorrect := act["is_correct"]; hasCorrect {
					t.Errorf("leaked is_correct in sanitized action: %v", act)
				}
				if _, hasPoints := act["points"]; hasPoints {
					t.Errorf("leaked points in sanitized action: %v", act)
				}
				if _, hasExplanation := act["explanation"]; hasExplanation {
					t.Errorf("leaked explanation in sanitized action: %v", act)
				}
			}
		}
	})

	t.Run("exposes only total_findings from expected outcomes", func(t *testing.T) {
		sanitized := sanitizeScenario(scenario, "sess-total-findings")
		if sanitized.TotalFindings != 1 {
			t.Fatalf("TotalFindings = %d, want 1", sanitized.TotalFindings)
		}
	})

	t.Run("produces identical option order across repeated calls for the same session_id (refresh stability)", func(t *testing.T) {
		sessionID := "sess-refresh-stability-99"
		first := sanitizeScenario(scenario, sessionID)
		firstDirect := sanitizePlaybookSteps(scenario.PlaybookSteps, sessionID)
		if !reflect.DeepEqual(first.PlaybookSteps, firstDirect) {
			t.Fatalf("expected sanitizeScenario and sanitizePlaybookSteps to produce identical PlaybookSteps")
		}
		for i := 0; i < 10; i++ {
			next := sanitizeScenario(scenario, sessionID)
			if !reflect.DeepEqual(first.PlaybookSteps, next.PlaybookSteps) {
				t.Fatalf("iteration %d: option order changed for same sessionID %s", i, sessionID)
			}
		}
	})

	t.Run("distributes correct option across non-zero indices across different session_ids", func(t *testing.T) {
		nonZeroIndexSeen := map[string]bool{
			"containment": false,
			"eradication": false,
			"recovery":    false,
		}
		correctIDs := map[string]string{
			"containment": "c1",
			"eradication": "e1",
			"recovery":    "r1",
		}

		for i := 0; i < 30; i++ {
			sessID := fmt.Sprintf("sess-distribution-%d", i)
			sanitized := sanitizeScenario(scenario, sessID)
			stepsMap := sanitized.PlaybookSteps.(map[string]interface{})

			for _, phase := range []string{"containment", "eradication", "recovery"} {
				actions := stepsMap[phase].([]map[string]interface{})
				if actions[0]["id"] != correctIDs[phase] {
					nonZeroIndexSeen[phase] = true
				}
			}
		}

		for phase, seen := range nonZeroIndexSeen {
			if !seen {
				t.Errorf("phase %s: correct option remained stuck at index 0 across all 30 sessions", phase)
			}
		}
	})

	t.Run("scoring via ScoreSubmission and Domain Breakdown are 100% invariant to shuffled display order", func(t *testing.T) {
		firstEvidenceIdx := firstEvidenceIndexForTest(t, scenario)
		baselineResult := services.ScoreSubmission(scenario, models.SubmitScenarioInput{
			SessionID:          "sess-score-baseline",
			IsTruePositive:     true,
			TPFPSelected:       true,
			SelectedActions:    []string{"c1", "e1", "r1"},
			SelectedLogIndices: []int{firstEvidenceIdx},
		})

		if baselineResult.TotalScore != 100.0 {
			t.Fatalf("expected baseline TotalScore 100.0, got %f", baselineResult.TotalScore)
		}

		for i := 0; i < 10; i++ {
			sessID := fmt.Sprintf("sess-score-shuffled-%d", i)
			_ = sanitizeScenario(scenario, sessID)

			res := services.ScoreSubmission(scenario, models.SubmitScenarioInput{
				SessionID:          sessID,
				IsTruePositive:     true,
				TPFPSelected:       true,
				SelectedActions:    []string{"r1", "c1", "e1"},
				SelectedLogIndices: []int{firstEvidenceIdx},
			})

			if res.TotalScore != baselineResult.TotalScore || res.ResponsePoints != baselineResult.ResponsePoints {
				t.Errorf("session %s: score changed after shuffling: got TotalScore=%f ResponsePoints=%f", sessID, res.TotalScore, res.ResponsePoints)
			}
			if !reflect.DeepEqual(res.DomainScores, baselineResult.DomainScores) {
				t.Errorf("session %s: DomainScores changed after shuffling: got %v, want %v", sessID, res.DomainScores, baselineResult.DomainScores)
			}
			if !reflect.DeepEqual(res.DomainScoreMap, baselineResult.DomainScoreMap) {
				t.Errorf("session %s: DomainScoreMap changed after shuffling: got %v, want %v", sessID, res.DomainScoreMap, baselineResult.DomainScoreMap)
			}
		}
	})
}

func firstEvidenceIndexForTest(t *testing.T, scenario models.Scenario) int {
	t.Helper()
	outcomes, ok := scenario.ExpectedOutcomes.(map[string]interface{})
	if !ok {
		t.Fatalf("expected_outcomes must be map")
	}
	findings := findingsFromOutcomes(outcomes["key_findings"])
	if len(findings) == 0 {
		t.Fatalf("expected at least 1 key finding")
	}
	switch indices := findings[0]["evidence_log_indices"].(type) {
	case []int:
		if len(indices) > 0 {
			return indices[0]
		}
	case []interface{}:
		if len(indices) > 0 {
			if v, ok := indices[0].(int); ok {
				return v
			}
			if v, ok := indices[0].(float64); ok {
				return int(v)
			}
		}
	}
	t.Fatalf("could not extract first evidence index from %v", findings[0])
	return 0
}

func TestBuildHistoryEntriesFromSessions_ExtractsSubtopicStyleAndEntities(t *testing.T) {
	scen1 := *services.GenerateFallbackScenario("domain2", "Threats, Vulnerabilities, and Mitigations")
	scen2 := *services.GenerateFallbackScenario("domain3", "Security Architecture")
	scen2.IsTruePositive = false

	sessions := []models.SimulationSession{
		{
			SessionID:       "sess-2",
			ScenarioID:      "sc-2",
			SelectionReason: "lowest_proficiency: domain3 (score: 55.0%, threshold: 70.0%) | subtopic: 3.2 | archetype: Approved Cloud Staging Bastion Troubleshooting | style: cloud_guardrail_alert",
		},
		{
			SessionID:       "sess-1",
			ScenarioID:      "sc-1",
			SelectionReason: "lowest_proficiency: domain2 (score: 40.0%, threshold: 70.0%) | subtopic: 2.2 | archetype: Spearphishing Attachment & Living-off-the-Land Execution | style: helpdesk_user_report",
		},
	}

	entries := buildHistoryEntriesFromSessions(sessions, func(sess models.SimulationSession) (models.Scenario, bool) {
		if sess.SessionID == "sess-2" {
			return scen2, true
		}
		return scen1, true
	})

	if len(entries) != 2 {
		t.Fatalf("expected 2 history entries, got %d", len(entries))
	}
	if entries[0].SubTopicID != "3.2" || entries[0].BriefingStyle != "cloud_guardrail_alert" || entries[0].IsTruePositive {
		t.Fatalf("unexpected first history entry: %+v", entries[0])
	}
	if entries[1].SubTopicID != "2.2" || entries[1].BriefingStyle != "helpdesk_user_report" || entries[1].TargetHost != "WS-FINANCE04" || entries[1].AttackerIP != "185.220.101.99" {
		t.Fatalf("unexpected second history entry: %+v", entries[1])
	}

	unresolved := buildHistoryEntriesFromSessions(sessions[:1], func(models.SimulationSession) (models.Scenario, bool) {
		return models.Scenario{}, false
	})
	if len(unresolved) != 1 || !unresolved[0].SkipCadenceVote {
		t.Fatalf("expected unresolved session scenario to mark SkipCadenceVote=true, got %+v", unresolved)
	}
}

func TestSimulationController_LockUserStartSerializesSameUser(t *testing.T) {
	sc := &SimulationController{}

	t.Run("serializes concurrent calls for the same user and cleans up lock entries", func(t *testing.T) {
		var inFlight atomic.Int32
		var maxInFlight atomic.Int32
		var wg sync.WaitGroup

		for i := 0; i < 4; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				unlock := sc.lockUserStart("user-same")
				cur := inFlight.Add(1)
				for {
					prev := maxInFlight.Load()
					if cur <= prev || maxInFlight.CompareAndSwap(prev, cur) {
						break
					}
				}
				time.Sleep(15 * time.Millisecond)
				inFlight.Add(-1)
				unlock()
			}()
		}
		wg.Wait()

		if maxInFlight.Load() != 1 {
			t.Fatalf("expected max concurrent calls for same user to be 1, got %d", maxInFlight.Load())
		}
		sc.startMu.Lock()
		remaining := len(sc.userStartLocks)
		sc.startMu.Unlock()
		if remaining != 0 {
			t.Fatalf("expected userStartLocks map to clean up after unlock, got %d entry(ies)", remaining)
		}
	})

	t.Run("allows distinct users to start scenarios concurrently", func(t *testing.T) {
		enteredBoth := make(chan struct{})
		var arrived atomic.Int32
		var wg sync.WaitGroup

		for _, uid := range []string{"user-a", "user-b"} {
			uid := uid
			wg.Add(1)
			go func() {
				defer wg.Done()
				unlock := sc.lockUserStart(uid)
				defer unlock()
				if arrived.Add(1) == 2 {
					close(enteredBoth)
				}
				select {
				case <-enteredBoth:
				case <-time.After(1 * time.Second):
					t.Errorf("distinct users blocked each other on %s", uid)
				}
			}()
		}
		wg.Wait()
	})
}

func TestSanitizeScenario_SanitizesTranslationsWithoutLeaks(t *testing.T) {
	scenario := models.Scenario{
		ScenarioID:      "scen-bilingual-sanitize-01",
		Title:           "MFA Push Fatigue Attack",
		Description:     "Multiple denied MFA pushes detected for user ajones.",
		DomainID:        "domain1",
		Difficulty:      2,
		IsTruePositive:  true,
		TpFpExplanation: "True Positive MFA fatigue",
		InitialLogs: []map[string]interface{}{
			{"timestamp": "2026-07-13T08:00:00Z", "source": "okta", "severity": "high", "message": "MFA push denied"},
		},
		ExpectedOutcomes: map[string]interface{}{
			"key_findings": []map[string]interface{}{
				{"id": "d1_f1", "description": "Repeated MFA denials", "points": 10},
			},
		},
		PlaybookSteps: map[string]interface{}{
			"containment": []map[string]interface{}{
				{"id": "d1_c1", "label": "Revoke active Okta sessions", "is_correct": true, "explanation": "Stops attacker session"},
				{"id": "d1_c2", "label": "Disable firewall completely", "is_correct": false, "explanation": "Dangerous distractor"},
				{"id": "d1_c3", "label": "Reset monitor brightness", "is_correct": false, "explanation": "Unrelated"},
			},
			"eradication": []map[string]interface{}{
				{"id": "d1_e1", "label": "Enforce FIDO2 keys", "is_correct": true, "explanation": "Phishing-resistant"},
				{"id": "d1_e2", "label": "Delete audit logs", "is_correct": false, "explanation": "Destroys evidence"},
				{"id": "d1_e3", "label": "Wipe smartphone", "is_correct": false, "explanation": "Wrong target"},
			},
			"recovery": []map[string]interface{}{
				{"id": "d1_r1", "label": "Rotate credentials and monitor", "is_correct": true, "explanation": "Safe recovery"},
				{"id": "d1_r2", "label": "Disable MFA for 48 hours", "is_correct": false, "explanation": "Weakens security"},
				{"id": "d1_r3", "label": "Reuse old password hash", "is_correct": false, "explanation": "Allows re-entry"},
			},
		},
		Translations: map[string]interface{}{
			"th": map[string]interface{}{
				"title":             "การโจมตี MFA Push Fatigue",
				"description":       "ตรวจพบการแจ้งเตือน MFA ที่ถูกปฏิเสธซ้ำๆ สำหรับผู้ใช้ ajones",
				"tp_fp_explanation": "คำอธิบายเฉลย True Positive ห้ามหลุดก่อนส่งคำตอบ",
				"findings": map[string]interface{}{
					"d1_f1": map[string]interface{}{
						"description": "ข้อความเฉลยจุดสังเกตที่ห้ามหลุด",
						"explanation": "คำอธิบายจุดสังเกตที่ห้ามหลุด",
					},
				},
				"playbook_steps": map[string]interface{}{
					"d1_c1": map[string]interface{}{"label": "เพิกถอน Okta session ทั้งหมดทันที", "explanation": "เหตุผลเฉลยที่ห้ามหลุด", "is_correct": true},
					"d1_c2": map[string]interface{}{"label": "ปิดไฟร์วอลล์ทั้งหมด", "explanation": "เหตุผลเฉลยที่ห้ามหลุด"},
					"d1_c3": map[string]interface{}{"label": "ปรับความสว่างหน้าจอ", "explanation": "เหตุผลเฉลยที่ห้ามหลุด"},
					"d1_e1": map[string]interface{}{"label": "บังคับใช้ FIDO2 WebAuthn", "explanation": "เหตุผลเฉลยที่ห้ามหลุด"},
					"d1_e2": map[string]interface{}{"label": "ลบ Audit Logs", "explanation": "เหตุผลเฉลยที่ห้ามหลุด"},
					"d1_e3": map[string]interface{}{"label": "ล้างเครื่องโทรศัพท์", "explanation": "เหตุผลเฉลยที่ห้ามหลุด"},
					"d1_r1": map[string]interface{}{"label": "หมุนเวียนรหัสผ่านและเฝ้าระวัง", "explanation": "เหตุผลเฉลยที่ห้ามหลุด"},
					"d1_r2": map[string]interface{}{"label": "ยกเว้น MFA 48 ชั่วโมง", "explanation": "เหตุผลเฉลยที่ห้ามหลุด"},
					"d1_r3": map[string]interface{}{"label": "ใช้รหัสผ่านเดิมซ้ำ", "explanation": "เหตุผลเฉลยที่ห้ามหลุด"},
				},
			},
		},
	}

	sanitized := sanitizeScenario(scenario, "sess-bilingual-01")
	transMap, ok := sanitized.Translations.(map[string]interface{})
	if !ok {
		t.Fatalf("expected sanitized Translations to be present map[string]interface{}, got %T", sanitized.Translations)
	}
	thMap, ok := transMap["th"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected sanitized translations.th map, got %T", transMap["th"])
	}
	if thMap["title"] != "การโจมตี MFA Push Fatigue" {
		t.Errorf("unexpected sanitized th title: %v", thMap["title"])
	}
	if thMap["description"] != "ตรวจพบการแจ้งเตือน MFA ที่ถูกปฏิเสธซ้ำๆ สำหรับผู้ใช้ ajones" {
		t.Errorf("unexpected sanitized th description: %v", thMap["description"])
	}
	if _, leaked := thMap["tp_fp_explanation"]; leaked {
		t.Fatalf("answer leak: sanitized translations.th exposed tp_fp_explanation")
	}
	if _, leaked := thMap["findings"]; leaked {
		t.Fatalf("answer leak: sanitized translations.th exposed findings")
	}
	pbMap, ok := thMap["playbook_steps"].(map[string]interface{})
	if !ok || len(pbMap) != 9 {
		t.Fatalf("expected 9 sanitized th playbook_steps entries, got %T (len=%d)", thMap["playbook_steps"], len(pbMap))
	}
	for id, rawStep := range pbMap {
		stepMap, ok := rawStep.(map[string]interface{})
		if !ok {
			t.Fatalf("step %s is not map: %T", id, rawStep)
		}
		if stepMap["label"] == "" {
			t.Errorf("step %s missing label", id)
		}
		if _, leaked := stepMap["explanation"]; leaked {
			t.Fatalf("answer leak: step %s exposed explanation", id)
		}
		if _, leaked := stepMap["is_correct"]; leaked {
			t.Fatalf("answer leak: step %s exposed is_correct", id)
		}
	}
}

func TestEvaluateStage2TheoryGate_IncludesCanonicalCode(t *testing.T) {
	gateErr := evaluateStage2TheoryGate("", "learner", 12, func() ([]string, []string) {
		return []string{}, []string{"domain1"}
	})
	if gateErr == nil {
		t.Fatal("expected TheoryGateErrorResponse")
	}
	if gateErr.Code != "SIM_THEORY_INCOMPLETE" {
		t.Fatalf("expected Code SIM_THEORY_INCOMPLETE, got %q", gateErr.Code)
	}
	if gateErr.Params["completed_count"] != 1 || gateErr.Params["total_domains"] != 5 {
		t.Fatalf("unexpected Params: %+v", gateErr.Params)
	}
	if gateErr.TotalSubtopics == nil || *gateErr.TotalSubtopics != 12 {
		t.Fatalf("expected dynamic TotalSubtopics=12, got %v", gateErr.TotalSubtopics)
	}
}

func TestEnsureScenarioStoryAndTranslation(t *testing.T) {
	translatedFixture := services.GenerateFallbackScenario("domain4", "Security Operations")
	translatedFixture.ScenarioID = "scen-legacy-test-01"

	t.Run("no-op when scenario already has complete EN+TH story beats", func(t *testing.T) {
		alreadyComplete := *translatedFixture
		var calls atomic.Int32
		sc := &SimulationController{
			upgradeStoryFn: func(ctx context.Context, s *models.Scenario) (string, map[string]any, error) {
				calls.Add(1)
				return "", map[string]any{}, nil
			},
		}
		sc.ensureScenarioStoryAndTranslation(context.Background(), &alreadyComplete)
		if calls.Load() != 0 {
			t.Fatalf("expected 0 upgrader calls when story and Thai translations are already complete, got %d", calls.Load())
		}
	})

	t.Run("fails open cleanly when LLM_API_KEY is unset", func(t *testing.T) {
		t.Setenv("LLM_API_KEY", "")
		legacy := *translatedFixture
		legacy.Description = "Old abrupt technical line."
		legacy.Translations = nil
		sc := &SimulationController{}
		sc.ensureScenarioStoryAndTranslation(context.Background(), &legacy)
		if legacy.Translations != nil || legacy.Description != "Old abrupt technical line." {
			t.Fatalf("expected legacy scenario to remain unchanged when LLM_API_KEY is unset")
		}
	})

	t.Run("upgrades legacy scenario to 4-beat EN+TH story and exposes sanitized non-spoiler fields", func(t *testing.T) {
		legacy := *translatedFixture
		legacy.Description = "Threat hunting flagged outbound beacons on WS-DEV09."
		legacy.Translations = nil
		expectedTrans, ok := translatedFixture.Translations.(map[string]any)
		if !ok {
			if typedMap, ok2 := translatedFixture.Translations.(map[string]interface{}); ok2 {
				expectedTrans = typedMap
			} else {
				t.Fatalf("unexpected fixture Translations type %T", translatedFixture.Translations)
			}
		}

		var calls atomic.Int32
		sc := &SimulationController{
			upgradeStoryFn: func(ctx context.Context, s *models.Scenario) (string, map[string]any, error) {
				calls.Add(1)
				return translatedFixture.Description, expectedTrans, nil
			},
		}

		sc.ensureScenarioStoryAndTranslation(context.Background(), &legacy)
		if calls.Load() != 1 {
			t.Fatalf("expected exactly 1 upgrader call, got %d", calls.Load())
		}
		if err := services.ValidateScenarioTranslationsTh(&legacy); err != nil {
			t.Fatalf("expected valid Thai translations after story backfill, got error: %v", err)
		}
		if !services.HasCompleteStory(&legacy) {
			t.Fatalf("expected complete EN+TH story beats after backfill")
		}

		// Calling again immediately on the upgraded scenario must not re-invoke LLM.
		sc.ensureScenarioStoryAndTranslation(context.Background(), &legacy)
		if calls.Load() != 1 {
			t.Fatalf("expected cached scenario not to re-run story upgrade, calls=%d", calls.Load())
		}

		sanitized := sanitizeScenario(legacy, "sess-backfill-01")
		if len(strings.Split(sanitized.Description, "\n\n")) != 3 {
			t.Fatalf("expected 3-paragraph EN description in sanitized response, got %q", sanitized.Description)
		}
		transMap, ok := sanitized.Translations.(map[string]interface{})
		if !ok {
			t.Fatalf("expected sanitized Translations map, got %T", sanitized.Translations)
		}
		thMap, ok := transMap["th"].(map[string]interface{})
		if !ok {
			t.Fatalf("expected sanitized translations.th, got %T", transMap["th"])
		}
		thDesc, _ := thMap["description"].(string)
		if len(strings.Split(thDesc, "\n\n")) != 3 {
			t.Fatalf("expected 3-paragraph TH description in sanitized translations.th, got %q", thDesc)
		}
		if _, leaked := thMap["tp_fp_explanation"]; leaked {
			t.Fatalf("sanitized translations.th leaked tp_fp_explanation")
		}
		if _, leaked := thMap["findings"]; leaked {
			t.Fatalf("sanitized translations.th leaked findings")
		}
	})
}

func TestAttemptDynamicScenarioGeneration_ConcurrencyShedding(t *testing.T) {
	t.Setenv("LLM_API_KEY", "sk-test-dummy-key")
	lim := services.NewLLMLimiter(1)
	holdRelease, acquired := lim.TryAcquire()
	if !acquired {
		t.Fatalf("expected initial permit acquisition to succeed")
	}

	var llmCalls atomic.Int32
	sc := &SimulationController{
		tryAcquireLLMSlotFn: lim.TryAcquire,
		generateLLMScenarioFn: func(context.Context, string, string, float64, []models.UserSkillProfile, services.ScenarioDiversityContext) (*models.Scenario, error) {
			llmCalls.Add(1)
			return nil, fmt.Errorf("upstream simulated failure")
		},
	}

	// While permit is saturated, controller must shed immediately without calling upstream LLM.
	genType, reason, _, scen := sc.attemptDynamicScenarioGeneration(
		"domain4",
		"Security Operations",
		40.0,
		nil,
		services.ScenarioDiversityContext{},
	)
	if llmCalls.Load() != 0 {
		t.Fatalf("expected 0 upstream LLM calls during saturation, got %d", llmCalls.Load())
	}
	if genType != "static_fallback" || reason != "llm_concurrency_shed" || scen != nil {
		t.Fatalf("got type=%q reason=%q scen=%v, want static_fallback / llm_concurrency_shed / nil", genType, reason, scen)
	}

	// Once released, controller acquires permit, calls upstream LLM once, and releases cleanly.
	holdRelease()
	genType, reason, _, _ = sc.attemptDynamicScenarioGeneration(
		"domain4",
		"Security Operations",
		40.0,
		nil,
		services.ScenarioDiversityContext{},
	)
	if llmCalls.Load() != 1 {
		t.Fatalf("expected 1 LLM call after permit release, got %d", llmCalls.Load())
	}
	if genType != "static_fallback" || !strings.Contains(reason, "upstream simulated failure") {
		t.Fatalf("unexpected fallback after upstream error: type=%q reason=%q", genType, reason)
	}
	// Verify permit was cleanly released even on upstream error.
	relAfter, okAfter := lim.TryAcquire()
	if !okAfter {
		t.Fatalf("expected LLM permit to be released after failed generation")
	}
	relAfter()
}

func TestAttemptDynamicScenarioGeneration_EmptyKeyAndSuccessPaths(t *testing.T) {
	t.Run("whitespace_api_key_skips_limiter_without_consuming_slot", func(t *testing.T) {
		t.Setenv("LLM_API_KEY", "   ")
		var acquireCalls atomic.Int32
		sc := &SimulationController{
			tryAcquireLLMSlotFn: func() (func(), bool) {
				acquireCalls.Add(1)
				return func() {}, true
			},
		}
		genType, reason, _, scen := sc.attemptDynamicScenarioGeneration(
			"domain4",
			"Security Operations",
			40.0,
			nil,
			services.ScenarioDiversityContext{},
		)
		if acquireCalls.Load() != 0 {
			t.Fatalf("expected 0 limiter acquisitions when LLM_API_KEY is blank, got %d", acquireCalls.Load())
		}
		if genType != "static_fallback" || !strings.Contains(reason, "not configured") || scen != nil {
			t.Fatalf("unexpected result for blank API key: type=%q reason=%q scen=%v", genType, reason, scen)
		}
	})

	t.Run("ai_generated_success_formats_reason_and_releases_permit", func(t *testing.T) {
		t.Setenv("LLM_API_KEY", "sk-test-dummy-key")
		lim := services.NewLLMLimiter(1)
		sc := &SimulationController{
			tryAcquireLLMSlotFn: lim.TryAcquire,
			generateLLMScenarioFn: func(context.Context, string, string, float64, []models.UserSkillProfile, services.ScenarioDiversityContext) (*models.Scenario, error) {
				return &models.Scenario{
					ScenarioID: "sc-ai-1",
					Title:      "Synthetic DNS Exfil",
				}, nil
			},
		}
		genType, reason, selReason, scen := sc.attemptDynamicScenarioGeneration(
			"domain4",
			"Security Operations",
			42.5,
			nil,
			services.ScenarioDiversityContext{
				TargetSubTopicID:    "4.1",
				TargetArchetype:     "dns_tunneling",
				TargetBriefingStyle: "urgent_escalation",
			},
		)
		if genType != "ai_generated" || reason != "" || scen == nil || scen.ScenarioID != "sc-ai-1" {
			t.Fatalf("unexpected ai_generated result: type=%q reason=%q scen=%v", genType, reason, scen)
		}
		if !strings.Contains(selReason, "subtopic: 4.1") || !strings.Contains(selReason, "archetype: dns_tunneling") {
			t.Fatalf("expected diversity metadata in selection reason, got %q", selReason)
		}
		rel, ok := lim.TryAcquire()
		if !ok {
			t.Fatalf("expected permit to be released after ai_generated success")
		}
		rel()
	})
}

func TestBuildSimulationStatusResponse_PostTestEligibilityAndReason(t *testing.T) {
	t.Setenv("MAX_SCENARIOS_CAP", "15")

	failing := []models.UserSkillProfile{
		{DomainID: "domain1", ProficiencyScore: 80},
		{DomainID: "domain2", ProficiencyScore: 55},
		{DomainID: "domain3", ProficiencyScore: 75},
		{DomainID: "domain4", ProficiencyScore: 85},
		{DomainID: "domain5", ProficiencyScore: 90},
	}
	passing := []models.UserSkillProfile{
		{DomainID: "domain1", ProficiencyScore: 80},
		{DomainID: "domain2", ProficiencyScore: 70},
		{DomainID: "domain3", ProficiencyScore: 75},
		{DomainID: "domain4", ProficiencyScore: 85},
		{DomainID: "domain5", ProficiencyScore: 90},
	}

	t.Run("locked when below cap and failing domain", func(t *testing.T) {
		resp := buildSimulationStatusResponse(failing, 14, true, []string{"domain1", "domain2", "domain3", "domain4", "domain5"}, nil)
		if !resp.NeedsTraining || resp.PostTestEligible || resp.PostTestUnlockReason != "" {
			t.Fatalf("expected locked status, got needs=%v eligible=%v reason=%q", resp.NeedsTraining, resp.PostTestEligible, resp.PostTestUnlockReason)
		}
	})

	t.Run("unlocked via max_scenarios_reached when cap reached below 70%", func(t *testing.T) {
		resp := buildSimulationStatusResponse(failing, 15, true, []string{"domain1", "domain2", "domain3", "domain4", "domain5"}, nil)
		if resp.NeedsTraining || !resp.PostTestEligible || resp.PostTestUnlockReason != services.PostTestUnlockReasonMaxScenariosReached {
			t.Fatalf("expected max_scenarios_reached unlock, got needs=%v eligible=%v reason=%q", resp.NeedsTraining, resp.PostTestEligible, resp.PostTestUnlockReason)
		}
		if resp.AllDomainsPassed {
			t.Fatalf("expected AllDomainsPassed=false when unlocked by cap")
		}
	})

	t.Run("unlocked via all_domains_passed takes precedence at cap", func(t *testing.T) {
		resp := buildSimulationStatusResponse(passing, 15, true, []string{"domain1", "domain2", "domain3", "domain4", "domain5"}, nil)
		if resp.NeedsTraining || !resp.PostTestEligible || !resp.AllDomainsPassed || resp.PostTestUnlockReason != services.PostTestUnlockReasonAllDomainsPassed {
			t.Fatalf("expected all_domains_passed precedence, got %+v", resp)
		}
	})

	t.Run("reflects custom MAX_SCENARIOS_CAP in MaxScenarios and cap unlock", func(t *testing.T) {
		t.Setenv("MAX_SCENARIOS_CAP", "10")
		resp := buildSimulationStatusResponse(failing, 10, true, []string{"domain1", "domain2", "domain3", "domain4", "domain5"}, nil)
		if resp.MaxScenarios != 10 || resp.CompletedScenarios != 10 {
			t.Fatalf("expected 10/10, got %d/%d", resp.CompletedScenarios, resp.MaxScenarios)
		}
		if !resp.PostTestEligible || resp.PostTestUnlockReason != services.PostTestUnlockReasonMaxScenariosReached {
			t.Fatalf("expected max_scenarios_reached unlock at custom cap 10, got %+v", resp)
		}
	})

	t.Run("honors per-learner maxScenarios override in buildSimulationStatusResponseWithCap", func(t *testing.T) {
		t.Setenv("MAX_SCENARIOS_CAP", "15")
		resp := buildSimulationStatusResponseWithCap(failing, 5, true, []string{"domain1", "domain2", "domain3", "domain4", "domain5"}, nil, 5)
		if resp.MaxScenarios != 5 || resp.CompletedScenarios != 5 {
			t.Fatalf("expected 5/5, got %d/%d", resp.CompletedScenarios, resp.MaxScenarios)
		}
		if !resp.PostTestEligible || resp.PostTestUnlockReason != services.PostTestUnlockReasonMaxScenariosReached {
			t.Fatalf("expected max_scenarios_reached unlock at per-learner cap 5, got %+v", resp)
		}
	})
}

func TestResolveResearchPostTestStatus(t *testing.T) {
	t.Setenv("MAX_SCENARIOS_CAP", "15")

	failing := []models.UserSkillProfile{
		{DomainID: "domain1", ProficiencyScore: 80},
		{DomainID: "domain2", ProficiencyScore: 55},
		{DomainID: "domain3", ProficiencyScore: 75},
		{DomainID: "domain4", ProficiencyScore: 85},
		{DomainID: "domain5", ProficiencyScore: 90},
	}

	t.Run("cap reached without post-test returns eligible true and max_scenarios_reached", func(t *testing.T) {
		allPassed, eligible, reason := resolveResearchPostTestStatus(failing, 15, false, models.ExamSession{})
		if allPassed || !eligible || reason != services.PostTestUnlockReasonMaxScenariosReached {
			t.Fatalf("expected allPassed=false eligible=true reason=max_scenarios_reached, got %v %v %q", allPassed, eligible, reason)
		}
	})

	t.Run("persisted post-test unlock reason overrides derived reason", func(t *testing.T) {
		persisted := services.PostTestUnlockReasonAllDomainsPassed
		allPassed, eligible, reason := resolveResearchPostTestStatus(failing, 15, true, models.ExamSession{
			PostTestUnlockReason: &persisted,
		})
		if !eligible || reason != services.PostTestUnlockReasonAllDomainsPassed || allPassed {
			t.Fatalf("expected persisted unlock reason %q, got %v %v %q", persisted, allPassed, eligible, reason)
		}
	})

	t.Run("below cap and failing stays ineligible with empty reason", func(t *testing.T) {
		allPassed, eligible, reason := resolveResearchPostTestStatus(failing, 3, false, models.ExamSession{})
		if allPassed || eligible || reason != "" {
			t.Fatalf("expected ineligible empty reason, got %v %v %q", allPassed, eligible, reason)
		}
	})
}

func TestBuildActiveSimulationPayload(t *testing.T) {
	scenario := *services.GenerateFallbackScenario("domain4", "Security Operations")
	scenario.ScenarioID = "scen-progress-payload"
	session := models.SimulationSession{
		SessionID:  "sess-progress-001",
		ScenarioID: scenario.ScenarioID,
		Status:     "in_progress",
	}

	t.Run("includes progress metadata for active session without type", func(t *testing.T) {
		payload := buildActiveSimulationPayload("", session, scenario, []int{2, 5}, 4, 10)
		if _, hasType := payload["type"]; hasType {
			t.Fatalf("expected no type key when empty, got %v", payload["type"])
		}
		if payload["completed_scenarios"] != 4 {
			t.Fatalf("completed_scenarios = %v, want 4", payload["completed_scenarios"])
		}
		if payload["max_scenarios"] != 10 {
			t.Fatalf("max_scenarios = %v, want 10", payload["max_scenarios"])
		}
		if payload["current_scenario_number"] != 5 {
			t.Fatalf("current_scenario_number = %v, want 5", payload["current_scenario_number"])
		}
	})

	t.Run("includes type=in_progress for session recovery", func(t *testing.T) {
		payload := buildActiveSimulationPayload("in_progress", session, scenario, nil, 0, 15)
		if payload["type"] != "in_progress" {
			t.Fatalf("type = %v, want in_progress", payload["type"])
		}
		if payload["completed_scenarios"] != 0 || payload["max_scenarios"] != 15 || payload["current_scenario_number"] != 1 {
			t.Fatalf("unexpected progress fields: %+v", payload)
		}
		indices, ok := payload["selected_log_indices"].([]int)
		if !ok || len(indices) != 0 {
			t.Fatalf("expected empty []int selected_log_indices, got %T %v", payload["selected_log_indices"], payload["selected_log_indices"])
		}
	})
}

func TestBuildSimulationResultPayload(t *testing.T) {
	scenario := *services.GenerateFallbackScenario("domain4", "Security Operations")
	session := models.SimulationSession{
		SessionID:  "sess-res-2",
		ScenarioID: scenario.ScenarioID,
		Status:     "completed",
	}

	before1 := 45.0
	deltas := []dto.DomainProficiencyDeltaDTO{
		{
			DomainID:    "domain1",
			DomainName:  "General Security Concepts",
			ScoreBefore: &before1,
			ScoreAfter:  52.0,
			Delta:       7.0,
			Threshold:   70,
			Passed:      false,
		},
	}

	payload := buildSimulationResultPayload(
		session,
		scenario,
		nil,
		models.ScenarioResult{TotalScore: 85},
		nil,
		deltas,
		5,
		10,
		2,
	)

	if payload["completed_scenarios"] != 5 {
		t.Fatalf("completed_scenarios = %v, want 5", payload["completed_scenarios"])
	}
	if payload["max_scenarios"] != 10 {
		t.Fatalf("max_scenarios = %v, want 10", payload["max_scenarios"])
	}
	if payload["scenario_order_number"] != 2 {
		t.Fatalf("scenario_order_number = %v, want 2", payload["scenario_order_number"])
	}
	gotDeltas, ok := payload["domain_deltas"].([]dto.DomainProficiencyDeltaDTO)
	if !ok || len(gotDeltas) != 1 || gotDeltas[0].Delta != 7.0 {
		t.Fatalf("unexpected domain_deltas: %#v", payload["domain_deltas"])
	}
}

func TestSimulationController_OptionalLevelQueryValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	sc := NewSimulationController(nil)

	for _, tc := range []struct {
		name    string
		path    string
		handler func(*gin.Context)
	}{
		{"GetProficiencyHistory rejects invalid ?level=", "/api/simulation/proficiency-history?level=expert", sc.GetProficiencyHistory},
		{"GetResearchSummary rejects invalid ?level=", "/api/analytics/research-summary?level=invalid", sc.GetResearchSummary},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			r.Use(func(c *gin.Context) {
				c.Set("user_id", "u-test-level-query")
				c.Next()
			})
			r.GET("/test", tc.handler)

			w := doJSONReq(t, r, http.MethodGet, strings.Replace(tc.path, strings.Split(tc.path, "?")[0], "/test", 1), nil, nil)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("expected 400 INVALID_TRAINING_LEVEL, got %d: %s", w.Code, w.Body.String())
			}
			var errResp dto.ErrorResponse
			_ = json.Unmarshal(w.Body.Bytes(), &errResp)
			if errResp.Code != "INVALID_TRAINING_LEVEL" {
				t.Fatalf("expected INVALID_TRAINING_LEVEL, got %q", errResp.Code)
			}
		})
	}
}
