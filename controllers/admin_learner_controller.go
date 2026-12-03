package controllers

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"strings"
	"time"

	"cybersim/dto"
	"cybersim/models"
	"cybersim/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var uuidRegex = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// ErrAdminLearnerNotFound is returned when a target learner ID does not exist,
// is inactive, or does not hold role='learner'.
var ErrAdminLearnerNotFound = errors.New("learner not found")

// AdminLearnerStore abstracts read-only learner cohort queries for testability.
type AdminLearnerStore interface {
	ListActiveLearnerRows() ([]dto.AdminLearnerRowDTO, error)
	GetLearnerHistory(userID string) (*dto.AdminLearnerHistoryResponseDTO, error)
	GetExamDomainScoresByUser(userIDs []string) (map[string]dto.AdminLearnerDomainScoresDTO, map[string]dto.AdminLearnerDomainScoresDTO, error)
}

type gormAdminLearnerStore struct {
	DB *gorm.DB
}

func (s *gormAdminLearnerStore) ListActiveLearnerRows() ([]dto.AdminLearnerRowDTO, error) {
	var users []models.User
	if err := s.DB.
		Where("role = ? AND is_active = ?", "learner", true).
		Order("created_at DESC, user_id ASC").
		Find(&users).Error; err != nil {
		return nil, err
	}
	if len(users) == 0 {
		return []dto.AdminLearnerRowDTO{}, nil
	}

	userIDs := make([]string, len(users))
	for i, u := range users {
		userIDs[i] = u.UserID
	}

	settings, err := services.GetTrainingSettings(s.DB)
	if err != nil {
		return nil, err
	}
	envCap := services.ResolveMaxScenariosCap()

	var examSessions []models.ExamSession
	if err := s.DB.
		Where("user_id IN ?", userIDs).
		Order("started_at DESC, session_id ASC").
		Find(&examSessions).Error; err != nil {
		return nil, err
	}

	var simSessions []models.SimulationSession
	if err := s.DB.
		Where("user_id IN ?", userIDs).
		Find(&simSessions).Error; err != nil {
		return nil, err
	}

	var skillProfiles []models.UserSkillProfile
	if err := s.DB.
		Where("user_id IN ?", userIDs).
		Find(&skillProfiles).Error; err != nil {
		return nil, err
	}

	var evalMetrics []models.EvaluationMetric
	if err := s.DB.
		Select("user_id").
		Where("user_id IN ?", userIDs).
		Find(&evalMetrics).Error; err != nil {
		return nil, err
	}

	// Resolve each learner's active/effective track first so Pre/Post pairing,
	// simulation counts, and skill profiles stay strictly within one track.
	effectiveLevelByUser := make(map[string]string, len(users))
	configuredLevelByUser := make(map[string]*string, len(users))
	for i := range users {
		u := &users[i]
		if u.TrainingLevel != nil && strings.TrimSpace(*u.TrainingLevel) != "" {
			lvl := models.NormalizeDifficultyLevel(u.TrainingLevel)
			configuredLevelByUser[u.UserID] = &lvl
			effectiveLevelByUser[u.UserID] = lvl
		}
	}
	for i := range examSessions {
		ex := &examSessions[i]
		if _, ok := effectiveLevelByUser[ex.UserID]; !ok && ex.ExamType == "pre" && strings.TrimSpace(ex.DifficultyLevel) != "" {
			lvl := models.NormalizeDifficultyLevel(&ex.DifficultyLevel)
			configuredLevelByUser[ex.UserID] = &lvl
			effectiveLevelByUser[ex.UserID] = lvl
		}
	}
	for i := range users {
		u := &users[i]
		if _, ok := effectiveLevelByUser[u.UserID]; !ok {
			effectiveLevelByUser[u.UserID] = models.DifficultyAdvanced
		}
	}

	// Index exam sessions per user (strictly within effectiveLevel)
	type examSummary struct {
		latestPre        *models.ExamSession
		latestPost       *models.ExamSession
		anyPreLevel      *string
		postUnlockReason *string
	}
	examsByUser := make(map[string]*examSummary, len(userIDs))
	for i := range examSessions {
		ex := &examSessions[i]
		exLevel := models.NormalizeDifficultyLevel(&ex.DifficultyLevel)
		if exLevel != effectiveLevelByUser[ex.UserID] {
			continue
		}
		es, ok := examsByUser[ex.UserID]
		if !ok {
			es = &examSummary{}
			examsByUser[ex.UserID] = es
		}
		switch ex.ExamType {
		case "pre":
			if es.anyPreLevel == nil && strings.TrimSpace(ex.DifficultyLevel) != "" {
				lvl := ex.DifficultyLevel
				es.anyPreLevel = &lvl
			}
			if ex.Status == "completed" && isNewerExamSession(ex, es.latestPre) {
				es.latestPre = ex
			}
		case "post":
			if es.postUnlockReason == nil && ex.PostTestUnlockReason != nil && strings.TrimSpace(*ex.PostTestUnlockReason) != "" {
				reason := *ex.PostTestUnlockReason
				es.postUnlockReason = &reason
			}
			if ex.Status == "completed" && isNewerExamSession(ex, es.latestPost) {
				es.latestPost = ex
			}
		}
	}

	// Index simulation aggregates per user (strictly within effectiveLevel)
	type simAgg struct {
		hasAny     bool
		completed  int
		elapsedSec int
	}
	simsByUser := make(map[string]*simAgg, len(userIDs))
	for i := range simSessions {
		ss := &simSessions[i]
		if models.NormalizeDifficultyLevel(&ss.DifficultyLevel) != effectiveLevelByUser[ss.UserID] {
			continue
		}
		agg, ok := simsByUser[ss.UserID]
		if !ok {
			agg = &simAgg{}
			simsByUser[ss.UserID] = agg
		}
		agg.hasAny = true
		if ss.Status == "completed" {
			agg.completed++
			agg.elapsedSec += ss.ElapsedSeconds
		}
	}

	// Index skill profiles per user (strictly within effectiveLevel)
	profilesByUser := make(map[string]map[string]float64, len(userIDs))
	for i := range skillProfiles {
		sp := &skillProfiles[i]
		if models.NormalizeDifficultyLevel(&sp.DifficultyLevel) != effectiveLevelByUser[sp.UserID] {
			continue
		}
		m, ok := profilesByUser[sp.UserID]
		if !ok {
			m = make(map[string]float64, 5)
			profilesByUser[sp.UserID] = m
		}
		m[sp.DomainID] = services.RoundExamScore(sp.ProficiencyScore)
	}

	// Index questionnaire submission
	evalSubmitted := make(map[string]bool, len(evalMetrics))
	for _, em := range evalMetrics {
		evalSubmitted[em.UserID] = true
	}

	rows := make([]dto.AdminLearnerRowDTO, 0, len(users))
	for i := range users {
		u := &users[i]
		es := examsByUser[u.UserID]
		sa := simsByUser[u.UserID]
		profMap := profilesByUser[u.UserID]
		qSubmitted := evalSubmitted[u.UserID]

		var difficultyLevel *string
		if u.TrainingLevel != nil && strings.TrimSpace(*u.TrainingLevel) != "" {
			lvl := *u.TrainingLevel
			difficultyLevel = &lvl
		} else if es != nil && es.anyPreLevel != nil {
			difficultyLevel = es.anyPreLevel
		}

		var preScore, postScore, learningGain *float64
		var postUnlockReason *string
		hasCompletedPre := false
		hasCompletedPost := false
		if es != nil {
			if es.latestPre != nil {
				hasCompletedPre = true
				sVal := services.ComputeSessionScore(es.latestPre.Score, 0, es.latestPre.TotalQuestions)
				preScore = &sVal
			}
			if es.latestPost != nil {
				hasCompletedPost = true
				sVal := services.ComputeSessionScore(es.latestPost.Score, 0, es.latestPost.TotalQuestions)
				postScore = &sVal
			}
			if preScore != nil && postScore != nil {
				g := services.RoundExamScore(*postScore - *preScore)
				learningGain = &g
			}
			postUnlockReason = es.postUnlockReason
		}

		completedScenarios := 0
		elapsedSec := 0
		hasAnySim := false
		if sa != nil {
			hasAnySim = sa.hasAny
			completedScenarios = sa.completed
			elapsedSec = sa.elapsedSec
		}

		domainScores, avgProf := buildDomainScoresAndAvg(profMap)

		rows = append(rows, dto.AdminLearnerRowDTO{
			UserID:                    u.UserID,
			ParticipantCode:           services.PseudonymizedParticipantCode(u.UserID),
			Nickname:                  u.Nickname,
			Email:                     u.Email,
			EmailVerified:             u.EmailVerified,
			CreatedAt:                 u.CreatedAt,
			LastLogin:                 u.LastLogin,
			DifficultyLevel:           difficultyLevel,
			SelectedMaxScenarios:      services.ResolveMaxScenariosFromState(u, settings, envCap),
			CompletedScenarios:        completedScenarios,
			CurrentStage:              services.DeriveLearnerStage(qSubmitted, hasCompletedPost, hasAnySim, hasCompletedPre),
			PostTestUnlockReason:      postUnlockReason,
			QuestionnaireSubmitted:    qSubmitted,
			PreTestScore:              preScore,
			PostTestScore:             postScore,
			LearningGain:              learningGain,
			AverageProficiency:        avgProf,
			DomainScores:              domainScores,
			TotalSimulationElapsedSec: elapsedSec,
		})
	}
	return rows, nil
}

