package handler

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"invisionu-sjt/api/internal/store"
)

type WebhookHandler struct {
	webhooks *store.WebhookStore
}

func NewWebhookHandler(webhooks *store.WebhookStore) *WebhookHandler {
	return &WebhookHandler{webhooks: webhooks}
}

func (h *WebhookHandler) Create(w http.ResponseWriter, r *http.Request) {
	adminID, ok := getUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "AUTH_REQUIRED")
		return
	}

	var req struct {
		URL    string   `json:"url"`
		Events []string `json:"events"`
		Secret string   `json:"secret"`
	}
	if err := decode(r, &req); err != nil || req.URL == "" {
		writeError(w, http.StatusBadRequest, "url required", "VALIDATION_ERROR")
		return
	}

	if len(req.URL) > 2000 {
		writeError(w, http.StatusBadRequest, "url too long", "VALIDATION_ERROR")
		return
	}

	validEvents := map[string]bool{
		"analysis.completed":  true,
		"status.changed":      true,
		"candidate.registered": true,
		"attempt.completed":    true,
	}
	for _, e := range req.Events {
		if !validEvents[e] {
			writeError(w, http.StatusBadRequest, "invalid event: "+e, "VALIDATION_ERROR")
			return
		}
	}

	webhook, err := h.webhooks.Create(r.Context(), req.URL, req.Events, req.Secret, adminID)
	if err != nil {
		logError(r, "WebhookHandler.Create", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	writeJSON(w, http.StatusCreated, webhook)
}

func (h *WebhookHandler) List(w http.ResponseWriter, r *http.Request) {
	webhooks, err := h.webhooks.List(r.Context())
	if err != nil {
		logError(r, "WebhookHandler.List", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	// Strip secrets from response
	for _, w := range webhooks {
		w.Secret = nil
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{"webhooks": webhooks})
}

func (h *WebhookHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id", "INVALID_ID")
		return
	}

	if err := h.webhooks.Delete(r.Context(), id); err != nil {
		logError(r, "WebhookHandler.Delete", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "deleted"})
}

// DispatchWebhooks sends event data to all registered webhooks for the given event.
// Runs asynchronously — returns immediately, goroutines deliver in background.
func DispatchWebhooks(webhookStore *store.WebhookStore, event string, payload interface{}) {
	// Use a short-lived context just for the DB query
	listCtx, listCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer listCancel()

	hooks, err := webhookStore.ListByEvent(listCtx, event)
	if err != nil {
		log.Printf("webhook dispatch: list error: %v", err)
		return
	}

	body, err := json.Marshal(map[string]interface{}{
		"event":     event,
		"timestamp": time.Now().Format(time.RFC3339),
		"data":      payload,
	})
	if err != nil {
		return
	}

	for _, hook := range hooks {
		go func(url string, secret *string) {
			// Each goroutine gets its own context and client
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()

			req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
			if err != nil {
				log.Printf("webhook dispatch: create request: %v", err)
				return
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("User-Agent", "InVisionU-Webhook/1.0")

			if secret != nil && *secret != "" {
				mac := hmac.New(sha256.New, []byte(*secret))
				mac.Write(body)
				sig := hex.EncodeToString(mac.Sum(nil))
				req.Header.Set("X-Webhook-Signature", "sha256="+sig)
			}

			client := &http.Client{Timeout: 10 * time.Second}
			resp, err := client.Do(req)
			if err != nil {
				log.Printf("webhook dispatch: %s → error: %v", url, err)
				return
			}
			resp.Body.Close()
			log.Printf("webhook dispatch: %s → %d", url, resp.StatusCode)
		}(hook.URL, hook.Secret)
	}
}
