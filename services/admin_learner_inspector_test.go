package services

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"
	"time"

	"cybersim/dto"
)

func f64Ptr(v float64) *float64 {
	return &v
}

func TestDeriveLearnerStage(t *testing.T) {
	cases := []struct {
		name                   string
		questionnaireSubmitted bool
		hasCompletedPostTest   bool
		hasAnySimulation       bool
		hasCompletedPreTest    bool
		want                   string
	}{
		{
			name:                   "questionnaire_done wins over everything",
			questionnaireSubmitted: true,
			hasCompletedPostTest:   true,
			hasAnySimulation:       true,
			hasCompletedPreTest:    true,
			want:                   "questionnaire_done",
		},
		{
			name:                 "post_test_done when no questionnaire yet",
			hasCompletedPostTest: true,
			hasAnySimulation:     true,
			hasCompletedPreTest:  true,
			want:                 "post_test_done",
		},
		{
			name:                "training when at least one simulation exists",
			hasAnySimulation:    true,
			hasCompletedPreTest: true,
			want:                "training",
		},
		{
			name:                "pre_test_done when pre completed and 0 simulations",
			hasCompletedPreTest: true,
			want:                "pre_test_done",
		},
		{
			name: "not_started when nothing completed",
			want: "not_started",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := DeriveLearnerStage(
				tc.questionnaireSubmitted,
				tc.hasCompletedPostTest,
				tc.hasAnySimulation,
				tc.hasCompletedPreTest,
			)
			if got != tc.want {
				t.Fatalf("DeriveLearnerStage() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestParseAdminLearnersQuery(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		q, err := ParseAdminLearnersQuery(AdminLearnersQueryInput{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if q.SortBy != "created_at" || q.SortDir != "desc" || q.Page != 1 || q.PageSize != 20 {
			t.Fatalf("unexpected defaults: %+v", q)
		}
	})

	t.Run("rejects invalid enum and inverted scenario range", func(t *testing.T) {
		invalidInputs := []AdminLearnersQueryInput{
			{Level: "expert"},
			{Stage: "unknown"},
			{SortBy: "password_hash"},
			{SortDir: "sideways"},
			{MinScenarios: "12", MaxScenarios: "5"},
			{MinScenarios: "-1"},
			{MinScenarios: "abc"},
		}
		for _, in := range invalidInputs {
			if _, err := ParseAdminLearnersQuery(in); err == nil {
				t.Fatalf("expected validation error for input %+v", in)
			}
		}
	})

	t.Run("clamps page_size to 1..100 and page >= 1", func(t *testing.T) {
		q, err := ParseAdminLearnersQuery(AdminLearnersQueryInput{
			Page:     "0",
			PageSize: "500",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if q.Page != 1 || q.PageSize != 100 {
			t.Fatalf("got page=%d page_size=%d, want 1 and 100", q.Page, q.PageSize)
		}
	})
}

func TestSortAdminLearnerRows_NullsAlwaysLast(t *testing.T) {
	t0 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	t1 := t0.Add(time.Hour)
	t2 := t0.Add(2 * time.Hour)

	rows := []dto.AdminLearnerRowDTO{
		{UserID: "u-nil", Nickname: "nil_gain", CreatedAt: t2, LearningGain: nil},
		{UserID: "u-low", Nickname: "low_gain", CreatedAt: t0, LearningGain: f64Ptr(5.0)},
		{UserID: "u-high", Nickname: "high_gain", CreatedAt: t1, LearningGain: f64Ptr(25.5)},
	}

	SortAdminLearnerRows(rows, "learning_gain", "asc")
	if rows[0].UserID != "u-low" || rows[1].UserID != "u-high" || rows[2].UserID != "u-nil" {
		t.Fatalf("asc order wrong (null must be last): %v, %v, %v", rows[0].UserID, rows[1].UserID, rows[2].UserID)
	}

	SortAdminLearnerRows(rows, "learning_gain", "desc")
	if rows[0].UserID != "u-high" || rows[1].UserID != "u-low" || rows[2].UserID != "u-nil" {
		t.Fatalf("desc order wrong (null must be last): %v, %v, %v", rows[0].UserID, rows[1].UserID, rows[2].UserID)
	}
}

func TestComputeAdminLearnerSummary(t *testing.T) {
	all := []dto.AdminLearnerRowDTO{
		{UserID: "1", CompletedScenarios: 10, LearningGain: f64Ptr(20.0)},
		{UserID: "2", CompletedScenarios: 4, LearningGain: f64Ptr(10.0)},
		{UserID: "3", CompletedScenarios: 2, LearningGain: nil},
		{UserID: "4", CompletedScenarios: 0, LearningGain: nil},
	}
	filtered := all[:3]

	summary := ComputeAdminLearnerSummary(all, filtered)
	if summary.TotalLearners != 4 || summary.FilteredCount != 3 {
		t.Fatalf("counts mismatch: %+v", summary)
	}
	if summary.LearningGainSampleSize != 2 || summary.AvgLearningGain == nil || *summary.AvgLearningGain != 15.0 {
		t.Fatalf("avg learning gain mismatch: %+v", summary)
	}
	if summary.AvgCompletedScenarios != 5.33 {
		t.Fatalf("avg completed scenarios = %v, want 5.33", summary.AvgCompletedScenarios)
	}

	emptySummary := ComputeAdminLearnerSummary(all, nil)
	if emptySummary.AvgLearningGain != nil || emptySummary.AvgCompletedScenarios != 0 {
		t.Fatalf("expected nil avg learning gain and 0 avg scenarios for empty filter, got %+v", emptySummary)
	}
}

func TestParseScenarioTPFPVerdict(t *testing.T) {
	cases := []struct {
		name        string
		skillGap    any
		expectedTP  bool
		wantCorrect *bool
		wantVerdict string
	}{
		{
			name:        "correct true positive",
			skillGap:    map[string]any{"tp_fp_correct": true},
			expectedTP:  true,
			wantCorrect: boolPtr(true),
			wantVerdict: "correct_tp",
		},
		{
			name:        "correct false positive",
			skillGap:    `{"tp_fp_correct": true}`,
			expectedTP:  false,
			wantCorrect: boolPtr(true),
			wantVerdict: "correct_fp",
		},
		{
			name:        "incorrect expected true positive",
			skillGap:    map[string]any{"tp_fp_correct": false},
			expectedTP:  true,
			wantCorrect: boolPtr(false),
			wantVerdict: "incorrect_expected_tp",
		},
		{
			name:        "incorrect expected false positive",
			skillGap:    map[string]any{"tp_fp_correct": false},
			expectedTP:  false,
			wantCorrect: boolPtr(false),
			wantVerdict: "incorrect_expected_fp",
		},
		{
			name:        "missing legacy field falls back to nil and empty",
			skillGap:    map[string]any{"total_score": 80},
			expectedTP:  true,
			wantCorrect: nil,
			wantVerdict: "",
		},
		{
			name:        "nil skill gap falls back cleanly",
			skillGap:    nil,
			expectedTP:  false,
			wantCorrect: nil,
			wantVerdict: "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotCorrect, gotVerdict := ParseScenarioTPFPVerdict(tc.skillGap, tc.expectedTP)
			if tc.wantCorrect == nil && gotCorrect != nil {
				t.Fatalf("gotCorrect = %v, want nil", *gotCorrect)
			}
			if tc.wantCorrect != nil && (gotCorrect == nil || *gotCorrect != *tc.wantCorrect) {
				t.Fatalf("gotCorrect = %v, want %v", gotCorrect, *tc.wantCorrect)
			}
			if gotVerdict != tc.wantVerdict {
				t.Fatalf("gotVerdict = %q, want %q", gotVerdict, tc.wantVerdict)
			}
		})
	}
}

func boolPtr(v bool) *bool {
	return &v
}

func TestBuildAdminLearnerCSV(t *testing.T) {
	t0 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	adv := "advanced"
	zero := 0.0

	items := []dto.AdminLearnerExportItemDTO{
		{
			ParticipantCode:           "P-11111111",
			Nickname:                  "=CMD()",
			EmailVerified:             true,
			DifficultyLevel:           &adv,
			SelectedMaxScenarios:      10,
			CompletedScenarios:        2,
			CurrentStage:              "training",
			QuestionnaireSubmitted:    false,
			PreScore:                  &zero,
			PostScore:                 nil,
			LearningGain:              nil,
			AverageProficiency:        nil,
			TotalSimulationElapsedSec: 420,
			PreDomain1:                &zero,
			CreatedAt:                 t0,
			LastLogin:                 nil,
		},
	}

	raw, err := BuildAdminLearnerCSV(items)
	if err != nil {
		t.Fatalf("BuildAdminLearnerCSV error: %v", err)
	}
	bom := []byte{0xEF, 0xBB, 0xBF}
	if !bytes.HasPrefix(raw, bom) {
		t.Fatalf("expected UTF-8 BOM prefix")
	}

	records, err := csv.NewReader(bytes.NewReader(raw[len(bom):])).ReadAll()
	if err != nil {
		t.Fatalf("parse CSV: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("expected 2 rows (header + 1 item), got %d", len(records))
	}
	if len(records[0]) != 31 {
		t.Fatalf("expected 31 columns, got %d", len(records[0]))
	}
	for _, h := range records[0] {
		if h == "email" {
			t.Fatalf("email PII column must be omitted from export")
		}
	}

	row := records[1]
	if row[0] != "P-11111111" {
		t.Fatalf("participant_code = %q", row[0])
	}
	if !strings.HasPrefix(row[1], "'") {
		t.Fatalf("expected formula neutralization on nickname, got %q", row[1])
	}
	if row[9] != "0.00" {
		t.Fatalf("expected pre_score=0.00 for explicit 0, got %q", row[9])
	}
	if row[10] != "" || row[11] != "" || row[24] != "" {
		t.Fatalf("expected empty string for nil post_score/learning_gain/post_domain1, got %q / %q / %q", row[10], row[11], row[24])
	}
}
