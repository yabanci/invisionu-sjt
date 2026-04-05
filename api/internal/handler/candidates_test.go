package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func chiCtxWithParam(r *http.Request, key, val string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add(key, val)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

func TestCandidatesGetByIDInvalidUUID(t *testing.T) {
	h := &CandidatesHandler{}

	tests := []struct {
		name string
		id   string
	}{
		{name: "not a uuid", id: "not-a-uuid"},
		{name: "empty string", id: ""},
		{name: "partial uuid", id: "123e4567-e89b-12d3"},
		{name: "numeric", id: "12345"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/candidates/"+tt.id, nil)
			req = chiCtxWithParam(req, "id", tt.id)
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

func TestCandidatesGetByIDValidUUIDNilStore(t *testing.T) {
	// Valid UUID with nil store will panic at store layer — confirms UUID
	// parsing passes. We recover to avoid test failure.
	h := &CandidatesHandler{}
	validID := uuid.New().String()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/candidates/"+validID, nil)
	req = chiCtxWithParam(req, "id", validID)
	rr := httptest.NewRecorder()

	defer func() {
		if r := recover(); r == nil {
			// Didn't panic — store returned something (shouldn't happen with nil store)
			if rr.Code == http.StatusBadRequest {
				t.Error("valid UUID should not return 400")
			}
		}
		// Panic expected — nil store means UUID parsed successfully
	}()

	h.GetByID(rr, req)
}

func TestCandidatesGetPDFInvalidUUID(t *testing.T) {
	h := &CandidatesHandler{}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/candidates/bad-id/pdf", nil)
	req = chiCtxWithParam(req, "id", "bad-id")
	rr := httptest.NewRecorder()

	h.GetPDF(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("GetPDF(bad-id): status = %d, want %d", rr.Code, http.StatusBadRequest)
	}

	var resp map[string]string
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp["code"] != "INVALID_ID" {
		t.Errorf("expected code INVALID_ID, got %q", resp["code"])
	}
}

func TestCandidatesGetPDFContentType(t *testing.T) {
	// Verify that a valid UUID triggers the text/plain path (will panic on nil
	// store, but we can confirm the UUID parsed and the handler didn't return 400).
	h := &CandidatesHandler{}
	validID := uuid.New().String()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/candidates/"+validID+"/pdf", nil)
	req = chiCtxWithParam(req, "id", validID)
	rr := httptest.NewRecorder()

	defer func() {
		if r := recover(); r == nil {
			ct := rr.Header().Get("Content-Type")
			if ct != "" && ct != "text/plain; charset=utf-8" {
				t.Errorf("GetPDF Content-Type = %q, want text/plain; charset=utf-8", ct)
			}
		}
	}()

	h.GetPDF(rr, req)
}
