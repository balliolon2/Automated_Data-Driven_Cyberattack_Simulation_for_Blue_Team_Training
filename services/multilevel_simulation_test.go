package services

import (
	"strings"
	"testing"

	"cybersim/models"
)

func strPtrTest(s string) *string {
	return &s
}

func makeValidScenarioForLevelTest(level string, logCount int, mitre *string) *models.Scenario {
	logs := make([]map[string]interface{}, 0, logCount)
	for i := 0; i < logCount; i++ {
		sev := "info"
		msg := "Routine workstation heartbeat telemetry recorded"
		if i == 1 {
			sev = "high"
			msg = "Suspicious login attempt detected on host WS-01 from 198.51.100.25"
		} else if i == 2 {
			sev = "warning"
			msg = "Unusual file access event observed for user alice on WS-01"
		}
		logs = append(logs, map[string]interface{}{
			"timestamp": "2026-12-03T05:00:00Z",
			"source":    "auth_log",
			"severity":  sev,
			"message":   msg + " #" + string(rune('A'+i)),
		})
	}

	diffInt := 3
	if level == models.DifficultyBeginner {
		diffInt = 1
	} else if level == models.DifficultyIntermediate {
		diffInt = 2
	}

	return &models.Scenario{
		Title:           "Level Validation Test Scenario",
		Description:     "You are checking an alert on WS-01 involving 198.51.100.25.",
		DomainID:        "domain1",
		Difficulty:      diffInt,
		DifficultyLevel: level,
		MitreTechnique:  mitre,
		IsTruePositive:  true,
		TpFpExplanation: "Suspicious login and unusual file access confirm unauthorized access.",
		InitialLogs:     logs,
		ExpectedOutcomes: map[string]interface{}{
			"key_findings": []map[string]interface{}{
				{
					"id":                   "f1",
					"description":          "Suspicious login from external IP 198.51.100.25",
					"domain_id":            "domain1",
					"points":               10,
					"evidence_log_indices": []int{1, 2},
					"verdict_support":      "malicious",
					"explanation":          "Logs 1 and 2 show unauthorized access.",
				},
			},
			"noise_log_indices": []int{0},
		},
		PlaybookSteps: map[string]interface{}{
			"containment": []map[string]interface{}{
				{"id": "c1", "label": "Lock the affected user account alice and block 198.51.100.25 immediately.", "is_correct": true, "explanation": "Stops active access."},
				{"id": "c2", "label": "Ignore the login alert and leave alice signed in on WS-01.", "is_correct": false, "explanation": "Leaves account exposed."},
				{"id": "c3", "label": "Shut down all office routers to stop normal staff work.", "is_correct": false, "explanation": "Causes unnecessary outage."},
			},
			"eradication": []map[string]interface{}{
				{"id": "e1", "label": "Reset password for alice, enable MFA, and revoke active sessions.", "is_correct": true, "explanation": "Removes attacker access."},
				{"id": "e2", "label": "Reinstall the entire email server before checking alice's account.", "is_correct": false, "explanation": "Unrelated to WS-01."},
				{"id": "e3", "label": "Delete all audit logs on WS-01 so the warning disappears.", "is_correct": false, "explanation": "Destroys evidence."},
			},
			"recovery": []map[string]interface{}{
				{"id": "r1", "label": "Confirm alice can sign in safely with MFA and monitor WS-01.", "is_correct": true, "explanation": "Verifies safe recovery."},
				{"id": "r2", "label": "Disable MFA for alice so she never sees login prompts again.", "is_correct": false, "explanation": "Weakens security."},
				{"id": "r3", "label": "Share alice's new password in the public team chat channel.", "is_correct": false, "explanation": "Exposes credentials."},
			},
		},
		Translations: map[string]interface{}{
			"th": map[string]interface{}{
				"title":             "สถานการณ์ทดสอบการตรวจสอบระดับ",
				"description":       "คุณกำลังตรวจสอบการแจ้งเตือนบน WS-01 ที่เกี่ยวข้องกับ 198.51.100.25",
				"tp_fp_explanation": "การเข้าสู่ระบบที่น่าสงสัยยืนยันว่ามีการเข้าถึงโดยไม่ได้รับอนุญาต",
				"findings": map[string]interface{}{
					"f1": map[string]interface{}{
						"description": "พบการเข้าสู่ระบบที่น่าสงสัยจาก IP 198.51.100.25",
						"explanation": "Log แสดงการเข้าถึงโดยไม่ได้รับอนุญาต",
					},
				},
				"playbook_steps": map[string]interface{}{
					"c1": map[string]interface{}{"label": "ล็อกบัญชี alice และบล็อก 198.51.100.25 ทันที", "explanation": "หยุดการเข้าถึงทันที"},
					"c2": map[string]interface{}{"label": "เพิกเฉยต่อการแจ้งเตือนและปล่อยให้ alice ใช้งานต่อ", "explanation": "ปล่อยให้บัญชีเสี่ยง"},
					"c3": map[string]interface{}{"label": "ปิดเราเตอร์ทั้งหมดในสำนักงานทันที", "explanation": "ทำให้ระบบล่มโดยไม่จำเป็น"},
					"e1": map[string]interface{}{"label": "รีเซ็ตรหัสผ่าน alice เปิด MFA และยกเลิกเซสชัน", "explanation": "ตัดสิทธิ์ผู้โจมตี"},
					"e2": map[string]interface{}{"label": "ติดตั้งอีเมลเซิร์ฟเวอร์ใหม่ทั้งหมดทันที", "explanation": "ไม่ตรงจุด"},
					"e3": map[string]interface{}{"label": "ลบ Log ทั้งหมดบน WS-01 ออก", "explanation": "ทำลายหลักฐาน"},
					"r1": map[string]interface{}{"label": "ยืนยันว่า alice เข้าใช้งานด้วย MFA ได้อย่างปลอดภัย", "explanation": "ตรวจสอบการกู้คืน"},
					"r2": map[string]interface{}{"label": "ปิด MFA สำหรับบัญชี alice ถาวร", "explanation": "ลดความปลอดภัย"},
					"r3": map[string]interface{}{"label": "ส่งรหัสผ่านใหม่ของ alice ในแชทสาธารณะ", "explanation": "เปิดเผยรหัสผ่าน"},
				},
			},
		},
		Status: "active",
	}
}

