package services

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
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
// for a completed Pre-Test exam session (defaulting to DifficultyAdvanced).
func BuildPreTestHistoryRows(
	userID string,
	sessionID string,
	domainScores []dto.DomainScoreDTO,
	recordedAt time.Time,
) []models.UserProficiencyHistory {
	return BuildPreTestHistoryRowsForLevel(userID, sessionID, models.DifficultyAdvanced, domainScores, recordedAt)
}

// BuildPreTestHistoryRowsForLevel constructs the 5 canonical baseline rows (step_index = 0)
// for a completed Pre-Test exam session tagged with difficultyLevel.
func BuildPreTestHistoryRowsForLevel(
	userID string,
	sessionID string,
	difficultyLevel string,
	domainScores []dto.DomainScoreDTO,
	recordedAt time.Time,
) []models.UserProficiencyHistory {
	level := models.NormalizeDifficultyLevel(&difficultyLevel)
	scoreByDomain := make(map[string]float64, len(domainScores))
	for _, ds := range domainScores {
		scoreByDomain[ds.DomainID] = roundProficiency2(ds.Percentage)
	}

	rows := make([]models.UserProficiencyHistory, 0, len(OrderedTheoryDomains))
	for _, spec := range OrderedTheoryDomains {
		rows = append(rows, models.UserProficiencyHistory{
			UserID:          userID,
			DifficultyLevel: level,
			DomainID:        spec.DomainID,
			EventType:       "pre_test",
			SessionID:       sessionID,
			StepIndex:       0,
			ScoreBefore:     nil,
			ScoreAfter:      scoreByDomain[spec.DomainID],
			Delta:           0,
			RecordedAt:      recordedAt,
		})
	}
	return rows
}

// BuildScenarioHistoryRows constructs all 5 canonical domain snapshot rows for a
// completed simulation scenario at stepIndex (defaulting to DifficultyAdvanced).
func BuildScenarioHistoryRows(
	userID string,
	sessionID string,
	stepIndex int,
	beforeScores map[string]float64,
	afterScores map[string]float64,
	recordedAt time.Time,
) []models.UserProficiencyHistory {
	return BuildScenarioHistoryRowsForLevel(userID, sessionID, models.DifficultyAdvanced, stepIndex, beforeScores, afterScores, recordedAt)
}

// BuildScenarioHistoryRowsForLevel constructs all 5 canonical domain snapshot rows for a
// completed simulation scenario at stepIndex tagged with difficultyLevel.
func BuildScenarioHistoryRowsForLevel(
	userID string,
	sessionID string,
	difficultyLevel string,
	stepIndex int,
	beforeScores map[string]float64,
	afterScores map[string]float64,
	recordedAt time.Time,
) []models.UserProficiencyHistory {
	level := models.NormalizeDifficultyLevel(&difficultyLevel)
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
			UserID:          userID,
			DifficultyLevel: level,
			DomainID:        spec.DomainID,
			EventType:       "scenario",
			SessionID:       sessionID,
			StepIndex:       stepIndex,
			ScoreBefore:     &beforeCopy,
			ScoreAfter:      afterVal,
			Delta:           deltaVal,
			RecordedAt:      recordedAt,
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
	return RecordPreTestProficiencyHistoryForLevel(tx, userID, sessionID, models.DifficultyAdvanced, domainScores, recordedAt)
}

// RecordPreTestProficiencyHistoryForLevel persists step_index = 0 baseline rows for
// all 5 domains tagged with difficultyLevel.
func RecordPreTestProficiencyHistoryForLevel(
	tx *gorm.DB,
	userID string,
	sessionID string,
	difficultyLevel string,
	domainScores []dto.DomainScoreDTO,
	recordedAt time.Time,
) error {
	rows := BuildPreTestHistoryRowsForLevel(userID, sessionID, difficultyLevel, domainScores, recordedAt)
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
	return RecordScenarioProficiencyHistoryForLevel(tx, userID, sessionID, models.DifficultyAdvanced, beforeScores, afterScores, recordedAt)
}

