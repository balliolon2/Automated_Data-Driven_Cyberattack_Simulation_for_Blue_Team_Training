package services

import (
	"encoding/json"
	"log"
	"time"

	"cybersim/dto"
	"cybersim/models"

	"gorm.io/gorm"
)

// BackfillScenarioInput bundles the resolved per-domain percentages and timestamp
// for one completed simulation session during historical proficiency replay.
type BackfillScenarioInput struct {
	SessionID      string
	RecordedAt     time.Time
	DomainScoreMap map[string]float64
}

func effectiveSessionTime(completedAt *time.Time, startedAt time.Time) time.Time {
	if completedAt != nil {
		return *completedAt
	}
	return startedAt
}

// SelectBaselinePreTest picks the latest completed Pre-Test occurring on or before
// firstScenarioTime, falling back to the latest completed Pre-Test overall if none
// precedes the first scenario.
func SelectBaselinePreTest(preTests []models.ExamSession, firstScenarioTime *time.Time) *models.ExamSession {
	if len(preTests) == 0 {
		return nil
	}
	var bestBefore *models.ExamSession
	var latestOverall *models.ExamSession
	pickLatest := func(current *models.ExamSession, candidate models.ExamSession, candTime time.Time) *models.ExamSession {
		if current == nil || !candTime.Before(effectiveSessionTime(current.CompletedAt, current.StartedAt)) {
			copySession := candidate
			return &copySession
		}
		return current
	}
	for _, candidate := range preTests {
		candTime := effectiveSessionTime(candidate.CompletedAt, candidate.StartedAt)
		latestOverall = pickLatest(latestOverall, candidate, candTime)
		if firstScenarioTime != nil && !candTime.After(*firstScenarioTime) {
			bestBefore = pickLatest(bestBefore, candidate, candTime)
		}
	}
	if bestBefore != nil {
		return bestBefore
	}
	return latestOverall
}

// ExtractDomainScoreMapFromSkillGap extracts per-domain scenario percentages from
// a persisted SimulationSession.SkillGap payload.
func ExtractDomainScoreMapFromSkillGap(skillGap any) map[string]float64 {
	if skillGap == nil {
		return nil
	}
	raw, err := json.Marshal(skillGap)
	if err != nil {
		return nil
	}
	var parsed models.ScenarioResult
	if err := json.Unmarshal(raw, &parsed); err != nil || len(parsed.DomainScores) == 0 {
		return nil
	}
	out := make(map[string]float64, len(parsed.DomainScores))
	for domainID, detail := range parsed.DomainScores {
		out[domainID] = detail.Percentage
	}
	return out
}

// ReplayUserProficiencyHistory deterministically reconstructs Pre-Test (step 0)
// and Scenario (step 1..N) proficiency snapshots using canonical ADR-0004 weights.
func ReplayUserProficiencyHistory(
	userID string,
	preTest *models.ExamSession,
	preTestDomainScores []dto.DomainScoreDTO,
	scenarios []BackfillScenarioInput,
) []models.UserProficiencyHistory {
	totalRows := len(scenarios) * len(OrderedTheoryDomains)
	if preTest != nil {
		totalRows += len(OrderedTheoryDomains)
	}
	rows := make([]models.UserProficiencyHistory, 0, totalRows)

	scores := make(map[string]float64, len(OrderedTheoryDomains))
	hasProfile := make(map[string]bool, len(OrderedTheoryDomains))

	if preTest != nil {
		preRows := BuildPreTestHistoryRows(userID, preTest.SessionID, preTestDomainScores, effectiveSessionTime(preTest.CompletedAt, preTest.StartedAt))
		rows = append(rows, preRows...)
		for _, r := range preRows {
			scores[r.DomainID] = r.ScoreAfter
			hasProfile[r.DomainID] = true
		}
	}

	for idx, sc := range scenarios {
		stepIndex := idx + 1
		beforeScores := make(map[string]float64, len(OrderedTheoryDomains))
		afterScores := make(map[string]float64, len(OrderedTheoryDomains))
		for _, spec := range OrderedTheoryDomains {
			beforeScores[spec.DomainID] = scores[spec.DomainID]
			afterScores[spec.DomainID] = scores[spec.DomainID]
		}
		for domainID, newScore := range sc.DomainScoreMap {
			if !hasProfile[domainID] {
				afterScores[domainID] = roundProficiency2(newScore)
				hasProfile[domainID] = true
			} else {
				afterScores[domainID] = CalculateUpdatedProficiency(scores[domainID], newScore)
			}
		}
		for _, spec := range OrderedTheoryDomains {
			scores[spec.DomainID] = afterScores[spec.DomainID]
		}
		rows = append(rows, BuildScenarioHistoryRows(userID, sc.SessionID, stepIndex, beforeScores, afterScores, sc.RecordedAt)...)
	}

	return rows
}

