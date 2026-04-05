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

// --- Auth response contract ---

func TestAuthResponseContract_Register(t *testing.T) {
	// Simulate the exact response shape that Register/Login produce.
	// The frontend destructures: data.tokens.access_token, data.user.id, etc.
	user := &model.User{
		ID:        uuid.New(),
		Email:     strPtr("test@example.com"),
		Role:      model.RoleCandidate,
		Locale:    "en",
		Name:      strPtr("Test User"),
		CreatedAt: time.Now(),
	}
	tokens := map[string]string{
		"access_token":  "fake-access",
		"refresh_token": "fake-refresh",
	}

	rr := httptest.NewRecorder()
	writeJSON(rr, http.StatusCreated, map[string]interface{}{
		"user":   user,
		"tokens": tokens,
	})

	if rr.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusCreated)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(rr.Body.Bytes(), &raw); err != nil {
		t.Fatalf("unmarshal top-level: %v", err)
	}

	t.Run("has tokens object", func(t *testing.T) {
		if _, ok := raw["tokens"]; !ok {
			t.Fatal("response missing 'tokens' key")
		}
		var tok map[string]string
		if err := json.Unmarshal(raw["tokens"], &tok); err != nil {
			t.Fatalf("unmarshal tokens: %v", err)
		}
		if tok["access_token"] == "" {
			t.Error("tokens.access_token is empty")
		}
		if tok["refresh_token"] == "" {
			t.Error("tokens.refresh_token is empty")
		}
	})

	t.Run("has user object with required fields", func(t *testing.T) {
		if _, ok := raw["user"]; !ok {
			t.Fatal("response missing 'user' key")
		}
		var u map[string]interface{}
		if err := json.Unmarshal(raw["user"], &u); err != nil {
			t.Fatalf("unmarshal user: %v", err)
		}

		requiredFields := []string{"id", "role", "locale"}
		for _, f := range requiredFields {
			if _, ok := u[f]; !ok {
				t.Errorf("user missing required field %q", f)
			}
		}
		// email may be omitempty but must exist for email-registered users
		if _, ok := u["email"]; !ok {
			t.Error("user missing 'email' field for email-registered user")
		}
	})

	t.Run("password is never serialized", func(t *testing.T) {
		var u map[string]interface{}
		json.Unmarshal(raw["user"], &u)
		if _, ok := u["password"]; ok {
			t.Error("user object exposes password field — json:\"-\" tag may be broken")
		}
	})
}

func TestAuthResponseContract_Login(t *testing.T) {
	user := &model.User{
		ID:              uuid.New(),
		Email:           strPtr("login@example.com"),
		Role:            model.RoleCandidate,
		Locale:          "en",
		CandidateStatus: "pending",
	}
	tokens := map[string]string{
		"access_token":  "at",
		"refresh_token": "rt",
	}

	rr := httptest.NewRecorder()
	writeJSON(rr, http.StatusOK, map[string]interface{}{
		"user":   user,
		"tokens": tokens,
	})

	var resp map[string]json.RawMessage
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	// Frontend checks: data.user.role to decide routing
	var u map[string]interface{}
	json.Unmarshal(resp["user"], &u)
	if u["role"] != "candidate" {
		t.Errorf("user.role = %v, want 'candidate'", u["role"])
	}
}

func TestAuthResponseContract_Refresh(t *testing.T) {
	// Refresh returns only tokens, no user
	rr := httptest.NewRecorder()
	writeJSON(rr, http.StatusOK, map[string]interface{}{
		"tokens": map[string]string{
			"access_token":  "new-at",
			"refresh_token": "new-rt",
		},
	})

	var resp map[string]json.RawMessage
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if _, ok := resp["tokens"]; !ok {
		t.Error("refresh response missing 'tokens'")
	}
	// Must NOT have user key
	if _, ok := resp["user"]; ok {
		t.Error("refresh response should not include 'user'")
	}
}

// --- Error response contract ---

