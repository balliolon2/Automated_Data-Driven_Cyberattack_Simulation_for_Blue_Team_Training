package services

import (
	"strings"

	"cybersim/models"

	"gorm.io/gorm"
)

// LevelUpEligibility captures backend-authoritative promotion eligibility for
// the learner's active training track.
type LevelUpEligibility struct {
	LevelUpEligible   bool
	NextTrainingLevel string
	LevelUpReason     string
}

// ResolveNextTrainingLevel returns the next one-way upward training track
// ("beginner" -> "intermediate", "intermediate" -> "advanced"), or "" when
// currentLevel is already at the top track or invalid.
func ResolveNextTrainingLevel(currentLevel string) string {
	switch strings.TrimSpace(strings.ToLower(currentLevel)) {
	case models.DifficultyBeginner:
		return models.DifficultyIntermediate
	case models.DifficultyIntermediate:
		return models.DifficultyAdvanced
	default:
		return ""
	}
}

func isLevelSelectable(available []LevelAvailability, targetLevel string) bool {
	if len(available) == 0 {
		return false
	}
	for _, item := range available {
		if strings.EqualFold(item.Level, targetLevel) {
			return item.Selectable
		}
	}
	return false
}

// EvaluateLevelUpEligibilityFromState computes level-up eligibility from
// preloaded track state without direct DB access.
func EvaluateLevelUpEligibilityFromState(
	currentLevel string,
	hasCompletedPostTest bool,
	hasCompletedPreTest bool,
	profiles []models.UserSkillProfile,
	completedScenarios int,
	availableLevels []LevelAvailability,
	threshold float64,
) LevelUpEligibility {
	nextLevel := ResolveNextTrainingLevel(currentLevel)
	if nextLevel == "" {
		return LevelUpEligibility{}
	}
	if !isLevelSelectable(availableLevels, nextLevel) {
		return LevelUpEligibility{}
	}

	if hasCompletedPostTest {
		return LevelUpEligibility{
			LevelUpEligible:   true,
			NextTrainingLevel: nextLevel,
			LevelUpReason:     models.LevelUpReasonPostTestCompleted,
		}
	}

	if hasCompletedPreTest && completedScenarios == 0 {
		elig := EvaluatePostTestEligibility(profiles, completedScenarios, 0, MinScenarios, threshold, false)
		if elig.AllDomainsPassed {
			return LevelUpEligibility{
				LevelUpEligible:   true,
				NextTrainingLevel: nextLevel,
				LevelUpReason:     models.LevelUpReasonPreTestEarlyPass,
			}
		}
	}

	return LevelUpEligibility{}
}

// EvaluateLevelUpEligibility evaluates level-up eligibility for userID on
// currentLevel against live PostgreSQL state and question pool readiness.
func EvaluateLevelUpEligibility(
	db *gorm.DB,
	userID string,
	currentLevel string,
) (LevelUpEligibility, error) {
	nextLevel := ResolveNextTrainingLevel(currentLevel)
	if nextLevel == "" || db == nil || strings.TrimSpace(userID) == "" {
		return LevelUpEligibility{}, nil
	}

	normalizedLevel := models.NormalizeDifficultyLevel(&currentLevel)
	availableLevels, err := ComputeAvailableLevels(db)
	if err != nil {
		return LevelUpEligibility{}, err
	}
	if !isLevelSelectable(availableLevels, nextLevel) {
		return LevelUpEligibility{}, nil
	}

	var postCount int64
	if err := db.Model(&models.ExamSession{}).
		Where("user_id = ? AND difficulty_level = ? AND exam_type = 'post' AND status = 'completed'", userID, normalizedLevel).
		Count(&postCount).Error; err != nil {
		return LevelUpEligibility{}, err
	}

	var preCount int64
	if err := db.Model(&models.ExamSession{}).
		Where("user_id = ? AND difficulty_level = ? AND exam_type = 'pre' AND status = 'completed'", userID, normalizedLevel).
		Count(&preCount).Error; err != nil {
		return LevelUpEligibility{}, err
	}

	var profiles []models.UserSkillProfile
	if err := db.Where("user_id = ? AND difficulty_level = ?", userID, normalizedLevel).Find(&profiles).Error; err != nil {
		return LevelUpEligibility{}, err
	}

	var completedSims int64
	if err := db.Model(&models.SimulationSession{}).
		Where("user_id = ? AND difficulty_level = ? AND status = 'completed'", userID, normalizedLevel).
		Count(&completedSims).Error; err != nil {
		return LevelUpEligibility{}, err
	}

	return EvaluateLevelUpEligibilityFromState(
		normalizedLevel,
		postCount > 0,
		preCount > 0,
		profiles,
		int(completedSims),
		availableLevels,
		ProficiencyThreshold,
	), nil
}
