package controllers

import (
	"encoding/json"
	"strings"
	"testing"

	"cybersim/dto"
)

func TestQuestionCitationAntiLeakAndPostSubmissionSerialization(t *testing.T) {
	// 1. Active exam QuestionDTO must never carry source_ref or source_url fields.
	activeQ := dto.QuestionDTO{
		QuestionID:   "q-active-1",
		DomainID:     "domain1",
		Type:         "multiple_choice",
		QuestionText: "What does MFA require?",
		Options:      map[string]string{"A": "Two factors", "B": "One factor"},
	}
	activeBytes, err := json.Marshal(activeQ)
	if err != nil {
		t.Fatalf("failed to marshal QuestionDTO: %v", err)
	}
	activeJSON := string(activeBytes)
	if strings.Contains(activeJSON, "source_ref") || strings.Contains(activeJSON, "source_url") {
		t.Fatalf("QuestionDTO must never expose source_ref or source_url pre-submission, got: %s", activeJSON)
	}

	// 2. Post-submission DetailedExamResultDTO includes both source_ref and source_url for web-cited items.
	ref := "[R11] CISA Secure Our World — Turn On Multifactor Authentication"
	url := "https://www.cisa.gov/secure-our-world/turn-mfa"
	reviewItem := dto.DetailedExamResultDTO{
		QuestionID:    "q-rev-1",
		DomainID:      "domain1",
		CorrectAnswer: "A",
		Explanation:   "Correct Answer: A.",
		SourceRef:     &ref,
		SourceURL:     &url,
	}
	revBytes, err := json.Marshal(reviewItem)
	if err != nil {
		t.Fatalf("failed to marshal DetailedExamResultDTO: %v", err)
	}
	revJSON := string(revBytes)
	if !strings.Contains(revJSON, `"source_ref"`) || !strings.Contains(revJSON, `"source_url"`) {
		t.Fatalf("DetailedExamResultDTO should include source_ref and source_url, got: %s", revJSON)
	}

	// 3. Legacy [R1] book item omits source_url when nil.
	legacyRef := "[R1] CompTIA Security+ SY0-701 Practice Tests (Gorgotsias, 2024)"
	legacyItem := dto.DetailedExamResultDTO{
		QuestionID:    "q-legacy-1",
		DomainID:      "domain1",
		CorrectAnswer: "B",
		SourceRef:     &legacyRef,
		SourceURL:     nil,
	}
	legacyBytes, err := json.Marshal(legacyItem)
	if err != nil {
		t.Fatalf("failed to marshal legacy DetailedExamResultDTO: %v", err)
	}
	legacyJSON := string(legacyBytes)
	if !strings.Contains(legacyJSON, `"source_ref"`) || strings.Contains(legacyJSON, `"source_url"`) {
		t.Fatalf("Legacy [R1] item should include source_ref and omit nil source_url, got: %s", legacyJSON)
	}

	// 4. Unattempted LearnSubtopicSampleQuestionDTO omits source_ref/source_url; attempted includes them.
	unattempted := dto.LearnSubtopicSampleQuestionDTO{
		QuestionID:   "q-sample-1",
		OrderIndex:   1,
		QuestionText: "Sample stem",
		Options:      map[string]string{"A": "Yes"},
	}
	uBytes, _ := json.Marshal(unattempted)
	if strings.Contains(string(uBytes), "source_ref") || strings.Contains(string(uBytes), "source_url") {
		t.Fatalf("Unattempted sample question must omit source_ref/source_url, got: %s", string(uBytes))
	}

	ans := "A"
	attempted := unattempted
	attempted.SubmittedAnswer = &ans
	attempted.SourceRef = &ref
	attempted.SourceURL = &url
	aBytes, _ := json.Marshal(attempted)
	if !strings.Contains(string(aBytes), `"source_ref"`) || !strings.Contains(string(aBytes), `"source_url"`) {
		t.Fatalf("Attempted sample question must include source_ref/source_url, got: %s", string(aBytes))
	}
}
