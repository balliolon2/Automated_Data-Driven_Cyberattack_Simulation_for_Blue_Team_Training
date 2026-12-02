package controllers

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"cybersim/dto"
	"cybersim/middlewares"
	"cybersim/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type fakeTrainingStore struct {
	settings      models.TrainingSettings
	nicknamesByID map[string]string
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