func TestValidateScenarioCandidate_LevelLogBoundsAndMitre(t *testing.T) {
	t.Run("beginner allows 5-7 logs and optional mitre_technique", func(t *testing.T) {
		if err := ValidateScenarioCandidate(makeValidScenarioForLevelTest(models.DifficultyBeginner, 4, nil)); err == nil {
			t.Fatalf("expected beginner with 4 logs to fail validation")
		}
		if err := ValidateScenarioCandidate(makeValidScenarioForLevelTest(models.DifficultyBeginner, 5, nil)); err != nil {
			t.Fatalf("expected beginner with 5 logs and nil mitre to pass, got: %v", err)
		}
		if err := ValidateScenarioCandidate(makeValidScenarioForLevelTest(models.DifficultyBeginner, 7, nil)); err != nil {
			t.Fatalf("expected beginner with 7 logs and nil mitre to pass, got: %v", err)
		}
		if err := ValidateScenarioCandidate(makeValidScenarioForLevelTest(models.DifficultyBeginner, 8, nil)); err == nil {
			t.Fatalf("expected beginner with 8 logs to fail validation")
		}
	})

	t.Run("intermediate enforces 8-12 logs and required mitre_technique", func(t *testing.T) {
		if err := ValidateScenarioCandidate(makeValidScenarioForLevelTest(models.DifficultyIntermediate, 7, strPtrTest("T1078"))); err == nil {
			t.Fatalf("expected intermediate with 7 logs to fail validation")
		}
		if err := ValidateScenarioCandidate(makeValidScenarioForLevelTest(models.DifficultyIntermediate, 8, strPtrTest("T1078"))); err != nil {
			t.Fatalf("expected intermediate with 8 logs and valid mitre to pass, got: %v", err)
		}
		if err := ValidateScenarioCandidate(makeValidScenarioForLevelTest(models.DifficultyIntermediate, 12, strPtrTest("T1078"))); err != nil {
			t.Fatalf("expected intermediate with 12 logs and valid mitre to pass, got: %v", err)
		}
		if err := ValidateScenarioCandidate(makeValidScenarioForLevelTest(models.DifficultyIntermediate, 13, strPtrTest("T1078"))); err == nil {
			t.Fatalf("expected intermediate with 13 logs to fail validation")
		}
		if err := ValidateScenarioCandidate(makeValidScenarioForLevelTest(models.DifficultyIntermediate, 10, nil)); err == nil {
			t.Fatalf("expected intermediate with nil mitre_technique to fail validation")
		}
	})

	t.Run("advanced keeps >= 10 logs rule", func(t *testing.T) {
		if err := ValidateScenarioCandidate(makeValidScenarioForLevelTest(models.DifficultyAdvanced, 9, nil)); err == nil {
			t.Fatalf("expected advanced with 9 logs to fail validation")
		}
		if err := ValidateScenarioCandidate(makeValidScenarioForLevelTest(models.DifficultyAdvanced, 10, nil)); err != nil {
			t.Fatalf("expected advanced with 10 logs to pass, got: %v", err)
		}
	})
}


