package services

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"cybersim/dto"
	"cybersim/models"
)

// Canonical learner progression stage identifiers.
const (
	LearnerStageNotStarted        = "not_started"
	LearnerStagePreTestDone       = "pre_test_done"
	LearnerStageTraining          = "training"
	LearnerStagePostTestDone      = "post_test_done"
	LearnerStageQuestionnaireDone = "questionnaire_done"
)

var validLearnerStages = map[string]bool{
	LearnerStageNotStarted:        true,
	LearnerStagePreTestDone:       true,
	LearnerStageTraining:          true,
	LearnerStagePostTestDone:      true,
	LearnerStageQuestionnaireDone: true,
}

var validLearnerSortColumns = map[string]bool{
	"created_at":                   true,
	"last_login":                   true,
	"nickname":                     true,
	"difficulty_level":             true,
	"selected_max_scenarios":       true,
	"completed_scenarios":          true,
	"pre_test_score":               true,
	"post_test_score":              true,
	"learning_gain":                true,
	"average_proficiency":          true,
	"total_simulation_elapsed_sec": true,
}

// AdminLearnersQueryInput captures raw query parameters from GET /api/admin/learners.
type AdminLearnersQueryInput struct {
	Search       string
	Level        string
	Stage        string
	MinScenarios string
	MaxScenarios string
	SortBy       string
	SortDir      string
	Page         string
	PageSize     string
}

// AdminLearnersQuery holds validated, normalized query options for listing learners.
type AdminLearnersQuery struct {
	Search       string
	Level        string
	Stage        string
	MinScenarios *int
	MaxScenarios *int
	SortBy       string
	SortDir      string
	Page         int
	PageSize     int
}

// DeriveLearnerStage computes the highest completed milestone in strict descending priority.
func DeriveLearnerStage(
	questionnaireSubmitted bool,
	hasCompletedPostTest bool,
	hasAnySimulation bool,
	hasCompletedPreTest bool,
) string {
	if questionnaireSubmitted {
		return LearnerStageQuestionnaireDone
	}
	if hasCompletedPostTest {
		return LearnerStagePostTestDone
	}
	if hasAnySimulation {
		return LearnerStageTraining
	}
	if hasCompletedPreTest {
		return LearnerStagePreTestDone
	}
	return LearnerStageNotStarted
}

// ParseAdminLearnersQuery validates and normalizes query parameters for /api/admin/learners.
func ParseAdminLearnersQuery(in AdminLearnersQueryInput) (*AdminLearnersQuery, error) {
	q := &AdminLearnersQuery{
		Search:   strings.TrimSpace(in.Search),
		Level:    strings.TrimSpace(strings.ToLower(in.Level)),
		Stage:    strings.TrimSpace(strings.ToLower(in.Stage)),
		SortBy:   strings.TrimSpace(strings.ToLower(in.SortBy)),
		SortDir:  strings.TrimSpace(strings.ToLower(in.SortDir)),
		Page:     1,
		PageSize: 20,
	}

	if q.Level != "" && !models.IsValidDifficultyLevel(q.Level) {
		return nil, fmt.Errorf("invalid level %q", in.Level)
	}
	if q.Stage != "" && !validLearnerStages[q.Stage] {
		return nil, fmt.Errorf("invalid stage %q", in.Stage)
	}

	if raw := strings.TrimSpace(in.MinScenarios); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 0 {
			return nil, fmt.Errorf("invalid min_scenarios %q", raw)
		}
		q.MinScenarios = &v
	}
	if raw := strings.TrimSpace(in.MaxScenarios); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 0 {
			return nil, fmt.Errorf("invalid max_scenarios %q", raw)
		}
		q.MaxScenarios = &v
	}
	if q.MinScenarios != nil && q.MaxScenarios != nil && *q.MinScenarios > *q.MaxScenarios {
		return nil, fmt.Errorf("min_scenarios (%d) cannot exceed max_scenarios (%d)", *q.MinScenarios, *q.MaxScenarios)
	}

	if q.SortBy == "" {
		q.SortBy = "created_at"
	} else if !validLearnerSortColumns[q.SortBy] {
		return nil, fmt.Errorf("invalid sort_by %q", in.SortBy)
	}

	if q.SortDir == "" {
		q.SortDir = "desc"
	} else if q.SortDir != "asc" && q.SortDir != "desc" {
		return nil, fmt.Errorf("invalid sort_dir %q", in.SortDir)
	}

	if raw := strings.TrimSpace(in.Page); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return nil, fmt.Errorf("invalid page %q", raw)
		}
		if v < 1 {
			v = 1
		}
		q.Page = v
	}

	if raw := strings.TrimSpace(in.PageSize); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return nil, fmt.Errorf("invalid page_size %q", raw)
		}
		if v < 1 {
			v = 1
		} else if v > 100 {
			v = 100
		}
		q.PageSize = v
	}

	return q, nil
}

