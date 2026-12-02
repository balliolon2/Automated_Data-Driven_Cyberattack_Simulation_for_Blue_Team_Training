package services

import "testing"

func TestResolveEffectiveMaxScenarios(t *testing.T) {
	t.Run("defaults to 15 when MAX_SCENARIOS_CAP is unset", func(t *testing.T) {
		t.Setenv("MAX_SCENARIOS_CAP", "")
		if got := ResolveEffectiveMaxScenarios(); got != 15 {
			t.Fatalf("ResolveEffectiveMaxScenarios() = %d, want 15", got)
		}
	})

	t.Run("honors valid MAX_SCENARIOS_CAP override", func(t *testing.T) {
		t.Setenv("MAX_SCENARIOS_CAP", "10")
		if got := ResolveEffectiveMaxScenarios(); got != 10 {
			t.Fatalf("ResolveEffectiveMaxScenarios() = %d, want 10", got)
		}
	})
}

func TestBuildActiveScenarioProgress(t *testing.T) {
	t.Run("Scenario 1 of 10 has 0 completed and current 1", func(t *testing.T) {
		got := BuildActiveScenarioProgress(0, 10)
		if got.CompletedScenarios != 0 || got.MaxScenarios != 10 || got.CurrentScenarioNumber != 1 {
			t.Fatalf("got %+v, want {CompletedScenarios:0 MaxScenarios:10 CurrentScenarioNumber:1}", got)
		}
	})

	t.Run("Scenario 5 of 10 has 4 completed and current 5", func(t *testing.T) {
		got := BuildActiveScenarioProgress(4, 10)
		if got.CompletedScenarios != 4 || got.MaxScenarios != 10 || got.CurrentScenarioNumber != 5 {
			t.Fatalf("got %+v, want {CompletedScenarios:4 MaxScenarios:10 CurrentScenarioNumber:5}", got)
		}
	})

	t.Run("clamps negative completed count to 0", func(t *testing.T) {
		got := BuildActiveScenarioProgress(-3, 10)
		if got.CompletedScenarios != 0 || got.CurrentScenarioNumber != 1 {
			t.Fatalf("got %+v, want CompletedScenarios=0 CurrentScenarioNumber=1", got)
		}
	})

	t.Run("preserves truthful over-cap current scenario number", func(t *testing.T) {
		got := BuildActiveScenarioProgress(10, 10)
		if got.CompletedScenarios != 10 || got.MaxScenarios != 10 || got.CurrentScenarioNumber != 11 {
			t.Fatalf("got %+v, want {CompletedScenarios:10 MaxScenarios:10 CurrentScenarioNumber:11}", got)
		}

		over := BuildActiveScenarioProgress(12, 10)
		if over.CompletedScenarios != 12 || over.MaxScenarios != 10 || over.CurrentScenarioNumber != 13 {
			t.Fatalf("got %+v, want {CompletedScenarios:12 MaxScenarios:10 CurrentScenarioNumber:13}", over)
		}
	})
}

func TestResolveScenarioOrderNumber(t *testing.T) {
	ordered := []string{"sess-1", "sess-2", "sess-3", "sess-4", "sess-5"}

	t.Run("returns 1-based chronological rank for first, historical, and latest sessions", func(t *testing.T) {
		if got := ResolveScenarioOrderNumber(ordered, "sess-1"); got != 1 {
			t.Fatalf("sess-1 rank = %d, want 1", got)
		}
		if got := ResolveScenarioOrderNumber(ordered, "sess-2"); got != 2 {
			t.Fatalf("sess-2 rank = %d, want 2", got)
		}
		if got := ResolveScenarioOrderNumber(ordered, "sess-5"); got != 5 {
			t.Fatalf("sess-5 rank = %d, want 5", got)
		}
	})

	t.Run("returns 0 when session is missing or list is empty", func(t *testing.T) {
		if got := ResolveScenarioOrderNumber(ordered, "sess-missing"); got != 0 {
			t.Fatalf("missing rank = %d, want 0", got)
		}
		if got := ResolveScenarioOrderNumber(nil, "sess-1"); got != 0 {
			t.Fatalf("empty list rank = %d, want 0", got)
		}
	})
}
