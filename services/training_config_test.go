package services

import (
	"testing"
	"time"

	"cybersim/models"
)

func strPtr(s string) *string {
	return &s
}

func TestValidateTrainingBounds(t *testing.T) {
	t.Run("accepts valid bounds and optional difficulty level", func(t *testing.T) {
		if err := ValidateTrainingBounds(3, 10, 15, nil); err != nil {
			t.Fatalf("expected valid bounds with nil level, got %v", err)
		}
		if err := ValidateTrainingBounds(1, 1, 50, strPtr("advanced")); err != nil {
			t.Fatalf("expected valid boundary 1..50 with advanced level, got %v", err)
		}
		if err := ValidateTrainingBounds(5, 8, 12, strPtr("beginner")); err != nil {
			t.Fatalf("expected valid beginner level, got %v", err)
		}
	})

	t.Run("rejects out-of-range or inverted bounds", func(t *testing.T) {
		cases := []struct {
			min, def, max int
		}{
			{0, 10, 15},
			{3, 10, 51},
			{10, 5, 15},
			{3, 16, 15},
			{12, 10, 8},
		}
		for _, tc := range cases {
			if err := ValidateTrainingBounds(tc.min, tc.def, tc.max, nil); err == nil {
				t.Fatalf("expected error for bounds (%d, %d, %d), got nil", tc.min, tc.def, tc.max)
			}
		}
	})

	t.Run("rejects invalid default_training_level", func(t *testing.T) {
		if err := ValidateTrainingBounds(3, 10, 15, strPtr("expert")); err == nil {
			t.Fatalf("expected error for invalid difficulty level 'expert'")
		}
	})
}

func TestResolveMaxScenariosFromState(t *testing.T) {
	defaultSettings := models.TrainingSettings{
		ID:                  1,
		DefaultMaxScenarios: 10,
		MinAllowedScenarios: 3,
		MaxAllowedScenarios: 15,
	}

	t.Run("locked learner keeps selected_max_scenarios even when admin narrows bounds", func(t *testing.T) {
		now := time.Now()
		user := &models.User{
			TrainingLevel:          strPtr("advanced"),
			SelectedMaxScenarios:   15,
			TrainingConfigLockedAt: &now,
		}
		narrowSettings := models.TrainingSettings{
			ID:                  1,
			DefaultMaxScenarios: 6,
			MinAllowedScenarios: 3,
			MaxAllowedScenarios: 8,
		}
		if got := ResolveMaxScenariosFromState(user, narrowSettings, 10); got != 15 {
			t.Fatalf("expected locked cap 15 to remain immutable, got %d", got)
		}
	})

	t.Run("unlocked configured learner clamps selected_max_scenarios to current admin bounds", func(t *testing.T) {
		user := &models.User{
			TrainingLevel:        strPtr("advanced"),
			SelectedMaxScenarios: 15,
		}
		narrowSettings := models.TrainingSettings{
			ID:                  1,
			DefaultMaxScenarios: 6,
			MinAllowedScenarios: 3,
			MaxAllowedScenarios: 8,
		}
		if got := ResolveMaxScenariosFromState(user, narrowSettings, 10); got != 8 {
			t.Fatalf("expected unlocked cap 15 clamped to max 8, got %d", got)
		}

		userLow := &models.User{
			TrainingLevel:        strPtr("advanced"),
			SelectedMaxScenarios: 2,
		}
		if got := ResolveMaxScenariosFromState(userLow, narrowSettings, 10); got != 3 {
			t.Fatalf("expected unlocked cap 2 clamped to min 3, got %d", got)
		}
	})

	t.Run("unconfigured learner uses admin default_max_scenarios", func(t *testing.T) {
		user := &models.User{
			TrainingLevel:        nil,
			SelectedMaxScenarios: 15, // stale or pre-default value
		}
		customSettings := models.TrainingSettings{
			ID:                  1,
			DefaultMaxScenarios: 7,
			MinAllowedScenarios: 3,
			MaxAllowedScenarios: 12,
		}
		if got := ResolveMaxScenariosFromState(user, customSettings, 10); got != 7 {
			t.Fatalf("expected unconfigured learner to use admin default 7, got %d", got)
		}
	})

	t.Run("nil user falls back to admin default, then env cap, then 10", func(t *testing.T) {
		if got := ResolveMaxScenariosFromState(nil, defaultSettings, 12); got != 10 {
			t.Fatalf("expected admin default 10, got %d", got)
		}
		if got := ResolveMaxScenariosFromState(nil, models.TrainingSettings{}, 12); got != 12 {
			t.Fatalf("expected env cap 12 when settings empty, got %d", got)
		}
		if got := ResolveMaxScenariosFromState(nil, models.TrainingSettings{}, 0); got != 10 {
			t.Fatalf("expected final fallback 10, got %d", got)
		}
	})
}

func TestComputeAvailableLevelsFromCounts(t *testing.T) {
	counts := map[string]map[string]int{
		"beginner": {
			"domain1": 4, "domain2": 7, "domain3": 5, "domain4": 7, "domain5": 6, // domain4 short by 1
		},
		"advanced": {
			"domain1": 40, "domain2": 70, "domain3": 50, "domain4": 80, "domain5": 60,
		},
	}

	levels := ComputeAvailableLevelsFromCounts(counts)
	if len(levels) != 3 {
		t.Fatalf("expected 3 levels, got %d", len(levels))
	}

	if levels[0].Level != "beginner" || levels[0].Selectable || levels[0].Reason != "coming_soon" || levels[0].QuestionCount != 29 {
		t.Fatalf("unexpected beginner availability: %+v", levels[0])
	}
	if levels[1].Level != "intermediate" || levels[1].Selectable || levels[1].Reason != "coming_soon" || levels[1].QuestionCount != 0 {
		t.Fatalf("unexpected intermediate availability: %+v", levels[1])
	}
	if levels[2].Level != "advanced" || !levels[2].Selectable || levels[2].Reason != "" || levels[2].QuestionCount != 300 {
		t.Fatalf("unexpected advanced availability: %+v", levels[2])
	}
}
