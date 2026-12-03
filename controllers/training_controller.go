package controllers

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"cybersim/dto"
	"cybersim/models"
	"cybersim/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// TrainingConfigStore abstracts persistence for TrainingController so HTTP
// handlers can be unit tested without a live PostgreSQL instance.
type TrainingConfigStore interface {
	GetAdminTrainingSettings() (*models.TrainingSettings, string, error)
	SaveAdminTrainingSettings(minAllowed, defaultMax, maxAllowed int, defaultLevel *string, adminUserID string, now time.Time) (*models.TrainingSettings, string, error)
	GetLearnerTrainingState(userID string) (*models.User, bool, error)
	SaveLearnerTrainingConfig(userID, level string, selectedMax int) error
	GetAvailableLevels() ([]services.LevelAvailability, error)
	GetLevelUpEligibility(userID, currentLevel string) (services.LevelUpEligibility, error)
	PromoteTrainingLevel(userID, fromLevel, toLevel, reason string, prevMaxScenarios, newMaxScenarios int) (*models.TrainingLevelTransition, int64, error)
}

type gormTrainingConfigStore struct {
	DB *gorm.DB
}

func (s *gormTrainingConfigStore) lookupNickname(userID *string) string {
	if s.DB == nil || userID == nil || strings.TrimSpace(*userID) == "" {
		return ""
	}
	var nickname string
	_ = s.DB.Table("users").Select("nickname").Where("user_id = ?", *userID).Scan(&nickname).Error
	return nickname
}

func (s *gormTrainingConfigStore) GetAdminTrainingSettings() (*models.TrainingSettings, string, error) {
	settings, err := services.GetTrainingSettings(s.DB)
	if err != nil {
		return nil, "", err
	}
	return &settings, s.lookupNickname(settings.UpdatedBy), nil
}

func (s *gormTrainingConfigStore) SaveAdminTrainingSettings(
	minAllowed, defaultMax, maxAllowed int,
	defaultLevel *string,
	adminUserID string,
	now time.Time,
) (*models.TrainingSettings, string, error) {
	var normalizedLevel *string
	if defaultLevel != nil && strings.TrimSpace(*defaultLevel) != "" {
		lvl := strings.TrimSpace(strings.ToLower(*defaultLevel))
		normalizedLevel = &lvl
	}

	var updatedByPtr *string
	if strings.TrimSpace(adminUserID) != "" {
		uid := strings.TrimSpace(adminUserID)
		updatedByPtr = &uid
	}

	record := models.TrainingSettings{
		ID:                   1,
		DefaultMaxScenarios:  defaultMax,
		MinAllowedScenarios:  minAllowed,
		MaxAllowedScenarios:  maxAllowed,
		DefaultTrainingLevel: normalizedLevel,
		UpdatedBy:            updatedByPtr,
		UpdatedAt:            now,
	}

	if err := s.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"default_max_scenarios", "min_allowed_scenarios", "max_allowed_scenarios", "default_training_level", "updated_by", "updated_at"}),
	}).Create(&record).Error; err != nil {
		return nil, "", err
	}

	return &record, s.lookupNickname(record.UpdatedBy), nil
}

func (s *gormTrainingConfigStore) GetLearnerTrainingState(userID string) (*models.User, bool, error) {
	var user models.User
	if err := s.DB.Select("user_id, training_level, selected_max_scenarios, training_config_locked_at").
		Where("user_id = ?", userID).First(&user).Error; err != nil {
		return nil, false, err
	}
	hasPreTest := user.TrainingConfigLockedAt != nil
	if !hasPreTest && user.TrainingLevel != nil && strings.TrimSpace(*user.TrainingLevel) != "" {
		activeLevel := models.NormalizeDifficultyLevel(user.TrainingLevel)
		var preCount int64
		if err := s.DB.Model(&models.ExamSession{}).
			Where("user_id = ? AND exam_type = 'pre' AND difficulty_level = ?", userID, activeLevel).
			Count(&preCount).Error; err == nil && preCount > 0 {
			hasPreTest = true
		}
	}
	return &user, hasPreTest, nil
}

func (s *gormTrainingConfigStore) SaveLearnerTrainingConfig(userID, level string, selectedMax int) error {
	return s.DB.Model(&models.User{}).
		Where("user_id = ?", userID).
		Updates(map[string]any{
			"training_level":         level,
			"selected_max_scenarios": selectedMax,
		}).Error
}

func (s *gormTrainingConfigStore) GetAvailableLevels() ([]services.LevelAvailability, error) {
	return services.ComputeAvailableLevels(s.DB)
}

