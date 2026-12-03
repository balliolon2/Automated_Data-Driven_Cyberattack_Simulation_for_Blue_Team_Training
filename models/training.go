package models

import (
	"strings"
	"time"
)

const (
	DifficultyBeginner     = "beginner"
	DifficultyIntermediate = "intermediate"
	DifficultyAdvanced     = "advanced"

	LevelUpReasonPreTestEarlyPass  = "pre_test_early_pass"
	LevelUpReasonPostTestCompleted = "post_test_completed"
)

// IsValidDifficultyLevel reports whether level is one of the canonical
// training track difficulty levels.
func IsValidDifficultyLevel(level string) bool {
	switch strings.TrimSpace(strings.ToLower(level)) {
	case DifficultyBeginner, DifficultyIntermediate, DifficultyAdvanced:
		return true
	default:
		return false
	}
}

// NormalizeDifficultyLevel returns a valid difficulty level, defaulting to
// DifficultyAdvanced when level is nil, empty, or invalid.
func NormalizeDifficultyLevel(level *string) string {
	if level == nil {
		return DifficultyAdvanced
	}
	trimmed := strings.TrimSpace(strings.ToLower(*level))
	if IsValidDifficultyLevel(trimmed) {
		return trimmed
	}
	return DifficultyAdvanced
}

// TrainingSettings stores the singleton (id = 1) admin-configured cohort defaults
// and allowed scenario cap bounds.
type TrainingSettings struct {
	ID                   int       `gorm:"primaryKey;default:1" json:"id"`
	DefaultMaxScenarios  int       `gorm:"not null;default:10" json:"default_max_scenarios"`
	MinAllowedScenarios  int       `gorm:"not null;default:3" json:"min_allowed_scenarios"`
	MaxAllowedScenarios  int       `gorm:"not null;default:15" json:"max_allowed_scenarios"`
	DefaultTrainingLevel *string   `gorm:"type:difficulty_level" json:"default_training_level,omitempty"`
	UpdatedBy            *string   `gorm:"type:uuid" json:"updated_by,omitempty"`
	UpdatedAt            time.Time `gorm:"not null;default:now()" json:"updated_at"`
}

func (TrainingSettings) TableName() string {
	return "training_settings"
}

// TrainingLevelTransition is an append-only audit record capturing one-way
// upward track promotions (beginner -> intermediate -> advanced).
type TrainingLevelTransition struct {
	TransitionID         string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"transition_id"`
	UserID               string    `gorm:"type:uuid;not null;index:idx_training_level_transitions_user,priority:1" json:"user_id"`
	User                 *User     `gorm:"foreignKey:UserID;references:UserID;constraint:-" json:"user,omitempty"`
	FromLevel            string    `gorm:"type:difficulty_level;not null" json:"from_level"`
	ToLevel               string    `gorm:"type:difficulty_level;not null" json:"to_level"`
	Reason                string    `gorm:"type:varchar(40);not null" json:"reason"`
	PreviousMaxScenarios  int       `gorm:"not null" json:"previous_max_scenarios"`
	NewMaxScenarios       int       `gorm:"not null" json:"new_max_scenarios"`
	CreatedAt             time.Time `gorm:"not null;default:now();index:idx_training_level_transitions_user,priority:2,sort:desc" json:"created_at"`
}

func (TrainingLevelTransition) TableName() string {
	return "training_level_transitions"
}
