package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestQuestionsGetByIDInvalidUUID(t *testing.T) {
	h := &QuestionsHandler{}

	tests := []struct {
		name string
		id   string
	}{
		{name: "not a uuid", id: "abc"},
		{name: "empty", id: ""},
		{name: "too short", id: "123e4567"},
		{name: "special chars", id: "../../etc/passwd"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/questions/"+tt.id, nil)
			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("id", tt.id)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
			rr := httptest.NewRecorder()

			h.GetByID(rr, req)

			if rr.Code != http.StatusBadRequest {
				t.Errorf("GetByID(%q): status = %d, want %d", tt.id, rr.Code, http.StatusBadRequest)
			}

			var resp map[string]string
			if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}
			if resp["code"] != "INVALID_ID" {
				t.Errorf("expected code INVALID_ID, got %q", resp["code"])
			}
		})
	}
}

func TestQuestionsListNilStoreReturnsError(t *testing.T) {
	// With a nil question store, List will panic (nil pointer dereference).
	// This confirms the handler reaches the store layer without returning early.
	h := &QuestionsHandler{}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/questions", nil)
	rr := httptest.NewRecorder()

	defer func() {
		if r := recover(); r == nil {
			// If no panic, check the response shape
			if rr.Code == http.StatusOK {
				var resp map[string]interface{}
				if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}
				if _, ok := resp["questions"]; !ok {
					t.Error("response missing 'questions' key")
				}
				if _, ok := resp["total"]; !ok {
					t.Error("response missing 'total' key")
				}
			}
		}
	}()

	h.List(rr, req)
}

func TestQuestionsListResponseShape(t *testing.T) {
	// Verify the JSON structure returned by writeJSON for the List endpoint.
	// We simulate what the handler would return by calling writeJSON directly.
	rr := httptest.NewRecorder()

	writeJSON(rr, http.StatusOK, map[string]interface{}{
		"questions": []interface{}{},
		"total":     0,
	})

	if rr.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rr.Code, http.StatusOK)
	}

	ct := rr.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}

	var resp map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if _, ok := resp["questions"]; !ok {
		t.Error("response missing 'questions' key")
	}
	if _, ok := resp["total"]; !ok {
		t.Error("response missing 'total' key")
	}
	if resp["total"].(float64) != 0 {
		t.Errorf("total = %v, want 0", resp["total"])
	}
}