func (s *gormTrainingConfigStore) GetLevelUpEligibility(userID, currentLevel string) (services.LevelUpEligibility, error) {
	return services.EvaluateLevelUpEligibility(s.DB, userID, currentLevel)
}

func (s *gormTrainingConfigStore) PromoteTrainingLevel(
	userID, fromLevel, toLevel, reason string,
	prevMaxScenarios, newMaxScenarios int,
) (*models.TrainingLevelTransition, int64, error) {
	var transition models.TrainingLevelTransition
	var abandonedTotal int64

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		now := time.Now().UTC()

		examRes := tx.Model(&models.ExamSession{}).
			Where("user_id = ? AND difficulty_level = ? AND status = 'in_progress'", userID, fromLevel).
			Update("status", "abandoned")
		if examRes.Error != nil {
			return examRes.Error
		}
		abandonedTotal += examRes.RowsAffected

		simRes := tx.Model(&models.SimulationSession{}).
			Where("user_id = ? AND difficulty_level = ? AND status = 'in_progress'", userID, fromLevel).
			Update("status", "abandoned")
		if simRes.Error != nil {
			return simRes.Error
		}
		abandonedTotal += simRes.RowsAffected

		if err := tx.Model(&models.User{}).
			Where("user_id = ?", userID).
			Updates(map[string]any{
				"training_level":            toLevel,
				"selected_max_scenarios":    newMaxScenarios,
				"training_config_locked_at": nil,
			}).Error; err != nil {
			return err
		}

		transition = models.TrainingLevelTransition{
			UserID:               userID,
			FromLevel:            fromLevel,
			ToLevel:              toLevel,
			Reason:               reason,
			PreviousMaxScenarios: prevMaxScenarios,
			NewMaxScenarios:      newMaxScenarios,
			CreatedAt:            now,
		}
		if err := tx.Create(&transition).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return &transition, abandonedTotal, nil
}

type TrainingController struct {
	DB    *gorm.DB
	store TrainingConfigStore
}

func NewTrainingController(db *gorm.DB) *TrainingController {
	return &TrainingController{
		DB:    db,
		store: &gormTrainingConfigStore{DB: db},
	}
}

func NewTrainingControllerWithStore(db *gorm.DB, store TrainingConfigStore) *TrainingController {
	return &TrainingController{
		DB:    db,
		store: store,
	}
}

func (tc *TrainingController) effectiveStore() TrainingConfigStore {
	if tc.store != nil {
		return tc.store
	}
	if tc.DB != nil {
		return &gormTrainingConfigStore{DB: tc.DB}
	}
	return nil
}

func toAdminTrainingConfigDTO(s *models.TrainingSettings, updatedByNickname string) dto.AdminTrainingConfigResponse {
	var nickPtr *string
	if strings.TrimSpace(updatedByNickname) != "" {
		n := strings.TrimSpace(updatedByNickname)
		nickPtr = &n
	}
	updatedAt := ""
	if !s.UpdatedAt.IsZero() {
		updatedAt = s.UpdatedAt.UTC().Format(time.RFC3339)
	}
	return dto.AdminTrainingConfigResponse{
		DefaultMaxScenarios:  s.DefaultMaxScenarios,
		MinAllowedScenarios:  s.MinAllowedScenarios,
		MaxAllowedScenarios:  s.MaxAllowedScenarios,
		DefaultTrainingLevel: s.DefaultTrainingLevel,
		UpdatedAt:            updatedAt,
		UpdatedByNickname:    nickPtr,
	}
}

func (tc *TrainingController) requireStore(c *gin.Context) (TrainingConfigStore, bool) {
	store := tc.effectiveStore()
	if store == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Training config store is unavailable", "code": "INTERNAL_SERVER_ERROR"})
		return nil, false
	}
	return store, true
}

func (tc *TrainingController) requireLearnerStore(c *gin.Context) (string, TrainingConfigStore, bool) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized", "code": "AUTH_UNAUTHORIZED"})
		return "", nil, false
	}
	userIDStr, ok := userID.(string)
	if !ok || strings.TrimSpace(userIDStr) == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized", "code": "AUTH_UNAUTHORIZED"})
		return "", nil, false
	}
	store, ok := tc.requireStore(c)
	if !ok {
		return "", nil, false
	}
	return userIDStr, store, true
}
// @Summary Get admin training configuration bounds
// @Description Returns platform-wide default max scenarios, allowed [min, max] bounds, optional default training level, and last update audit metadata.
// @Tags Admin
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.AdminTrainingConfigResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /admin/training-config [get]
func (tc *TrainingController) GetAdminTrainingConfig(c *gin.Context) {
	store, ok := tc.requireStore(c)
	if !ok {
		return
	}
	settings, nickname, err := store.GetAdminTrainingSettings()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load training configuration", "code": "INTERNAL_SERVER_ERROR"})
		return
	}
	c.JSON(http.StatusOK, toAdminTrainingConfigDTO(settings, nickname))
}