// FilterAdminLearnerRows applies search, level, stage, and selected_max_scenarios filters.
func FilterAdminLearnerRows(rows []dto.AdminLearnerRowDTO, q *AdminLearnersQuery) []dto.AdminLearnerRowDTO {
	if q == nil {
		return append([]dto.AdminLearnerRowDTO(nil), rows...)
	}
	searchLower := strings.ToLower(q.Search)
	out := make([]dto.AdminLearnerRowDTO, 0, len(rows))
	for _, r := range rows {
		if searchLower != "" {
			if !strings.Contains(strings.ToLower(r.Nickname), searchLower) &&
				!strings.Contains(strings.ToLower(r.Email), searchLower) {
				continue
			}
		}
		if q.Level != "" {
			if r.DifficultyLevel == nil || *r.DifficultyLevel != q.Level {
				continue
			}
		}
		if q.Stage != "" && r.CurrentStage != q.Stage {
			continue
		}
		if q.MinScenarios != nil && r.SelectedMaxScenarios < *q.MinScenarios {
			continue
		}
		if q.MaxScenarios != nil && r.SelectedMaxScenarios > *q.MaxScenarios {
			continue
		}
		out = append(out, r)
	}
	return out
}

// SortAdminLearnerRows orders rows in-place with NULLS LAST for all nullable columns
// and deterministic created_at DESC, user_id ASC tie-breaking.
func SortAdminLearnerRows(rows []dto.AdminLearnerRowDTO, sortBy, sortDir string) {
	desc := strings.ToLower(sortDir) != "asc"
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		cmp, handled := compareAdminLearnerField(a, b, sortBy, desc)
		if handled && cmp != 0 {
			return cmp < 0
		}
		if !a.CreatedAt.Equal(b.CreatedAt) {
			return a.CreatedAt.After(b.CreatedAt)
		}
		return a.UserID < b.UserID
	})
}

func compareAdminLearnerField(a, b dto.AdminLearnerRowDTO, sortBy string, desc bool) (int, bool) {
	switch sortBy {
	case "created_at":
		return compareTime(a.CreatedAt, b.CreatedAt, desc), true
	case "last_login":
		return compareNullableTime(a.LastLogin, b.LastLogin, desc), true
	case "nickname":
		c := strings.Compare(strings.ToLower(a.Nickname), strings.ToLower(b.Nickname))
		if desc {
			c = -c
		}
		return c, true
	case "difficulty_level":
		return compareNullableString(a.DifficultyLevel, b.DifficultyLevel, desc), true
	case "selected_max_scenarios":
		return compareInt(a.SelectedMaxScenarios, b.SelectedMaxScenarios, desc), true
	case "completed_scenarios":
		return compareInt(a.CompletedScenarios, b.CompletedScenarios, desc), true
	case "pre_test_score":
		return compareNullableFloat(a.PreTestScore, b.PreTestScore, desc), true
	case "post_test_score":
		return compareNullableFloat(a.PostTestScore, b.PostTestScore, desc), true
	case "learning_gain":
		return compareNullableFloat(a.LearningGain, b.LearningGain, desc), true
	case "average_proficiency":
		return compareNullableFloat(a.AverageProficiency, b.AverageProficiency, desc), true
	case "total_simulation_elapsed_sec":
		return compareInt(a.TotalSimulationElapsedSec, b.TotalSimulationElapsedSec, desc), true
	default:
		return 0, false
	}
}

