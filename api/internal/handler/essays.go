package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"invisionu-sjt/api/internal/store"
)

type EssayHandler struct {
	essays   *store.EssayStore
	attempts *store.AttemptStore
}

func NewEssayHandler(essays *store.EssayStore, attempts *store.AttemptStore) *EssayHandler {
	return &EssayHandler{essays: essays, attempts: attempts}
}

func (h *EssayHandler) ListQuestions(w http.ResponseWriter, r *http.Request) {
	questions, err := h.essays.ListQuestions(r.Context())
	if err != nil {
		logError(r, "EssayHandler.ListQuestions", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}
	writeJSON(w, http.StatusOK, questions)
}

func (h *EssayHandler) SubmitEssays(w http.ResponseWriter, r *http.Request) {
	attemptID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid attempt id", "INVALID_ID")
		return
	}

	attempt, err := h.attempts.GetByID(r.Context(), attemptID)
	if err != nil || attempt == nil {
		writeError(w, http.StatusNotFound, "attempt not found", "NOT_FOUND")
		return
	}

	var req struct {
		Answers []struct {
			EssayQuestionID string `json:"essay_question_id"`
			Response        string `json:"response"`
		} `json:"answers"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body", "INVALID_BODY")
		return
	}

	for _, ans := range req.Answers {
		eqID, err := uuid.Parse(ans.EssayQuestionID)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid essay_question_id: "+ans.EssayQuestionID, "INVALID_ID")
			return
		}
		if err := h.essays.SaveAnswer(r.Context(), attemptID, eqID, ans.Response); err != nil {
			logError(r, "EssayHandler.SubmitEssays.SaveAnswer", err)
			writeError(w, http.StatusInternalServerError, "failed to save essay", "INTERNAL")
			return
		}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"saved": len(req.Answers),
	})
}
