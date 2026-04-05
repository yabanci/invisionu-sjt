package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestToggleBlindMode_NoAuth(t *testing.T) {
	h := &PreferencesHandler{}

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"blind_mode":true}`))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	h.ToggleBlindMode(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rr.Code)
	}

	var resp map[string]string
	json.Unmarshal(rr.Body.Bytes(), &resp)
	if resp["code"] != "AUTH_REQUIRED" {
		t.Errorf("code = %q, want AUTH_REQUIRED", resp["code"])
	}
}

func TestMarkOnboardingSeen_NoAuth(t *testing.T) {
	h := &PreferencesHandler{}

	req := httptest.NewRequest(http.MethodPost, "/", nil)
	rr := httptest.NewRecorder()

	h.MarkOnboardingSeen(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rr.Code)
	}

	var resp map[string]string
	json.Unmarshal(rr.Body.Bytes(), &resp)
	if resp["code"] != "AUTH_REQUIRED" {
		t.Errorf("code = %q, want AUTH_REQUIRED", resp["code"])
	}
}

func TestGetPreferences_NoAuth(t *testing.T) {
	h := &PreferencesHandler{}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()

	h.GetPreferences(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rr.Code)
	}
}
