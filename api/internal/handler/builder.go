package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"invisionu-sjt/api/internal/store"
)

type BuilderHandler struct {
	questions *store.QuestionStore
	essays    *store.EssayStore
}

func NewBuilderHandler(questions *store.QuestionStore, essays *store.EssayStore) *BuilderHandler {
	return &BuilderHandler{questions: questions, essays: essays}
}

// CreateQuestion creates a new SJT question.
func (h *BuilderHandler) CreateQuestion(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Number    int                   `json:"number"`
		Technique string                `json:"technique"`
		Dimension int                   `json:"dimension"`
		Body      string                `json:"body"`
		Context   *string               `json:"context"`
		Options   []map[string]string   `json:"options"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body", "INVALID_BODY")
		return
	}

	if req.Body == "" || len(req.Options) != 4 || req.Dimension < 1 || req.Dimension > 10 {
		writeError(w, http.StatusBadRequest, "body, 4 options, and dimension (1-10) required", "VALIDATION_ERROR")
		return
	}

	validTechniques := map[string]bool{"FC": true, "RS": true, "PB": true, "FR": true, "TF": true, "DT": true}
	if !validTechniques[req.Technique] {
		writeError(w, http.StatusBadRequest, "technique must be FC, RS, PB, FR, TF, or DT", "VALIDATION_ERROR")
		return
	}

	for _, opt := range req.Options {
		if opt["label"] == "" || opt["text"] == "" {
			writeError(w, http.StatusBadRequest, "each option needs label and text", "VALIDATION_ERROR")
			return
		}
	}

	optJSON, err := json.Marshal(req.Options)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid options format", "INVALID_BODY")
		return
	}

	q, err := h.questions.Create(r.Context(), req.Number, req.Technique, req.Dimension, req.Body, req.Context, optJSON)
	if err != nil {
		logError(r, "Builder.CreateQuestion", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	writeJSON(w, http.StatusCreated, q)
}

// UpdateQuestion updates an existing question.
func (h *BuilderHandler) UpdateQuestion(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id", "INVALID_ID")
		return
	}

	var req struct {
		Body      *string               `json:"body"`
		Context   *string               `json:"context"`
		Options   []map[string]string   `json:"options"`
		Active    *bool                 `json:"active"`
		Technique *string               `json:"technique"`
		Dimension *int                  `json:"dimension"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body", "INVALID_BODY")
		return
	}

	if err := h.questions.Update(r.Context(), id, req.Body, req.Context, req.Options, req.Active, req.Technique, req.Dimension); err != nil {
		logError(r, "Builder.UpdateQuestion", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "updated"})
}

// ToggleQuestion activates or deactivates a question.
func (h *BuilderHandler) ToggleQuestion(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id", "INVALID_ID")
		return
	}

	var req struct {
		Active bool `json:"active"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body", "INVALID_BODY")
		return
	}

	if err := h.questions.Update(r.Context(), id, nil, nil, nil, &req.Active, nil, nil); err != nil {
		logError(r, "Builder.ToggleQuestion", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	writeJSON(w, http.StatusOK, map[string]bool{"active": req.Active})
}

// CreateEssayQuestion creates a new essay question.
func (h *BuilderHandler) CreateEssayQuestion(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Number    int    `json:"number"`
		Body      string `json:"body"`
		Dimension int    `json:"dimension"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body", "INVALID_BODY")
		return
	}

	if req.Body == "" || req.Dimension < 1 || req.Dimension > 10 {
		writeError(w, http.StatusBadRequest, "body and dimension (1-10) required", "VALIDATION_ERROR")
		return
	}

	eq, err := h.essays.CreateQuestion(r.Context(), req.Number, req.Body, req.Dimension)
	if err != nil {
		logError(r, "Builder.CreateEssayQuestion", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	writeJSON(w, http.StatusCreated, eq)
}