func isNewerExamSession(candidate, current *models.ExamSession) bool {
	if current == nil {
		return true
	}
	if candidate.CompletedAt != nil && current.CompletedAt != nil {
		return candidate.CompletedAt.After(*current.CompletedAt)
	}
	if candidate.CompletedAt != nil {
		return true
	}
	if current.CompletedAt != nil {
		return false
	}
	return candidate.StartedAt.After(current.StartedAt)
}

func buildDomainScoresAndAvg(profMap map[string]float64) (dto.AdminLearnerDomainScoresDTO, *float64) {
	var ds dto.AdminLearnerDomainScoresDTO
	if len(profMap) == 0 {
		return ds, nil
	}
	var sum float64
	var count int
	assign := func(id string, target **float64) {
		if v, ok := profMap[id]; ok {
			val := v
			*target = &val
			sum += val
			count++
		}
	}
	assign("domain1", &ds.Domain1)
	assign("domain2", &ds.Domain2)
	assign("domain3", &ds.Domain3)
	assign("domain4", &ds.Domain4)
	assign("domain5", &ds.Domain5)
	if count == 0 {
		return ds, nil
	}
	avg := services.RoundExamScore(sum / float64(count))
	return ds, &avg
}

// AdminLearnerController serves strictly read-only admin endpoints for inspecting learner progress.
type AdminLearnerController struct {
	DB    *gorm.DB
	store AdminLearnerStore
}

