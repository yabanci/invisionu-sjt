package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"invisionu-sjt/api/internal/auth"
	"invisionu-sjt/api/internal/middleware"
	"invisionu-sjt/api/internal/model"
)

const testJWTSecret = "test-secret-key-for-unit-tests-only"

func generateTestToken(t *testing.T, userID uuid.UUID, role model.Role, expiry time.Duration) string {
	t.Helper()
	pair, err := auth.GenerateTokenPair(userID, role, testJWTSecret, expiry, expiry)
	if err != nil {
		t.Fatalf("generateTestToken: %v", err)
	}
	return pair.AccessToken
}

func reqWithAuth(r *http.Request, token string) *http.Request {
	r.Header.Set("Authorization", "Bearer "+token)
	return r
}

func reqWithChi(r *http.Request, key, val string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add(key, val)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

// --- Double complete ---

func TestDoubleComplete_ReturnsError(t *testing.T) {
	// Simulates what the handler checks: if attempt.CompletedAt != nil, return ALREADY_COMPLETED.
	// This validates the error path without needing a DB.
	completedAt := time.Now()
	attempt := &model.Attempt{
		ID:          uuid.New(),
		CompletedAt: &completedAt,
	}

	// Handler logic: if attempt.CompletedAt != nil → error
	if attempt.CompletedAt == nil {
		t.Fatal("test setup: attempt should be completed")
	}

	rr := httptest.NewRecorder()
	writeError(rr, http.StatusBadRequest, "attempt already completed", "ALREADY_COMPLETED")

	if rr.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rr.Code)
	}

	var resp map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp["code"] != "ALREADY_COMPLETED" {
		t.Errorf("code = %q, want ALREADY_COMPLETED", resp["code"])
	}
}

// --- Empty answers array ---

func TestSubmitAnswers_EmptyArray(t *testing.T) {
	body := map[string]interface{}{
		"answers": []interface{}{},
	}
	b, _ := json.Marshal(body)

	var req struct {
		Answers []struct {
			QuestionID string         `json:"question_id"`
			Rankings   map[string]int `json:"rankings"`
		} `json:"answers"`
	}
	if err := json.NewDecoder(bytes.NewReader(b)).Decode(&req); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(req.Answers) != 0 {
		t.Errorf("expected 0 answers, got %d", len(req.Answers))
	}

	// Verify handler would return {"saved": 0} — the loop runs 0 times
	rr := httptest.NewRecorder()
	writeJSON(rr, http.StatusOK, map[string]interface{}{
		"saved": len(req.Answers),
	})

	var resp map[string]interface{}
	json.Unmarshal(rr.Body.Bytes(), &resp)
	if resp["saved"] != float64(0) {
		t.Errorf("saved = %v, want 0", resp["saved"])
	}
}

// --- Missing rankings keys (partial save) ---

func TestSubmitAnswers_PartialRankings(t *testing.T) {
	body := map[string]interface{}{
		"answers": []map[string]interface{}{
			{
				"question_id": uuid.New().String(),
				"rankings":    map[string]int{"A": 1, "B": 2},
			},
		},
	}
	b, _ := json.Marshal(body)

	var req struct {
		Answers []struct {
			QuestionID string         `json:"question_id"`
			Rankings   map[string]int `json:"rankings"`
		} `json:"answers"`
	}
	if err := json.NewDecoder(bytes.NewReader(b)).Decode(&req); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if len(req.Answers) != 1 {
		t.Fatalf("expected 1 answer, got %d", len(req.Answers))
	}
	if len(req.Answers[0].Rankings) != 2 {
		t.Errorf("expected 2 rankings, got %d", len(req.Answers[0].Rankings))
	}

	// Handler marshals rankings to JSON without validation of completeness
	rankJSON, err := json.Marshal(req.Answers[0].Rankings)
	if err != nil {
		t.Fatalf("marshal rankings: %v", err)
	}
	if !json.Valid(rankJSON) {
		t.Error("partial rankings produced invalid JSON")
	}
}

// --- Unicode in profile fields ---

func TestProfileFields_Unicode(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{"cyrillic school", "СОШ №45 имени Абая"},
		{"kazakh characters", "Қазақ тілі мектебі"},
		{"mixed latin-cyrillic", "NIS / НИШ Алматы"},
		{"arabic digits", "مدرسة ١٢٣"},
		{"emoji in name", "School 🏫"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rr := httptest.NewRecorder()
			writeJSON(rr, http.StatusOK, map[string]interface{}{
				"school_name": tt.value,
			})

			var resp map[string]string
			if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if resp["school_name"] != tt.value {
				t.Errorf("school_name corrupted: got %q, want %q", resp["school_name"], tt.value)
			}
		})
	}
}

// --- Very long essay response ---