func TestErrorResponseContract(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		message string
		code    string
	}{
		{"bad request", http.StatusBadRequest, "invalid request body", "INVALID_BODY"},
		{"unauthorized", http.StatusUnauthorized, "invalid credentials", "INVALID_CREDENTIALS"},
		{"forbidden", http.StatusForbidden, "insufficient permissions", "FORBIDDEN"},
		{"not found", http.StatusNotFound, "not found", "NOT_FOUND"},
		{"conflict", http.StatusConflict, "email already registered", "EMAIL_EXISTS"},
		{"internal", http.StatusInternalServerError, "internal error", "INTERNAL"},
		{"validation", http.StatusBadRequest, "email and password required", "VALIDATION_ERROR"},
		{"already completed", http.StatusBadRequest, "attempt already completed", "ALREADY_COMPLETED"},
		{"invalid id", http.StatusBadRequest, "invalid attempt id", "INVALID_ID"},
		{"invalid status", http.StatusBadRequest, "status must be pending, shortlisted, waitlisted, or rejected", "INVALID_STATUS"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rr := httptest.NewRecorder()
			writeError(rr, tt.status, tt.message, tt.code)

			if rr.Code != tt.status {
				t.Errorf("status = %d, want %d", rr.Code, tt.status)
			}

			ct := rr.Header().Get("Content-Type")
			if ct != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}

			var resp map[string]interface{}
			if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}

			if _, ok := resp["error"]; !ok {
				t.Error("error response missing 'error' field")
			}
			if _, ok := resp["code"]; !ok {
				t.Error("error response missing 'code' field")
			}
			if resp["error"] != tt.message {
				t.Errorf("error = %q, want %q", resp["error"], tt.message)
			}
			if resp["code"] != tt.code {
				t.Errorf("code = %q, want %q", resp["code"], tt.code)
			}

			// Must have exactly 2 keys — no extra fields
			if len(resp) != 2 {
				t.Errorf("error response has %d fields, want exactly 2 (error, code)", len(resp))
			}
		})
	}
}

// --- Questions list contract ---

func TestQuestionsListContract(t *testing.T) {
	questions := []*model.Question{
		{
			ID:        uuid.New(),
			Number:    1,
			Technique: "FC",
			Dimension: 1,
			Body:      "Sample question",
			Options:   json.RawMessage(`[{"label":"A","text":"Option A"},{"label":"B","text":"Option B"}]`),
			Active:    true,
			CreatedAt: time.Now(),
		},
	}

	rr := httptest.NewRecorder()
	writeJSON(rr, http.StatusOK, map[string]interface{}{
		"questions": questions,
		"total":     len(questions),
	})

	var resp map[string]json.RawMessage
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	t.Run("top-level keys", func(t *testing.T) {
		if _, ok := resp["questions"]; !ok {
			t.Error("missing 'questions' key")
		}
		if _, ok := resp["total"]; !ok {
			t.Error("missing 'total' key")
		}
	})

	t.Run("question object fields", func(t *testing.T) {
		var qs []map[string]interface{}
		if err := json.Unmarshal(resp["questions"], &qs); err != nil {
			t.Fatalf("unmarshal questions: %v", err)
		}
		if len(qs) != 1 {
			t.Fatalf("expected 1 question, got %d", len(qs))
		}

		q := qs[0]
		requiredFields := []string{"id", "number", "technique", "dimension", "body", "options"}
		for _, f := range requiredFields {
			if _, ok := q[f]; !ok {
				t.Errorf("question missing field %q", f)
			}
		}

		// options must be a JSON array
		opts, ok := q["options"].([]interface{})
		if !ok {
			t.Fatal("options is not a JSON array")
		}
		if len(opts) != 2 {
			t.Errorf("expected 2 options, got %d", len(opts))
		}
	})

	t.Run("total is numeric", func(t *testing.T) {
		var total float64
		if err := json.Unmarshal(resp["total"], &total); err != nil {
			t.Fatalf("total is not numeric: %v", err)
		}
		if total != 1 {
			t.Errorf("total = %v, want 1", total)
		}
	})
}

// --- Candidates list contract ---

