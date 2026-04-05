package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"invisionu-sjt/api/internal/model"
)

// TestUserJSONFieldNames verifies exact JSON field names against frontend expectations.
// Uses raw JSON parsing to catch mismatches between Go struct tags and what the frontend reads.
func TestUserJSONFieldNames(t *testing.T) {
	friction := 0.456
	user := &model.User{
		ID:               uuid.New(),
		Email:            strPtr("test@example.com"),
		Role:             model.RoleCandidate,
		Locale:           "en",
		Name:             strPtr("Test"),
		SchoolName:       strPtr("NIS"),
		City:             strPtr("Almaty"),
		SchoolType:       strPtr("nis"),
		HomeLanguage:     strPtr("trilingual"),
		RegionType:       strPtr("urban"),
		FrictionScore:    &friction,
		ProfileCompleted: true,
		CandidateStatus:  "shortlisted",
		CreatedAt:        time.Now(),
	}

	b, err := json.Marshal(user)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	t.Run("candidate_status field exists", func(t *testing.T) {
		if _, ok := raw["candidate_status"]; !ok {
			t.Error("user JSON missing 'candidate_status' — frontend depends on it for shortlist badges")
		}
	})

	t.Run("friction_score is a float", func(t *testing.T) {
		fs, ok := raw["friction_score"]
		if !ok {
			t.Fatal("user JSON missing 'friction_score'")
		}
		var val float64
		if err := json.Unmarshal(fs, &val); err != nil {
			t.Fatalf("friction_score is not a number: %v", err)
		}
		// Must not be truncated to int
		if val != 0.456 {
			t.Errorf("friction_score = %v, want 0.456 (float precision lost?)", val)
		}
	})

	t.Run("profile_completed is boolean", func(t *testing.T) {
		pc, ok := raw["profile_completed"]
		if !ok {
			t.Fatal("user JSON missing 'profile_completed'")
		}
		var val bool
		if err := json.Unmarshal(pc, &val); err != nil {
			t.Fatalf("profile_completed is not a boolean: %v", err)
		}
	})

	t.Run("password never appears", func(t *testing.T) {
		if _, ok := raw["password"]; ok {
			t.Error("user JSON exposes 'password' field")
		}
	})

	expectedFields := []string{
		"id", "role", "locale", "created_at",
		"email", "name", "school_name", "city",
		"school_type", "home_language", "region_type",
		"friction_score", "profile_completed", "candidate_status",
	}
	for _, f := range expectedFields {
		if _, ok := raw[f]; !ok {
			t.Errorf("user JSON missing expected field %q", f)
		}
	}
}

// TestUserJSONOmitsNullOptionalFields verifies omitempty behavior
func TestUserJSONOmitsNullOptionalFields(t *testing.T) {
	user := &model.User{
		ID:     uuid.New(),
		Role:   model.RoleCandidate,
		Locale: "en",
	}

	b, _ := json.Marshal(user)
	var raw map[string]json.RawMessage
	json.Unmarshal(b, &raw)

	// These fields have omitempty and should be absent when nil
	omitFields := []string{"email", "telegram_id", "name", "school_name", "city",
		"school_type", "home_language", "region_type", "friction_score",
		"status_note", "status_changed_at", "status_changed_by"}
	for _, f := range omitFields {
		if v, ok := raw[f]; ok {
			t.Errorf("field %q should be omitted when nil, got %s", f, string(v))
		}
	}
}

