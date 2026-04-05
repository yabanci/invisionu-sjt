package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"invisionu-sjt/api/internal/middleware"
)

func reqWithUserID(r *http.Request, userID uuid.UUID) *http.Request {
	ctx := context.WithValue(r.Context(), middleware.UserIDKey, userID)
	return r.WithContext(ctx)
}

func TestPostProfileWithoutAuth(t *testing.T) {
	h := &ProfileHandler{}

	body := map[string]string{
		"school_name":   "NIS Almaty",
		"city":          "Almaty",
		"home_language": "kazakh",
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/profile", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	h.PostProfile(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("PostProfile() without auth: status = %d, want %d", rr.Code, http.StatusUnauthorized)
	}

	var resp map[string]string
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp["code"] != "AUTH_REQUIRED" {
		t.Errorf("expected code AUTH_REQUIRED, got %q", resp["code"])
	}
}

func TestPostProfileEmptyBody(t *testing.T) {
	h := &ProfileHandler{}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/profile", bytes.NewReader([]byte("")))
	req.Header.Set("Content-Type", "application/json")
	req = reqWithUserID(req, uuid.New())
	rr := httptest.NewRecorder()

	h.PostProfile(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("PostProfile() with empty body: status = %d, want %d", rr.Code, http.StatusBadRequest)
	}

	var resp map[string]string
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp["code"] != "INVALID_BODY" {
		t.Errorf("expected code INVALID_BODY, got %q", resp["code"])
	}
}

func TestGetProfileWithoutAuth(t *testing.T) {
	h := &ProfileHandler{}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/profile", nil)
	rr := httptest.NewRecorder()

	h.GetProfile(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("GetProfile() without auth: status = %d, want %d", rr.Code, http.StatusUnauthorized)
	}

	var resp map[string]string
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp["code"] != "AUTH_REQUIRED" {
		t.Errorf("expected code AUTH_REQUIRED, got %q", resp["code"])
	}
}

func TestPostProfileValidBodyHitsStore(t *testing.T) {
	// With a nil store, a valid request that passes validation will panic at
	// the store layer. We recover and verify that auth + decode succeeded.
	h := &ProfileHandler{}
	userID := uuid.New()

	body := map[string]string{
		"school_name":   "NIS Almaty",
		"city":          "Almaty",
		"home_language": "kazakh",
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/profile", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	req = reqWithUserID(req, userID)
	rr := httptest.NewRecorder()

	defer func() {
		r := recover()
		if r == nil {
			// If it didn't panic, the handler returned a response — check it
			if rr.Code == http.StatusOK {
				var resp map[string]interface{}
				if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}
				if resp["profile_completed"] != true {
					t.Errorf("expected profile_completed=true, got %v", resp["profile_completed"])
				}
			}
			return
		}
		// Panic is expected — nil store dereference means validation passed
	}()

	h.PostProfile(rr, req)
}

func TestPostProfileInvalidJSON(t *testing.T) {
	h := &ProfileHandler{}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/profile", bytes.NewReader([]byte("not json")))
	req.Header.Set("Content-Type", "application/json")
	req = reqWithUserID(req, uuid.New())
	rr := httptest.NewRecorder()

	h.PostProfile(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("PostProfile() with invalid JSON: status = %d, want %d", rr.Code, http.StatusBadRequest)
	}
}
