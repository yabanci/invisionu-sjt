package handler

import (
	"net/http"

	"invisionu-sjt/api/internal/store"
)

type MyStatusHandler struct {
	attempts *store.AttemptStore
	analysis *store.AnalysisStore
}

func NewMyStatusHandler(attempts *store.AttemptStore, analysis *store.AnalysisStore) *MyStatusHandler {
	return &MyStatusHandler{attempts: attempts, analysis: analysis}
}

// GetMyStatus returns the current user's attempt and analysis status.
// GET /api/v1/my-status
func (h *MyStatusHandler) GetMyStatus(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "AUTH_REQUIRED")
		return
	}

	attempts, err := h.attempts.ListByUserID(r.Context(), userID)
	if err != nil {
		logError(r, "MyStatus.ListByUserID", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	result := map[string]interface{}{
		"has_attempt":    false,
		"completed":      false,
		"has_analysis":   false,
		"attempt_id":     nil,
		"analysis_status": nil,
	}

	for _, a := range attempts {
		result["has_attempt"] = true
		result["attempt_id"] = a.ID.String()

		if a.CompletedAt != nil {
			result["completed"] = true

			an, err := h.analysis.GetByAttemptID(r.Context(), a.ID)
			if err != nil {
				logError(r, "MyStatus.GetAnalysis", err)
				continue
			}
			if an != nil {
				result["has_analysis"] = true
				result["analysis_status"] = an.Status
				if an.DimensionScores != nil {
					result["has_scores"] = true
				}
			}
			break
		}
	}

	writeJSON(w, http.StatusOK, result)
}
