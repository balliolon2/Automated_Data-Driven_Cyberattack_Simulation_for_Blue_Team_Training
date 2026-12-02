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

// UpdateAdminTrainingConfigRequest updates the singleton training_settings row.
type UpdateAdminTrainingConfigRequest struct {
	DefaultMaxScenarios  int     `json:"default_max_scenarios" example:"10"`
	MinAllowedScenarios  int     `json:"min_allowed_scenarios" example:"3"`
	MaxAllowedScenarios  int     `json:"max_allowed_scenarios" example:"15"`
	DefaultTrainingLevel *string `json:"default_training_level,omitempty" example:"advanced"`
}
