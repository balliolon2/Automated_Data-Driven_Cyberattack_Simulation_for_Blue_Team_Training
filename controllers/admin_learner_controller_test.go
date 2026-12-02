package controllers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"cybersim/dto"
	"cybersim/middlewares"
	"cybersim/models"

	"github.com/gin-gonic/gin"
)

type fakeAdminLearnerStore struct {
	rows       []dto.AdminLearnerRowDTO
	histories  map[string]*dto.AdminLearnerHistoryResponseDTO
	preDomains map[string]dto.AdminLearnerDomainScoresDTO
	postDomains map[string]dto.AdminLearnerDomainScoresDTO
}

func (f *fakeAdminLearnerStore) ListActiveLearnerRows() ([]dto.AdminLearnerRowDTO, error) {
	out := make([]dto.AdminLearnerRowDTO, len(f.rows))
	copy(out, f.rows)
	return out, nil
}

func (f *fakeAdminLearnerStore) GetLearnerHistory(userID string) (*dto.AdminLearnerHistoryResponseDTO, error) {
	if f.histories != nil {
		if h, ok := f.histories[userID]; ok {
			return h, nil
		}
	}
	return nil, ErrAdminLearnerNotFound
}

func (f *fakeAdminLearnerStore) GetExamDomainScoresByUser(userIDs []string) (map[string]dto.AdminLearnerDomainScoresDTO, map[string]dto.AdminLearnerDomainScoresDTO, error) {
	return f.preDomains, f.postDomains, nil
}

func setupAdminLearnerRouter(store AdminLearnerStore, role string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	ctrl := NewAdminLearnerControllerWithStore(nil, store)

	admin := r.Group("/api/admin")
	if role != "" {
		admin.Use(func(c *gin.Context) {
			c.Set("user_id", "admin-user-1")
			c.Set("role", role)
			c.Next()
		})
	} else {
		admin.Use(middlewares.AuthMiddleware())
	}
	admin.Use(middlewares.RequireAdmin())
	admin.GET("/learners", ctrl.ListLearners)
	admin.GET("/learners/export", ctrl.ExportLearners)
	admin.GET("/learners/:id/history", ctrl.GetLearnerHistory)
	return r
}

func TestAdminLearnerController_RBAC(t *testing.T) {
	store := &fakeAdminLearnerStore{}

	t.Run("unauthenticated returns 401 AUTH_UNAUTHORIZED", func(t *testing.T) {
		r := setupAdminLearnerRouter(store, "")
		req := httptest.NewRequest(http.MethodGet, "/api/admin/learners", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", w.Code)
		}
		var body map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &body)
		if body["code"] != "AUTH_UNAUTHORIZED" {
			t.Fatalf("code = %v, want AUTH_UNAUTHORIZED", body["code"])
		}
	})

	for _, nonAdmin := range []string{"learner", "specialist"} {
		t.Run(nonAdmin+" returns 403 AUTH_FORBIDDEN", func(t *testing.T) {
			r := setupAdminLearnerRouter(store, nonAdmin)
			req := httptest.NewRequest(http.MethodGet, "/api/admin/learners", nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != http.StatusForbidden {
				t.Fatalf("status = %d, want 403", w.Code)
			}
			var body map[string]any
			_ = json.Unmarshal(w.Body.Bytes(), &body)
			if body["code"] != "AUTH_FORBIDDEN" {
				t.Fatalf("code = %v, want AUTH_FORBIDDEN", body["code"])
			}
		})
	}
}