func TestBuildScenarioDiversityContextForLevel(t *testing.T) {
	bCtx := BuildScenarioDiversityContextForLevel("domain2", models.DifficultyBeginner, nil)
	if bCtx.DifficultyLevel != models.DifficultyBeginner {
		t.Fatalf("expected DifficultyLevel=beginner, got %q", bCtx.DifficultyLevel)
	}
	if !strings.HasPrefix(bCtx.TargetSubTopicID, "b2.") {
		t.Fatalf("expected beginner domain2 subtopic b2.*, got %q", bCtx.TargetSubTopicID)
	}

	iCtx := BuildScenarioDiversityContextForLevel("domain2", models.DifficultyIntermediate, nil)
	if iCtx.DifficultyLevel != models.DifficultyIntermediate {
		t.Fatalf("expected DifficultyLevel=intermediate, got %q", iCtx.DifficultyLevel)
	}
	if !strings.HasPrefix(iCtx.TargetSubTopicID, "i2.") {
		t.Fatalf("expected intermediate domain2 subtopic i2.*, got %q", iCtx.TargetSubTopicID)
	}

	aCtx := BuildScenarioDiversityContextForLevel("domain2", models.DifficultyAdvanced, nil)
	if aCtx.DifficultyLevel != models.DifficultyAdvanced {
		t.Fatalf("expected DifficultyLevel=advanced, got %q", aCtx.DifficultyLevel)
	}
	if !strings.HasPrefix(aCtx.TargetSubTopicID, "2.") {
		t.Fatalf("expected advanced domain2 subtopic 2.*, got %q", aCtx.TargetSubTopicID)
	}
}

