package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/invisionu/sjt-api/internal/store"
)

type AnalysisHandler struct {
	analysis *store.AnalysisStore
	attempts *store.AttemptStore
}

func NewAnalysisHandler(analysis *store.AnalysisStore, attempts *store.AttemptStore) *AnalysisHandler {
	return &AnalysisHandler{analysis: analysis, attempts: attempts}
}

func (h *AnalysisHandler) GetByAttemptID(w http.ResponseWriter, r *http.Request) {
	attemptID, err := uuid.Parse(chi.URLParam(r, "attempt_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid attempt_id", "INVALID_ID")
		return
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
