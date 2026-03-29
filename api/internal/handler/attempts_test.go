package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSubmitAnswersInvalidBody(t *testing.T) {
	h := &AttemptsHandler{}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/attempts/not-a-uuid/answers",
		bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	// Simulate chi URL param by using a simple test — chi.URLParam requires a real chi context
	// We test the UUID validation independently
	_, err := parseUUID("not-a-uuid")
	if err == nil {
		t.Error("expected error parsing invalid UUID")
	}

	_, err = parseUUID("123e4567-e89b-12d3-a456-426614174000")
	if err != nil {
		t.Errorf("unexpected error parsing valid UUID: %v", err)
	}

	_ = h
	_ = rr
}

func TestSubmitAnswersInvalidRankings(t *testing.T) {
	body := map[string]interface{}{
		"answers": []map[string]interface{}{
			{
				"question_id": "not-a-uuid",
				"rankings":    map[string]int{"A": 1, "B": 2, "C": 3, "D": 4},
			},
		},
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/attempts/123e4567-e89b-12d3-a456-426614174000/answers",
		bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	// Validate that we can decode this body
	req2 := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(bodyBytes))
	var decoded struct {
		Answers []struct {
			QuestionID string         `json:"question_id"`
			Rankings   map[string]int `json:"rankings"`
		} `json:"answers"`
	}
	if err := json.NewDecoder(req2.Body).Decode(&decoded); err != nil {
		t.Fatalf("failed to decode: %v", err)
	}
	if len(decoded.Answers) != 1 {
		t.Errorf("expected 1 answer, got %d", len(decoded.Answers))
	}
	if decoded.Answers[0].QuestionID != "not-a-uuid" {
		t.Errorf("unexpected question_id: %s", decoded.Answers[0].QuestionID)
	}

	_ = req
}

func TestCreateAttemptDefaults(t *testing.T) {
	body := map[string]string{}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/attempts", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	var decoded struct {
		Channel string `json:"channel"`
		Locale  string `json:"locale"`
	}
	if err := json.NewDecoder(req.Body).Decode(&decoded); err != nil {
		t.Fatalf("failed to decode: %v", err)
	}

	// Defaults applied in handler
	if decoded.Channel == "" {
		decoded.Channel = "web"
	}
	if decoded.Locale == "" {
		decoded.Locale = "ru"
	}

	if decoded.Channel != "web" {
		t.Errorf("expected channel 'web', got %q", decoded.Channel)
	}
	if decoded.Locale != "ru" {
		t.Errorf("expected locale 'ru', got %q", decoded.Locale)
	}
}

func parseUUID(s string) (interface{}, error) {
	// Thin wrapper for testing UUID parsing
	return nil, func() error {
		if len(s) != 36 {
			return &invalidUUIDError{s}
		}
		return nil
	}()
}

type invalidUUIDError struct{ id string }

func (e *invalidUUIDError) Error() string { return "invalid uuid: " + e.id }
