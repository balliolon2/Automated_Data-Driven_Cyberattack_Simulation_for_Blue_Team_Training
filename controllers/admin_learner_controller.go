package controllers

import (
	"math"
	"net/http"
	"strings"

	"cybersim/dto"
	"cybersim/models"
	"cybersim/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// AdminLearnerStore abstracts read-only learner cohort queries for testability.
type AdminLearnerStore interface {
	ListActiveLearnerRows() ([]dto.AdminLearnerRowDTO, error)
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

	// Index exam sessions per user
	type examSummary struct {
		latestPre        *models.ExamSession
		latestPost       *models.ExamSession
		anyPreLevel      *string
		postUnlockReason *string
	}
	examsByUser := make(map[string]*examSummary, len(userIDs))
	for i := range examSessions {
		ex := &examSessions[i]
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

	// Index simulation aggregates per user
	type simAgg struct {
		hasAny     bool
		completed  int
		elapsedSec int
	}
	simsByUser := make(map[string]*simAgg, len(userIDs))
	for i := range simSessions {
		ss := &simSessions[i]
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

	// Index skill profiles per user
	profilesByUser := make(map[string]map[string]float64, len(userIDs))
	for i := range skillProfiles {
		sp := &skillProfiles[i]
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
