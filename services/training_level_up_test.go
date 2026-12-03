package services

import (
	"testing"

	"cybersim/models"
)

func TestResolveNextTrainingLevel(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"beginner", "intermediate"},
		{"intermediate", "advanced"},
		{"advanced", ""},
		{"", ""},
		{"unknown", ""},
	}
	for _, tc := range cases {
		if got := ResolveNextTrainingLevel(tc.in); got != tc.want {
			t.Errorf("ResolveNextTrainingLevel(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestEvaluateLevelUpEligibilityFromState(t *testing.T) {
	allAvailable := []LevelAvailability{
		{Level: "beginner", Selectable: true, QuestionCount: 150},
		{Level: "intermediate", Selectable: true, QuestionCount: 150},
		{Level: "advanced", Selectable: true, QuestionCount: 540},
	}
	passing := makeProfiles(map[string]float64{
		"domain1": 75,
		"domain2": 80,
		"domain3": 70,
		"domain4": 85,
		"domain5": 90,
	})
	failing := makeProfiles(map[string]float64{
		"domain1": 75,
		"domain2": 65,
		"domain3": 70,
		"domain4": 85,
		"domain5": 90,
	})

	t.Run("beginner pre-test 5/5 early pass with 0 scenarios is eligible", func(t *testing.T) {
		got := EvaluateLevelUpEligibilityFromState("beginner", false, true, passing, 0, allAvailable, 70.0)
		if !got.LevelUpEligible || got.NextTrainingLevel != "intermediate" || got.LevelUpReason != models.LevelUpReasonPreTestEarlyPass {
			t.Fatalf("unexpected eligibility: %+v", got)
		}
	})

	t.Run("pre-test early pass disables once completedScenarios > 0", func(t *testing.T) {
		got := EvaluateLevelUpEligibilityFromState("beginner", false, true, passing, 1, allAvailable, 70.0)
		if got.LevelUpEligible {
			t.Fatalf("expected ineligible once scenario completed, got %+v", got)
		}
	})

	t.Run("post_test_completed unlocks regardless of score and takes precedence", func(t *testing.T) {
		got := EvaluateLevelUpEligibilityFromState("intermediate", true, true, failing, 3, allAvailable, 70.0)
		if !got.LevelUpEligible || got.NextTrainingLevel != "advanced" || got.LevelUpReason != models.LevelUpReasonPostTestCompleted {
			t.Fatalf("unexpected post-test eligibility: %+v", got)
		}
	})

	t.Run("advanced track is never eligible for level-up", func(t *testing.T) {
		got := EvaluateLevelUpEligibilityFromState("advanced", true, true, passing, 0, allAvailable, 70.0)
		if got.LevelUpEligible || got.NextTrainingLevel != "" || got.LevelUpReason != "" {
			t.Fatalf("expected advanced ineligible, got %+v", got)
		}
	})

	t.Run("unseeded target track blocks eligibility", func(t *testing.T) {
		noInt := []LevelAvailability{
			{Level: "beginner", Selectable: true, QuestionCount: 150},
			{Level: "intermediate", Selectable: false, QuestionCount: 0, Reason: "coming_soon"},
			{Level: "advanced", Selectable: true, QuestionCount: 540},
		}
		got := EvaluateLevelUpEligibilityFromState("beginner", false, true, passing, 0, noInt, 70.0)
		if got.LevelUpEligible {
			t.Fatalf("expected ineligible when intermediate unavailable, got %+v", got)
		}
	})
}
