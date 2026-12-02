package services

import (
	"errors"
	"fmt"
	"strings"

	"cybersim/models"
	"gorm.io/gorm"
)

const (
	MinAllowedScenariosHardFloor = 1
	MaxAllowedScenariosHardCap   = 50
	DefaultMinAllowedScenarios   = 3
	DefaultMaxAllowedScenarios   = 15
)

// RequiredPreTestDomainCounts defines the 30-question CompTIA Security+ SY0-701
// domain distribution required before a difficulty level is selectable.
var RequiredPreTestDomainCounts = map[string]int{
	"domain1": 4,
	"domain2": 7,
	"domain3": 5,
	"domain4": 8,
	"domain5": 6,
}

// LevelAvailability describes whether a training difficulty level has enough
// active questions in PostgreSQL to support a full 30-question Pre-Test.
type LevelAvailability struct {
	Level         string `json:"level"`
	Selectable    bool   `json:"selectable"`
	QuestionCount int    `json:"question_count"`
	Reason        string `json:"reason,omitempty"`
}

// ValidateTrainingBounds verifies admin-configured scenario bounds and optional
// default difficulty level.
func ValidateTrainingBounds(minAllowed, defaultMax, maxAllowed int, defaultLevel *string) error {
	if minAllowed < MinAllowedScenariosHardFloor || maxAllowed > MaxAllowedScenariosHardCap {
		return fmt.Errorf("scenario bounds must be between %d and %d", MinAllowedScenariosHardFloor, MaxAllowedScenariosHardCap)
	}
	if minAllowed > defaultMax || defaultMax > maxAllowed {
		return errors.New("bounds must satisfy min_allowed_scenarios <= default_max_scenarios <= max_allowed_scenarios")
	}
	if defaultLevel != nil && strings.TrimSpace(*defaultLevel) != "" {
		if !models.IsValidDifficultyLevel(*defaultLevel) {
			return fmt.Errorf("invalid default_training_level: %q", *defaultLevel)
		}
	}
	return nil
}

func defaultTrainingSettingsFromEnv() models.TrainingSettings {
	def := ResolveMaxScenariosCap()
	minAllowed := DefaultMinAllowedScenarios
	if minAllowed > def {
		minAllowed = def
	}
	maxAllowed := DefaultMaxAllowedScenarios
	if maxAllowed < def {
		maxAllowed = def
	}
	return models.TrainingSettings{
		ID:                  1,
		DefaultMaxScenarios: def,
		MinAllowedScenarios: minAllowed,
		MaxAllowedScenarios: maxAllowed,
	}
}

// GetTrainingSettings reads the singleton admin training_settings row (id = 1),
// falling back gracefully to MAX_SCENARIOS_CAP / DefaultMaxScenarios (10) when
// DB is nil or the row is absent.
func GetTrainingSettings(db *gorm.DB) (models.TrainingSettings, error) {
	fallback := defaultTrainingSettingsFromEnv()
	if db == nil {
		return fallback, nil
	}

	var settings models.TrainingSettings
	err := db.Where("id = ?", 1).First(&settings).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fallback, nil
		}
		return fallback, err
	}
	if settings.DefaultMaxScenarios <= 0 {
		settings.DefaultMaxScenarios = fallback.DefaultMaxScenarios
	}
	if settings.MinAllowedScenarios <= 0 {
		settings.MinAllowedScenarios = fallback.MinAllowedScenarios
	}
	if settings.MaxAllowedScenarios <= 0 {
		settings.MaxAllowedScenarios = fallback.MaxAllowedScenarios
	}
	return settings, nil
}

// ResolveMaxScenariosFromState resolves a learner's effective scenario cap from
// user state, admin DB settings, and env fallback:
//  1. Locked learner's selected_max_scenarios (immutable even if admin narrows bounds)
//  2. Unlocked configured learner's selected_max_scenarios (clamped to current [min, max])
//  3. Admin DB training_settings.default_max_scenarios
//  4. Env MAX_SCENARIOS_CAP
//  5. DefaultMaxScenarios (10)
func ResolveMaxScenariosFromState(user *models.User, settings models.TrainingSettings, envCap int) int {
	fallback := settings.DefaultMaxScenarios
	if fallback <= 0 {
		if envCap >= MinAllowedScenariosHardFloor && envCap <= MaxAllowedScenariosHardCap {
			fallback = envCap
		} else {
			fallback = DefaultMaxScenarios
		}
	}

	if user == nil {
		return fallback
	}

	if user.TrainingConfigLockedAt != nil && user.SelectedMaxScenarios > 0 {
		return user.SelectedMaxScenarios
	}

	if user.TrainingLevel != nil && user.SelectedMaxScenarios > 0 {
		val := user.SelectedMaxScenarios
		if settings.MinAllowedScenarios > 0 && val < settings.MinAllowedScenarios {
			val = settings.MinAllowedScenarios
		}
		if settings.MaxAllowedScenarios > 0 && val > settings.MaxAllowedScenarios {
			val = settings.MaxAllowedScenarios
		}
		return val
	}

	return fallback
}