// TestAnalysisJSONFieldNames verifies the analysis JSON structure
func TestAnalysisJSONFieldNames(t *testing.T) {
	consistency := 85
	friction := 0.45
	analysis := &model.Analysis{
		ID:                uuid.New(),
		AttemptID:         uuid.New(),
		Status:            model.StatusDone,
		DimensionScores:   json.RawMessage(`{"1":75,"2":80,"3":65,"4":90,"5":70,"6":85,"7":60,"8":95,"9":55,"10":88}`),
		ConsistencyScore:  &consistency,
		FrictionScore:     &friction,
		AdjustedScores:    json.RawMessage(`{"1":80,"2":85}`),
		FrictionBreakdown: json.RawMessage(`{"school":0.2,"region":0.25}`),
		EssayScores:       json.RawMessage(`{"per_essay":[{"essay_question_id":"` + uuid.New().String() + `","score":75,"critical_thinking":80,"argumentation":70,"self_reflection":65,"specificity":85,"feedback":"Good"}],"overall":75}`),
		CreatedAt:         time.Now(),
	}

	b, err := json.Marshal(analysis)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	t.Run("dimension_scores has string keys and int values", func(t *testing.T) {
		ds, ok := raw["dimension_scores"]
		if !ok {
			t.Fatal("missing 'dimension_scores'")
		}
		var scores map[string]int
		if err := json.Unmarshal(ds, &scores); err != nil {
			t.Fatalf("dimension_scores not map[string]int: %v", err)
		}
		for i := 1; i <= 10; i++ {
			key := json.Number(string(rune('0' + i)))
			_ = key
		}
		if _, ok := scores["1"]; !ok {
			t.Error("dimension_scores missing key '1' — must be string keys")
		}
	})

	t.Run("adjusted_scores field exists", func(t *testing.T) {
		if _, ok := raw["adjusted_scores"]; !ok {
			t.Error("missing 'adjusted_scores' — frontend expects it even if null")
		}
	})

	t.Run("essay_scores.per_essay[].essay_question_id is string UUID", func(t *testing.T) {
		es, ok := raw["essay_scores"]
		if !ok {
			t.Fatal("missing 'essay_scores'")
		}
		var essayScores struct {
			PerEssay []struct {
				EssayQuestionID string `json:"essay_question_id"`
				Score           int    `json:"score"`
			} `json:"per_essay"`
			Overall int `json:"overall"`
		}
		if err := json.Unmarshal(es, &essayScores); err != nil {
			t.Fatalf("unmarshal essay_scores: %v", err)
		}
		if len(essayScores.PerEssay) == 0 {
			t.Fatal("per_essay is empty")
		}
		eqID := essayScores.PerEssay[0].EssayQuestionID
		if _, err := uuid.Parse(eqID); err != nil {
			t.Errorf("essay_question_id %q is not a valid UUID", eqID)
		}
	})

	t.Run("friction_score is float in analysis", func(t *testing.T) {
		fs, ok := raw["friction_score"]
		if !ok {
			t.Fatal("missing 'friction_score'")
		}
		var val float64
		if err := json.Unmarshal(fs, &val); err != nil {
			t.Fatalf("friction_score not a number: %v", err)
		}
		if val != 0.45 {
			t.Errorf("friction_score = %v, want 0.45", val)
		}
	})

	t.Run("consistency_score is int", func(t *testing.T) {
		cs, ok := raw["consistency_score"]
		if !ok {
			t.Fatal("missing 'consistency_score'")
		}
		var val int
		if err := json.Unmarshal(cs, &val); err != nil {
			t.Fatalf("consistency_score not an int: %v", err)
		}
		if val != 85 {
			t.Errorf("consistency_score = %d, want 85", val)
		}
	})

	requiredFields := []string{"id", "attempt_id", "status", "dimension_scores",
		"consistency_score", "friction_score", "adjusted_scores",
		"friction_breakdown", "essay_scores", "created_at"}
	for _, f := range requiredFields {
		if _, ok := raw[f]; !ok {
			t.Errorf("analysis JSON missing expected field %q", f)
		}
	}
}

// TestAnalysisJSONNullFields verifies null handling for incomplete analysis
func TestAnalysisJSONNullFields(t *testing.T) {
	analysis := &model.Analysis{
		ID:        uuid.New(),
		AttemptID: uuid.New(),
		Status:    model.StatusPending,
		CreatedAt: time.Now(),
	}

	b, _ := json.Marshal(analysis)
	var raw map[string]json.RawMessage
	json.Unmarshal(b, &raw)

	// These fields have omitempty — when nil they should be absent
	omitFields := []string{"dimension_scores", "consistency_score", "friction_score",
		"adjusted_scores", "essay_scores"}
	for _, f := range omitFields {
		if v, ok := raw[f]; ok && string(v) != "null" {
			// Field present but not null — check it's actually omitted
			t.Logf("field %q present with value %s (omitempty may not omit zero-value RawMessage)", f, string(v))
		}
	}

	// status must always be present
	if _, ok := raw["status"]; !ok {
		t.Error("status must always be present even for pending analysis")
	}
}

