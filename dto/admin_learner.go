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
