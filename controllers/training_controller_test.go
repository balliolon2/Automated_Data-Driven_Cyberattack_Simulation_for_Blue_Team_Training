package controllers

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"cybersim/dto"
	"cybersim/middlewares"
	"cybersim/models"
	"cybersim/services"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type fakeTrainingStore struct {
	settings        models.TrainingSettings
	nicknamesByID     map[string]string
	users             map[string]*models.User
	availableLevels   []services.LevelAvailability
	levelUpEligByUser map[string]services.LevelUpEligibility
	abandonedByUser   map[string]int64
	transitions       []models.TrainingLevelTransition
}

func newFakeTrainingStore() *fakeTrainingStore {
	return &fakeTrainingStore{
		settings: models.TrainingSettings{
			ID:                  1,
			DefaultMaxScenarios: 10,
			MinAllowedScenarios: 3,
			MaxAllowedScenarios: 15,
			UpdatedAt:           time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC),
		},
		nicknamesByID: map[string]string{
			"admin-1": "lead_admin",
		},
		levelUpEligByUser: make(map[string]services.LevelUpEligibility),
		abandonedByUser:   make(map[string]int64),
	}
}

func (f *fakeTrainingStore) GetAdminTrainingSettings() (*models.TrainingSettings, string, error) {
	s := f.settings
	var nick string
	if s.UpdatedBy != nil {
		nick = f.nicknamesByID[*s.UpdatedBy]
	}
	return &s, nick, nil
}

func (f *fakeTrainingStore) SaveAdminTrainingSettings(minAllowed, defaultMax, maxAllowed int, defaultLevel *string, adminUserID string, now time.Time) (*models.TrainingSettings, string, error) {
	f.settings.MinAllowedScenarios = minAllowed
	f.settings.DefaultMaxScenarios = defaultMax
	f.settings.MaxAllowedScenarios = maxAllowed
	f.settings.DefaultTrainingLevel = defaultLevel
	f.settings.UpdatedBy = &adminUserID
	f.settings.UpdatedAt = now
	return &f.settings, f.nicknamesByID[adminUserID], nil
}

func (f *fakeTrainingStore) GetLearnerTrainingState(userID string) (*models.User, bool, error) {
	u, ok := f.users[userID]
	if !ok {
		return nil, false, gormErrNotFound()
	}
	c := *u
	return &c, u.TrainingConfigLockedAt != nil, nil
}

func (f *fakeTrainingStore) SaveLearnerTrainingConfig(userID, level string, selectedMax int) error {
	u, ok := f.users[userID]
	if !ok {
		return gormErrNotFound()
	}
	lvl := level
	u.TrainingLevel = &lvl
	u.SelectedMaxScenarios = selectedMax
	return nil
}

func (f *fakeTrainingStore) GetAvailableLevels() ([]services.LevelAvailability, error) {
	return f.availableLevels, nil
}

func (f *fakeTrainingStore) GetLevelUpEligibility(userID, currentLevel string) (services.LevelUpEligibility, error) {
	if elig, ok := f.levelUpEligByUser[userID]; ok {
		return elig, nil
	}
	return services.LevelUpEligibility{}, nil
}

func (f *fakeTrainingStore) PromoteTrainingLevel(
	userID, fromLevel, toLevel, reason string,
	prevMaxScenarios, newMaxScenarios int,
) (*models.TrainingLevelTransition, int64, error) {
	u, ok := f.users[userID]
	if !ok {
		return nil, 0, gormErrNotFound()
	}
	lvl := toLevel
	u.TrainingLevel = &lvl
	u.SelectedMaxScenarios = newMaxScenarios
	u.TrainingConfigLockedAt = nil
	delete(f.levelUpEligByUser, userID)

	tr := models.TrainingLevelTransition{
		TransitionID:         "tr-1",
		UserID:               userID,
		FromLevel:            fromLevel,
		ToLevel:              toLevel,
		Reason:               reason,
		PreviousMaxScenarios: prevMaxScenarios,
		NewMaxScenarios:      newMaxScenarios,
		CreatedAt:            time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC),
	}
	f.transitions = append(f.transitions, tr)
	abandoned := f.abandonedByUser[userID]
	f.abandonedByUser[userID] = 0
	return &tr, abandoned, nil
}

func gormErrNotFound() error {
	return &notFoundErr{}
}

type notFoundErr struct{}

func (e *notFoundErr) Error() string { return "record not found" }