func TestSynthesizeFullScenario_LevelTelemetryBounds(t *testing.T) {
	baseMicro := func(level string) aiMicroScenario {
		return aiMicroScenario{
			Title:           "Suspicious Login Alert",
			TitleTh:         "การแจ้งเตือนการเข้าสู่ระบบที่น่าสงสัย",
			Description:     "You are checking an alert on LAPTOP-01 involving 198.51.100.77.",
			DescriptionTh:   "คุณกำลังตรวจสอบการแจ้งเตือนบน LAPTOP-01 ที่เกี่ยวข้องกับ 198.51.100.77",
			DifficultyLevel: level,
			MitreTechnique:  "T1078",
			IsTruePositive:  true,
			TpFpExplanation: "Unauthorized login from unknown IP.",
			TpFpExplanationTh: "การเข้าสู่ระบบโดยไม่ได้รับอนุญาตจาก IP ที่ไม่รู้จัก",
			AttackerIP:      "198.51.100.77",
			TargetHost:      "LAPTOP-01",
			PrimaryUser:     "somchai",
			IncidentLogs: []aiIncidentLog{
				{Source: "auth_log", Severity: "warning", Host: "LAPTOP-01", SrcIP: "198.51.100.77", User: "somchai", Message: "Failed password login attempt for somchai from 198.51.100.77", RelativeOffsetSec: 0},
				{Source: "auth_log", Severity: "high", Host: "LAPTOP-01", SrcIP: "198.51.100.77", User: "somchai", Message: "Successful login for somchai from 198.51.100.77 without MFA", RelativeOffsetSec: 40},
				{Source: "file_audit", Severity: "high", Host: "LAPTOP-01", SrcIP: "198.51.100.77", User: "somchai", Message: "Sensitive folder SharedDocs downloaded by somchai", RelativeOffsetSec: 90},
			},
			Findings: []aiFinding{
				{
					Description:   "Login from unknown IP 198.51.100.77 without MFA.",
					DescriptionTh: "การเข้าสู่ระบบจาก IP 198.51.100.77 โดยไม่มี MFA",
					DomainID:      "domain1",
					Points:        10,
					EvidenceLogMessages: []string{
						"Successful login for somchai from 198.51.100.77 without MFA",
						"Sensitive folder SharedDocs downloaded by somchai",
					},
					VerdictSupport: "malicious",
					Explanation:    "Shows unauthorized login and file download.",
					ExplanationTh:  "แสดงการเข้าสู่ระบบโดยไม่ได้รับอนุญาตและดาวน์โหลดไฟล์",
				},
			},
			ContainmentSteps: []aiResponseActionOption{
				{Label: "Lock somchai account and block 198.51.100.77 right away.", LabelTh: "ล็อกบัญชี somchai และบล็อก 198.51.100.77 ทันที", IsCorrect: true, Explanation: "Stops access.", ExplanationTh: "หยุดการเข้าถึง"},
				{Label: "Leave somchai account active on LAPTOP-01 without changes.", LabelTh: "ปล่อยบัญชี somchai ใช้งานต่อบน LAPTOP-01", IsCorrect: false, Explanation: "Unsafe.", ExplanationTh: "ไม่ปลอดภัย"},
				{Label: "Turn off the entire building Wi-Fi for all staff.", LabelTh: "ปิด Wi-Fi ทั้งอาคารทันที", IsCorrect: false, Explanation: "Disruptive.", ExplanationTh: "กระทบงานทั้งหมด"},
			},
			EradicationSteps: []aiResponseActionOption{
				{Label: "Reset somchai password and turn on MFA immediately.", LabelTh: "เปลี่ยนรหัสผ่าน somchai และเปิด MFA ทันที", IsCorrect: true, Explanation: "Secures account.", ExplanationTh: "ป้องกันบัญชี"},
				{Label: "Delete all user documents on LAPTOP-01 permanently.", LabelTh: "ลบเอกสารทั้งหมดบน LAPTOP-01 ทิ้ง", IsCorrect: false, Explanation: "Data loss.", ExplanationTh: "ข้อมูลหาย"},
				{Label: "Clear all security logs on LAPTOP-01 right now.", LabelTh: "ลบประวัติความปลอดภัยทั้งหมดบน LAPTOP-01", IsCorrect: false, Explanation: "Loses evidence.", ExplanationTh: "เสียหลักฐาน"},
			},
			RecoverySteps: []aiResponseActionOption{
				{Label: "Verify somchai can sign in with MFA and check LAPTOP-01.", LabelTh: "ตรวจสอบให้ somchai เข้าใช้งานด้วย MFA ได้อย่างปลอดภัย", IsCorrect: true, Explanation: "Safe recovery.", ExplanationTh: "กู้คืนปลอดภัย"},
				{Label: "Disable MFA prompts for somchai permanently.", LabelTh: "ปิดการถาม MFA สำหรับ somchai ถาวร", IsCorrect: false, Explanation: "Weakens security.", ExplanationTh: "ลดความปลอดภัย"},
				{Label: "Post somchai new password in group chat.", LabelTh: "ส่งรหัสผ่านใหม่ในกลุ่มแชท", IsCorrect: false, Explanation: "Leaks password.", ExplanationTh: "รหัสผ่านรั่ว"},
			},
		}
	}

	bScenario := synthesizeFullScenario(baseMicro(models.DifficultyBeginner), "domain1", "Security Concepts")
	bLogs := normalizePhaseStepSlice(bScenario.InitialLogs)
	if len(bLogs) < 5 || len(bLogs) > 7 {
		t.Fatalf("expected beginner synthesized logs in [5,7], got %d", len(bLogs))
	}
	if bScenario.Difficulty != 1 || bScenario.DifficultyLevel != models.DifficultyBeginner {
		t.Fatalf("expected beginner Difficulty=1 DifficultyLevel=beginner, got %d %q", bScenario.Difficulty, bScenario.DifficultyLevel)
	}
	if err := ValidateScenarioCandidate(bScenario); err != nil {
		t.Fatalf("expected beginner synthesized scenario to pass validation, got: %v", err)
	}

	iScenario := synthesizeFullScenario(baseMicro(models.DifficultyIntermediate), "domain1", "Security Concepts")
	iLogs := normalizePhaseStepSlice(iScenario.InitialLogs)
	if len(iLogs) < 8 || len(iLogs) > 12 {
		t.Fatalf("expected intermediate synthesized logs in [8,12], got %d", len(iLogs))
	}
	if iScenario.Difficulty != 2 || iScenario.DifficultyLevel != models.DifficultyIntermediate {
		t.Fatalf("expected intermediate Difficulty=2 DifficultyLevel=intermediate, got %d %q", iScenario.Difficulty, iScenario.DifficultyLevel)
	}
	if err := ValidateScenarioCandidate(iScenario); err != nil {
		t.Fatalf("expected intermediate synthesized scenario to pass validation, got: %v", err)
	}
}

