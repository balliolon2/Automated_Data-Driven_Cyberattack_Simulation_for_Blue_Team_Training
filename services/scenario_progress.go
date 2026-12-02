package services

// ScenarioProgress holds normalized scenario quota progress metadata shared
// across simulation status, active session, start, and result endpoints.
type ScenarioProgress struct {
	CompletedScenarios    int `json:"completed_scenarios"`
	MaxScenarios          int `json:"max_scenarios"`
	CurrentScenarioNumber int `json:"current_scenario_number,omitempty"`
	ScenarioOrderNumber   int `json:"scenario_order_number,omitempty"`
}

// ResolveEffectiveMaxScenarios returns the learner's active scenario cap.
// Today it delegates to ResolveMaxScenariosCap(); Issue #107 will substitute
// per-learner selected_max_scenarios here in a single place.
func ResolveEffectiveMaxScenarios() int {
	return ResolveMaxScenariosCap()
}

// BuildActiveScenarioProgress computes progress metadata for an in-progress
// simulation session. CurrentScenarioNumber is truthful (completed + 1) and
// never clamped downward if maxScenarios was lowered mid-run.
func BuildActiveScenarioProgress(completedScenarios, maxScenarios int) ScenarioProgress {
	if completedScenarios < 0 {
		completedScenarios = 0
	}
	return ScenarioProgress{
		CompletedScenarios:    completedScenarios,
		MaxScenarios:          maxScenarios,
		CurrentScenarioNumber: completedScenarios + 1,
	}
}

// ResolveScenarioOrderNumber returns the deterministic 1-based chronological
// rank of targetSessionID within orderedCompletedSessionIDs, or 0 if absent.
func ResolveScenarioOrderNumber(orderedCompletedSessionIDs []string, targetSessionID string) int {
	for i, sid := range orderedCompletedSessionIDs {
		if sid == targetSessionID {
			return i + 1
		}
	}
	return 0
}