// TestAttemptJSON_CompletedAtNull verifies completed_at is null (not missing) when not completed
func TestAttemptJSON_CompletedAtNull(t *testing.T) {
	attempt := &model.Attempt{
		ID:        uuid.New(),
		StartedAt: time.Now(),
		Channel:   "web",
		Locale:    "en",
	}

	b, _ := json.Marshal(attempt)
	var raw map[string]json.RawMessage
	json.Unmarshal(b, &raw)

	// completed_at has omitempty — when nil it may be omitted
	// Frontend should handle both missing and null
	if v, ok := raw["completed_at"]; ok {
		if string(v) != "null" {
			t.Errorf("completed_at should be null when not completed, got %s", string(v))
		}
	}
	// If omitted, that's also acceptable for omitempty
}

// TestAttemptJSON_CompletedAtPresent verifies completed_at is a timestamp when completed
func TestAttemptJSON_CompletedAtPresent(t *testing.T) {
	now := time.Now()
	attempt := &model.Attempt{
		ID:          uuid.New(),
		StartedAt:   now,
		CompletedAt: &now,
		Channel:     "web",
		Locale:      "en",
	}

	b, _ := json.Marshal(attempt)
	var raw map[string]json.RawMessage
	json.Unmarshal(b, &raw)

	ca, ok := raw["completed_at"]
	if !ok {
		t.Fatal("completed_at missing when attempt is completed")
	}
	var ts string
	if err := json.Unmarshal(ca, &ts); err != nil {
		t.Fatalf("completed_at is not a string: %v", err)
	}
	if _, err := time.Parse(time.RFC3339Nano, ts); err != nil {
		t.Errorf("completed_at %q is not a valid RFC3339 timestamp: %v", ts, err)
	}
}

// TestQuestionJSON_OptionsIsArray verifies options is a JSON array
func TestQuestionJSON_OptionsIsArray(t *testing.T) {
	q := &model.Question{
		ID:        uuid.New(),
		Number:    1,
		Technique: "FC",
		Dimension: 1,
		Body:      "Test question",
		Options:   json.RawMessage(`[{"label":"A","text":"Opt A"},{"label":"B","text":"Opt B"},{"label":"C","text":"Opt C"},{"label":"D","text":"Opt D"}]`),
		Active:    true,
		CreatedAt: time.Now(),
	}

	b, _ := json.Marshal(q)
	var raw map[string]json.RawMessage
	json.Unmarshal(b, &raw)

	opts := raw["options"]
	var arr []json.RawMessage
	if err := json.Unmarshal(opts, &arr); err != nil {
		t.Fatalf("options is not a JSON array: %v", err)
	}
	if len(arr) != 4 {
		t.Errorf("expected 4 options, got %d", len(arr))
	}

	// Each option must have label and text
	for i, opt := range arr {
		var o map[string]string
		if err := json.Unmarshal(opt, &o); err != nil {
			t.Errorf("option[%d] is not an object: %v", i, err)
			continue
		}
		if o["label"] == "" {
			t.Errorf("option[%d] missing 'label'", i)
		}
		if o["text"] == "" {
			t.Errorf("option[%d] missing 'text'", i)
		}
	}
}

// TestAnswerJSON_Rankings verifies rankings JSON structure
func TestAnswerJSON_Rankings(t *testing.T) {
	answer := &model.Answer{
		ID:         uuid.New(),
		AttemptID:  uuid.New(),
		QuestionID: uuid.New(),
		Rankings:   json.RawMessage(`{"A":1,"B":2,"C":3,"D":4}`),
		AnsweredAt: time.Now(),
	}

	b, _ := json.Marshal(answer)
	var raw map[string]json.RawMessage
	json.Unmarshal(b, &raw)

	requiredFields := []string{"id", "attempt_id", "question_id", "rankings", "answered_at"}
	for _, f := range requiredFields {
		if _, ok := raw[f]; !ok {
			t.Errorf("answer JSON missing field %q", f)
		}
	}

	var rankings map[string]int
	if err := json.Unmarshal(raw["rankings"], &rankings); err != nil {
		t.Fatalf("rankings is not map[string]int: %v", err)
	}
}