// UpdateAdminTrainingConfig godoc
// @Summary Update admin training configuration bounds
// @Description Updates default max scenarios, allowed [min, max] bounds (1..50, min <= default <= max), and optional default training level.
// @Tags Admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.UpdateAdminTrainingConfigRequest true "Updated training bounds configuration"
// @Success 200 {object} dto.AdminTrainingConfigResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /admin/training-config [put]
func (tc *TrainingController) UpdateAdminTrainingConfig(c *gin.Context) {
	store, ok := tc.requireStore(c)
	if !ok {
		return
	}

	var req dto.UpdateAdminTrainingConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid training bounds payload.",
			"code":  "INVALID_TRAINING_BOUNDS",
		})
		return
	}

	if err := services.ValidateTrainingBounds(req.MinAllowedScenarios, req.DefaultMaxScenarios, req.MaxAllowedScenarios, req.DefaultTrainingLevel); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
			"code":  "INVALID_TRAINING_BOUNDS",
		})
		return
	}

	adminUserID, _ := c.Get("user_id")
	adminIDStr, _ := adminUserID.(string)

	saved, nickname, err := store.SaveAdminTrainingSettings(
		req.MinAllowedScenarios,
		req.DefaultMaxScenarios,
		req.MaxAllowedScenarios,
		req.DefaultTrainingLevel,
		adminIDStr,
		time.Now().UTC(),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save training configuration", "code": "INTERNAL_SERVER_ERROR"})
		return
	}

	c.JSON(http.StatusOK, toAdminTrainingConfigDTO(saved, nickname))
}

func buildLearnerTrainingPresets(settings *models.TrainingSettings) []dto.TrainingPresetDTO {
	presetSpecs := []struct {
		value    int
		labelKey string
	}{
		{5, "quick"},
		{10, "standard"},
		{15, "intensive"},
	}
	presets := make([]dto.TrainingPresetDTO, 0, len(presetSpecs))
	for _, spec := range presetSpecs {
		presets = append(presets, dto.TrainingPresetDTO{
			Value:     spec.value,
			LabelKey:  spec.labelKey,
			Enabled:   spec.value >= settings.MinAllowedScenarios && spec.value <= settings.MaxAllowedScenarios,
			IsDefault: spec.value == settings.DefaultMaxScenarios,
		})
	}
	return presets
}

func buildLearnerTrainingConfigResponse(
	user *models.User,
	locked bool,
	settings *models.TrainingSettings,
	levels []services.LevelAvailability,
	elig services.LevelUpEligibility,
) dto.LearnerTrainingConfigResponse {
	configured := user.TrainingLevel != nil && strings.TrimSpace(*user.TrainingLevel) != ""
	selectedMax := services.ResolveMaxScenariosFromState(user, *settings, services.ResolveMaxScenariosCap())

	var lockedAtStr *string
	if user.TrainingConfigLockedAt != nil && !user.TrainingConfigLockedAt.IsZero() {
		formatted := user.TrainingConfigLockedAt.UTC().Format(time.RFC3339)
		lockedAtStr = &formatted
	}

	availDTOs := make([]dto.LevelAvailabilityDTO, 0, len(levels))
	for _, lvl := range levels {
		availDTOs = append(availDTOs, dto.LevelAvailabilityDTO{
			Level:         lvl.Level,
			Selectable:    lvl.Selectable,
			QuestionCount: lvl.QuestionCount,
			Reason:        lvl.Reason,
		})
	}

	return dto.LearnerTrainingConfigResponse{
		TrainingLevel:        user.TrainingLevel,
		SelectedMaxScenarios: selectedMax,
		Configured:           configured,
		Locked:               locked,
		LockedAt:             lockedAtStr,
		DefaultMaxScenarios:  settings.DefaultMaxScenarios,
		MinAllowedScenarios:  settings.MinAllowedScenarios,
		MaxAllowedScenarios:  settings.MaxAllowedScenarios,
		DefaultTrainingLevel: settings.DefaultTrainingLevel,
		Presets:              buildLearnerTrainingPresets(settings),
		AvailableLevels:      availDTOs,
		LevelUpEligible:      elig.LevelUpEligible,
		NextTrainingLevel:    elig.NextTrainingLevel,
		LevelUpReason:        elig.LevelUpReason,
	}
}

