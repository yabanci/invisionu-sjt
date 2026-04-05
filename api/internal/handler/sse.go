package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"invisionu-sjt/api/internal/store"
)

type SSEHandler struct {
	analysis *store.AnalysisStore
	attempts *store.AttemptStore
}

func NewSSEHandler(analysis *store.AnalysisStore, attempts *store.AttemptStore) *SSEHandler {
	return &SSEHandler{analysis: analysis, attempts: attempts}
}

// StreamAnalysis handles GET /api/v1/analysis/{attempt_id}/stream
func (h *SSEHandler) StreamAnalysis(w http.ResponseWriter, r *http.Request) {
	userID, _ := getUserID(r)
	attemptID, err := uuid.Parse(chi.URLParam(r, "attempt_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid attempt id", "INVALID_ID")
		return
	}

	// Ownership check
	if !isCommitteeOrAdmin(r) {
		attempt, err := h.attempts.GetByID(r.Context(), attemptID)
		if err != nil || attempt == nil {
			writeError(w, http.StatusNotFound, "not found", "NOT_FOUND")
			return
		}
		if attempt.UserID == nil || *attempt.UserID != userID {
			writeError(w, http.StatusForbidden, "access denied", "FORBIDDEN")
			return
		}
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming not supported", "INTERNAL")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	lastStatus := ""

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			analysis, err := h.analysis.GetByAttemptID(ctx, attemptID)
			if err != nil || analysis == nil {
				fmt.Fprintf(w, ": keepalive\n\n")
				flusher.Flush()
				continue
			}

			status := string(analysis.Status)
			if status == lastStatus {
				fmt.Fprintf(w, ": keepalive\n\n")
				flusher.Flush()
				continue
			}

			lastStatus = status
			data := map[string]interface{}{"status": status}
			if status == "done" {
				data["dimension_scores"] = json.RawMessage(analysis.DimensionScores)
				data["consistency_score"] = analysis.ConsistencyScore
				data["essay_scores"] = json.RawMessage(analysis.EssayScores)
			}

			jsonData, _ := json.Marshal(data)
			fmt.Fprintf(w, "event: analysis\ndata: %s\n\n", jsonData)
			flusher.Flush()

			if status == "done" || status == "failed" {
				return
			}
		}
	}
}
