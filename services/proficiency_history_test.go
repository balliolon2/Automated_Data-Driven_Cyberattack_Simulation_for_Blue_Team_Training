package services

import (
	"testing"
	"time"

	"cybersim/dto"
	"cybersim/models"
)

func TestBuildPreTestHistoryRows_AllFiveDomainsBaseline(t *testing.T) {
	now := time.Date(2026, 12, 2, 8, 30, 0, 0, time.UTC)
	scores := []dto.DomainScoreDTO{
		{DomainID: "domain3", Percentage: 60.123},
		{DomainID: "domain1", Percentage: 45.0},
		{DomainID: "domain5", Percentage: 83.336},
	}

	rows := BuildPreTestHistoryRows("user-1", "exam-sess-1", scores, now)
	if len(rows) != 5 {
		t.Fatalf("expected 5 rows, got %d", len(rows))
	}

	wantOrder := []string{"domain1", "domain2", "domain3", "domain4", "domain5"}
	wantScores := map[string]float64{
		"domain1": 45.0,
		"domain2": 0.0,
		"domain3": 60.12,
		"domain4": 0.0,
		"domain5": 83.34,
	}

	for i, row := range rows {
		if row.DomainID != wantOrder[i] {
			t.Errorf("row[%d].DomainID = %q, want %q", i, row.DomainID, wantOrder[i])
		}
		if row.EventType != "pre_test" {
			t.Errorf("row[%d].EventType = %q, want pre_test", i, row.EventType)
		}
		if row.StepIndex != 0 {
			t.Errorf("row[%d].StepIndex = %d, want 0", i, row.StepIndex)
		}
		if row.ScoreBefore != nil {
			t.Errorf("row[%d].ScoreBefore = %v, want nil", i, *row.ScoreBefore)
		}
		if row.ScoreAfter != wantScores[row.DomainID] {
			t.Errorf("row[%d] (%s) ScoreAfter = %v, want %v", i, row.DomainID, row.ScoreAfter, wantScores[row.DomainID])
		}
		if row.Delta != 0 {
			t.Errorf("row[%d].Delta = %v, want 0", i, row.Delta)
		}
	}
}

func TestBuildScenarioHistoryRows_PositiveNegativeAndUntouchedDeltas(t *testing.T) {
	now := time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	before := map[string]float64{
		"domain1": 45.0,
		"domain2": 60.0,
		"domain3": 70.0,
		"domain4": 50.0,
		"domain5": 80.0,
	}
	after := map[string]float64{
		"domain1": 52.0,  // +7.0
		"domain2": 56.5,  // -3.5
		"domain3": 70.0,  // 0.0
		"domain4": 50.0,  // 0.0
		"domain5": 80.0,  // 0.0
	}

	rows := BuildScenarioHistoryRows("user-1", "sim-sess-1", 1, before, after, now)
	if len(rows) != 5 {
		t.Fatalf("expected 5 rows, got %d", len(rows))
	}

	wantDeltas := map[string]float64{
		"domain1": 7.0,
		"domain2": -3.5,
		"domain3": 0.0,
		"domain4": 0.0,
		"domain5": 0.0,
	}

	for i, row := range rows {
		if row.EventType != "scenario" {
			t.Errorf("row[%d].EventType = %q, want scenario", i, row.EventType)
		}
		if row.StepIndex != 1 {
			t.Errorf("row[%d].StepIndex = %d, want 1", i, row.StepIndex)
		}
		if row.ScoreBefore == nil || *row.ScoreBefore != before[row.DomainID] {
			t.Errorf("row[%d].ScoreBefore = %v, want %v", i, row.ScoreBefore, before[row.DomainID])
		}
		if row.ScoreAfter != after[row.DomainID] {
			t.Errorf("row[%d].ScoreAfter = %v, want %v", i, row.ScoreAfter, after[row.DomainID])
		}
		if row.Delta != wantDeltas[row.DomainID] {
			t.Errorf("row[%d] (%s) Delta = %v, want %v", i, row.DomainID, row.Delta, wantDeltas[row.DomainID])
		}
	}
}

func TestMapHistoryRowsToDomainDeltas_CanonicalOrderAndThreshold(t *testing.T) {
	b1 := 45.0
	b2 := 72.0
	rows := []models.UserProficiencyHistory{
		{DomainID: "domain2", ScoreBefore: &b2, ScoreAfter: 68.5, Delta: -3.5},
		{DomainID: "domain1", ScoreBefore: &b1, ScoreAfter: 70.0, Delta: 25.0},
	}

	deltas := MapHistoryRowsToDomainDeltas(rows, 70.0)
	if len(deltas) != 2 {
		t.Fatalf("expected 2 deltas, got %d", len(deltas))
	}
	if deltas[0].DomainID != "domain1" || !deltas[0].Passed || deltas[0].Delta != 25.0 {
		t.Errorf("unexpected deltas[0]: %+v", deltas[0])
	}
	if deltas[1].DomainID != "domain2" || deltas[1].Passed || deltas[1].Delta != -3.5 {
		t.Errorf("unexpected deltas[1]: %+v", deltas[1])
	}
	if deltas[0].DomainName == "" || deltas[1].DomainName == "" {
		t.Errorf("expected canonical domain names to be populated: %+v", deltas)
	}
}