func TestAdminLearnerController_ListLearners_FilterSortPaginateAndSummary(t *testing.T) {
	t0 := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	adv := models.DifficultyAdvanced
	beg := models.DifficultyBeginner
	unlockAll := "all_domains_passed"
	zero := 0.0
	pre50 := 50.0
	post80 := 80.0
	gain30 := 30.0
	pre60 := 60.0
	post70 := 70.0
	gain10 := 10.0

	store := &fakeAdminLearnerStore{
		rows: []dto.AdminLearnerRowDTO{
			{
				UserID:               "11111111-1111-1111-1111-111111111111",
				ParticipantCode:      "P-11111111",
				Nickname:             "alice",
				Email:                "alice@ku.th",
				EmailVerified:        true,
				CreatedAt:            t0,
				DifficultyLevel:      &adv,
				SelectedMaxScenarios: 10,
				CompletedScenarios:   6,
				CurrentStage:         "post_test_done",
				PostTestUnlockReason: &unlockAll,
				PreTestScore:         &pre50,
				PostTestScore:        &post80,
				LearningGain:         &gain30,
			},
			{
				UserID:               "22222222-2222-2222-2222-222222222222",
				ParticipantCode:      "P-22222222",
				Nickname:             "bob",
				Email:                "bob@ku.th",
				EmailVerified:        false,
				CreatedAt:            t0.Add(time.Hour),
				DifficultyLevel:      &adv,
				SelectedMaxScenarios: 15,
				CompletedScenarios:   4,
				CurrentStage:         "post_test_done",
				PreTestScore:         &pre60,
				PostTestScore:        &post70,
				LearningGain:         &gain10,
			},
			{
				UserID:               "33333333-3333-3333-3333-333333333333",
				ParticipantCode:      "P-33333333",
				Nickname:             "charlie",
				Email:                "charlie@ku.th",
				EmailVerified:        true,
				CreatedAt:            t0.Add(2 * time.Hour),
				DifficultyLevel:      &beg,
				SelectedMaxScenarios: 5,
				CompletedScenarios:   0,
				CurrentStage:         "pre_test_done",
				PreTestScore:         &zero,
				PostTestScore:        nil,
				LearningGain:         nil,
			},
		},
	}

	r := setupAdminLearnerRouter(store, "admin")

	t.Run("invalid query returns 400 VALIDATION_ERROR", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/admin/learners?min_scenarios=10&max_scenarios=5", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", w.Code)
		}
		var body map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &body)
		if body["code"] != "VALIDATION_ERROR" {
			t.Fatalf("code = %v, want VALIDATION_ERROR", body["code"])
		}
	})

	t.Run("filtered summary spans across pagination", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/admin/learners?level=advanced&sort_by=learning_gain&sort_dir=asc&page=1&page_size=1", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body=%s", w.Code, w.Body.String())
		}

		var resp dto.AdminLearnersResponseDTO
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}
		if resp.Summary.TotalLearners != 3 || resp.Summary.FilteredCount != 2 {
			t.Fatalf("summary counts wrong: %+v", resp.Summary)
		}
		if resp.Summary.AvgLearningGain == nil || *resp.Summary.AvgLearningGain != 20.0 {
			t.Fatalf("expected avg_learning_gain=20.0 across all filtered rows, got %+v", resp.Summary.AvgLearningGain)
		}
		if resp.Pagination.TotalPages != 2 || len(resp.Items) != 1 || resp.Items[0].Nickname != "bob" {
			t.Fatalf("pagination/sort mismatch: pagination=%+v items=%+v", resp.Pagination, resp.Items)
		}
	})

	t.Run("preserves 0 vs null for pre_test_score and post_test_score", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/admin/learners?search=charlie@ku.th", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", w.Code)
		}
		var resp dto.AdminLearnersResponseDTO
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if len(resp.Items) != 1 {
			t.Fatalf("expected 1 item, got %d", len(resp.Items))
		}
		item := resp.Items[0]
		if item.PreTestScore == nil || *item.PreTestScore != 0 {
			t.Fatalf("expected pre_test_score = 0, got %v", item.PreTestScore)
		}
		if item.PostTestScore != nil || item.LearningGain != nil {
			t.Fatalf("expected nil post_test_score and learning_gain, got %v / %v", item.PostTestScore, item.LearningGain)
		}
	})
}

func TestAdminLearnerController_GetLearnerHistory(t *testing.T) {
	t0 := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	adv := models.DifficultyAdvanced
	validID := "11111111-1111-1111-1111-111111111111"
	missingID := "99999999-9999-9999-9999-999999999999"

	store := &fakeAdminLearnerStore{
		histories: map[string]*dto.AdminLearnerHistoryResponseDTO{
			validID: {
				Learner: dto.AdminLearnerDossierHeaderDTO{
					UserID:               validID,
					ParticipantCode:      "P-11111111",
					Nickname:             "alice",
					Email:                "alice@ku.th",
					EmailVerified:        true,
					CreatedAt:            t0,
					DifficultyLevel:      &adv,
					SelectedMaxScenarios: 10,
					CompletedScenarios:   0,
					CurrentStage:         "not_started",
				},
				Exams: dto.AdminLearnerExamsBundleDTO{
					DomainDeltas: []dto.ExamDomainDeltaDTO{},
				},
				CurrentProficiency: []dto.AdminLearnerCurrentDomainDTO{},
				ProficiencyHistory: dto.ProficiencyHistoryResponse{
					UserID:    validID,
					Threshold: 70,
					Steps:     []dto.ProficiencyHistoryStepDTO{},
				},
				ScenarioHistory: []dto.AdminLearnerScenarioItemDTO{},
			},
		},
	}

	t.Run("non-admin receives 403 AUTH_FORBIDDEN", func(t *testing.T) {
		r := setupAdminLearnerRouter(store, "learner")
		req := httptest.NewRequest(http.MethodGet, "/api/admin/learners/"+validID+"/history", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", w.Code)
		}
	})

	r := setupAdminLearnerRouter(store, "admin")

	t.Run("malformed UUID returns 400 VALIDATION_ERROR", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/admin/learners/not-a-uuid/history", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", w.Code)
		}
		var body map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &body)
		if body["code"] != "VALIDATION_ERROR" {
			t.Fatalf("code = %v, want VALIDATION_ERROR", body["code"])
		}
	})

	t.Run("missing or non-learner returns 404 NOT_FOUND", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/admin/learners/"+missingID+"/history", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", w.Code)
		}
		var body map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &body)
		if body["code"] != "NOT_FOUND" {
			t.Fatalf("code = %v, want NOT_FOUND", body["code"])
		}
	})

	t.Run("returns 200 OK with clean empty-state dossier for not_started learner", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/admin/learners/"+validID+"/history", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body=%s", w.Code, w.Body.String())
		}
		var resp dto.AdminLearnerHistoryResponseDTO
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if resp.Learner.Nickname != "alice" || resp.Learner.CurrentStage != "not_started" {
			t.Fatalf("unexpected learner header: %+v", resp.Learner)
		}
		if len(resp.ProficiencyHistory.Steps) != 0 || len(resp.ScenarioHistory) != 0 {
			t.Fatalf("expected empty history/scenarios for not_started learner")
		}
	})
}