// GetLearnerTrainingConfig godoc
// @Summary Get learner training track configuration
// @Description Returns the authenticated learner's active training level, selected max scenarios, lock status, admin bounds/presets, and dynamically computed level availability.
// @Tags Training
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.LearnerTrainingConfigResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /training/config [get]
func (tc *TrainingController) GetLearnerTrainingConfig(c *gin.Context) {
	userIDStr, store, ok := tc.requireLearnerStore(c)
	if !ok {
		return
	}

	user, locked, err := store.GetLearnerTrainingState(userIDStr)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found", "code": "USER_NOT_FOUND"})
		return
	}
	settings, _, err := store.GetAdminTrainingSettings()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load training bounds", "code": "INTERNAL_SERVER_ERROR"})
		return
	}
	levels, err := store.GetAvailableLevels()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to evaluate available training levels", "code": "INTERNAL_SERVER_ERROR"})
		return
	}

	var elig services.LevelUpEligibility
	if user.TrainingLevel != nil && strings.TrimSpace(*user.TrainingLevel) != "" {
		elig, err = store.GetLevelUpEligibility(userIDStr, *user.TrainingLevel)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to evaluate level-up eligibility", "code": "INTERNAL_SERVER_ERROR"})
			return
		}
	}

	c.JSON(http.StatusOK, buildLearnerTrainingConfigResponse(user, locked, settings, levels, elig))
}

// UpdateLearnerTrainingConfig godoc
// @Summary Update learner training track configuration
// @Description Sets the learner's training_level and selected_max_scenarios prior to starting Pre-Test. Rejects with 409 TRAINING_CONFIG_LOCKED once Pre-Test begins.
// @Tags Training
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.UpdateLearnerTrainingConfigRequest true "Learner training track selection"
// @Success 200 {object} dto.LearnerTrainingConfigResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 409 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /training/config [put]
func (tc *TrainingController) UpdateLearnerTrainingConfig(c *gin.Context) {
	userIDStr, store, ok := tc.requireLearnerStore(c)
	if !ok {
		return
	}

	user, locked, err := store.GetLearnerTrainingState(userIDStr)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found", "code": "USER_NOT_FOUND"})
		return
	}
	if locked || user.TrainingConfigLockedAt != nil {
		c.JSON(http.StatusConflict, gin.H{
			"error": "Training configuration is locked once Pre-Test begins.",
			"code":  "TRAINING_CONFIG_LOCKED",
		})
		return
	}

	var req dto.UpdateLearnerTrainingConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid training configuration payload.",
			"code":  "AUTH_INVALID_PAYLOAD",
		})
		return
	}

	level := strings.TrimSpace(strings.ToLower(req.TrainingLevel))
	if !models.IsValidDifficultyLevel(level) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid training_level. Allowed values: beginner, intermediate, advanced.",
			"code":  "INVALID_TRAINING_LEVEL",
		})
		return
	}

	levels, err := store.GetAvailableLevels()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to evaluate available training levels", "code": "INTERNAL_SERVER_ERROR"})
		return
	}
	selectable := false
	for _, item := range levels {
		if item.Level == level {
			selectable = item.Selectable
			break
		}
	}
	if !selectable {
		c.JSON(http.StatusConflict, gin.H{
			"error": "Selected training level is not yet available.",
			"code":  "TRAINING_LEVEL_UNAVAILABLE",
		})
		return
	}

	settings, _, err := store.GetAdminTrainingSettings()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load training bounds", "code": "INTERNAL_SERVER_ERROR"})
		return
	}
	if req.SelectedMaxScenarios < settings.MinAllowedScenarios || req.SelectedMaxScenarios > settings.MaxAllowedScenarios {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Selected max scenarios is outside allowed bounds.",
			"code":  "INVALID_MAX_SCENARIOS",
			"params": gin.H{
				"min": settings.MinAllowedScenarios,
				"max": settings.MaxAllowedScenarios,
			},
		})
		return
	}

	if err := store.SaveLearnerTrainingConfig(userIDStr, level, req.SelectedMaxScenarios); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save training configuration", "code": "INTERNAL_SERVER_ERROR"})
		return
	}

	updatedUser, updatedLocked, err := store.GetLearnerTrainingState(userIDStr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to reload training configuration", "code": "INTERNAL_SERVER_ERROR"})
		return
	}
	c.JSON(http.StatusOK, buildLearnerTrainingConfigResponse(updatedUser, updatedLocked, settings, levels, services.LevelUpEligibility{}))
}

