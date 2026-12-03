package dto

// AdminTrainingConfigResponse represents the platform-wide training bounds
// and defaults managed by administrators.
type AdminTrainingConfigResponse struct {
	DefaultMaxScenarios  int     `json:"default_max_scenarios" example:"10"`
	MinAllowedScenarios  int     `json:"min_allowed_scenarios" example:"3"`
	MaxAllowedScenarios  int     `json:"max_allowed_scenarios" example:"15"`
	DefaultTrainingLevel *string `json:"default_training_level,omitempty" example:"advanced"`
	UpdatedAt            string  `json:"updated_at" example:"2026-12-02T09:00:00Z"`
	UpdatedByNickname    *string `json:"updated_by_nickname,omitempty" example:"admin"`
}

// TrainingPresetDTO describes a quick-select max_scenarios preset button.
type TrainingPresetDTO struct {
	Value     int    `json:"value" example:"10"`
	LabelKey  string `json:"label_key" example:"standard"`
	Enabled   bool   `json:"enabled" example:"true"`
	IsDefault bool   `json:"is_default" example:"true"`
}

// LevelAvailabilityDTO indicates whether a difficulty level has enough seeded
// questions in PostgreSQL to start a 30-question Pre-Test.
type LevelAvailabilityDTO struct {
	Level         string `json:"level" example:"advanced"`
	Selectable    bool   `json:"selectable" example:"true"`
	QuestionCount int    `json:"question_count" example:"540"`
	Reason        string `json:"reason,omitempty" example:"coming_soon"`
}

// LearnerTrainingConfigResponse returns the learner's current setup state,
// active admin bounds/defaults, preset metadata, and dynamic level readiness.
type LearnerTrainingConfigResponse struct {
	TrainingLevel        *string                `json:"training_level" example:"advanced"`
	SelectedMaxScenarios int                    `json:"selected_max_scenarios" example:"10"`
	Configured           bool                   `json:"configured" example:"true"`
	Locked               bool                   `json:"locked" example:"false"`
	LockedAt             *string                `json:"locked_at,omitempty" example:"2026-12-02T09:05:00Z"`
	DefaultMaxScenarios  int                    `json:"default_max_scenarios" example:"10"`
	MinAllowedScenarios  int                    `json:"min_allowed_scenarios" example:"3"`
	MaxAllowedScenarios  int                    `json:"max_allowed_scenarios" example:"15"`
	DefaultTrainingLevel *string                `json:"default_training_level,omitempty" example:"advanced"`
	Presets              []TrainingPresetDTO    `json:"presets"`
	AvailableLevels      []LevelAvailabilityDTO `json:"available_levels"`
	LevelUpEligible      bool                   `json:"level_up_eligible" example:"false"`
	NextTrainingLevel    string                 `json:"next_training_level" example:"intermediate"`
	LevelUpReason        string                 `json:"level_up_reason" example:"pre_test_early_pass"`
}

// LevelUpTrainingTrackRequest confirms promotion to the next upward track
// with an optional bounded scenario cap override.
type LevelUpTrainingTrackRequest struct {
	TargetLevel          string `json:"target_level,omitempty" example:"intermediate"`
	SelectedMaxScenarios *int   `json:"selected_max_scenarios,omitempty" example:"10"`
}

// LevelUpTrainingTrackResponse returns the completed track promotion details.
type LevelUpTrainingTrackResponse struct {
	PreviousLevel        string `json:"previous_level" example:"beginner"`
	TrainingLevel        string `json:"training_level" example:"intermediate"`
	SelectedMaxScenarios int    `json:"selected_max_scenarios" example:"10"`
	Reason               string `json:"reason" example:"pre_test_early_pass"`
	TransitionID         string `json:"transition_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	TransitionedAt       string `json:"transitioned_at" example:"2026-12-03T10:00:00Z"`
	AbandonedSessions    int64  `json:"abandoned_sessions" example:"0"`
}

// UpdateLearnerTrainingConfigRequest updates the learner's Training Track and
// max_scenarios before Pre-Test begins.
type UpdateLearnerTrainingConfigRequest struct {
	TrainingLevel        string `json:"training_level" binding:"required" example:"advanced"`
	SelectedMaxScenarios int    `json:"selected_max_scenarios" example:"10"`
}

// UpdateAdminTrainingConfigRequest updates the singleton training_settings row.
type UpdateAdminTrainingConfigRequest struct {
	DefaultMaxScenarios  int     `json:"default_max_scenarios" example:"10"`
	MinAllowedScenarios  int     `json:"min_allowed_scenarios" example:"3"`
	MaxAllowedScenarios  int     `json:"max_allowed_scenarios" example:"15"`
	DefaultTrainingLevel *string `json:"default_training_level,omitempty" example:"advanced"`
}
