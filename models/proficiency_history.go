package models

import "time"

// UserProficiencyHistory records a point-in-time snapshot of a learner's
// proficiency in one security domain at Pre-Test (step_index = 0) or after a
// completed Simulation Scenario (step_index = 1..N).
type UserProficiencyHistory struct {
	HistoryID       string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"history_id"`
	UserID          string    `gorm:"type:uuid;not null;index:idx_user_proficiency_history_user_step,priority:1;index:idx_user_proficiency_history_user_level,priority:1;uniqueIndex:uq_user_proficiency_history_user_session_domain,priority:1" json:"user_id"`
	User            *User     `gorm:"foreignKey:UserID;references:UserID;constraint:-" json:"user,omitempty"`
	DifficultyLevel string    `gorm:"type:difficulty_level;not null;default:'advanced';index:idx_user_proficiency_history_user_level,priority:2" json:"difficulty_level"`
	DomainID        string    `gorm:"type:varchar(32);not null;index:idx_user_proficiency_history_user_step,priority:3;uniqueIndex:uq_user_proficiency_history_user_session_domain,priority:3" json:"domain_id"`
	EventType       string    `gorm:"type:varchar(16);not null" json:"event_type"`
	SessionID       string    `gorm:"type:uuid;not null;index:idx_user_proficiency_history_session;uniqueIndex:uq_user_proficiency_history_user_session_domain,priority:2" json:"session_id"`
	StepIndex       int       `gorm:"not null;index:idx_user_proficiency_history_user_step,priority:2" json:"step_index"`
	ScoreBefore     *float64  `gorm:"type:double precision" json:"score_before"`
	ScoreAfter      float64   `gorm:"type:double precision;not null" json:"score_after"`
	Delta           float64   `gorm:"type:double precision;not null;default:0" json:"delta"`
	RecordedAt      time.Time `gorm:"type:timestamptz;not null;default:now();index:idx_user_proficiency_history_user_level,priority:3" json:"recorded_at"`
}

func (UserProficiencyHistory) TableName() string {
	return "user_proficiency_history"
}