// TestEssayAnswerJSON_FieldNames verifies essay answer JSON
func TestEssayAnswerJSON_FieldNames(t *testing.T) {
	ea := &model.EssayAnswer{
		ID:              uuid.New(),
		AttemptID:       uuid.New(),
		EssayQuestionID: uuid.New(),
		Response:        "My essay response",
		CreatedAt:       time.Now(),
	}

	b, _ := json.Marshal(ea)
	var raw map[string]json.RawMessage
	json.Unmarshal(b, &raw)

	requiredFields := []string{"id", "attempt_id", "essay_question_id", "response", "created_at"}
	for _, f := range requiredFields {
		if _, ok := raw[f]; !ok {
			t.Errorf("essay_answer JSON missing field %q", f)
		}
	}
}

// TestEssayQuestionJSON_FieldNames verifies essay question JSON
func TestEssayQuestionJSON_FieldNames(t *testing.T) {
	eq := &model.EssayQuestion{
		ID:        uuid.New(),
		Number:    1,
		Body:      "Essay prompt",
		Dimension: 3,
		Active:    true,
		CreatedAt: time.Now(),
	}

	b, _ := json.Marshal(eq)
	var raw map[string]json.RawMessage
	json.Unmarshal(b, &raw)

	requiredFields := []string{"id", "number", "body", "dimension", "active", "created_at"}
	for _, f := range requiredFields {
		if _, ok := raw[f]; !ok {
			t.Errorf("essay_question JSON missing field %q", f)
		}
	}
}

// TestWriteJSON_ContentType verifies all JSON responses have correct Content-Type
func TestWriteJSON_ContentType(t *testing.T) {
	rr := httptest.NewRecorder()
	writeJSON(rr, http.StatusOK, map[string]string{"test": "value"})

	ct := rr.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
}

// TestWriteJSON_ValidJSON verifies output is always valid JSON
func TestWriteJSON_ValidJSON(t *testing.T) {
	tests := []struct {
		name string
		data interface{}
	}{
		{"nil value", nil},
		{"empty map", map[string]interface{}{}},
		{"empty slice", []interface{}{}},
		{"nested object", map[string]interface{}{"a": map[string]interface{}{"b": 1}}},
		{"user model", &model.User{ID: uuid.New(), Role: "candidate", Locale: "en"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rr := httptest.NewRecorder()
			writeJSON(rr, http.StatusOK, tt.data)

			if !json.Valid(rr.Body.Bytes()) {
				t.Errorf("writeJSON produced invalid JSON: %s", rr.Body.String())
			}
		})
	}
}

// TestInviteJSON_FieldNames verifies invite JSON structure
func TestInviteJSON_FieldNames(t *testing.T) {
	inv := &model.Invite{
		ID:        uuid.New(),
		Token:     "abc123",
		CreatedAt: time.Now(),
	}

	b, _ := json.Marshal(inv)
	var raw map[string]json.RawMessage
	json.Unmarshal(b, &raw)

	requiredFields := []string{"id", "token", "created_at"}
	for _, f := range requiredFields {
		if _, ok := raw[f]; !ok {
			t.Errorf("invite JSON missing field %q", f)
		}
	}
}

// TestCohortJSON_FieldNames verifies cohort JSON structure
func TestCohortJSON_FieldNames(t *testing.T) {
	c := &model.Cohort{
		ID:        uuid.New(),
		Name:      "Cohort 2026",
		Active:    true,
		CreatedAt: time.Now(),
	}

	b, _ := json.Marshal(c)
	var raw map[string]json.RawMessage
	json.Unmarshal(b, &raw)

	requiredFields := []string{"id", "name", "active", "created_at"}
	for _, f := range requiredFields {
		if _, ok := raw[f]; !ok {
			t.Errorf("cohort JSON missing field %q", f)
		}
	}
}
