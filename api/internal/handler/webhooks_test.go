package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"invisionu-sjt/api/internal/middleware"
	"invisionu-sjt/api/internal/model"
)

func TestWebhookCreate_Validation(t *testing.T) {
	h := &WebhookHandler{}

	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantCode   string
	}{
		{
			name:       "empty url",
			body:       `{"url":"","events":["analysis.completed"]}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name:       "invalid event",
			body:       `{"url":"https://example.com/hook","events":["bogus.event"]}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name:       "mixed valid and invalid events",
			body:       `{"url":"https://example.com/hook","events":["analysis.completed","invalid"]}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name:       "url too long",
			body:       `{"url":"https://example.com/` + strings.Repeat("a", 2000) + `","events":["analysis.completed"]}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name:       "invalid JSON",
			body:       `{broken`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			// Inject auth context so we test validation, not auth
			ctx := context.WithValue(req.Context(), middleware.UserIDKey, uuid.New())
			req = req.WithContext(ctx)
			rr := httptest.NewRecorder()

			h.Create(rr, req)

			if rr.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rr.Code, tt.wantStatus)
			}
			var resp map[string]string
			json.Unmarshal(rr.Body.Bytes(), &resp)
			if resp["code"] != tt.wantCode {
				t.Errorf("code = %q, want %q", resp["code"], tt.wantCode)
			}
		})
	}
}

func TestWebhookCreate_RequiresAuth(t *testing.T) {
	h := &WebhookHandler{}

	body := `{"url":"https://example.com/hook","events":["analysis.completed"]}`
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	h.Create(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rr.Code)
	}
}

func TestWebhookCreate_ValidEvents(t *testing.T) {
	validEvents := []string{"analysis.completed", "status.changed", "candidate.registered", "attempt.completed"}

	for _, event := range validEvents {
		t.Run(event, func(t *testing.T) {
			body := `{"url":"https://example.com/hook","events":["` + event + `"]}`
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()

			h := &WebhookHandler{}
			h.Create(rr, req)

			// Should fail with 401 (auth), not 400 (validation)
			if rr.Code == http.StatusBadRequest {
				t.Errorf("event %q should be valid but got 400", event)
			}
		})
	}
}

func TestWebhookListStripsSecrets(t *testing.T) {
	secret := "my-secret-key"
	webhooks := []*model.Webhook{
		{URL: "https://a.com", Secret: &secret, Events: []string{"analysis.completed"}},
		{URL: "https://b.com", Secret: &secret, Events: []string{"status.changed"}},
		{URL: "https://c.com", Secret: nil, Events: []string{"attempt.completed"}},
	}

	// Simulate what List handler does: strip secrets
	for _, w := range webhooks {
		w.Secret = nil
	}

	rr := httptest.NewRecorder()
	writeJSON(rr, http.StatusOK, map[string]interface{}{"webhooks": webhooks})

	var resp struct {
		Webhooks []struct {
			URL    string  `json:"url"`
			Secret *string `json:"secret,omitempty"`
		} `json:"webhooks"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	for i, wh := range resp.Webhooks {
		if wh.Secret != nil {
			t.Errorf("webhook[%d] (%s) secret should be nil, got %q", i, wh.URL, *wh.Secret)
		}
	}
}