func TestBuildLevelScenarioPrompts_DifferentiatesTracks(t *testing.T) {
	bSys, bUser := buildLevelScenarioPrompts("domain2", "Threats", 55.0, nil, BuildScenarioDiversityContextForLevel("domain2", models.DifficultyBeginner, nil))
	if !strings.Contains(bSys+bUser, "Beginner") && !strings.Contains(bSys+bUser, "beginner") {
		t.Fatalf("expected beginner prompt to reference beginner level")
	}
	if !strings.Contains(bUser, "5 to 7") && !strings.Contains(bUser, "2 to 3") {
		t.Fatalf("expected beginner prompt to specify compact log chain")
	}

	iSys, iUser := buildLevelScenarioPrompts("domain2", "Threats", 55.0, nil, BuildScenarioDiversityContextForLevel("domain2", models.DifficultyIntermediate, nil))
	if !strings.Contains(iSys+iUser, "Junior SOC") && !strings.Contains(iSys+iUser, "Intermediate") {
		t.Fatalf("expected intermediate prompt to reference Junior SOC / Intermediate")
	}
	if !strings.Contains(iUser, "mitre_technique") {
		t.Fatalf("expected intermediate prompt to request mitre_technique")
	}

	aSys, _ := buildLevelScenarioPrompts("domain2", "Threats", 55.0, nil, BuildScenarioDiversityContextForLevel("domain2", models.DifficultyAdvanced, nil))
	if !strings.Contains(aSys, "CompTIA Security+ 701") {
		t.Fatalf("expected advanced prompt to preserve CompTIA Security+ 701 wording")
	}
}


func TestGenerateFallbackScenarioForLevel_AllLevelsAndDomains(t *testing.T) {
	domains := []string{"domain1", "domain2", "domain3", "domain4", "domain5"}
	levels := []string{models.DifficultyBeginner, models.DifficultyIntermediate, models.DifficultyAdvanced}

	for _, level := range levels {
		for _, domainID := range domains {
			sc := GenerateFallbackScenarioForLevel(domainID, "Test Domain", level)
			if sc == nil {
				t.Fatalf("level=%s domain=%s: got nil scenario", level, domainID)
			}
			if sc.DifficultyLevel != level {
				t.Errorf("level=%s domain=%s: expected DifficultyLevel=%q, got %q", level, domainID, level, sc.DifficultyLevel)
			}
			if sc.DomainID != domainID {
				t.Errorf("level=%s domain=%s: expected DomainID=%q, got %q", level, domainID, domainID, sc.DomainID)
			}
			if err := ValidateScenarioCandidate(sc); err != nil {
				t.Errorf("level=%s domain=%s: ValidateScenarioCandidate failed: %v", level, domainID, err)
			}
		}
	}
}


func TestScenarioSeedMatchKey_SeparatesLevelsWithSameTitle(t *testing.T) {
	b := models.Scenario{Title: "Suspicious Login", DomainID: "domain1", DifficultyLevel: models.DifficultyBeginner}
	i := models.Scenario{Title: "Suspicious Login", DomainID: "domain1", DifficultyLevel: models.DifficultyIntermediate}
	a := models.Scenario{Title: "Suspicious Login", DomainID: "domain1", DifficultyLevel: models.DifficultyAdvanced}

	if scenarioSeedMatchKey(b) == scenarioSeedMatchKey(i) || scenarioSeedMatchKey(i) == scenarioSeedMatchKey(a) {
		t.Fatalf("expected scenarioSeedMatchKey to distinguish beginner, intermediate, and advanced")
	}
}
