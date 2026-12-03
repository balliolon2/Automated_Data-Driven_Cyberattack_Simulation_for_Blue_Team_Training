package models

import (
	"fmt"
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestExamSessionCreate_PostTestUnlockReason(t *testing.T) {
	db, err := gorm.Open(
		postgres.New(postgres.Config{DSN: "host=127.0.0.1 port=1 user=x dbname=x sslmode=disable"}),
		&gorm.Config{DryRun: true, DisableAutomaticPing: true},
	)
	if err != nil {
		t.Fatalf("failed to open dry-run gorm db: %v", err)
	}

	t.Run("persists explicit post_test_unlock_reason", func(t *testing.T) {
		reason := "max_scenarios_reached"
		s := ExamSession{
			UserID:               "00000000-0000-0000-0000-000000000001",
			ExamType:             "post",
			Status:               "in_progress",
			TotalQuestions:       30,
			PostTestUnlockReason: &reason,
		}
		sql := db.ToSQL(func(tx *gorm.DB) *gorm.DB {
			return tx.Create(&s)
		})
		if !strings.Contains(sql, `"post_test_unlock_reason"`) || !strings.Contains(sql, "max_scenarios_reached") {
			t.Fatalf("expected INSERT SQL to persist max_scenarios_reached, got: %s", sql)
		}
	})

	t.Run("allows nil post_test_unlock_reason", func(t *testing.T) {
		s := ExamSession{
			UserID:         "00000000-0000-0000-0000-000000000001",
			ExamType:       "pre",
			Status:         "in_progress",
			TotalQuestions: 30,
		}
		sql := db.ToSQL(func(tx *gorm.DB) *gorm.DB {
			return tx.Create(&s)
		})
		if !strings.Contains(sql, "NULL") {
			t.Fatalf("expected INSERT SQL to allow NULL post_test_unlock_reason, got: %s", sql)
		}
	})
}

func TestQuestionCreate_PersistsExplicitIsActive(t *testing.T) {
	db, err := gorm.Open(
		postgres.New(postgres.Config{DSN: "host=127.0.0.1 port=1 user=x dbname=x sslmode=disable"}),
		&gorm.Config{DryRun: true, DisableAutomaticPing: true},
	)
	if err != nil {
		t.Fatalf("failed to open dry-run gorm db: %v", err)
	}

	for _, tc := range []struct {
		name     string
		isActive bool
	}{
		{name: "false_is_persisted_verbatim", isActive: false},
		{name: "true_is_persisted_verbatim", isActive: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := Question{
				DomainID:      "domain1",
				Type:          "multiple_choice",
				QuestionText:  "Sample question",
				Options:       []string{},
				CorrectAnswer: "A",
				IsActive:      tc.isActive,
			}
			sql := db.ToSQL(func(tx *gorm.DB) *gorm.DB {
				return tx.Create(&q)
			})
			if !strings.Contains(sql, `"is_active"`) {
				t.Fatalf("expected INSERT SQL to include is_active column, got: %s", sql)
			}
			want := fmt.Sprintf("%t", tc.isActive)
			if v := insertColumnValue(t, sql, "is_active"); v != want {
				t.Fatalf("expected is_active value to be %s, got %q in SQL: %s", want, v, sql)
			}
		})
	}
}
