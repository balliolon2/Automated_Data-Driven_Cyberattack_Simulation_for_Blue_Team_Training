package dto

import "time"

// AdminLearnerDomainScoresDTO represents the 5 canonical domain proficiency scores
// (0-100) for a learner, using nil when no profile row exists yet.
type AdminLearnerDomainScoresDTO struct {
	Domain1 *float64 `json:"domain1"`
	Domain2 *float64 `json:"domain2"`
	Domain3 *float64 `json:"domain3"`
	Domain4 *float64 `json:"domain4"`
	Domain5 *float64 `json:"domain5"`
}

// AdminLearnerRowDTO represents one active learner row in GET /api/admin/learners.
type AdminLearnerRowDTO struct {
	UserID                    string                      `json:"user_id"`
	ParticipantCode           string                      `json:"participant_code"`
	Nickname                  string                      `json:"nickname"`
	Email                     string                      `json:"email"`
	EmailVerified             bool                        `json:"email_verified"`
	CreatedAt                 time.Time                   `json:"created_at"`
	LastLogin                 *time.Time                  `json:"last_login"`
	DifficultyLevel           *string                     `json:"difficulty_level"`
	SelectedMaxScenarios      int                         `json:"selected_max_scenarios"`
	CompletedScenarios        int                         `json:"completed_scenarios"`
	CurrentStage              string                      `json:"current_stage"`
	PostTestUnlockReason      *string                     `json:"post_test_unlock_reason"`
	QuestionnaireSubmitted    bool                        `json:"questionnaire_submitted"`
	PreTestScore              *float64                    `json:"pre_test_score"`
	PostTestScore             *float64                    `json:"post_test_score"`
	LearningGain              *float64                    `json:"learning_gain"`
	AverageProficiency        *float64                    `json:"average_proficiency"`
	DomainScores              AdminLearnerDomainScoresDTO `json:"domain_scores"`
	TotalSimulationElapsedSec int                         `json:"total_simulation_elapsed_sec"`
}

// AdminLearnerSummaryDTO holds cohort KPIs computed across the full filtered set.
type AdminLearnerSummaryDTO struct {
	TotalLearners          int      `json:"total_learners"`
	FilteredCount          int      `json:"filtered_count"`
	AvgLearningGain        *float64 `json:"avg_learning_gain"`
	LearningGainSampleSize int      `json:"learning_gain_sample_size"`
	AvgCompletedScenarios  float64  `json:"avg_completed_scenarios"`
}

// AdminLearnerPaginationDTO describes pagination metadata for /api/admin/learners.
type AdminLearnerPaginationDTO struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	TotalItems int `json:"total_items"`
	TotalPages int `json:"total_pages"`
}

// AdminLearnersResponseDTO is the response envelope for GET /api/admin/learners.
type AdminLearnersResponseDTO struct {
	Summary    AdminLearnerSummaryDTO    `json:"summary"`
	Pagination AdminLearnerPaginationDTO `json:"pagination"`
	Items      []AdminLearnerRowDTO      `json:"items"`
}

// AdminLearnerDossierHeaderDTO describes the learner profile & track summary in /history.
type AdminLearnerDossierHeaderDTO struct {
	UserID                    string     `json:"user_id"`
	ParticipantCode           string     `json:"participant_code"`
	Nickname                  string     `json:"nickname"`
	Email                     string     `json:"email"`
	EmailVerified             bool       `json:"email_verified"`
	CreatedAt                 time.Time  `json:"created_at"`
	LastLogin                 *time.Time `json:"last_login"`
	DifficultyLevel           *string    `json:"difficulty_level"`
	SelectedMaxScenarios      int        `json:"selected_max_scenarios"`
	CompletedScenarios        int        `json:"completed_scenarios"`
	CurrentStage              string     `json:"current_stage"`
	PostTestUnlockReason      *string    `json:"post_test_unlock_reason"`
	QuestionnaireSubmitted    bool       `json:"questionnaire_submitted"`
	TotalSimulationElapsedSec int        `json:"total_simulation_elapsed_sec"`
}

// AdminLearnerExamSummaryDTO summarizes a completed Pre-Test or Post-Test session.
type AdminLearnerExamSummaryDTO struct {
	SessionID        string           `json:"session_id"`
	DifficultyLevel  string           `json:"difficulty_level,omitempty"`
	Score            float64          `json:"score"`
	CorrectCount     int64            `json:"correct_count"`
	TotalQuestions   int              `json:"total_questions"`
	TimeSpentSeconds *int             `json:"time_spent_seconds"`
	CompletedAt      *time.Time       `json:"completed_at"`
	UnlockReason     *string          `json:"unlock_reason,omitempty"`
	DomainScores     []DomainScoreDTO `json:"domain_scores"`
}

// AdminLearnerExamsBundleDTO groups Pre-Test, Post-Test, Learning Gain, and domain deltas.
type AdminLearnerExamsBundleDTO struct {
	PreTest      *AdminLearnerExamSummaryDTO `json:"pre_test"`
	PostTest     *AdminLearnerExamSummaryDTO `json:"post_test"`
	LearningGain *float64                    `json:"learning_gain"`
	DomainDeltas []ExamDomainDeltaDTO        `json:"domain_deltas"`
}

