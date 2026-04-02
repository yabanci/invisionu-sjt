package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"invisionu-sjt/api/internal/model"
	"invisionu-sjt/api/internal/store"
)

type QuestionsHandler struct {
	questions *store.QuestionStore
}

func NewQuestionsHandler(questions *store.QuestionStore) *QuestionsHandler {
	return &QuestionsHandler{questions: questions}
}

func (h *QuestionsHandler) List(w http.ResponseWriter, r *http.Request) {
	questions, err := h.questions.List(r.Context())
	if err != nil {
		logError(r, "Questions.List", err)
		writeError(w, http.StatusInternalServerError, "failed to fetch questions — check that migrations and seed have been run", "INTERNAL")
		return
	}
	if questions == nil {
		questions = []*model.Question{}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"questions": questions,
		"total":     len(questions),
	})
}

func (h *QuestionsHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid question id", "INVALID_ID")
		return
	}

	q, err := h.questions.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}
	if q == nil {
		writeError(w, http.StatusNotFound, "question not found", "NOT_FOUND")
		return
	}

	writeJSON(w, http.StatusOK, q)
}
