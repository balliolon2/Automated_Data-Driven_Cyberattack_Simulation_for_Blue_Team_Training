package controllers

import (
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
