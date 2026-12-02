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
	rows []dto.AdminLearnerRowDTO
}

func (f *fakeAdminLearnerStore) ListActiveLearnerRows() ([]dto.AdminLearnerRowDTO, error) {
	out := make([]dto.AdminLearnerRowDTO, len(f.rows))
	copy(out, f.rows)
	return out, nil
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