func TestCandidatesListContract(t *testing.T) {
	user := &model.User{
		ID:              uuid.New(),
		Email:           strPtr("candidate@test.com"),
		Role:            model.RoleCandidate,
		Locale:          "en",
		Name:            strPtr("Test Candidate"),
		CandidateStatus: "pending",
		CreatedAt:       time.Now(),
	}
	attempts := []*model.Attempt{
		{
			ID:        uuid.New(),
			UserID:    &user.ID,
			StartedAt: time.Now(),
			Channel:   "web",
			Locale:    "en",
		},
	}

	result := []map[string]interface{}{
		{
			"user":     user,
			"attempts": attempts,
		},
	}

	rr := httptest.NewRecorder()
	writeJSON(rr, http.StatusOK, map[string]interface{}{
		"candidates": result,
		"total":      len(result),
	})

	var resp map[string]json.RawMessage
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	t.Run("top-level keys", func(t *testing.T) {
		if _, ok := resp["candidates"]; !ok {
			t.Error("missing 'candidates' key")
		}
		if _, ok := resp["total"]; !ok {
			t.Error("missing 'total' key")
		}
	})

	t.Run("candidate has user and attempts", func(t *testing.T) {
		var candidates []map[string]json.RawMessage
		if err := json.Unmarshal(resp["candidates"], &candidates); err != nil {
			t.Fatalf("unmarshal candidates: %v", err)
		}
		if len(candidates) != 1 {
			t.Fatalf("expected 1 candidate, got %d", len(candidates))
		}

		c := candidates[0]
		if _, ok := c["user"]; !ok {
			t.Error("candidate missing 'user' key")
		}
		if _, ok := c["attempts"]; !ok {
			t.Error("candidate missing 'attempts' key")
		}
	})

	t.Run("user.id accessible for frontend map", func(t *testing.T) {
		var candidates []map[string]json.RawMessage
		json.Unmarshal(resp["candidates"], &candidates)

		var u map[string]interface{}
		if err := json.Unmarshal(candidates[0]["user"], &u); err != nil {
			t.Fatalf("unmarshal user: %v", err)
		}
		if _, ok := u["id"]; !ok {
			t.Error("user missing 'id' — frontend does data.candidates.map(c => c.user.id)")
		}
	})
}

// --- Candidate profile (GetByID) contract ---

func TestCandidateGetByIDContract(t *testing.T) {
	// Simulate exact response from CandidatesHandler.GetByID
	user := &model.User{
		ID:              uuid.New(),
		Email:           strPtr("detail@test.com"),
		Role:            model.RoleCandidate,
		Locale:          "en",
		CandidateStatus: "shortlisted",
		CreatedAt:       time.Now(),
	}

	rr := httptest.NewRecorder()
	writeJSON(rr, http.StatusOK, map[string]interface{}{
		"user":            user,
		"attempts":        []*model.Attempt{},
		"analysis":        nil,
		"essay_answers":   nil,
		"essay_questions": nil,
	})

	var resp map[string]json.RawMessage
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	requiredKeys := []string{"user", "attempts", "analysis", "essay_answers", "essay_questions"}
	for _, key := range requiredKeys {
		t.Run("has_"+key, func(t *testing.T) {
			if _, ok := resp[key]; !ok {
				t.Errorf("response missing %q — frontend expects all keys even if null", key)
			}
		})
	}

	t.Run("null analysis is JSON null", func(t *testing.T) {
		if string(resp["analysis"]) != "null" {
			t.Errorf("analysis = %s, want null", string(resp["analysis"]))
		}
	})

	t.Run("null essay_answers is JSON null", func(t *testing.T) {
		if string(resp["essay_answers"]) != "null" {
			t.Errorf("essay_answers = %s, want null", string(resp["essay_answers"]))
		}
	})
}

// --- Profile response contract ---

func TestProfilePostResponseContract(t *testing.T) {
	rr := httptest.NewRecorder()
	writeJSON(rr, http.StatusOK, map[string]interface{}{
		"profile_completed": true,
		"school_type":       "nis",
		"region_type":       "urban",
	})

	var resp map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	requiredFields := []string{"profile_completed", "school_type", "region_type"}
	for _, f := range requiredFields {
		if _, ok := resp[f]; !ok {
			t.Errorf("POST /profile response missing %q", f)
		}
	}

	if resp["profile_completed"] != true {
		t.Errorf("profile_completed = %v, want true", resp["profile_completed"])
	}
}