// LevelUpTrainingTrack godoc
// @Summary Promote learner one-way upward to the next training track
// @Description Atomically promotes an eligible learner (pre_test_early_pass or post_test_completed) from beginner->intermediate or intermediate->advanced, auto-abandoning any in-progress sessions on the old track, preserving all historical records, resetting config lock, and logging training_level_transitions.
// @Tags Training
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body dto.LevelUpTrainingTrackRequest false "Optional target_level and selected_max_scenarios override"
// @Success 200 {object} dto.LevelUpTrainingTrackResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 409 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /training/level-up [post]
func (tc *TrainingController) LevelUpTrainingTrack(c *gin.Context) {
	userIDStr, store, ok := tc.requireLearnerStore(c)
	if !ok {
		return
	}

	var req dto.LevelUpTrainingTrackRequest
	if c.Request.Body != nil {
		if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid level-up payload", "code": "INVALID_REQUEST"})
			return
		}
	}

	user, _, err := store.GetLearnerTrainingState(userIDStr)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found", "code": "USER_NOT_FOUND"})
		return
	}
	if user.TrainingLevel == nil || strings.TrimSpace(*user.TrainingLevel) == "" {
		c.JSON(http.StatusConflict, gin.H{
			"error": "Please select your initial Training Track before leveling up.",
			"code":  "TRAINING_CONFIG_REQUIRED",
		})
		return
	}

	fromLevel := models.NormalizeDifficultyLevel(user.TrainingLevel)
	nextLevel := services.ResolveNextTrainingLevel(fromLevel)
	if nextLevel == "" {
		c.JSON(http.StatusConflict, gin.H{
			"error": "You are already on the highest Training Track (advanced).",
			"code":  "ALREADY_AT_MAX_LEVEL",
		})
		return
	}

	if reqTarget := strings.TrimSpace(strings.ToLower(req.TargetLevel)); reqTarget != "" && reqTarget != nextLevel {
		c.JSON(http.StatusConflict, gin.H{
			"error": "Requested target_level does not match the next eligible upward track.",
			"code":  "LEVEL_UP_TARGET_MISMATCH",
		})
		return
	}

	levels, err := store.GetAvailableLevels()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to evaluate available training levels", "code": "INTERNAL_SERVER_ERROR"})
		return
	}
	nextSelectable := false
	for _, item := range levels {
		if strings.EqualFold(item.Level, nextLevel) {
			nextSelectable = item.Selectable
			break
		}
	}
	if !nextSelectable {
		c.JSON(http.StatusConflict, gin.H{
			"error": "The target training track does not have enough seeded questions yet.",
			"code":  "NEXT_LEVEL_UNAVAILABLE",
		})
		return
	}

	elig, err := store.GetLevelUpEligibility(userIDStr, fromLevel)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to evaluate level-up eligibility", "code": "INTERNAL_SERVER_ERROR"})
		return
	}
	if !elig.LevelUpEligible || elig.NextTrainingLevel != nextLevel {
		c.JSON(http.StatusConflict, gin.H{
			"error": "You are not currently eligible to level up from this track.",
			"code":  "LEVEL_UP_NOT_ELIGIBLE",
		})
		return
	}

	settings, _, err := store.GetAdminTrainingSettings()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load training bounds", "code": "INTERNAL_SERVER_ERROR"})
		return
	}
	prevMax := services.ResolveMaxScenariosFromState(user, *settings, services.ResolveMaxScenariosCap())
	newMax := prevMax
	if req.SelectedMaxScenarios != nil {
		newMax = *req.SelectedMaxScenarios
		if newMax < settings.MinAllowedScenarios || newMax > settings.MaxAllowedScenarios {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "selected_max_scenarios is outside the administrator-allowed range.",
				"code":  "INVALID_MAX_SCENARIOS",
			})
			return
		}
	}

	transition, abandoned, err := store.PromoteTrainingLevel(userIDStr, fromLevel, nextLevel, elig.LevelUpReason, prevMax, newMax)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to promote training track", "code": "INTERNAL_SERVER_ERROR"})
		return
	}

	c.JSON(http.StatusOK, dto.LevelUpTrainingTrackResponse{
		PreviousLevel:        fromLevel,
		TrainingLevel:        nextLevel,
		SelectedMaxScenarios: newMax,
		Reason:               elig.LevelUpReason,
		TransitionID:         transition.TransitionID,
		TransitionedAt:       transition.CreatedAt.UTC().Format(time.RFC3339),
		AbandonedSessions:    abandoned,
	})
}