func signTrainingRoleJWT(t *testing.T, userID, role, nickname string) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":  userID,
		"role":     role,
		"nickname": nickname,
		"exp":      time.Now().Add(time.Hour).Unix(),
	})
	signed, err := tok.SignedString([]byte("training-test-secret"))
	if err != nil {
		t.Fatalf("sign jwt: %v", err)
	}
	return signed
}

func makeAdminTrainingRouter(tc *TrainingController) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	admin := r.Group("/api/admin", middlewares.AuthMiddleware(), middlewares.RequireAdmin())
	admin.GET("/training-config", tc.GetAdminTrainingConfig)
	admin.PUT("/training-config", tc.UpdateAdminTrainingConfig)
	return r
}

func TestAdminTrainingConfigEndpoints(t *testing.T) {
	t.Setenv("JWT_SECRET", "training-test-secret")

	t.Run("rejects non-admin learner with 403", func(t *testing.T) {
		store := newFakeTrainingStore()
		r := makeAdminTrainingRouter(NewTrainingControllerWithStore(nil, store))

		w := doJSONReq(t, r, http.MethodGet, "/api/admin/training-config", nil, map[string]string{
			"Authorization": "Bearer " + signTrainingRoleJWT(t, "learner-1", "learner", "alice"),
		})
		if w.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for learner, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("returns current admin training config", func(t *testing.T) {
		store := newFakeTrainingStore()
		r := makeAdminTrainingRouter(NewTrainingControllerWithStore(nil, store))

		w := doJSONReq(t, r, http.MethodGet, "/api/admin/training-config", nil, map[string]string{
			"Authorization": "Bearer " + signTrainingRoleJWT(t, "admin-1", "admin", "lead_admin"),
		})
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d: %s", w.Code, w.Body.String())
		}
		var resp dto.AdminTrainingConfigResponse
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}
		if resp.DefaultMaxScenarios != 10 || resp.MinAllowedScenarios != 3 || resp.MaxAllowedScenarios != 15 {
			t.Fatalf("unexpected bounds: %+v", resp)
		}
	})

	t.Run("updates valid bounds and records updated_by_nickname", func(t *testing.T) {
		store := newFakeTrainingStore()
		r := makeAdminTrainingRouter(NewTrainingControllerWithStore(nil, store))

		lvl := "intermediate"
		w := doJSONReq(t, r, http.MethodPut, "/api/admin/training-config", map[string]any{
			"min_allowed_scenarios":  4,
			"default_max_scenarios":  8,
			"max_allowed_scenarios":  12,
			"default_training_level": lvl,
		}, map[string]string{
			"Authorization": "Bearer " + signTrainingRoleJWT(t, "admin-1", "admin", "lead_admin"),
		})
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d: %s", w.Code, w.Body.String())
		}
		var resp dto.AdminTrainingConfigResponse
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.MinAllowedScenarios != 4 || resp.DefaultMaxScenarios != 8 || resp.MaxAllowedScenarios != 12 {
			t.Fatalf("expected updated bounds 4/8/12, got %+v", resp)
		}
		if resp.DefaultTrainingLevel == nil || *resp.DefaultTrainingLevel != "intermediate" {
			t.Fatalf("expected default_training_level='intermediate', got %v", resp.DefaultTrainingLevel)
		}
		if resp.UpdatedByNickname == nil || *resp.UpdatedByNickname != "lead_admin" {
			t.Fatalf("expected updated_by_nickname='lead_admin', got %v", resp.UpdatedByNickname)
		}
	})

	t.Run("rejects invalid bounds with 400 INVALID_TRAINING_BOUNDS", func(t *testing.T) {
		store := newFakeTrainingStore()
		r := makeAdminTrainingRouter(NewTrainingControllerWithStore(nil, store))

		badPayloads := []map[string]any{
			{"min_allowed_scenarios": 0, "default_max_scenarios": 10, "max_allowed_scenarios": 15},
			{"min_allowed_scenarios": 5, "default_max_scenarios": 4, "max_allowed_scenarios": 15},
			{"min_allowed_scenarios": 3, "default_max_scenarios": 10, "max_allowed_scenarios": 51},
			{"min_allowed_scenarios": 3, "default_max_scenarios": 10, "max_allowed_scenarios": 15, "default_training_level": "expert"},
		}
		for _, payload := range badPayloads {
			w := doJSONReq(t, r, http.MethodPut, "/api/admin/training-config", payload, map[string]string{
				"Authorization": "Bearer " + signTrainingRoleJWT(t, "admin-1", "admin", "lead_admin"),
			})
			if w.Code != http.StatusBadRequest {
				t.Fatalf("expected 400 for payload %+v, got %d: %s", payload, w.Code, w.Body.String())
			}
			var errResp dto.ErrorResponse
			_ = json.Unmarshal(w.Body.Bytes(), &errResp)
			if errResp.Code != "INVALID_TRAINING_BOUNDS" {
				t.Fatalf("expected code=INVALID_TRAINING_BOUNDS, got %q", errResp.Code)
			}
		}
	})
}