func TestProfileGetResponseContract(t *testing.T) {
	rr := httptest.NewRecorder()
	writeJSON(rr, http.StatusOK, map[string]interface{}{
		"profile_completed": true,
		"school_name":       "NIS Almaty",
		"city":              "Almaty",
		"home_language":     "trilingual",
		"school_type":       "nis",
		"region_type":       "urban",
	})

	var resp map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	requiredFields := []string{"profile_completed", "school_name", "city", "home_language", "school_type", "region_type"}
	for _, f := range requiredFields {
		if _, ok := resp[f]; !ok {
			t.Errorf("GET /profile response missing %q", f)
		}
	}
}

// --- Analysis contract ---

func TestAnalysisResponseContract(t *testing.T) {
	consistency := 85
	friction := 0.45
	analysis := &model.Analysis{
		ID:               uuid.New(),
		AttemptID:        uuid.New(),
		Status:           model.StatusDone,
		DimensionScores:  json.RawMessage(`{"1":75,"2":80,"3":65,"4":90,"5":70,"6":85,"7":60,"8":95,"9":55,"10":88}`),
		ConsistencyScore: &consistency,
		FrictionScore:    &friction,
		AdjustedScores:   json.RawMessage(`{"1":80,"2":85}`),
		EssayScores:      json.RawMessage(`{"per_essay":[{"essay_question_id":"` + uuid.New().String() + `","score":75}],"overall":75}`),
		CreatedAt:        time.Now(),
	}

	rr := httptest.NewRecorder()
	writeJSON(rr, http.StatusOK, analysis)

	var resp map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	requiredFields := []string{"status", "dimension_scores", "consistency_score", "essay_scores"}
	for _, f := range requiredFields {
		if _, ok := resp[f]; !ok {
			t.Errorf("analysis response missing %q", f)
		}
	}

	if resp["status"] != "done" {
		t.Errorf("status = %v, want 'done'", resp["status"])
	}
}

// --- Stats contract ---

func TestStatsResponseContract(t *testing.T) {
	rr := httptest.NewRecorder()
	writeJSON(rr, http.StatusOK, map[string]interface{}{
		"total_candidates":   10,
		"completed":          7,
		"pending":            3,
		"total_questions":    20,
		"total_invites":      5,
		"used_invites":       2,
		"status_breakdown":   map[string]int{"pending": 3, "shortlisted": 4, "waitlisted": 2, "rejected": 1},
		"dimension_averages": map[string]int{"1": 75, "2": 80},
	})

	var resp map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	requiredFields := []string{"total_candidates", "completed", "pending", "status_breakdown", "dimension_averages"}
	for _, f := range requiredFields {
		if _, ok := resp[f]; !ok {
			t.Errorf("stats response missing %q", f)
		}
	}

	t.Run("status_breakdown is object with expected keys", func(t *testing.T) {
		sb, ok := resp["status_breakdown"].(map[string]interface{})
		if !ok {
			t.Fatal("status_breakdown is not an object")
		}
		for _, key := range []string{"pending", "shortlisted", "waitlisted", "rejected"} {
			if _, ok := sb[key]; !ok {
				t.Errorf("status_breakdown missing key %q", key)
			}
		}
	})
}

// --- Complete attempt response contract ---

func TestCompleteAttemptResponseContract(t *testing.T) {
	attemptID := uuid.New()
	analysisID := uuid.New()

	rr := httptest.NewRecorder()
	writeJSON(rr, http.StatusOK, map[string]interface{}{
		"attempt_id":  attemptID,
		"analysis_id": analysisID,
		"status":      "pending",
	})

	var resp map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	for _, f := range []string{"attempt_id", "analysis_id", "status"} {
		if _, ok := resp[f]; !ok {
			t.Errorf("complete response missing %q", f)
		}
	}
}

// --- Attempt GetByID response contract ---

func TestAttemptGetByIDResponseContract(t *testing.T) {
	attempt := &model.Attempt{
		ID:        uuid.New(),
		StartedAt: time.Now(),
		Channel:   "web",
		Locale:    "en",
	}
	answers := []*model.Answer{}

	rr := httptest.NewRecorder()
	writeJSON(rr, http.StatusOK, map[string]interface{}{
		"attempt":       attempt,
		"answers_count": len(answers),
		"answers":       answers,
	})

	var resp map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	for _, f := range []string{"attempt", "answers_count", "answers"} {
		if _, ok := resp[f]; !ok {
			t.Errorf("attempt GetByID response missing %q", f)
		}
	}
}

func strPtr(s string) *string {
	return &s
}