func compareInt(a, b int, desc bool) int {
	if a == b {
		return 0
	}
	if desc {
		if a > b {
			return -1
		}
		return 1
	}
	if a < b {
		return -1
	}
	return 1
}

func compareTime(a, b time.Time, desc bool) int {
	if a.Equal(b) {
		return 0
	}
	if desc {
		if a.After(b) {
			return -1
		}
		return 1
	}
	if a.Before(b) {
		return -1
	}
	return 1
}

func compareNullableTime(a, b *time.Time, desc bool) int {
	if a == nil && b == nil {
		return 0
	}
	if a == nil {
		return 1 // NULLS LAST
	}
	if b == nil {
		return -1
	}
	return compareTime(*a, *b, desc)
}

func compareNullableFloat(a, b *float64, desc bool) int {
	if a == nil && b == nil {
		return 0
	}
	if a == nil {
		return 1 // NULLS LAST
	}
	if b == nil {
		return -1
	}
	if *a == *b {
		return 0
	}
	if desc {
		if *a > *b {
			return -1
		}
		return 1
	}
	if *a < *b {
		return -1
	}
	return 1
}

func compareNullableString(a, b *string, desc bool) int {
	if a == nil && b == nil {
		return 0
	}
	if a == nil {
		return 1 // NULLS LAST
	}
	if b == nil {
		return -1
	}
	c := strings.Compare(strings.ToLower(*a), strings.ToLower(*b))
	if desc {
		c = -c
	}
	return c
}

// ComputeAdminLearnerSummary aggregates cohort KPIs across the full filtered slice.
func ComputeAdminLearnerSummary(allRows, filteredRows []dto.AdminLearnerRowDTO) dto.AdminLearnerSummaryDTO {
	summary := dto.AdminLearnerSummaryDTO{
		TotalLearners: len(allRows),
		FilteredCount: len(filteredRows),
	}
	if len(filteredRows) == 0 {
		return summary
	}

	var gainSum float64
	var gainCount int
	var completedSum int

	for _, r := range filteredRows {
		completedSum += r.CompletedScenarios
		if r.LearningGain != nil {
			gainSum += *r.LearningGain
			gainCount++
		}
	}

	summary.LearningGainSampleSize = gainCount
	if gainCount > 0 {
		avgGain := RoundExamScore(gainSum / float64(gainCount))
		summary.AvgLearningGain = &avgGain
	}
	summary.AvgCompletedScenarios = RoundExamScore(float64(completedSum) / float64(len(filteredRows)))
	return summary
}

// ParseScenarioTPFPVerdict extracts tp_fp_correct from simulation_sessions.skill_gap
// and maps it against scenarios.is_true_positive into a canonical verdict key.
func ParseScenarioTPFPVerdict(skillGap any, expectedIsTruePositive bool) (*bool, string) {
	if skillGap == nil {
		return nil, ""
	}
	var payload struct {
		TpFpCorrect *bool `json:"tp_fp_correct"`
	}
	switch v := skillGap.(type) {
	case string:
		if strings.TrimSpace(v) == "" {
			return nil, ""
		}
		if err := json.Unmarshal([]byte(v), &payload); err != nil {
			return nil, ""
		}
	case []byte:
		if len(v) == 0 {
			return nil, ""
		}
		if err := json.Unmarshal(v, &payload); err != nil {
			return nil, ""
		}
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return nil, ""
		}
		if err := json.Unmarshal(b, &payload); err != nil {
			return nil, ""
		}
	}

	if payload.TpFpCorrect == nil {
		return nil, ""
	}
	if *payload.TpFpCorrect {
		if expectedIsTruePositive {
			return payload.TpFpCorrect, "correct_tp"
		}
		return payload.TpFpCorrect, "correct_fp"
	}
	if expectedIsTruePositive {
		return payload.TpFpCorrect, "incorrect_expected_tp"
	}
	return payload.TpFpCorrect, "incorrect_expected_fp"
}