// RecordScenarioProficiencyHistoryForLevel computes the next per-level step_index and
// persists all 5 domain snapshot rows tagged with difficultyLevel.
func RecordScenarioProficiencyHistoryForLevel(
	tx *gorm.DB,
	userID string,
	sessionID string,
	difficultyLevel string,
	beforeScores map[string]float64,
	afterScores map[string]float64,
	recordedAt time.Time,
) error {
	level := models.NormalizeDifficultyLevel(&difficultyLevel)
	var maxStep int
	if err := tx.Model(&models.UserProficiencyHistory{}).
		Where("user_id = ? AND difficulty_level = ?", userID, level).
		Select("COALESCE(MAX(step_index), 0)").
		Scan(&maxStep).Error; err != nil {
		return err
	}
	nextStep := maxStep + 1
	rows := BuildScenarioHistoryRowsForLevel(userID, sessionID, level, nextStep, beforeScores, afterScores, recordedAt)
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

// ScenarioStepMeta holds bilingual display metadata for a simulation step.
type ScenarioStepMeta struct {
	ScenarioID       string
	ScenarioTitle    string
	ScenarioTitleTH  string
	TargetedDomainID string
}

func extractThaiTitle(raw any) string {
	transMap, ok := raw.(map[string]interface{})
	if !ok || len(transMap) == 0 {
		return ""
	}
	thMap, ok := transMap["th"].(map[string]interface{})
	if !ok {
		return ""
	}
	title, _ := thMap["title"].(string)
	return title
}

// BuildProficiencyHistoryResponse groups ledger rows into chronologically ordered
// timeline steps with canonical domain1..domain5 ordering and affected_domain_ids.
func BuildProficiencyHistoryResponse(
	userID string,
	rows []models.UserProficiencyHistory,
	metaBySession map[string]ScenarioStepMeta,
	threshold float64,
) dto.ProficiencyHistoryResponse {
	if len(rows) == 0 {
		return dto.ProficiencyHistoryResponse{
			UserID:    userID,
			Threshold: threshold,
			Steps:     []dto.ProficiencyHistoryStepDTO{},
		}
	}

	type stepGroup struct {
		stepIndex  int
		eventType  string
		sessionID  string
		recordedAt time.Time
		rows       []models.UserProficiencyHistory
	}
	groupsByKey := make(map[string]*stepGroup)
	for _, r := range rows {
		key := fmt.Sprintf("%d:%s", r.StepIndex, r.SessionID)
		g, exists := groupsByKey[key]
		if !exists {
			g = &stepGroup{
				stepIndex:  r.StepIndex,
				eventType:  r.EventType,
				sessionID:  r.SessionID,
				recordedAt: r.RecordedAt,
			}
			groupsByKey[key] = g
		}
		if r.RecordedAt.After(g.recordedAt) {
			g.recordedAt = r.RecordedAt
		}
		g.rows = append(g.rows, r)
	}

	orderedGroups := make([]*stepGroup, 0, len(groupsByKey))
	for _, g := range groupsByKey {
		orderedGroups = append(orderedGroups, g)
	}
	sort.Slice(orderedGroups, func(i, j int) bool {
		if orderedGroups[i].stepIndex != orderedGroups[j].stepIndex {
			return orderedGroups[i].stepIndex < orderedGroups[j].stepIndex
		}
		return orderedGroups[i].recordedAt.Before(orderedGroups[j].recordedAt)
	})

	steps := make([]dto.ProficiencyHistoryStepDTO, 0, len(orderedGroups))
	for _, g := range orderedGroups {
		label := "Pre-Test"
		if g.eventType == "scenario" {
			label = fmt.Sprintf("S%d", g.stepIndex)
		}
		domains := MapHistoryRowsToDomainDeltas(g.rows, threshold)
		step := dto.ProficiencyHistoryStepDTO{
			StepIndex:  g.stepIndex,
			EventType:  g.eventType,
			Label:      label,
			SessionID:  g.sessionID,
			RecordedAt: g.recordedAt,
			Domains:    domains,
		}
		if g.eventType == "scenario" {
			meta := metaBySession[g.sessionID]
			step.ScenarioID = meta.ScenarioID
			step.ScenarioTitle = meta.ScenarioTitle
			step.ScenarioTitleTH = meta.ScenarioTitleTH
			step.TargetedDomainID = meta.TargetedDomainID

			affectedSet := make(map[string]bool)
			if meta.TargetedDomainID != "" {
				affectedSet[meta.TargetedDomainID] = true
			}
			for _, d := range domains {
				if d.Delta != 0 {
					affectedSet[d.DomainID] = true
				}
			}
			affected := make([]string, 0, len(affectedSet))
			for _, spec := range OrderedTheoryDomains {
				if affectedSet[spec.DomainID] {
					affected = append(affected, spec.DomainID)
				}
			}
			step.AffectedDomainIDs = affected
		}
		steps = append(steps, step)
	}

	return dto.ProficiencyHistoryResponse{
		UserID:    userID,
		Threshold: threshold,
		Steps:     steps,
	}
}

// GetUserProficiencyHistory fetches a learner's complete chronological proficiency
// timeline from user_proficiency_history, enriched with bilingual scenario titles.
// Designed for reuse by both learner views and the Admin Learner Inspector (#105).
func GetUserProficiencyHistory(db *gorm.DB, userID string) (*dto.ProficiencyHistoryResponse, error) {
	return GetUserProficiencyHistoryForLevel(db, userID, "")
}

// GetUserProficiencyHistoryForLevel fetches a learner's chronological proficiency
// timeline filtered to difficultyLevel when non-empty.
func GetUserProficiencyHistoryForLevel(db *gorm.DB, userID, difficultyLevel string) (*dto.ProficiencyHistoryResponse, error) {
	var rows []models.UserProficiencyHistory
	q := db.Where("user_id = ?", userID)
	if trimmed := strings.TrimSpace(strings.ToLower(difficultyLevel)); trimmed != "" {
		q = q.Where("difficulty_level = ?", trimmed)
	}
	if err := q.Order("step_index ASC, domain_id ASC").
		Find(&rows).Error; err != nil {
		return nil, err
	}

	if len(rows) == 0 {
		resp := BuildProficiencyHistoryResponse(userID, nil, nil, ProficiencyThreshold)
		return &resp, nil
	}

	scenarioSessionIDs := make([]string, 0)
	seenSessions := make(map[string]bool)
	for _, r := range rows {
		if r.EventType == "scenario" && !seenSessions[r.SessionID] {
			seenSessions[r.SessionID] = true
			scenarioSessionIDs = append(scenarioSessionIDs, r.SessionID)
		}
	}

	metaBySession := make(map[string]ScenarioStepMeta, len(scenarioSessionIDs))
	if len(scenarioSessionIDs) > 0 {
		var simRows []models.SimulationSession
		if err := db.Select("session_id, scenario_id").
			Where("session_id IN ?", scenarioSessionIDs).
			Find(&simRows).Error; err != nil {
			return nil, err
		}

		scenarioIDs := make([]string, 0, len(simRows))
		seenScenarios := make(map[string]bool)
		for _, s := range simRows {
			if !seenScenarios[s.ScenarioID] {
				seenScenarios[s.ScenarioID] = true
				scenarioIDs = append(scenarioIDs, s.ScenarioID)
			}
		}

		scenarioByID := make(map[string]models.Scenario)
		if len(scenarioIDs) > 0 {
			var scenarios []models.Scenario
			if err := db.Select("scenario_id, title, domain_id, translations").
				Where("scenario_id IN ?", scenarioIDs).
				Find(&scenarios).Error; err != nil {
				return nil, err
			}
			for _, sc := range scenarios {
				scenarioByID[sc.ScenarioID] = sc
			}
		}

		var snaps []models.ScenarioSnapshot
		if err := db.Select("session_id, scenario_data").
			Where("session_id IN ?", scenarioSessionIDs).
			Find(&snaps).Error; err != nil {
			return nil, err
		}
		snapBySession := make(map[string]models.Scenario, len(snaps))
		for _, snap := range snaps {
			if snap.ScenarioData == nil {
				continue
			}
			if raw, mErr := json.Marshal(snap.ScenarioData); mErr == nil {
				var sc models.Scenario
				if uErr := json.Unmarshal(raw, &sc); uErr == nil {
					snapBySession[snap.SessionID] = sc
				}
			}
		}

		for _, s := range simRows {
			base := scenarioByID[s.ScenarioID]
			snap, hasSnap := snapBySession[s.SessionID]
			title := base.Title
			titleTH := extractThaiTitle(base.Translations)
			domainID := base.DomainID
			if hasSnap {
				if snap.Title != "" {
					title = snap.Title
				}
				if snapTH := extractThaiTitle(snap.Translations); snapTH != "" {
					titleTH = snapTH
				}
				if snap.DomainID != "" {
					domainID = snap.DomainID
				}
			}
			metaBySession[s.SessionID] = ScenarioStepMeta{
				ScenarioID:       s.ScenarioID,
				ScenarioTitle:    title,
				ScenarioTitleTH:  titleTH,
				TargetedDomainID: domainID,
			}
		}
	}

	resp := BuildProficiencyHistoryResponse(userID, rows, metaBySession, ProficiencyThreshold)
	return &resp, nil
}
