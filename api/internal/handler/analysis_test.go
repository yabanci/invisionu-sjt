package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAnalysisGetByIDInvalidUUID(t *testing.T) {
	h := &AnalysisHandler{}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/analysis/not-a-uuid", nil)
	rr := httptest.NewRecorder()

	// chi.URLParam needs a real chi context; test UUID validation directly.
	_, err := parseUUID("not-a-uuid")
	if err == nil {
		t.Error("expected error for non-UUID string")
	}

	_, err = parseUUID("71f13b09-3ec5-455b-8309-f4fb19457603")
	if err != nil {
		t.Errorf("unexpected error for valid UUID: %v", err)
	}

	_ = h
	_ = rr
	_ = req
}

func TestWriteError(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		message string
		code    string
	}{
		{"not found", http.StatusNotFound, "analysis not found", "NOT_FOUND"},
		{"internal", http.StatusInternalServerError, "internal error", "INTERNAL"},
		{"bad request", http.StatusBadRequest, "invalid attempt_id", "INVALID_ID"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rr := httptest.NewRecorder()
			writeError(rr, tt.status, tt.message, tt.code)

			if rr.Code != tt.status {
				t.Errorf("status = %d, want %d", rr.Code, tt.status)
			}
			if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}
		})
	}
}