func makeLearnerTrainingRouter(tc *TrainingController) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	grp := r.Group("/api/training", middlewares.AuthMiddleware())
	grp.GET("/config", tc.GetLearnerTrainingConfig)
	grp.PUT("/config", tc.UpdateLearnerTrainingConfig)
	return r
}

func TestLearnerTrainingConfigEndpoints(t *testing.T) {
	t.Setenv("JWT_SECRET", "training-test-secret")

	newStoreWithUsers := func() *fakeTrainingStore {
		s := newFakeTrainingStore()
		s.users = map[string]*models.User{
			"u-new": {
				UserID:               "u-new",
				TrainingLevel:        nil,
				SelectedMaxScenarios: 10,
			},
			"u-locked": {
				UserID:                 "u-locked",
				TrainingLevel:          strPtr("advanced"),
				SelectedMaxScenarios:   10,
				TrainingConfigLockedAt: timePtr(time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)),
			},
		}
		s.availableLevels = []services.LevelAvailability{
			{Level: "beginner", Selectable: false, QuestionCount: 0, Reason: "coming_soon"},
			{Level: "intermediate", Selectable: false, QuestionCount: 0, Reason: "coming_soon"},
			{Level: "advanced", Selectable: true, QuestionCount: 540},
		}
		return s
	}

	t.Run("GET /api/training/config returns unconfigured learner with presets and available_levels", func(t *testing.T) {
		store := newStoreWithUsers()
		r := makeLearnerTrainingRouter(NewTrainingControllerWithStore(nil, store))

		w := doJSONReq(t, r, http.MethodGet, "/api/training/config", nil, map[string]string{
			"Authorization": "Bearer " + signTrainingRoleJWT(t, "u-new", "learner", "newbie"),
		})
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d: %s", w.Code, w.Body.String())
		}
		var resp dto.LearnerTrainingConfigResponse
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if resp.Configured || resp.Locked || resp.TrainingLevel != nil {
			t.Fatalf("expected unconfigured unlocked state, got %+v", resp)
		}
		if resp.SelectedMaxScenarios != 10 || len(resp.Presets) != 3 || len(resp.AvailableLevels) != 3 {
			t.Fatalf("unexpected presets/levels: %+v", resp)
		}
	})

	t.Run("PUT /api/training/config rejects unseeded level with 409 TRAINING_LEVEL_UNAVAILABLE", func(t *testing.T) {
		store := newStoreWithUsers()
		r := makeLearnerTrainingRouter(NewTrainingControllerWithStore(nil, store))

		w := doJSONReq(t, r, http.MethodPut, "/api/training/config", map[string]any{
			"training_level":         "beginner",
			"selected_max_scenarios": 10,
		}, map[string]string{
			"Authorization": "Bearer " + signTrainingRoleJWT(t, "u-new", "learner", "newbie"),
		})
		if w.Code != http.StatusConflict {
			t.Fatalf("expected 409 Conflict, got %d: %s", w.Code, w.Body.String())
		}
		var errResp dto.ErrorResponse
		_ = json.Unmarshal(w.Body.Bytes(), &errResp)
		if errResp.Code != "TRAINING_LEVEL_UNAVAILABLE" {
			t.Fatalf("expected code=TRAINING_LEVEL_UNAVAILABLE, got %q", errResp.Code)
		}
	})

	t.Run("PUT /api/training/config rejects out-of-bounds max scenarios with 400 INVALID_MAX_SCENARIOS", func(t *testing.T) {
		store := newStoreWithUsers()
		r := makeLearnerTrainingRouter(NewTrainingControllerWithStore(nil, store))

		w := doJSONReq(t, r, http.MethodPut, "/api/training/config", map[string]any{
			"training_level":         "advanced",
			"selected_max_scenarios": 20,
		}, map[string]string{
			"Authorization": "Bearer " + signTrainingRoleJWT(t, "u-new", "learner", "newbie"),
		})
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 Bad Request, got %d: %s", w.Code, w.Body.String())
		}
		var errResp dto.ErrorResponse
		_ = json.Unmarshal(w.Body.Bytes(), &errResp)
		if errResp.Code != "INVALID_MAX_SCENARIOS" {
			t.Fatalf("expected code=INVALID_MAX_SCENARIOS, got %q", errResp.Code)
		}
	})

	t.Run("PUT /api/training/config saves valid config and rejects locked user with 409 TRAINING_CONFIG_LOCKED", func(t *testing.T) {
		store := newStoreWithUsers()
		r := makeLearnerTrainingRouter(NewTrainingControllerWithStore(nil, store))

		w := doJSONReq(t, r, http.MethodPut, "/api/training/config", map[string]any{
			"training_level":         "advanced",
			"selected_max_scenarios": 5,
		}, map[string]string{
			"Authorization": "Bearer " + signTrainingRoleJWT(t, "u-new", "learner", "newbie"),
		})
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d: %s", w.Code, w.Body.String())
		}
		var resp dto.LearnerTrainingConfigResponse
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if !resp.Configured || resp.TrainingLevel == nil || *resp.TrainingLevel != "advanced" || resp.SelectedMaxScenarios != 5 {
			t.Fatalf("unexpected saved config: %+v", resp)
		}

		wLocked := doJSONReq(t, r, http.MethodPut, "/api/training/config", map[string]any{
			"training_level":         "advanced",
			"selected_max_scenarios": 10,
		}, map[string]string{
			"Authorization": "Bearer " + signTrainingRoleJWT(t, "u-locked", "learner", "locked"),
		})
		if wLocked.Code != http.StatusConflict {
			t.Fatalf("expected 409 Conflict for locked user, got %d: %s", wLocked.Code, wLocked.Body.String())
		}
		var errResp dto.ErrorResponse
		_ = json.Unmarshal(wLocked.Body.Bytes(), &errResp)
		if errResp.Code != "TRAINING_CONFIG_LOCKED" {
			t.Fatalf("expected code=TRAINING_CONFIG_LOCKED, got %q", errResp.Code)
		}
	})
}