// AdminLearnerCurrentDomainDTO represents one domain row in current_proficiency.
type AdminLearnerCurrentDomainDTO struct {
	DomainID           string  `json:"domain_id"`
	DomainName         string  `json:"domain_name"`
	ProficiencyScore   float64 `json:"proficiency_score"`
	Threshold          float64 `json:"threshold"`
	Passed             bool    `json:"passed"`
	ScenariosCompleted int     `json:"scenarios_completed"`
}

// AdminLearnerScenarioItemDTO represents one completed simulation session (S1..SN).
type AdminLearnerScenarioItemDTO struct {
	StepIndex              int        `json:"step_index"`
	SessionID              string     `json:"session_id"`
	ScenarioID             string     `json:"scenario_id"`
	ScenarioTitle          string     `json:"scenario_title"`
	ScenarioTitleTH        string     `json:"scenario_title_th,omitempty"`
	DomainID               string     `json:"domain_id"`
	DomainName             string     `json:"domain_name"`
	DifficultyLevel        string     `json:"difficulty_level"`
	FinalScore             *float64   `json:"final_score"`
	TpFpCorrect            *bool      `json:"tp_fp_correct"`
	ExpectedIsTruePositive bool       `json:"expected_is_true_positive"`
	TpFpVerdict            string     `json:"tp_fp_verdict"`
	TotalActions           int        `json:"total_actions"`
	ElapsedSeconds         int        `json:"elapsed_seconds"`
	CompletionReason       string     `json:"completion_reason"`
	CompletedAt            *time.Time `json:"completed_at"`
}

// AdminLearnerLevelTransitionDTO records one upward training track promotion
// in GET /api/admin/learners/:id/history.
type AdminLearnerLevelTransitionDTO struct {
	TransitionID         string    `json:"transition_id"`
	FromLevel            string    `json:"from_level"`
	ToLevel              string    `json:"to_level"`
	Reason               string    `json:"reason"`
	PreviousMaxScenarios int       `json:"previous_max_scenarios"`
	NewMaxScenarios      int       `json:"new_max_scenarios"`
	CreatedAt            time.Time `json:"created_at"`
}

// AdminLearnerHistoryResponseDTO is the read-only dossier payload for GET /api/admin/learners/:id/history.
type AdminLearnerHistoryResponseDTO struct {
	Learner            AdminLearnerDossierHeaderDTO     `json:"learner"`
	Exams              AdminLearnerExamsBundleDTO       `json:"exams"`
	CurrentProficiency []AdminLearnerCurrentDomainDTO   `json:"current_proficiency"`
	ProficiencyHistory ProficiencyHistoryResponse       `json:"proficiency_history"`
	ScenarioHistory    []AdminLearnerScenarioItemDTO    `json:"scenario_history"`
	LevelTransitions   []AdminLearnerLevelTransitionDTO `json:"level_transitions"`
}

// AdminLearnerExportItemDTO represents one pseudonymized 31-column research record (omits email PII).
type AdminLearnerExportItemDTO struct {
	ParticipantCode           string     `json:"participant_code"`
	Nickname                  string     `json:"nickname"`
	EmailVerified             bool       `json:"email_verified"`
	DifficultyLevel           *string    `json:"difficulty_level"`
	SelectedMaxScenarios      int        `json:"selected_max_scenarios"`
	CompletedScenarios        int        `json:"completed_scenarios"`
	CurrentStage              string     `json:"current_stage"`
	PostTestUnlockReason      *string    `json:"post_test_unlock_reason"`
	QuestionnaireSubmitted    bool       `json:"questionnaire_submitted"`
	PreScore                  *float64   `json:"pre_score"`
	PostScore                 *float64   `json:"post_score"`
	LearningGain              *float64   `json:"learning_gain"`
	AverageProficiency        *float64   `json:"average_proficiency"`
	TotalSimulationElapsedSec int        `json:"total_simulation_elapsed_sec"`
	PreDomain1                *float64   `json:"pre_domain1"`
	PreDomain2                *float64   `json:"pre_domain2"`
	PreDomain3                *float64   `json:"pre_domain3"`
	PreDomain4                *float64   `json:"pre_domain4"`
	PreDomain5                *float64   `json:"pre_domain5"`
	CurrentDomain1            *float64   `json:"current_domain1"`
	CurrentDomain2            *float64   `json:"current_domain2"`
	CurrentDomain3            *float64   `json:"current_domain3"`
	CurrentDomain4            *float64   `json:"current_domain4"`
	CurrentDomain5            *float64   `json:"current_domain5"`
	PostDomain1               *float64   `json:"post_domain1"`
	PostDomain2               *float64   `json:"post_domain2"`
	PostDomain3               *float64   `json:"post_domain3"`
	PostDomain4               *float64   `json:"post_domain4"`
	PostDomain5               *float64   `json:"post_domain5"`
	CreatedAt                 time.Time  `json:"created_at"`
	LastLogin                 *time.Time `json:"last_login"`
}

// AdminLearnerExportJSONResponseDTO is the JSON export envelope for GET /api/admin/learners/export?format=json.
type AdminLearnerExportJSONResponseDTO struct {
	ExportedAt time.Time                   `json:"exported_at"`
	Filters    map[string]any              `json:"filters"`
	TotalCount int                         `json:"total_count"`
	Items      []AdminLearnerExportItemDTO `json:"items"`
}