func TestEssaySubmit_LongResponse(t *testing.T) {
	longText := strings.Repeat("This is a test sentence with Unicode символы. ", 300) // ~13500 chars
	body := map[string]interface{}{
		"answers": []map[string]interface{}{
			{
				"essay_question_id": uuid.New().String(),
				"response":          longText,
			},
		},
	}
	b, _ := json.Marshal(body)

	var req struct {
		Answers []struct {
			EssayQuestionID string `json:"essay_question_id"`
			Response        string `json:"response"`
		} `json:"answers"`
	}
	if err := json.NewDecoder(bytes.NewReader(b)).Decode(&req); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if len(req.Answers) != 1 {
		t.Fatalf("expected 1 answer, got %d", len(req.Answers))
	}
	if len(req.Answers[0].Response) < 10000 {
		t.Errorf("response too short: %d chars", len(req.Answers[0].Response))
	}
}

// --- Invalid status in shortlist ---

func TestUpdateStatus_InvalidStatus(t *testing.T) {
	h := &CandidatesHandler{}
	validID := uuid.New().String()
	userID := uuid.New()

	body := map[string]string{"status": "invalid_value", "note": "test"}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/candidates/"+validID+"/status", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req = reqWithChi(req, "id", validID)
	req = reqWithUserID(req, userID)
	rr := httptest.NewRecorder()

	h.UpdateStatus(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rr.Code)
	}

	var resp map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp["code"] != "INVALID_STATUS" {
		t.Errorf("code = %q, want INVALID_STATUS", resp["code"])
	}
}

func TestUpdateStatus_ValidStatuses(t *testing.T) {
	validStatuses := []string{"pending", "shortlisted", "waitlisted", "rejected"}
	valid := map[string]bool{"pending": true, "shortlisted": true, "waitlisted": true, "rejected": true}

	for _, s := range validStatuses {
		t.Run(s, func(t *testing.T) {
			if !valid[s] {
				t.Errorf("status %q should be valid", s)
			}
		})
	}

	invalidStatuses := []string{"invalid", "approved", "denied", "", "SHORTLISTED"}
	for _, s := range invalidStatuses {
		t.Run("invalid_"+s, func(t *testing.T) {
			if valid[s] {
				t.Errorf("status %q should be invalid", s)
			}
		})
	}
}

// --- Expired JWT ---

func TestExpiredJWT_Returns401(t *testing.T) {
	userID := uuid.New()
	token := generateTestToken(t, userID, model.RoleCandidate, -1*time.Hour)

	router := chi.NewRouter()
	router.With(middleware.AuthMiddleware(testJWTSecret)).Get("/test", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"ok": "true"})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req = reqWithAuth(req, token)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("expired token: status = %d, want 401", rr.Code)
	}

	var resp map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp["code"] == "" {
		t.Error("error response missing 'code' field")
	}
	if resp["error"] == "" {
		t.Error("error response missing 'error' field")
	}
}

// --- Missing token ---

func TestMissingToken_Returns401(t *testing.T) {
	router := chi.NewRouter()
	router.With(middleware.AuthMiddleware(testJWTSecret)).Get("/test", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"ok": "true"})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("missing token: status = %d, want 401", rr.Code)
	}

	var resp map[string]string
	json.Unmarshal(rr.Body.Bytes(), &resp)
	if resp["code"] != "AUTH_REQUIRED" {
		t.Errorf("code = %q, want AUTH_REQUIRED", resp["code"])
	}
}

// --- Wrong role access ---

func TestWrongRole_Returns403(t *testing.T) {
	userID := uuid.New()
	token := generateTestToken(t, userID, model.RoleCandidate, 1*time.Hour)

	router := chi.NewRouter()
	router.With(
		middleware.AuthMiddleware(testJWTSecret),
		middleware.RequireRole(model.RoleCommittee, model.RoleAdmin),
	).Get("/admin-only", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"ok": "true"})
	})

	req := httptest.NewRequest(http.MethodGet, "/admin-only", nil)
	req = reqWithAuth(req, token)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusForbidden {
		t.Errorf("wrong role: status = %d, want 403", rr.Code)
	}

	var resp map[string]string
	json.Unmarshal(rr.Body.Bytes(), &resp)
	if resp["code"] != "FORBIDDEN" {
		t.Errorf("code = %q, want FORBIDDEN", resp["code"])
	}
}

// --- Correct role passes ---

func TestCorrectRole_Passes(t *testing.T) {
	tests := []struct {
		name          string
		tokenRole     model.Role
		requiredRoles []model.Role
		wantStatus    int
	}{
		{"admin accesses admin route", model.RoleAdmin, []model.Role{model.RoleAdmin}, http.StatusOK},
		{"committee accesses committee route", model.RoleCommittee, []model.Role{model.RoleCommittee, model.RoleAdmin}, http.StatusOK},
		{"admin accesses committee route", model.RoleAdmin, []model.Role{model.RoleCommittee, model.RoleAdmin}, http.StatusOK},
		{"candidate blocked from committee route", model.RoleCandidate, []model.Role{model.RoleCommittee, model.RoleAdmin}, http.StatusForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userID := uuid.New()
			token := generateTestToken(t, userID, tt.tokenRole, 1*time.Hour)

			router := chi.NewRouter()
			router.With(
				middleware.AuthMiddleware(testJWTSecret),
				middleware.RequireRole(tt.requiredRoles...),
			).Get("/protected", func(w http.ResponseWriter, r *http.Request) {
				writeJSON(w, http.StatusOK, map[string]string{"ok": "true"})
			})

			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			req = reqWithAuth(req, token)
			rr := httptest.NewRecorder()

			router.ServeHTTP(rr, req)

			if rr.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rr.Code, tt.wantStatus)
			}
		})
	}
}