func strPtr(s string) *string { return &s }
func timePtr(t time.Time) *time.Time { return &t }

func TestLevelUpTrainingTrackEndpoint(t *testing.T) {
	t.Setenv("JWT_SECRET", "training-test-secret")

	makeStore := func() *fakeTrainingStore {
		store := newFakeTrainingStore()
		store.availableLevels = []services.LevelAvailability{
			{Level: "beginner", Selectable: true, QuestionCount: 150},
			{Level: "intermediate", Selectable: true, QuestionCount: 150},
			{Level: "advanced", Selectable: true, QuestionCount: 540},
		}
		store.users = map[string]*models.User{
			"u-beg": {
				UserID:                 "u-beg",
				TrainingLevel:          strPtr("beginner"),
				SelectedMaxScenarios:   10,
				TrainingConfigLockedAt: timePtr(time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)),
			},
			"u-adv": {
				UserID:                 "u-adv",
				TrainingLevel:          strPtr("advanced"),
				SelectedMaxScenarios:   10,
				TrainingConfigLockedAt: timePtr(time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)),
			},
		}
		store.levelUpEligByUser["u-beg"] = services.LevelUpEligibility{
			LevelUpEligible:   true,
			NextTrainingLevel: "intermediate",
			LevelUpReason:     models.LevelUpReasonPreTestEarlyPass,
		}
		store.abandonedByUser["u-beg"] = 1
		return store
	}

	makeRouter := func(store *fakeTrainingStore) *gin.Engine {
		gin.SetMode(gin.TestMode)
		r := gin.New()
		tc := NewTrainingControllerWithStore(nil, store)
		grp := r.Group("/api/training", middlewares.AuthMiddleware())
		grp.GET("/config", tc.GetLearnerTrainingConfig)
		grp.POST("/level-up", tc.LevelUpTrainingTrack)
		return r
	}

	t.Run("GET /config exposes level_up_eligible and POST /level-up promotes beginner -> intermediate atomically", func(t *testing.T) {
		store := makeStore()
		r := makeRouter(store)
		headers := map[string]string{
			"Authorization": "Bearer " + signTrainingRoleJWT(t, "u-beg", "learner", "beg"),
		}

		wCfg := doJSONReq(t, r, http.MethodGet, "/api/training/config", nil, headers)
		if wCfg.Code != http.StatusOK {
			t.Fatalf("expected 200 GET /config, got %d: %s", wCfg.Code, wCfg.Body.String())
		}
		var cfg dto.LearnerTrainingConfigResponse
		_ = json.Unmarshal(wCfg.Body.Bytes(), &cfg)
		if !cfg.LevelUpEligible || cfg.NextTrainingLevel != "intermediate" || cfg.LevelUpReason != "pre_test_early_pass" {
			t.Fatalf("unexpected level-up fields in /config: %+v", cfg)
		}

		wUp := doJSONReq(t, r, http.MethodPost, "/api/training/level-up", map[string]any{
			"target_level":           "intermediate",
			"selected_max_scenarios": 12,
		}, headers)
		if wUp.Code != http.StatusOK {
			t.Fatalf("expected 200 POST /level-up, got %d: %s", wUp.Code, wUp.Body.String())
		}
		var upResp dto.LevelUpTrainingTrackResponse
		_ = json.Unmarshal(wUp.Body.Bytes(), &upResp)
		if upResp.PreviousLevel != "beginner" || upResp.TrainingLevel != "intermediate" || upResp.SelectedMaxScenarios != 12 || upResp.AbandonedSessions != 1 {
			t.Fatalf("unexpected level-up response: %+v", upResp)
		}
		if store.users["u-beg"].TrainingConfigLockedAt != nil {
			t.Fatalf("expected training_config_locked_at to be cleared after level-up")
		}
		if len(store.transitions) != 1 || store.transitions[0].ToLevel != "intermediate" {
			t.Fatalf("expected 1 transition recorded, got %+v", store.transitions)
		}
	})

	t.Run("rejects advanced user with 409 ALREADY_AT_MAX_LEVEL", func(t *testing.T) {
		store := makeStore()
		r := makeRouter(store)
		w := doJSONReq(t, r, http.MethodPost, "/api/training/level-up", map[string]any{}, map[string]string{
			"Authorization": "Bearer " + signTrainingRoleJWT(t, "u-adv", "learner", "adv"),
		})
		if w.Code != http.StatusConflict {
			t.Fatalf("expected 409, got %d: %s", w.Code, w.Body.String())
		}
		var errResp dto.ErrorResponse
		_ = json.Unmarshal(w.Body.Bytes(), &errResp)
		if errResp.Code != "ALREADY_AT_MAX_LEVEL" {
			t.Fatalf("expected ALREADY_AT_MAX_LEVEL, got %q", errResp.Code)
		}
	})

	t.Run("rejects target_level mismatch and out-of-bounds selected_max_scenarios", func(t *testing.T) {
		store := makeStore()
		r := makeRouter(store)
		headers := map[string]string{
			"Authorization": "Bearer " + signTrainingRoleJWT(t, "u-beg", "learner", "beg"),
		}

		wMismatch := doJSONReq(t, r, http.MethodPost, "/api/training/level-up", map[string]any{
			"target_level": "advanced",
		}, headers)
		if wMismatch.Code != http.StatusConflict {
			t.Fatalf("expected 409 LEVEL_UP_TARGET_MISMATCH, got %d", wMismatch.Code)
		}

		wBounds := doJSONReq(t, r, http.MethodPost, "/api/training/level-up", map[string]any{
			"target_level":           "intermediate",
			"selected_max_scenarios": 99,
		}, headers)
		if wBounds.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 INVALID_MAX_SCENARIOS, got %d", wBounds.Code)
		}
	})

	t.Run("rejects when target level is unavailable in ComputeAvailableLevels", func(t *testing.T) {
		store := makeStore()
		store.availableLevels[1].Selectable = false
		r := makeRouter(store)
		w := doJSONReq(t, r, http.MethodPost, "/api/training/level-up", map[string]any{}, map[string]string{
			"Authorization": "Bearer " + signTrainingRoleJWT(t, "u-beg", "learner", "beg"),
		})
		if w.Code != http.StatusConflict {
			t.Fatalf("expected 409 NEXT_LEVEL_UNAVAILABLE, got %d", w.Code)
		}
		var errResp dto.ErrorResponse
		_ = json.Unmarshal(w.Body.Bytes(), &errResp)
		if errResp.Code != "NEXT_LEVEL_UNAVAILABLE" {
			t.Fatalf("expected NEXT_LEVEL_UNAVAILABLE, got %q", errResp.Code)
		}
	})
}