// ExtractScenarioThaiTitle returns the Thai title from scenario translations JSONB.
func ExtractScenarioThaiTitle(translations any) string {
	return extractThaiTitle(translations)
}

var adminLearnerCSVHeaders = []string{
	"participant_code",
	"nickname",
	"email_verified",
	"difficulty_level",
	"selected_max_scenarios",
	"completed_scenarios",
	"current_stage",
	"post_test_unlock_reason",
	"questionnaire_submitted",
	"pre_score",
	"post_score",
	"learning_gain",
	"average_proficiency",
	"total_simulation_elapsed_sec",
	"pre_domain1",
	"pre_domain2",
	"pre_domain3",
	"pre_domain4",
	"pre_domain5",
	"current_domain1",
	"current_domain2",
	"current_domain3",
	"current_domain4",
	"current_domain5",
	"post_domain1",
	"post_domain2",
	"post_domain3",
	"post_domain4",
	"post_domain5",
	"created_at",
	"last_login",
}

// BuildAdminLearnerCSV serializes pseudonymized learner research rows into a UTF-8 BOM
// RFC 4180 CSV with formula neutralization and empty strings for nil values.
func BuildAdminLearnerCSV(items []dto.AdminLearnerExportItemDTO) ([]byte, error) {
	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF})

	w := csv.NewWriter(&buf)
	if err := w.Write(adminLearnerCSVHeaders); err != nil {
		return nil, err
	}

	fmtOptStr := func(s *string) string {
		if s == nil {
			return ""
		}
		return *s
	}
	fmtOptFloat := func(f *float64) string {
		if f == nil {
			return ""
		}
		return fmt.Sprintf("%.2f", *f)
	}
	fmtOptTime := func(t *time.Time) string {
		if t == nil {
			return ""
		}
		return t.UTC().Format(time.RFC3339)
	}

	for _, it := range items {
		record := []string{
			it.ParticipantCode,
			NeutralizeCSVFormula(it.Nickname),
			strconv.FormatBool(it.EmailVerified),
			fmtOptStr(it.DifficultyLevel),
			strconv.Itoa(it.SelectedMaxScenarios),
			strconv.Itoa(it.CompletedScenarios),
			it.CurrentStage,
			fmtOptStr(it.PostTestUnlockReason),
			strconv.FormatBool(it.QuestionnaireSubmitted),
			fmtOptFloat(it.PreScore),
			fmtOptFloat(it.PostScore),
			fmtOptFloat(it.LearningGain),
			fmtOptFloat(it.AverageProficiency),
			strconv.Itoa(it.TotalSimulationElapsedSec),
			fmtOptFloat(it.PreDomain1),
			fmtOptFloat(it.PreDomain2),
			fmtOptFloat(it.PreDomain3),
			fmtOptFloat(it.PreDomain4),
			fmtOptFloat(it.PreDomain5),
			fmtOptFloat(it.CurrentDomain1),
			fmtOptFloat(it.CurrentDomain2),
			fmtOptFloat(it.CurrentDomain3),
			fmtOptFloat(it.CurrentDomain4),
			fmtOptFloat(it.CurrentDomain5),
			fmtOptFloat(it.PostDomain1),
			fmtOptFloat(it.PostDomain2),
			fmtOptFloat(it.PostDomain3),
			fmtOptFloat(it.PostDomain4),
			fmtOptFloat(it.PostDomain5),
			it.CreatedAt.UTC().Format(time.RFC3339),
			fmtOptTime(it.LastLogin),
		}
		if err := w.Write(record); err != nil {
			return nil, err
		}
	}

	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