func loadExamDomainScoresForBackfill(tx *gorm.DB, sessionID string) ([]dto.DomainScoreDTO, error) {
	var rows []struct {
		models.Question
		OrderIndex int    `gorm:"column:order_index"`
		UserAnswer string `gorm:"column:user_answer"`
		IsCorrect  bool   `gorm:"column:is_correct"`
	}
	if err := tx.Table("exam_session_questions").
		Select("questions.*, exam_session_questions.order_index, COALESCE(exam_session_questions.user_answer, '') AS user_answer, COALESCE(exam_session_questions.is_correct, false) AS is_correct").
		Joins("JOIN questions ON questions.question_id = exam_session_questions.question_id").
		Where("exam_session_questions.session_id = ?", sessionID).
		Order("exam_session_questions.order_index ASC").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	detailed := make([]dto.DetailedExamResultDTO, len(rows))
	for i, r := range rows {
		detailed[i] = dto.DetailedExamResultDTO{
			QuestionID: r.QuestionID,
			DomainID:   r.DomainID,
			SubTopicID: r.SubTopicID,
			OrderIndex: r.OrderIndex,
			UserAnswer: r.UserAnswer,
			IsCorrect:  r.IsCorrect,
		}
	}
	review := SummarizeExamResults(detailed, ProficiencyThreshold)
	return review.DomainScores, nil
}

func loadScenarioForBackfill(tx *gorm.DB, sim models.SimulationSession) (models.Scenario, error) {
	var snap models.ScenarioSnapshot
	if err := tx.Where("session_id = ?", sim.SessionID).First(&snap).Error; err == nil && snap.ScenarioData != nil {
		if raw, marshalErr := json.Marshal(snap.ScenarioData); marshalErr == nil {
			var scenario models.Scenario
			if unmarshalErr := json.Unmarshal(raw, &scenario); unmarshalErr == nil && scenario.ScenarioID != "" {
				return scenario, nil
			}
		}
	}
	var scenario models.Scenario
	if err := tx.Where("scenario_id = ?", sim.ScenarioID).First(&scenario).Error; err != nil {
		return models.Scenario{}, err
	}
	return scenario, nil
}

// BackfillProficiencyHistory idempotently reconstructs missing user_proficiency_history
// rows for all existing users with completed Pre-Tests and/or simulation sessions.
// It never mutates user_skill_profiles.
func BackfillProficiencyHistory(db *gorm.DB) error {
	var userIDs []string
	if err := db.Raw(`
		SELECT DISTINCT user_id FROM (
			SELECT user_id FROM exam_sessions WHERE exam_type = 'pre' AND status = 'completed'
			UNION
			SELECT user_id FROM simulation_sessions WHERE status = 'completed'
		) AS eligible_users
	`).Scan(&userIDs).Error; err != nil {
		return err
	}

	processedUsers := 0
	for _, userID := range userIDs {
		if err := db.Transaction(func(tx *gorm.DB) error {
			var preTests []models.ExamSession
			if err := tx.Where("user_id = ? AND exam_type = 'pre' AND status = 'completed'", userID).
				Order("COALESCE(completed_at, started_at) ASC, started_at ASC, session_id ASC").
				Find(&preTests).Error; err != nil {
				return err
			}

			var simSessions []models.SimulationSession
			if err := tx.Where("user_id = ? AND status = 'completed'", userID).
				Order("COALESCE(completed_at, started_at) ASC, started_at ASC, session_id ASC").
				Find(&simSessions).Error; err != nil {
				return err
			}

			var firstSimTime *time.Time
			if len(simSessions) > 0 {
				t := effectiveSessionTime(simSessions[0].CompletedAt, simSessions[0].StartedAt)
				firstSimTime = &t
			}

			baselinePre := SelectBaselinePreTest(preTests, firstSimTime)
			var preScores []dto.DomainScoreDTO
			if baselinePre != nil {
				var err error
				preScores, err = loadExamDomainScoresForBackfill(tx, baselinePre.SessionID)
				if err != nil {
					return err
				}
			}

			scenarioInputs := make([]BackfillScenarioInput, 0, len(simSessions))
			for _, sim := range simSessions {
				domainMap := ExtractDomainScoreMapFromSkillGap(sim.SkillGap)
				if len(domainMap) == 0 {
					scenario, scenarioErr := loadScenarioForBackfill(tx, sim)
					if scenarioErr != nil {
						return scenarioErr
					}
					var actions []models.SessionAction
					if actionsErr := tx.Where("session_id = ?", sim.SessionID).Order("step_order ASC").Find(&actions).Error; actionsErr != nil {
						return actionsErr
					}
					domainMap = ReconstructFromActions(scenario, actions).DomainScoreMap
				}
				scenarioInputs = append(scenarioInputs, BackfillScenarioInput{
					SessionID:      sim.SessionID,
					RecordedAt:     effectiveSessionTime(sim.CompletedAt, sim.StartedAt),
					DomainScoreMap: domainMap,
				})
			}

			rows := ReplayUserProficiencyHistory(userID, baselinePre, preScores, scenarioInputs)
			if len(rows) == 0 {
				return nil
			}
			return insertProficiencyHistoryRows(tx, rows)
		}); err != nil {
			return err
		}
		processedUsers++
	}

	log.Printf("Proficiency history backfill check completed across %d learner(s).", processedUsers)
	return nil
}
