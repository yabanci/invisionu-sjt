package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"invisionu-sjt/api/internal/store"
)

type AnalysisHandler struct {
	analysis *store.AnalysisStore
	attempts *store.AttemptStore
}

func NewAnalysisHandler(analysis *store.AnalysisStore, attempts *store.AttemptStore) *AnalysisHandler {
	return &AnalysisHandler{analysis: analysis, attempts: attempts}
}

func (h *AnalysisHandler) GetByAttemptID(w http.ResponseWriter, r *http.Request) {
	userID, _ := getUserID(r)
	attemptID, err := uuid.Parse(chi.URLParam(r, "attempt_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid attempt_id", "INVALID_ID")
		return
	}

	// Ownership check: candidates can only see their own analysis
	if !isCommitteeOrAdmin(r) {
		attempt, err := h.attempts.GetByID(r.Context(), attemptID)
		if err != nil || attempt == nil {
			writeError(w, http.StatusNotFound, "analysis not found", "NOT_FOUND")
			return
		}
		if attempt.UserID == nil || *attempt.UserID != userID {
			writeError(w, http.StatusForbidden, "access denied", "FORBIDDEN")
			return
		}
	}

	analysis, err := h.analysis.GetByAttemptID(r.Context(), attemptID)
	if err != nil {
		logError(r, "analysis.GetByAttemptID", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}
	if analysis == nil {
		writeError(w, http.StatusNotFound, "analysis not found", "NOT_FOUND")
		return
	}

	writeJSON(w, http.StatusOK, analysis)
}