// NewAdminLearnerController constructs an AdminLearnerController backed by GORM.
func NewAdminLearnerController(db *gorm.DB) *AdminLearnerController {
	return &AdminLearnerController{
		DB:    db,
		store: &gormAdminLearnerStore{DB: db},
	}
}

// NewAdminLearnerControllerWithStore constructs an AdminLearnerController with an injected store for tests.
func NewAdminLearnerControllerWithStore(db *gorm.DB, store AdminLearnerStore) *AdminLearnerController {
	return &AdminLearnerController{
		DB:    db,
		store: store,
	}
}

func (alc *AdminLearnerController) effectiveStore() AdminLearnerStore {
	if alc.store != nil {
		return alc.store
	}
	if alc.DB == nil {
		return nil
	}
	return &gormAdminLearnerStore{DB: alc.DB}
}

// ListLearners returns paginated, filtered, and sorted active learners plus cohort KPIs.
// @Summary List active learners with progress summary and KPIs
// @Description Read-only cohort overview for Admins and Advisors covering active learners, track config, Pre/Post scores, Learning Gain, 5-domain proficiency, and filtered KPI summary.
// @Tags Admin
// @Produce json
// @Security BearerAuth
// @Param search query string false "Case-insensitive search by nickname or email"
// @Param level query string false "Filter by difficulty level (beginner | intermediate | advanced)"
// @Param stage query string false "Filter by stage (not_started | pre_test_done | training | post_test_done | questionnaire_done)"
// @Param min_scenarios query int false "Minimum selected_max_scenarios"
// @Param max_scenarios query int false "Maximum selected_max_scenarios"
// @Param sort_by query string false "Sort column (default created_at)"
// @Param sort_dir query string false "Sort direction: asc | desc (default desc)"
// @Param page query int false "Page number (default 1)"
// @Param page_size query int false "Page size 1..100 (default 20)"
// @Success 200 {object} dto.AdminLearnersResponseDTO
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /admin/learners [get]
func (alc *AdminLearnerController) ListLearners(c *gin.Context) {
	q, err := services.ParseAdminLearnersQuery(services.AdminLearnersQueryInput{
		Search:       c.Query("search"),
		Level:        c.Query("level"),
		Stage:        c.Query("stage"),
		MinScenarios: c.Query("min_scenarios"),
		MaxScenarios: c.Query("max_scenarios"),
		SortBy:       c.Query("sort_by"),
		SortDir:      c.Query("sort_dir"),
		Page:         c.Query("page"),
		PageSize:     c.Query("page_size"),
	})
	if err != nil {
		respondAPIError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	store := alc.effectiveStore()
	if store == nil {
		respondAPIError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Learner store is not configured")
		return
	}

	allRows, err := store.ListActiveLearnerRows()
	if err != nil {
		respondAPIError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load learner cohort")
		return
	}

	filtered := services.FilterAdminLearnerRows(allRows, q)
	services.SortAdminLearnerRows(filtered, q.SortBy, q.SortDir)
	summary := services.ComputeAdminLearnerSummary(allRows, filtered)

	totalItems := len(filtered)
	totalPages := 0
	if totalItems > 0 {
		totalPages = int(math.Ceil(float64(totalItems) / float64(q.PageSize)))
	}

	offset := (q.Page - 1) * q.PageSize
	var pagedItems []dto.AdminLearnerRowDTO
	if offset >= totalItems {
		pagedItems = []dto.AdminLearnerRowDTO{}
	} else {
		end := offset + q.PageSize
		if end > totalItems {
			end = totalItems
		}
		pagedItems = filtered[offset:end]
	}

	c.JSON(http.StatusOK, dto.AdminLearnersResponseDTO{
		Summary: summary,
		Pagination: dto.AdminLearnerPaginationDTO{
			Page:       q.Page,
			PageSize:   q.PageSize,
			TotalItems: totalItems,
			TotalPages: totalPages,
		},
		Items: pagedItems,
	})
}

// GetLearnerHistory returns the full read-only dossier for a single active learner.
// @Summary Get individual learner historical dossier
// @Description Read-only dossier for Admins and Advisors including profile/track config, Pre/Post exam comparison, current 5-domain proficiency, full proficiency timeline, and chronological completed scenario history.
// @Tags Admin
// @Produce json
// @Security BearerAuth
// @Param id path string true "Learner User UUID"
// @Success 200 {object} dto.AdminLearnerHistoryResponseDTO
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /admin/learners/{id}/history [get]
func (alc *AdminLearnerController) GetLearnerHistory(c *gin.Context) {
	userID := strings.TrimSpace(c.Param("id"))
	if !uuidRegex.MatchString(userID) {
		respondAPIError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid learner user ID format")
		return
	}

	store := alc.effectiveStore()
	if store == nil {
		respondAPIError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Learner store is not configured")
		return
	}

	dossier, err := store.GetLearnerHistory(userID)
	if err != nil {
		if errors.Is(err, ErrAdminLearnerNotFound) {
			respondAPIError(c, http.StatusNotFound, "NOT_FOUND", "Learner not found")
			return
		}
		respondAPIError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load learner history")
		return
	}

	c.JSON(http.StatusOK, dossier)
}

func (s *gormAdminLearnerStore) GetLearnerHistory(userID string) (*dto.AdminLearnerHistoryResponseDTO, error) {
	var user models.User
	if err := s.DB.Where("user_id = ? AND role = ? AND is_active = ?", userID, "learner", true).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAdminLearnerNotFound
		}
		return nil, err
	}

	settings, err := services.GetTrainingSettings(s.DB)
	if err != nil {
		return nil, err
	}
	envCap := services.ResolveMaxScenariosCap()

	var examSessions []models.ExamSession
	if err := s.DB.Where("user_id = ?", userID).Order("started_at DESC, session_id ASC").Find(&examSessions).Error; err != nil {
		return nil, err
	}

	var anyPreLevel *string
	for i := range examSessions {
		ex := &examSessions[i]
		if ex.ExamType == "pre" && strings.TrimSpace(ex.DifficultyLevel) != "" {
			lvl := ex.DifficultyLevel
			anyPreLevel = &lvl
			break
		}
	}

	var difficultyLevel *string
	if user.TrainingLevel != nil && strings.TrimSpace(*user.TrainingLevel) != "" {
		lvl := *user.TrainingLevel
		difficultyLevel = &lvl
	} else if anyPreLevel != nil {
		difficultyLevel = anyPreLevel
	}
	effectiveLevel := models.NormalizeDifficultyLevel(difficultyLevel)

	var latestPre, latestPost *models.ExamSession
	var postUnlockReason *string
	for i := range examSessions {
		ex := &examSessions[i]
		if models.NormalizeDifficultyLevel(&ex.DifficultyLevel) != effectiveLevel {
			continue
		}
		switch ex.ExamType {
		case "pre":
			if ex.Status == "completed" && isNewerExamSession(ex, latestPre) {
				latestPre = ex
			}
		case "post":
			if postUnlockReason == nil && ex.PostTestUnlockReason != nil && strings.TrimSpace(*ex.PostTestUnlockReason) != "" {
				r := *ex.PostTestUnlockReason
				postUnlockReason = &r
			}
			if ex.Status == "completed" && isNewerExamSession(ex, latestPost) {
				latestPost = ex
			}
		}
	}

	var simSessions []models.SimulationSession
	if err := s.DB.
		Where("user_id = ?", userID).
		Order("COALESCE(completed_at, started_at) ASC, started_at ASC, session_id ASC").
		Find(&simSessions).Error; err != nil {
		return nil, err
	}

	hasAnySim := false
	activeCompletedCount := 0
	completedSims := make([]models.SimulationSession, 0, len(simSessions))
	totalElapsed := 0
	scenarioIDSet := make(map[string]bool)
	scenarioIDs := make([]string, 0)
	for _, ss := range simSessions {
		ssLevel := models.NormalizeDifficultyLevel(&ss.DifficultyLevel)
		if ssLevel == effectiveLevel {
			hasAnySim = true
		}
		if ss.Status == "completed" {
			completedSims = append(completedSims, ss)
			if ssLevel == effectiveLevel {
				activeCompletedCount++
				totalElapsed += ss.ElapsedSeconds
			}
			if !scenarioIDSet[ss.ScenarioID] {
				scenarioIDSet[ss.ScenarioID] = true
				scenarioIDs = append(scenarioIDs, ss.ScenarioID)
			}
		}
	}

	var evalCount int64
	if err := s.DB.Model(&models.EvaluationMetric{}).Where("user_id = ?", userID).Count(&evalCount).Error; err != nil {
		return nil, err
	}
	questionnaireSubmitted := evalCount > 0

	var preReview, postReview *services.ExamReviewData
	var preSummary, postSummary *dto.AdminLearnerExamSummaryDTO
	if latestPre != nil {
		preReview, preSummary, err = s.loadExamSummary(latestPre)
		if err != nil {
			return nil, err
		}
	}
	if latestPost != nil {
		postReview, postSummary, err = s.loadExamSummary(latestPost)
		if err != nil {
			return nil, err
		}
		if postSummary != nil && postSummary.UnlockReason == nil {
			postSummary.UnlockReason = postUnlockReason
		}
	}

	examsBundle := dto.AdminLearnerExamsBundleDTO{
		PreTest:      preSummary,
		PostTest:     postSummary,
		DomainDeltas: []dto.ExamDomainDeltaDTO{},
	}
	if preSummary != nil && postSummary != nil {
		gain := services.RoundExamScore(postSummary.Score - preSummary.Score)
		examsBundle.LearningGain = &gain
		if comp := services.BuildPreComparison(
			latestPre.SessionID,
			latestPre.Score,
			latestPre.TotalQuestions,
			preReview,
			latestPost.Score,
			latestPost.TotalQuestions,
			postReview,
		); comp != nil && comp.DomainDeltas != nil {
			examsBundle.DomainDeltas = comp.DomainDeltas
		}
	}

	var skillProfiles []models.UserSkillProfile
	if err := s.DB.Where("user_id = ? AND difficulty_level = ?", userID, effectiveLevel).Find(&skillProfiles).Error; err != nil {
		return nil, err
	}
	profByDomain := make(map[string]models.UserSkillProfile, len(skillProfiles))
	for _, sp := range skillProfiles {
		profByDomain[sp.DomainID] = sp
	}
	currentProficiency := make([]dto.AdminLearnerCurrentDomainDTO, 0, len(services.OrderedTheoryDomains))
	for _, spec := range services.OrderedTheoryDomains {
		sp, ok := profByDomain[spec.DomainID]
		if !ok {
			continue
		}
		score := services.RoundExamScore(sp.ProficiencyScore)
		currentProficiency = append(currentProficiency, dto.AdminLearnerCurrentDomainDTO{
			DomainID:           spec.DomainID,
			DomainName:         spec.DomainName,
			ProficiencyScore:   score,
			Threshold:          services.ProficiencyThreshold,
			Passed:             score >= services.ProficiencyThreshold,
			ScenariosCompleted: sp.ScenariosCompleted,
		})
	}

	profHistory, err := services.GetUserProficiencyHistoryForLevel(s.DB, userID, effectiveLevel)
	if err != nil {
		return nil, err
	}
	if profHistory == nil {
		profHistory = &dto.ProficiencyHistoryResponse{
			UserID:    userID,
			Threshold: services.ProficiencyThreshold,
			Steps:     []dto.ProficiencyHistoryStepDTO{},
		}
	}

	scenarioByID := make(map[string]models.Scenario, len(scenarioIDs))
	if len(scenarioIDs) > 0 {
		var scenarios []models.Scenario
		if err := s.DB.Where("scenario_id IN ?", scenarioIDs).Find(&scenarios).Error; err != nil {
			return nil, err
		}
		for _, sc := range scenarios {
			scenarioByID[sc.ScenarioID] = sc
		}
	}

	domainNameByID := make(map[string]string, len(services.OrderedTheoryDomains))
	for _, spec := range services.OrderedTheoryDomains {
		domainNameByID[spec.DomainID] = spec.DomainName
	}

	scenarioHistory := make([]dto.AdminLearnerScenarioItemDTO, 0, len(completedSims))
	for idx, ss := range completedSims {
		sc := scenarioByID[ss.ScenarioID]
		tpFpCorrect, tpFpVerdict := services.ParseScenarioTPFPVerdict(ss.SkillGap, sc.IsTruePositive)
		var finalScore *float64
		if ss.FinalScore != nil {
			v := services.RoundExamScore(*ss.FinalScore)
			finalScore = &v
		}
		scenarioHistory = append(scenarioHistory, dto.AdminLearnerScenarioItemDTO{
			StepIndex:              idx + 1,
			SessionID:              ss.SessionID,
			ScenarioID:             ss.ScenarioID,
			ScenarioTitle:          sc.Title,
			ScenarioTitleTH:        services.ExtractScenarioThaiTitle(sc.Translations),
			DomainID:               sc.DomainID,
			DomainName:             domainNameByID[sc.DomainID],
			DifficultyLevel:        ss.DifficultyLevel,
			FinalScore:             finalScore,
			TpFpCorrect:            tpFpCorrect,
			ExpectedIsTruePositive: sc.IsTruePositive,
			TpFpVerdict:            tpFpVerdict,
			TotalActions:           ss.TotalActions,
			ElapsedSeconds:         ss.ElapsedSeconds,
			CompletionReason:       ss.CompletionReason,
			CompletedAt:            ss.CompletedAt,
		})
	}

	var dbTransitions []models.TrainingLevelTransition
	if err := s.DB.Where("user_id = ?", userID).Order("created_at ASC, transition_id ASC").Find(&dbTransitions).Error; err != nil {
		return nil, err
	}
	levelTransitions := make([]dto.AdminLearnerLevelTransitionDTO, 0, len(dbTransitions))
	for _, tr := range dbTransitions {
		levelTransitions = append(levelTransitions, dto.AdminLearnerLevelTransitionDTO{
			TransitionID:         tr.TransitionID,
			FromLevel:            tr.FromLevel,
			ToLevel:              tr.ToLevel,
			Reason:               tr.Reason,
			PreviousMaxScenarios: tr.PreviousMaxScenarios,
			NewMaxScenarios:      tr.NewMaxScenarios,
			CreatedAt:            tr.CreatedAt,
		})
	}

	return &dto.AdminLearnerHistoryResponseDTO{
		Learner: dto.AdminLearnerDossierHeaderDTO{
			UserID:                    user.UserID,
			ParticipantCode:           services.PseudonymizedParticipantCode(user.UserID),
			Nickname:                  user.Nickname,
			Email:                     user.Email,
			EmailVerified:             user.EmailVerified,
			CreatedAt:                 user.CreatedAt,
			LastLogin:                 user.LastLogin,
			DifficultyLevel:           difficultyLevel,
			SelectedMaxScenarios:      services.ResolveMaxScenariosFromState(&user, settings, envCap),
			CompletedScenarios:        activeCompletedCount,
			CurrentStage:              services.DeriveLearnerStage(questionnaireSubmitted, latestPost != nil, hasAnySim, latestPre != nil),
			PostTestUnlockReason:      postUnlockReason,
			QuestionnaireSubmitted:    questionnaireSubmitted,
			TotalSimulationElapsedSec: totalElapsed,
		},
		Exams:              examsBundle,
		CurrentProficiency: currentProficiency,
		ProficiencyHistory: *profHistory,
		ScenarioHistory:    scenarioHistory,
		LevelTransitions:   levelTransitions,
	}, nil
}

