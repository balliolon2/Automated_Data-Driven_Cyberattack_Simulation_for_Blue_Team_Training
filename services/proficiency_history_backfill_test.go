package services

import (
	"testing"
	"time"

	"cybersim/dto"
	"cybersim/models"
)

func ptrTime(t time.Time) *time.Time { return &t }

func TestSelectBaselinePreTest(t *testing.T) {
	t0 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	t1 := time.Date(2026, 12, 1, 11, 0, 0, 0, time.UTC)
	tScenario := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	t2Later := time.Date(2026, 12, 1, 13, 0, 0, 0, time.UTC)

	preTests := []models.ExamSession{
		{SessionID: "pre-1", StartedAt: t0, CompletedAt: ptrTime(t0)},
		{SessionID: "pre-2", StartedAt: t1, CompletedAt: ptrTime(t1)},
		{SessionID: "pre-3", StartedAt: t2Later, CompletedAt: ptrTime(t2Later)},
	}

	got := SelectBaselinePreTest(preTests, &tScenario)
	if got == nil || got.SessionID != "pre-2" {
		t.Fatalf("expected pre-2 (latest before first scenario), got %+v", got)
	}

	// If all Pre-Tests are after the first scenario, fall back to latest Pre-Test overall
	tEarlyScenario := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	gotFallback := SelectBaselinePreTest(preTests, &tEarlyScenario)
	if gotFallback == nil || gotFallback.SessionID != "pre-3" {
		t.Fatalf("expected pre-3 fallback when none precedes scenario, got %+v", gotFallback)
	}

	// If no scenarios exist, pick latest Pre-Test
	gotNoScen := SelectBaselinePreTest(preTests, nil)
	if gotNoScen == nil || gotNoScen.SessionID != "pre-3" {
		t.Fatalf("expected pre-3 when no scenarios, got %+v", gotNoScen)
	}

	if gotEmpty := SelectBaselinePreTest(nil, &tScenario); gotEmpty != nil {
		t.Fatalf("expected nil for empty preTests, got %+v", gotEmpty)
	}
}

func TestExtractDomainScoreMapFromSkillGap(t *testing.T) {
	skillGap := map[string]any{
		"total_score": 80.0,
		"domain_scores": map[string]any{
			"domain1": map[string]any{"earned": 40.0, "max_points": 50.0, "percentage": 80.0},
			"domain4": map[string]any{"earned": 30.0, "max_points": 50.0, "percentage": 60.0},
		},
	}

	got := ExtractDomainScoreMapFromSkillGap(skillGap)
	if len(got) != 2 || got["domain1"] != 80.0 || got["domain4"] != 60.0 {
		t.Fatalf("unexpected extracted domain scores: %+v", got)
	}

	if empty := ExtractDomainScoreMapFromSkillGap(nil); len(empty) != 0 {
		t.Fatalf("expected empty map for nil skillGap, got %+v", empty)
	}
}