func TestAdminLearnerController_ExportLearners(t *testing.T) {
	t0 := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	adv := models.DifficultyAdvanced
	beg := models.DifficultyBeginner
	pre50 := 50.0
	post80 := 80.0
	gain30 := 30.0
	d1 := 75.0

	store := &fakeAdminLearnerStore{
		rows: []dto.AdminLearnerRowDTO{
			{
				UserID:               "11111111-1111-1111-1111-111111111111",
				ParticipantCode:      "P-11111111",
				Nickname:             "alice",
				Email:                "alice@ku.th",
				EmailVerified:        true,
				CreatedAt:            t0,
				DifficultyLevel:      &adv,
				SelectedMaxScenarios: 10,
				CompletedScenarios:   6,
				CurrentStage:         "post_test_done",
				PreTestScore:         &pre50,
				PostTestScore:        &post80,
				LearningGain:         &gain30,
			},
			{
				UserID:               "22222222-2222-2222-2222-222222222222",
				ParticipantCode:      "P-22222222",
				Nickname:             "bob",
				Email:                "bob@ku.th",
				EmailVerified:        true,
				CreatedAt:            t0.Add(time.Hour),
				DifficultyLevel:      &beg,
				SelectedMaxScenarios: 5,
				CompletedScenarios:   1,
				CurrentStage:         "training",
			},
		},
		preDomains: map[string]dto.AdminLearnerDomainScoresDTO{
			"11111111-1111-1111-1111-111111111111": {Domain1: &d1},
		},
		postDomains: map[string]dto.AdminLearnerDomainScoresDTO{
			"11111111-1111-1111-1111-111111111111": {Domain1: &post80},
		},
	}

	t.Run("non-admin receives 403 AUTH_FORBIDDEN", func(t *testing.T) {
		r := setupAdminLearnerRouter(store, "specialist")
		req := httptest.NewRequest(http.MethodGet, "/api/admin/learners/export?format=csv", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", w.Code)
		}
	})

	r := setupAdminLearnerRouter(store, "admin")

	t.Run("invalid format returns 400 VALIDATION_ERROR", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/admin/learners/export?format=xml", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", w.Code)
		}
	})

	t.Run("csv export respects filters and omits email PII", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/admin/learners/export?format=csv&level=advanced", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", w.Code)
		}
		disp := w.Header().Get("Content-Disposition")
		if disp == "" {
			t.Fatalf("expected Content-Disposition header")
		}
		body := w.Body.String()
		if contains := (len(body) > 0 && (string(body) != "")); !contains {
			t.Fatalf("empty CSV body")
		}
		if bytes := w.Body.Bytes(); len(bytes) < 3 || bytes[0] != 0xEF || bytes[1] != 0xBB || bytes[2] != 0xBF {
			t.Fatalf("expected UTF-8 BOM")
		}
		if stringsContains(body, "alice@ku.th") || stringsContains(body, "bob") {
			t.Fatalf("CSV leaked email PII or ignored level filter: %s", body)
		}
	})

	t.Run("json export returns structured unpaginated envelope without email", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/admin/learners/export?format=json&page=99&page_size=1", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", w.Code)
		}
		var resp dto.AdminLearnerExportJSONResponseDTO
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal json export: %v", err)
		}
		if resp.TotalCount != 2 || len(resp.Items) != 2 {
			t.Fatalf("expected all 2 rows unpaginated, got %d", resp.TotalCount)
		}
		if stringsContains(w.Body.String(), "alice@ku.th") {
			t.Fatalf("JSON export must omit email PII")
		}
	})
}

func stringsContains(s, substr string) bool {
	return len(substr) == 0 || (len(s) >= len(substr) && func() bool {
		for i := 0; i <= len(s)-len(substr); i++ {
			if s[i:i+len(substr)] == substr {
				return true
			}
		}
		return false
	}())
}