func (s *gormAdminLearnerStore) loadExamSummary(ex *models.ExamSession) (*services.ExamReviewData, *dto.AdminLearnerExamSummaryDTO, error) {
	var rows []dto.DetailedExamResultDTO
	if err := s.DB.Table("exam_session_questions esq").
		Select("esq.question_id, esq.order_index, q.domain_id, q.sub_topic_id, q.type, q.question_text, q.options, esq.user_answer, q.correct_answer, COALESCE(esq.is_correct, false) AS is_correct, q.explanation, q.mitre_ref").
		Joins("JOIN questions q ON q.question_id = esq.question_id").
		Where("esq.session_id = ?", ex.SessionID).
		Order("esq.order_index ASC").
		Scan(&rows).Error; err != nil {
		return nil, nil, err
	}

	review := services.SummarizeExamResults(rows, services.ProficiencyThreshold)
	score := services.ComputeSessionScore(ex.Score, review.CorrectCount, ex.TotalQuestions)
	return review, &dto.AdminLearnerExamSummaryDTO{
		SessionID:        ex.SessionID,
		DifficultyLevel:  models.NormalizeDifficultyLevel(&ex.DifficultyLevel),
		Score:            score,
		CorrectCount:     review.CorrectCount,
		TotalQuestions:   ex.TotalQuestions,
		TimeSpentSeconds: ex.TimeSpentSeconds,
		CompletedAt:      ex.CompletedAt,
		UnlockReason:     ex.PostTestUnlockReason,
		DomainScores:     review.DomainScores,
	}, nil
}

