package services

import (
	"math"
	"time"

	"cybersim/dto"
	"cybersim/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func roundProficiency2(val float64) float64 {
	return math.Round(val*100) / 100
}

func domainDisplayNameMap() map[string]string {
	out := make(map[string]string, len(OrderedTheoryDomains))
	for _, spec := range OrderedTheoryDomains {
		out[spec.DomainID] = spec.DomainName
	}
	return out
}

// BuildPreTestHistoryRows constructs the 5 canonical baseline rows (step_index = 0)
// for a completed Pre-Test exam session.
func BuildPreTestHistoryRows(
	userID string,
	sessionID string,
	domainScores []dto.DomainScoreDTO,
	recordedAt time.Time,
) []models.UserProficiencyHistory {
	scoreByDomain := make(map[string]float64, len(domainScores))
	for _, ds := range domainScores {
		scoreByDomain[ds.DomainID] = roundProficiency2(ds.Percentage)
	}

	rows := make([]models.UserProficiencyHistory, 0, len(OrderedTheoryDomains))
	for _, spec := range OrderedTheoryDomains {
		rows = append(rows, models.UserProficiencyHistory{
			UserID:      userID,
			DomainID:    spec.DomainID,
			EventType:   "pre_test",
			SessionID:   sessionID,
			StepIndex:   0,
			ScoreBefore: nil,
			ScoreAfter:  scoreByDomain[spec.DomainID],
			Delta:       0,
			RecordedAt:  recordedAt,
		})
	}
	return rows
}

// BuildScenarioHistoryRows constructs all 5 canonical domain snapshot rows for a
// completed simulation scenario at stepIndex.
func BuildScenarioHistoryRows(
	userID string,
	sessionID string,
	stepIndex int,
	beforeScores map[string]float64,
	afterScores map[string]float64,
	recordedAt time.Time,
) []models.UserProficiencyHistory {
	rows := make([]models.UserProficiencyHistory, 0, len(OrderedTheoryDomains))
	for _, spec := range OrderedTheoryDomains {
		beforeVal := roundProficiency2(beforeScores[spec.DomainID])
		afterVal := beforeVal
		if updated, ok := afterScores[spec.DomainID]; ok {
			afterVal = roundProficiency2(updated)
		}
		deltaVal := roundProficiency2(afterVal - beforeVal)
		beforeCopy := beforeVal
		rows = append(rows, models.UserProficiencyHistory{
			UserID:      userID,
			DomainID:    spec.DomainID,
			EventType:   "scenario",
			SessionID:   sessionID,
			StepIndex:   stepIndex,
			ScoreBefore: &beforeCopy,
			ScoreAfter:  afterVal,
			Delta:       deltaVal,
			RecordedAt:  recordedAt,
		})
	}
	return rows
}

// MapHistoryRowsToDomainDeltas converts persisted history rows into canonically ordered
// DomainProficiencyDeltaDTO slices (domain1..domain5).
func MapHistoryRowsToDomainDeltas(
	rows []models.UserProficiencyHistory,
	threshold float64,
) []dto.DomainProficiencyDeltaDTO {
	if len(rows) == 0 {
		return nil
	}
	byDomain := make(map[string]models.UserProficiencyHistory, len(rows))
	for _, r := range rows {
		byDomain[r.DomainID] = r
	}
	names := domainDisplayNameMap()
	deltas := make([]dto.DomainProficiencyDeltaDTO, 0, len(rows))
	for _, spec := range OrderedTheoryDomains {
		row, ok := byDomain[spec.DomainID]
		if !ok {
			continue
		}
		var scoreBefore *float64
		if row.ScoreBefore != nil {
			b := roundProficiency2(*row.ScoreBefore)
			scoreBefore = &b
		}
		scoreAfter := roundProficiency2(row.ScoreAfter)
		deltas = append(deltas, dto.DomainProficiencyDeltaDTO{
			DomainID:    spec.DomainID,
			DomainName:  names[spec.DomainID],
			ScoreBefore: scoreBefore,
			ScoreAfter:  scoreAfter,
			Delta:       roundProficiency2(row.Delta),
			Threshold:   threshold,
			Passed:      scoreAfter >= threshold,
		})
	}
	return deltas
}

func insertProficiencyHistoryRows(tx *gorm.DB, rows []models.UserProficiencyHistory) error {
	return tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "session_id"}, {Name: "domain_id"}},
		DoNothing: true,
	}).Create(&rows).Error
}

// RecordPreTestProficiencyHistory persists step_index = 0 baseline rows for all 5 domains
// inside the Pre-Test finalization transaction. Conflicts are ignored for idempotency.
func RecordPreTestProficiencyHistory(
	tx *gorm.DB,
	userID string,
	sessionID string,
	domainScores []dto.DomainScoreDTO,
	recordedAt time.Time,
) error {
	rows := BuildPreTestHistoryRows(userID, sessionID, domainScores, recordedAt)
	return insertProficiencyHistoryRows(tx, rows)
}

// RecordScenarioProficiencyHistory computes the next step_index and persists all 5 domain
// snapshot rows inside the scenario submission transaction.
func RecordScenarioProficiencyHistory(
	tx *gorm.DB,
	userID string,
	sessionID string,
	beforeScores map[string]float64,
	afterScores map[string]float64,
	recordedAt time.Time,
) error {
	var maxStep int
	if err := tx.Model(&models.UserProficiencyHistory{}).
		Where("user_id = ?", userID).
		Select("COALESCE(MAX(step_index), 0)").
		Scan(&maxStep).Error; err != nil {
		return err
	}
	nextStep := maxStep + 1
	rows := BuildScenarioHistoryRows(userID, sessionID, nextStep, beforeScores, afterScores, recordedAt)
	return insertProficiencyHistoryRows(tx, rows)
}

// GetSessionDomainDeltas returns the point-in-time domain_deltas recorded for a
// specific completed simulation session.
func GetSessionDomainDeltas(
	db *gorm.DB,
	userID string,
	sessionID string,
	threshold float64,
) ([]dto.DomainProficiencyDeltaDTO, error) {
	var rows []models.UserProficiencyHistory
	if err := db.Where("user_id = ? AND session_id = ? AND event_type = 'scenario'", userID, sessionID).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return MapHistoryRowsToDomainDeltas(rows, threshold), nil
}
