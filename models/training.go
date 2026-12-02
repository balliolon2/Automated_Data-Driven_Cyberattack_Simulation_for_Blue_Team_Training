package models

import (
	"strings"
	"time"
)

const (
	DifficultyBeginner     = "beginner"
	DifficultyIntermediate = "intermediate"
	DifficultyAdvanced     = "advanced"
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