func (s *gormAdminLearnerStore) GetExamDomainScoresByUser(userIDs []string) (map[string]dto.AdminLearnerDomainScoresDTO, map[string]dto.AdminLearnerDomainScoresDTO, error) {
	preMap := make(map[string]dto.AdminLearnerDomainScoresDTO, len(userIDs))
	postMap := make(map[string]dto.AdminLearnerDomainScoresDTO, len(userIDs))
	if len(userIDs) == 0 {
		return preMap, postMap, nil
	}

	var userLevels []struct {
		UserID        string
		TrainingLevel *string
	}
	if err := s.DB.Table("users").
		Select("user_id, training_level").
		Where("user_id IN ?", userIDs).
		Scan(&userLevels).Error; err != nil {
		return nil, nil, err
	}
	activeLevelByUser := make(map[string]string, len(userLevels))
	for _, ul := range userLevels {
		if ul.TrainingLevel != nil && strings.TrimSpace(*ul.TrainingLevel) != "" {
			activeLevelByUser[ul.UserID] = models.NormalizeDifficultyLevel(ul.TrainingLevel)
		}
	}

	var completedExams []models.ExamSession
	if err := s.DB.
		Where("user_id IN ? AND status = ?", userIDs, "completed").
		Order("started_at DESC, session_id ASC").
		Find(&completedExams).Error; err != nil {
		return nil, nil, err
	}

	for i := range completedExams {
		ex := &completedExams[i]
		if _, hasActive := activeLevelByUser[ex.UserID]; !hasActive && ex.ExamType == "pre" && strings.TrimSpace(ex.DifficultyLevel) != "" {
			activeLevelByUser[ex.UserID] = models.NormalizeDifficultyLevel(&ex.DifficultyLevel)
		}
	}

	latestPreByUser := make(map[string]*models.ExamSession)
	latestPostByUser := make(map[string]*models.ExamSession)
	for i := range completedExams {
		ex := &completedExams[i]
		expectedLvl, hasActive := activeLevelByUser[ex.UserID]
		if !hasActive {
			expectedLvl = models.DifficultyAdvanced
		}
		if models.NormalizeDifficultyLevel(&ex.DifficultyLevel) != expectedLvl {
			continue
		}
		if ex.ExamType == "pre" && isNewerExamSession(ex, latestPreByUser[ex.UserID]) {
			latestPreByUser[ex.UserID] = ex
		} else if ex.ExamType == "post" && isNewerExamSession(ex, latestPostByUser[ex.UserID]) {
			latestPostByUser[ex.UserID] = ex
		}
	}

	sessionToUserType := make(map[string]struct {
		userID   string
		examType string
	})
	sessionIDs := make([]string, 0, len(latestPreByUser)+len(latestPostByUser))
	for uid, ex := range latestPreByUser {
		sessionIDs = append(sessionIDs, ex.SessionID)
		sessionToUserType[ex.SessionID] = struct {
			userID   string
			examType string
		}{uid, "pre"}
	}
	for uid, ex := range latestPostByUser {
		sessionIDs = append(sessionIDs, ex.SessionID)
		sessionToUserType[ex.SessionID] = struct {
			userID   string
			examType string
		}{uid, "post"}
	}
	if len(sessionIDs) == 0 {
		return preMap, postMap, nil
	}

	type rawAggRow struct {
		SessionID string
		DomainID  string
		Total     int64
		Correct   int64
	}
	var aggRows []rawAggRow
	if err := s.DB.Table("exam_session_questions esq").
		Select("esq.session_id, q.domain_id, COUNT(*) AS total, SUM(CASE WHEN COALESCE(esq.is_correct, false) THEN 1 ELSE 0 END) AS correct").
		Joins("JOIN questions q ON q.question_id = esq.question_id").
		Where("esq.session_id IN ?", sessionIDs).
		Group("esq.session_id, q.domain_id").
		Scan(&aggRows).Error; err != nil {
		return nil, nil, err
	}

	bySession := make(map[string]map[string]float64)
	for _, r := range aggRows {
		if r.Total <= 0 {
			continue
		}
		m, ok := bySession[r.SessionID]
		if !ok {
			m = make(map[string]float64, 5)
			bySession[r.SessionID] = m
		}
		m[r.DomainID] = services.RoundExamScore(float64(r.Correct) / float64(r.Total) * 100)
	}

	for sid, meta := range sessionToUserType {
		ds, _ := buildDomainScoresAndAvg(bySession[sid])
		if meta.examType == "pre" {
			preMap[meta.userID] = ds
		} else {
			postMap[meta.userID] = ds
		}
	}

	return preMap, postMap, nil
}