// ResolveUserMaxScenarios returns the effective scenario cap for userID using
// the single canonical precedence order.
func ResolveUserMaxScenarios(db *gorm.DB, userID string) int {
	_, _, _, selectedMax, _ := ResolveUserTrainingLevel(db, userID)
	return selectedMax
}

// ResolveUserTrainingLevel returns the learner's effective difficulty level
// (defaulting to "advanced" when nil), whether they have explicitly configured
// a track, whether their config is locked, and their resolved max_scenarios.
func ResolveUserTrainingLevel(db *gorm.DB, userID string) (level string, configured bool, locked bool, selectedMax int, err error) {
	settings, _ := GetTrainingSettings(db)
	envCap := ResolveMaxScenariosCap()
	if db == nil || strings.TrimSpace(userID) == "" {
		return models.DifficultyAdvanced, false, false, ResolveMaxScenariosFromState(nil, settings, envCap), nil
	}

	var user models.User
	if err = db.Select("user_id, training_level, selected_max_scenarios, training_config_locked_at").
		Where("user_id = ?", userID).First(&user).Error; err != nil {
		return models.DifficultyAdvanced, false, false, ResolveMaxScenariosFromState(nil, settings, envCap), err
	}

	level = models.NormalizeDifficultyLevel(user.TrainingLevel)
	configured = user.TrainingLevel != nil && strings.TrimSpace(*user.TrainingLevel) != ""
	locked = user.TrainingConfigLockedAt != nil
	selectedMax = ResolveMaxScenariosFromState(&user, settings, envCap)
	return level, configured, locked, selectedMax, nil
}

// ComputeAvailableLevelsFromCounts evaluates level readiness against the
// required 4/7/5/8/6 domain question distribution.
func ComputeAvailableLevelsFromCounts(counts map[string]map[string]int) []LevelAvailability {
	orderedLevels := []string{
		models.DifficultyBeginner,
		models.DifficultyIntermediate,
		models.DifficultyAdvanced,
	}
	out := make([]LevelAvailability, 0, len(orderedLevels))
	for _, lvl := range orderedLevels {
		domainMap := counts[lvl]
		total := 0
		for _, c := range domainMap {
			total += c
		}
		selectable := true
		for domainID, minNeeded := range RequiredPreTestDomainCounts {
			if domainMap[domainID] < minNeeded {
				selectable = false
				break
			}
		}
		item := LevelAvailability{
			Level:         lvl,
			Selectable:    selectable,
			QuestionCount: total,
		}
		if !selectable {
			item.Reason = "coming_soon"
		}
		out = append(out, item)
	}
	return out
}

// ComputeAvailableLevels queries active questions in PostgreSQL grouped by
// (difficulty_level, domain_id) and computes readiness for all 3 levels.
func ComputeAvailableLevels(db *gorm.DB) ([]LevelAvailability, error) {
	counts := map[string]map[string]int{
		models.DifficultyBeginner:     {},
		models.DifficultyIntermediate: {},
		models.DifficultyAdvanced:     {},
	}
	if db == nil {
		return ComputeAvailableLevelsFromCounts(counts), nil
	}

	type row struct {
		DifficultyLevel string
		DomainID        string
		Total           int
	}
	var rows []row
	if err := db.Table("questions").
		Select("difficulty_level, domain_id, COUNT(*) AS total").
		Where("is_active = true").
		Group("difficulty_level, domain_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}

	for _, r := range rows {
		lvl := strings.TrimSpace(strings.ToLower(r.DifficultyLevel))
		if _, ok := counts[lvl]; !ok {
			counts[lvl] = make(map[string]int)
		}
		counts[lvl][r.DomainID] = r.Total
	}
	return ComputeAvailableLevelsFromCounts(counts), nil
}
