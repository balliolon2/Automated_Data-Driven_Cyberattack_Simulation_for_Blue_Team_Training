package controllers

import (
	"testing"

	"cybersim/dto"
	"cybersim/models"
	"cybersim/services"
)

func TestSimulationPayloads_ExposeTrainingAndDifficultyLevel(t *testing.T) {
	for _, level := range []string{models.DifficultyBeginner, models.DifficultyIntermediate, models.DifficultyAdvanced} {
		scenario := *services.GenerateFallbackScenarioForLevel("domain2", "Threats", level)
		scenario.ScenarioID = "scen-" + level
		session := models.SimulationSession{
			SessionID:       "sess-" + level,
			DifficultyLevel: level,
		}

		active := buildActiveSimulationPayload("", session, scenario, []int{0}, 1, 10)
		if got, _ := active["training_level"].(string); got != level {
			t.Fatalf("active payload training_level = %q, want %q", got, level)
		}
		scenResp, ok := active["scenario"].(ScenarioResponse)
		if !ok {
			t.Fatalf("expected ScenarioResponse in active payload")
		}
		if scenResp.DifficultyLevel != level {
			t.Fatalf("sanitized scenario difficulty_level = %q, want %q", scenResp.DifficultyLevel, level)
		}

		result := buildSimulationResultPayload(
			session,
			scenario,
			nil,
			models.ScenarioResult{TotalScore: 85.0},
			nil,
			[]dto.DomainProficiencyDeltaDTO{},
			2,
			10,
			2,
		)
		if got, _ := result["training_level"].(string); got != level {
			t.Fatalf("result payload training_level = %q, want %q", got, level)
		}
	}
}

func TestScoringContinuity_ADR0004AcrossAllLevels(t *testing.T) {
	for _, level := range []string{models.DifficultyBeginner, models.DifficultyIntermediate, models.DifficultyAdvanced} {
		sc := services.GenerateFallbackScenarioForLevel("domain1", "Security Concepts", level)
		tp := sc.IsTruePositive
		res := services.ScoreSubmission(*sc, models.SubmitScenarioInput{
			IsTruePositive: tp,
		})
		// Correct TP/FP gives 20 TP/FP points (20% weight) uniformly across all 3 levels
		if !res.TPFPCorrect || res.TPFPPoints != 20.0 {
			t.Fatalf("level=%s: expected TPFPCorrect=true and TPFPPoints=20.0, got correct=%v tpfp=%.2f", level, res.TPFPCorrect, res.TPFPPoints)
		}
		// ADR-0004: 0.70 * 50.0 + 0.30 * 90.0 = 62.0
		updated := services.CalculateUpdatedProficiency(50.0, 90.0)
		if updated != 62.0 {
			t.Fatalf("level=%s: expected ADR-0004 updated proficiency=62.0, got %.2f", level, updated)
		}
	}
}