// ExportLearners downloads the filtered, sorted, unpaginated cohort as pseudonymized CSV or JSON.
// @Summary Export filtered learner progress dataset (CSV or JSON)
// @Description Exports all matching active learners (omitting email PII, using participant_code) in 31 flat research-ready columns.
// @Tags Admin
// @Produce text/csv,application/json
// @Security BearerAuth
// @Param format query string false "Export format: csv (default) | json"
// @Param search query string false "Case-insensitive search by nickname or email"
// @Param level query string false "Filter by difficulty level"
// @Param stage query string false "Filter by stage"
// @Param min_scenarios query int false "Minimum selected_max_scenarios"
// @Param max_scenarios query int false "Maximum selected_max_scenarios"
// @Param sort_by query string false "Sort column"
// @Param sort_dir query string false "Sort direction: asc | desc"
// @Success 200 {object} dto.AdminLearnerExportJSONResponseDTO
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /admin/learners/export [get]
func (alc *AdminLearnerController) ExportLearners(c *gin.Context) {
	format := strings.TrimSpace(strings.ToLower(c.Query("format")))
	if format == "" {
		format = "csv"
	}
	if format != "csv" && format != "json" {
		respondAPIError(c, http.StatusBadRequest, "VALIDATION_ERROR", "format must be csv or json")
		return
	}

	q, err := services.ParseAdminLearnersQuery(services.AdminLearnersQueryInput{
		Search:       c.Query("search"),
		Level:        c.Query("level"),
		Stage:        c.Query("stage"),
		MinScenarios: c.Query("min_scenarios"),
		MaxScenarios: c.Query("max_scenarios"),
		SortBy:       c.Query("sort_by"),
		SortDir:      c.Query("sort_dir"),
	})
	if err != nil {
		respondAPIError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	store := alc.effectiveStore()
	if store == nil {
		respondAPIError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Learner store is not configured")
		return
	}

	allRows, err := store.ListActiveLearnerRows()
	if err != nil {
		respondAPIError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load learner cohort")
		return
	}

	filtered := services.FilterAdminLearnerRows(allRows, q)
	services.SortAdminLearnerRows(filtered, q.SortBy, q.SortDir)

	userIDs := make([]string, len(filtered))
	for i, r := range filtered {
		userIDs[i] = r.UserID
	}
	preByUser, postByUser, err := store.GetExamDomainScoresByUser(userIDs)
	if err != nil {
		respondAPIError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load exam domain scores")
		return
	}

	exportItems := make([]dto.AdminLearnerExportItemDTO, 0, len(filtered))
	for _, r := range filtered {
		preD := preByUser[r.UserID]
		postD := postByUser[r.UserID]
		exportItems = append(exportItems, dto.AdminLearnerExportItemDTO{
			ParticipantCode:           r.ParticipantCode,
			Nickname:                  r.Nickname,
			EmailVerified:             r.EmailVerified,
			DifficultyLevel:           r.DifficultyLevel,
			SelectedMaxScenarios:      r.SelectedMaxScenarios,
			CompletedScenarios:        r.CompletedScenarios,
			CurrentStage:              r.CurrentStage,
			PostTestUnlockReason:      r.PostTestUnlockReason,
			QuestionnaireSubmitted:    r.QuestionnaireSubmitted,
			PreScore:                  r.PreTestScore,
			PostScore:                 r.PostTestScore,
			LearningGain:              r.LearningGain,
			AverageProficiency:        r.AverageProficiency,
			TotalSimulationElapsedSec: r.TotalSimulationElapsedSec,
			PreDomain1:                preD.Domain1,
			PreDomain2:                preD.Domain2,
			PreDomain3:                preD.Domain3,
			PreDomain4:                preD.Domain4,
			PreDomain5:                preD.Domain5,
			CurrentDomain1:            r.DomainScores.Domain1,
			CurrentDomain2:            r.DomainScores.Domain2,
			CurrentDomain3:            r.DomainScores.Domain3,
			CurrentDomain4:            r.DomainScores.Domain4,
			CurrentDomain5:            r.DomainScores.Domain5,
			PostDomain1:               postD.Domain1,
			PostDomain2:               postD.Domain2,
			PostDomain3:               postD.Domain3,
			PostDomain4:               postD.Domain4,
			PostDomain5:               postD.Domain5,
			CreatedAt:                 r.CreatedAt,
			LastLogin:                 r.LastLogin,
		})
	}

	dateStamp := time.Now().UTC().Format("20060102")
	if format == "json" {
		c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="learner_progress_%s.json"`, dateStamp))
		c.JSON(http.StatusOK, dto.AdminLearnerExportJSONResponseDTO{
			ExportedAt: time.Now().UTC(),
			Filters: map[string]any{
				"search":        q.Search,
				"level":         q.Level,
				"stage":         q.Stage,
				"min_scenarios": q.MinScenarios,
				"max_scenarios": q.MaxScenarios,
				"sort_by":       q.SortBy,
				"sort_dir":      q.SortDir,
			},
			TotalCount: len(exportItems),
			Items:      exportItems,
		})
		return
	}

	csvBytes, err := services.BuildAdminLearnerCSV(exportItems)
	if err != nil {
		respondAPIError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to build CSV export")
		return
	}
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="learner_progress_%s.csv"`, dateStamp))
	c.Data(http.StatusOK, "text/csv; charset=utf-8", csvBytes)
}
