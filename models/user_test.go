package models

import (
	"fmt"
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestUserCreate_PersistsExplicitIsActive(t *testing.T) {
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
			u := User{
				Email:        tc.name + "@soc.local",
				Nickname:     tc.name,
				PasswordHash: "hashed",
				IsActive:     tc.isActive,
			}
			sql := db.ToSQL(func(tx *gorm.DB) *gorm.DB {
				return tx.Create(&u)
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

func insertColumnValue(t *testing.T, sql, col string) string {
	t.Helper()
	colsStart := strings.Index(sql, "(")
	colsEnd := strings.Index(sql, ") VALUES (")
	if colsStart == -1 || colsEnd == -1 {
		t.Fatalf("unexpected INSERT SQL format: %s", sql)
	}
	cols := strings.Split(sql[colsStart+1:colsEnd], ",")
	valsStart := colsEnd + len(") VALUES (")
	valsEnd := strings.Index(sql[valsStart:], ")")
	if valsEnd == -1 {
		t.Fatalf("unexpected VALUES format: %s", sql)
	}
	vals := strings.Split(sql[valsStart:valsStart+valsEnd], ",")
	if len(cols) != len(vals) {
		t.Fatalf("column/value count mismatch (%d vs %d) in SQL: %s", len(cols), len(vals), sql)
	}
	target := `"` + col + `"`
	for i, c := range cols {
		if strings.TrimSpace(c) == target {
			return strings.TrimSpace(vals[i])
		}
	}
	t.Fatalf("column %s not found in SQL: %s", target, sql)
	return ""
}
