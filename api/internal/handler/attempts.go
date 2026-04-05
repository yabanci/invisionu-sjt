package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"invisionu-sjt/api/internal/model"
	"invisionu-sjt/api/internal/store"
	"github.com/redis/go-redis/v9"
)

type AttemptsHandler struct {
	attempts  *store.AttemptStore
	analysis  *store.AnalysisStore
	questions *store.QuestionStore
	invites   *store.InviteStore
	redis     *redis.Client
}

func NewAttemptsHandler(attempts *store.AttemptStore, analysis *store.AnalysisStore, questions *store.QuestionStore, invites *store.InviteStore, rdb *redis.Client) *AttemptsHandler {
	return &AttemptsHandler{attempts: attempts, analysis: analysis, questions: questions, invites: invites, redis: rdb}
}

func (h *AttemptsHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, _ := getUserID(r)

	var req struct {
		Channel     string `json:"channel"`
		Locale      string `json:"locale"`
		InviteToken string `json:"invite_token"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body", "INVALID_BODY")
		return
	}

	if req.Channel == "" {
		req.Channel = "web"
	}
	if req.Locale == "" {
		req.Locale = "en"
	}

	// Validate invite token if provided
	if req.InviteToken != "" {
		invite, err := h.invites.GetByToken(r.Context(), req.InviteToken)
		if err != nil {
			logError(r, "Create.GetInvite", err)
			writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
			return
		}
		if invite == nil {
			writeError(w, http.StatusBadRequest, "invalid invite token", "INVALID_INVITE")
			return
		}
		if invite.UsedBy != nil {
			writeError(w, http.StatusBadRequest, "invite already used", "INVITE_USED")
			return
		}
		if invite.ExpiresAt != nil && invite.ExpiresAt.Before(time.Now()) {
			writeError(w, http.StatusBadRequest, "invite expired", "INVITE_EXPIRED")
			return
		}
	}

	var uid *uuid.UUID
	if userID != uuid.Nil {
		uid = &userID
		// Enforce one active attempt per user — return existing uncompleted attempt.
		active, err := h.attempts.GetActiveAttempt(r.Context(), userID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
			return
		}
		if active != nil {
			writeJSON(w, http.StatusOK, active)
			return
		}
	}

	attempt, err := h.attempts.Create(r.Context(), uid, req.InviteToken, req.Channel, req.Locale)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create attempt", "INTERNAL")
		return
	}

	// Mark invite as used
	if req.InviteToken != "" && uid != nil {
		if err := h.invites.MarkUsed(r.Context(), req.InviteToken, *uid); err != nil {
			logError(r, "Create.MarkInviteUsed", err)
		}
	}

	writeJSON(w, http.StatusCreated, attempt)
}

func (h *AttemptsHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	userID, _ := getUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid attempt id", "INVALID_ID")
		return
	}

	attempt, err := h.attempts.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}
	if attempt == nil {
		writeError(w, http.StatusNotFound, "attempt not found", "NOT_FOUND")
		return
	}

	// Ownership check: candidates can only see their own attempts
	if !isCommitteeOrAdmin(r) && (attempt.UserID == nil || *attempt.UserID != userID) {
		writeError(w, http.StatusForbidden, "access denied", "FORBIDDEN")
		return
	}

	answers, err := h.attempts.GetAnswers(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"attempt":       attempt,
		"answers_count": len(answers),
		"answers":       answers,
	})
}

func (h *AttemptsHandler) SubmitAnswers(w http.ResponseWriter, r *http.Request) {
	userID, _ := getUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid attempt id", "INVALID_ID")
		return
	}

	attempt, err := h.attempts.GetByID(r.Context(), id)
	if err != nil || attempt == nil {
		writeError(w, http.StatusNotFound, "attempt not found", "NOT_FOUND")
		return
	}

	// Ownership check
	if attempt.UserID == nil || *attempt.UserID != userID {
		writeError(w, http.StatusForbidden, "access denied", "FORBIDDEN")
		return
	}

	if attempt.CompletedAt != nil {
		writeError(w, http.StatusBadRequest, "attempt already completed", "ALREADY_COMPLETED")
		return
	}

	var req struct {
		Answers []struct {
			QuestionID string         `json:"question_id"`
			Rankings   map[string]int `json:"rankings"`
		} `json:"answers"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body", "INVALID_BODY")
		return
	}

	for _, ans := range req.Answers {
		qID, err := uuid.Parse(ans.QuestionID)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid question_id: "+ans.QuestionID, "INVALID_ID")
			return
		}

		rankingsJSON, err := json.Marshal(ans.Rankings)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid rankings", "INVALID_RANKINGS")
			return
		}

		if _, err := h.attempts.SaveAnswer(r.Context(), id, qID, rankingsJSON); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to save answer", "INTERNAL")
			return
		}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"saved": len(req.Answers),
	})
}

func (h *AttemptsHandler) Complete(w http.ResponseWriter, r *http.Request) {
	userID, _ := getUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid attempt id", "INVALID_ID")
		return
	}

	attempt, err := h.attempts.GetByID(r.Context(), id)
	if err != nil || attempt == nil {
		writeError(w, http.StatusNotFound, "attempt not found", "NOT_FOUND")
		return
	}

	// Ownership check
	if attempt.UserID == nil || *attempt.UserID != userID {
		writeError(w, http.StatusForbidden, "access denied", "FORBIDDEN")
		return
	}

	if attempt.CompletedAt != nil {
		writeError(w, http.StatusBadRequest, "attempt already completed", "ALREADY_COMPLETED")
		return
	}

	if err := h.attempts.Complete(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to complete attempt", "INTERNAL")
		return
	}

	// Create analysis record and enqueue job
	analysis, err := h.analysis.Create(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create analysis", "INTERNAL")
		return
	}

	// Enqueue async analysis job via Redis Stream
	if err := h.enqueueAnalysis(r.Context(), id); err != nil {
		// Non-fatal: analysis record exists, worker will pick it up
		_ = err
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"attempt_id":  id,
		"analysis_id": analysis.ID,
		"status":      "pending",
	})
}

func (h *AttemptsHandler) enqueueAnalysis(ctx context.Context, attemptID uuid.UUID) error {
	return h.redis.XAdd(ctx, &redis.XAddArgs{
		Stream: "analysis:queue",
		Values: map[string]interface{}{
			"attempt_id": attemptID.String(),
		},
	}).Err()
}

type answersWithQuestions struct {
	Answers   []*model.Answer
	Questions map[uuid.UUID]*model.Question
}

func (h *AttemptsHandler) getAnswersWithQuestions(ctx context.Context, attemptID uuid.UUID) (*answersWithQuestions, error) {
	answers, err := h.attempts.GetAnswers(ctx, attemptID)
	if err != nil {
		return nil, err
	}

	qMap := make(map[uuid.UUID]*model.Question)
	allQ, err := h.questions.List(ctx)
	if err != nil {
		return nil, err
	}
	for _, q := range allQ {
		qMap[q.ID] = q
	}

	return &answersWithQuestions{Answers: answers, Questions: qMap}, nil
}