func TestReplayUserProficiencyHistory_PreTestAndWeightedScenarios(t *testing.T) {
	tPre := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	tS1 := time.Date(2026, 12, 1, 11, 0, 0, 0, time.UTC)
	tS2 := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

	pre := &models.ExamSession{SessionID: "pre-1", StartedAt: tPre, CompletedAt: ptrTime(tPre)}
	preScores := []dto.DomainScoreDTO{
		{DomainID: "domain1", Percentage: 50.0},
		{DomainID: "domain2", Percentage: 60.0},
		{DomainID: "domain3", Percentage: 70.0},
		{DomainID: "domain4", Percentage: 40.0},
		{DomainID: "domain5", Percentage: 80.0},
	}

	scenarios := []BackfillScenarioInput{
		{
			SessionID:      "sim-1",
			RecordedAt:     tS1,
			DomainScoreMap: map[string]float64{"domain1": 100.0}, // 0.70*50 + 0.30*100 = 65.0 (+15.0)
		},
		{
			SessionID:      "sim-2",
			RecordedAt:     tS2,
			DomainScoreMap: map[string]float64{"domain1": 0.0, "domain4": 100.0}, // d1: 0.70*65 + 0 = 45.5 (-19.5); d4: 0.70*40 + 30 = 58.0 (+18.0)
		},
	}

	rows := ReplayUserProficiencyHistory("u-1", pre, preScores, scenarios)
	if len(rows) != 15 {
		t.Fatalf("expected 15 rows (3 steps * 5 domains), got %d", len(rows))
	}

	// Verify step 0 (Pre-Test)
	if rows[0].StepIndex != 0 || rows[0].EventType != "pre_test" || rows[0].ScoreBefore != nil || rows[0].ScoreAfter != 50.0 {
		t.Fatalf("unexpected step 0 domain1 row: %+v", rows[0])
	}
	// Verify step 1 domain1: 50 -> 65 (+15)
	s1d1 := rows[5]
	if s1d1.StepIndex != 1 || s1d1.ScoreBefore == nil || *s1d1.ScoreBefore != 50.0 || s1d1.ScoreAfter != 65.0 || s1d1.Delta != 15.0 {
		t.Fatalf("unexpected step 1 domain1 row: %+v", s1d1)
	}
	// Verify step 1 untouched domain2: 60 -> 60 (0)
	s1d2 := rows[6]
	if s1d2.DomainID != "domain2" || *s1d2.ScoreBefore != 60.0 || s1d2.ScoreAfter != 60.0 || s1d2.Delta != 0.0 {
		t.Fatalf("unexpected step 1 domain2 row: %+v", s1d2)
	}
	// Verify step 2 domain1: 65 -> 45.5 (-19.5)
	s2d1 := rows[10]
	if s2d1.StepIndex != 2 || *s2d1.ScoreBefore != 65.0 || s2d1.ScoreAfter != 45.5 || s2d1.Delta != -19.5 {
		t.Fatalf("unexpected step 2 domain1 row: %+v", s2d1)
	}
	// Verify step 2 domain4: 40 -> 58 (+18)
	s2d4 := rows[13]
	if s2d4.DomainID != "domain4" || *s2d4.ScoreBefore != 40.0 || s2d4.ScoreAfter != 58.0 || s2d4.Delta != 18.0 {
		t.Fatalf("unexpected step 2 domain4 row: %+v", s2d4)
	}
}

func TestReplayUserProficiencyHistory_LegacyWithoutPreTest(t *testing.T) {
	tS1 := time.Date(2026, 12, 1, 11, 0, 0, 0, time.UTC)
	tS2 := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

	scenarios := []BackfillScenarioInput{
		{
			SessionID:      "sim-1",
			RecordedAt:     tS1,
			DomainScoreMap: map[string]float64{"domain3": 80.0}, // first-profile rule: 0 -> 80 (+80)
		},
		{
			SessionID:      "sim-2",
			RecordedAt:     tS2,
			DomainScoreMap: map[string]float64{"domain3": 50.0}, // weighted: 0.70*80 + 0.30*50 = 71.0 (-9.0)
		},
	}

	rows := ReplayUserProficiencyHistory("u-legacy", nil, nil, scenarios)
	if len(rows) != 10 {
		t.Fatalf("expected 10 rows (2 steps * 5 domains), got %d", len(rows))
	}

	s1d3 := rows[2]
	if s1d3.StepIndex != 1 || s1d3.ScoreBefore == nil || *s1d3.ScoreBefore != 0.0 || s1d3.ScoreAfter != 80.0 || s1d3.Delta != 80.0 {
		t.Fatalf("unexpected legacy step 1 domain3 row: %+v", s1d3)
	}
	s2d3 := rows[7]
	if s2d3.StepIndex != 2 || *s2d3.ScoreBefore != 80.0 || s2d3.ScoreAfter != 71.0 || s2d3.Delta != -9.0 {
		t.Fatalf("unexpected legacy step 2 domain3 row: %+v", s2d3)
	}
}