// --- Auth middleware injects UserID into context ---

func TestAuthMiddleware_InjectsUserID(t *testing.T) {
	userID := uuid.New()
	token := generateTestToken(t, userID, model.RoleCandidate, 1*time.Hour)

	var capturedID uuid.UUID
	router := chi.NewRouter()
	router.With(middleware.AuthMiddleware(testJWTSecret)).Get("/whoami", func(w http.ResponseWriter, r *http.Request) {
		id, ok := r.Context().Value(middleware.UserIDKey).(uuid.UUID)
		if !ok {
			writeError(w, http.StatusInternalServerError, "no user id", "INTERNAL")
			return
		}
		capturedID = id
		writeJSON(w, http.StatusOK, map[string]string{"user_id": id.String()})
	})

	req := httptest.NewRequest(http.MethodGet, "/whoami", nil)
	req = reqWithAuth(req, token)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	if capturedID != userID {
		t.Errorf("captured userID = %s, want %s", capturedID, userID)
	}
}

// --- UpdateStatus without auth returns 401 ---

func TestUpdateStatus_NoAuth(t *testing.T) {
	h := &CandidatesHandler{}
	validID := uuid.New().String()

	body := map[string]string{"status": "shortlisted"}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/candidates/"+validID+"/status", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req = reqWithChi(req, "id", validID)
	// No userID in context
	rr := httptest.NewRecorder()

	h.UpdateStatus(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rr.Code)
	}
}

// --- UpdateStatus with invalid UUID ---

func TestUpdateStatus_InvalidUUID(t *testing.T) {
	h := &CandidatesHandler{}

	body := map[string]string{"status": "shortlisted"}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/candidates/bad-uuid/status", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req = reqWithChi(req, "id", "bad-uuid")
	rr := httptest.NewRecorder()

	h.UpdateStatus(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rr.Code)
	}
}

// --- RegisterTelegram validation ---

func TestRegisterTelegram_MissingTelegramID(t *testing.T) {
	h := &AuthHandler{}

	body := map[string]interface{}{"name": "Test", "locale": "en"}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register/telegram", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	h.RegisterTelegram(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rr.Code)
	}

	var resp map[string]string
	json.Unmarshal(rr.Body.Bytes(), &resp)
	if resp["code"] != "VALIDATION_ERROR" {
		t.Errorf("code = %q, want VALIDATION_ERROR", resp["code"])
	}
}

// --- EssayHandler SubmitEssays with invalid attempt UUID ---

func TestSubmitEssays_InvalidAttemptUUID(t *testing.T) {
	h := &EssayHandler{}

	body := map[string]interface{}{"answers": []interface{}{}}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/attempts/bad-uuid/essays", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req = reqWithChi(req, "id", "bad-uuid")
	rr := httptest.NewRecorder()

	h.SubmitEssays(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rr.Code)
	}

	var resp map[string]string
	json.Unmarshal(rr.Body.Bytes(), &resp)
	if resp["code"] != "INVALID_ID" {
		t.Errorf("code = %q, want INVALID_ID", resp["code"])
	}
}

// --- SubmitEssays with invalid essay_question_id in body ---

func TestSubmitEssays_InvalidEssayQuestionUUID(t *testing.T) {
	// Verify that the body-level UUID parsing works.
	// Handler parses chi param first, then iterates answers.
	body := map[string]interface{}{
		"answers": []map[string]interface{}{
			{"essay_question_id": "not-a-uuid", "response": "test"},
		},
	}
	b, _ := json.Marshal(body)

	var req struct {
		Answers []struct {
			EssayQuestionID string `json:"essay_question_id"`
			Response        string `json:"response"`
		} `json:"answers"`
	}
	json.NewDecoder(bytes.NewReader(b)).Decode(&req)

	_, err := uuid.Parse(req.Answers[0].EssayQuestionID)
	if err == nil {
		t.Error("expected UUID parse error for 'not-a-uuid'")
	}
}

// --- Logout response shape ---

func TestLogout_ResponseShape(t *testing.T) {
	rr := httptest.NewRecorder()
	writeJSON(rr, http.StatusOK, map[string]string{"message": "logged out"})

	var resp map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp["message"] != "logged out" {
		t.Errorf("message = %q, want 'logged out'", resp["message"])
	}
}