func TestBuildProficiencyHistoryResponse_EmptyAndPopulatedSteps(t *testing.T) {
	emptyResp := BuildProficiencyHistoryResponse("user-empty", nil, nil, 70.0)
	if emptyResp.UserID != "user-empty" || emptyResp.Threshold != 70.0 || emptyResp.Steps == nil || len(emptyResp.Steps) != 0 {
		t.Fatalf("expected non-nil empty steps slice, got %+v", emptyResp)
	}

	t0 := time.Date(2026, 12, 2, 8, 0, 0, 0, time.UTC)
	t1 := time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	b1 := 50.0
	b4 := 40.0
	rows := []models.UserProficiencyHistory{
		{UserID: "u-1", SessionID: "pre-1", EventType: "pre_test", StepIndex: 0, DomainID: "domain4", ScoreAfter: 40, Delta: 0, RecordedAt: t0},
		{UserID: "u-1", SessionID: "pre-1", EventType: "pre_test", StepIndex: 0, DomainID: "domain1", ScoreAfter: 50, Delta: 0, RecordedAt: t0},
		{UserID: "u-1", SessionID: "sim-1", EventType: "scenario", StepIndex: 1, DomainID: "domain4", ScoreBefore: &b4, ScoreAfter: 58, Delta: 18, RecordedAt: t1},
		{UserID: "u-1", SessionID: "sim-1", EventType: "scenario", StepIndex: 1, DomainID: "domain1", ScoreBefore: &b1, ScoreAfter: 50, Delta: 0, RecordedAt: t1},
	}
	meta := map[string]ScenarioStepMeta{
		"sim-1": {
			ScenarioID:       "sc-1",
			ScenarioTitle:    "Suspicious PowerShell",
			ScenarioTitleTH:  "พบ PowerShell น่าสงสัย",
			TargetedDomainID: "domain2",
		},
	}

	resp := BuildProficiencyHistoryResponse("u-1", rows, meta, 70.0)
	if len(resp.Steps) != 2 {
		t.Fatalf("expected 2 steps, got %d", len(resp.Steps))
	}
	if resp.Steps[0].Label != "Pre-Test" || resp.Steps[0].Domains[0].DomainID != "domain1" || resp.Steps[0].Domains[1].DomainID != "domain4" {
		t.Fatalf("unexpected step 0: %+v", resp.Steps[0])
	}
	s1 := resp.Steps[1]
	if s1.Label != "S1" || s1.ScenarioTitle != "Suspicious PowerShell" || s1.ScenarioTitleTH != "พบ PowerShell น่าสงสัย" {
		t.Fatalf("unexpected step 1 metadata: %+v", s1)
	}
	// AffectedDomainIDs should be canonical union of targeted (domain2) + non-zero delta (domain4)
	if len(s1.AffectedDomainIDs) != 2 || s1.AffectedDomainIDs[0] != "domain2" || s1.AffectedDomainIDs[1] != "domain4" {
		t.Fatalf("unexpected affected_domain_ids: %v", s1.AffectedDomainIDs)
	}
}

func TestBuildHistoryRowsForLevel_StampsDifficultyLevel(t *testing.T) {
	now := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	preScores := []dto.DomainScoreDTO{
		{DomainID: "domain1", Percentage: 75.0},
		{DomainID: "domain2", Percentage: 80.0},
	}

	preRows := BuildPreTestHistoryRowsForLevel("user-1", "pre-beg", models.DifficultyBeginner, preScores, now)
	if len(preRows) != 5 {
		t.Fatalf("expected 5 pre rows, got %d", len(preRows))
	}
	for i, row := range preRows {
		if row.DifficultyLevel != models.DifficultyBeginner {
			t.Errorf("preRows[%d].DifficultyLevel = %q, want %q", i, row.DifficultyLevel, models.DifficultyBeginner)
		}
	}

	scenRows := BuildScenarioHistoryRowsForLevel(
		"user-1",
		"scen-int",
		models.DifficultyIntermediate,
		1,
		map[string]float64{"domain1": 70},
		map[string]float64{"domain1": 75},
		now,
	)
	if len(scenRows) != 5 {
		t.Fatalf("expected 5 scenario rows, got %d", len(scenRows))
	}
	for i, row := range scenRows {
		if row.DifficultyLevel != models.DifficultyIntermediate {
			t.Errorf("scenRows[%d].DifficultyLevel = %q, want %q", i, row.DifficultyLevel, models.DifficultyIntermediate)
		}
	}
}
