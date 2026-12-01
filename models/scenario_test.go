package models

import (
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestScenarioCreate_PersistsExplicitFalseIsTruePositive(t *testing.T) {
	db, err := gorm.Open(
		postgres.New(postgres.Config{DSN: "host=127.0.0.1 port=1 user=x dbname=x sslmode=disable"}),
		&gorm.Config{DryRun: true, DisableAutomaticPing: true},
	)
	if err != nil {
		t.Fatalf("failed to open dry-run gorm db: %v", err)
	}

	t.Run("false_is_persisted_verbatim", func(t *testing.T) {
		s := Scenario{
			Title:          "Authorized Certificate Rotation",
			DomainID:       "domain1",
			InitialLogs:    []any{},
			IsTruePositive: false,
		}
		sql := db.ToSQL(func(tx *gorm.DB) *gorm.DB {
			return tx.Create(&s)
		})
		if !strings.Contains(sql, `"is_true_positive"`) {
			t.Fatalf("expected INSERT SQL to include is_true_positive column, got: %s", sql)
		}
		if !strings.Contains(sql, "false") || strings.Contains(sql, "VALUES ('Authorized Certificate Rotation','','domain1',3,'[]',NULL,NULL,true,") {
			t.Fatalf("expected INSERT SQL to persist false for is_true_positive, got: %s", sql)
		}
	})

	t.Run("true_is_persisted_verbatim", func(t *testing.T) {
		s := Scenario{
			Title:          "Rogue CA Issuance",
			DomainID:       "domain1",
			InitialLogs:    []any{},
			IsTruePositive: true,
		}
		sql := db.ToSQL(func(tx *gorm.DB) *gorm.DB {
			return tx.Create(&s)
		})
		if !strings.Contains(sql, `"is_true_positive"`) {
			t.Fatalf("expected INSERT SQL to include is_true_positive column, got: %s", sql)
		}
		if !strings.Contains(sql, "true") {
			t.Fatalf("expected INSERT SQL to persist true for is_true_positive, got: %s", sql)
		}
	})
}
