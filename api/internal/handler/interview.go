package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"invisionu-sjt/api/internal/ai"
	"invisionu-sjt/api/internal/model"
	"invisionu-sjt/api/internal/store"
)

type InterviewHandler struct {
	interviews *store.InterviewStore
	analysis   *store.AnalysisStore
	attempts   *store.AttemptStore
	notifs     *store.NotificationStore
	aiClient   *ai.Client
}

func NewInterviewHandler(interviews *store.InterviewStore, analysis *store.AnalysisStore, attempts *store.AttemptStore, notifs *store.NotificationStore, aiClient *ai.Client) *InterviewHandler {
	return &InterviewHandler{interviews: interviews, analysis: analysis, attempts: attempts, notifs: notifs, aiClient: aiClient}
}

var dimNames = []string{
	"Challenge Injustice", "Growth Mindset", "Community Impact", "Teamwork",
	"Initiative", "Integrity", "Resilience", "Leadership w/o Status",
	"Interdisciplinary Thinking", "Access & Equity",
}

func (h *InterviewHandler) StartSession(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "AUTH_REQUIRED")
		return
	}

	var req struct {
		AttemptID string `json:"attempt_id"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body", "INVALID_BODY")
		return
	}

	attemptID, err := uuid.Parse(req.AttemptID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid attempt_id", "INVALID_ID")
		return
	}

	an, err := h.analysis.GetByAttemptID(r.Context(), attemptID)
	if err != nil || an == nil {
		writeError(w, http.StatusNotFound, "analysis not found", "NOT_FOUND")
		return
	}

	var scores map[string]int
	if an.DimensionScores != nil {
		json.Unmarshal(an.DimensionScores, &scores) //nolint:errcheck
	}

	targetDims := findWeakestDimensions(scores, 3)

	session, err := h.interviews.CreateSession(r.Context(), userID, attemptID, targetDims)
	if err != nil {
		logError(r, "StartSession", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	firstQ := h.generateQuestion(r, targetDims[0], nil)
	msg, _ := h.interviews.AddMessage(r.Context(), session.ID, "interviewer", firstQ, &targetDims[0])

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"session": session,
		"message": msg,
	})
}

func (h *InterviewHandler) SendMessage(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "AUTH_REQUIRED")
		return
	}

	sessionID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid session id", "INVALID_ID")
		return
	}

	session, err := h.interviews.GetSession(r.Context(), sessionID)
	if err != nil || session == nil {
		writeError(w, http.StatusNotFound, "session not found", "NOT_FOUND")
		return
	}
	if session.CandidateID != userID {
		writeError(w, http.StatusForbidden, "access denied", "FORBIDDEN")
		return
	}
	if session.Status != "active" {
		writeError(w, http.StatusBadRequest, "session already completed", "SESSION_COMPLETED")
		return
	}

	var req struct {
		Content string `json:"content"`
	}
	if err := decode(r, &req); err != nil || req.Content == "" {
		writeError(w, http.StatusBadRequest, "content required", "VALIDATION_ERROR")
		return
	}
	if len(req.Content) > 5000 {
		writeError(w, http.StatusBadRequest, "response too long", "VALIDATION_ERROR")
		return
	}

	candidateMsg, err := h.interviews.AddMessage(r.Context(), sessionID, "candidate", req.Content, nil)
	if err != nil {
		logError(r, "SendMessage.Save", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	messages, _ := h.interviews.GetMessages(r.Context(), sessionID)

	if len(messages) >= 10 {
		_ = h.interviews.CompleteSession(r.Context(), sessionID)
		if h.notifs != nil {
			h.notifs.Create(r.Context(), session.CandidateID, "interview_complete", //nolint:errcheck
				"Practice Interview Completed",
				"Your practice interview session has been completed.",
				"/portal")
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"candidate_message": candidateMsg,
			"ai_message":        nil,
			"session_completed":  true,
		})
		return
	}

	dimIndex := (len(messages) / 2) % len(session.TargetDimensions)
	targetDim := session.TargetDimensions[dimIndex]

	followUp := h.generateFollowUp(r, sessionID, messages, targetDim)
	aiMsg, _ := h.interviews.AddMessage(r.Context(), sessionID, "interviewer", followUp, &targetDim)

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"candidate_message": candidateMsg,
		"ai_message":        aiMsg,
		"session_completed":  false,
	})
}

func (h *InterviewHandler) GetSession(w http.ResponseWriter, r *http.Request) {
	userID, _ := getUserID(r)
	sessionID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id", "INVALID_ID")
		return
	}

	session, err := h.interviews.GetSession(r.Context(), sessionID)
	if err != nil || session == nil {
		writeError(w, http.StatusNotFound, "session not found", "NOT_FOUND")
		return
	}
	if !isCommitteeOrAdmin(r) && session.CandidateID != userID {
		writeError(w, http.StatusForbidden, "access denied", "FORBIDDEN")
		return
	}

	messages, _ := h.interviews.GetMessages(r.Context(), sessionID)

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"session":  session,
		"messages": messages,
	})
}

func (h *InterviewHandler) ListSessions(w http.ResponseWriter, r *http.Request) {
	candidateID, err := uuid.Parse(chi.URLParam(r, "candidate_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id", "INVALID_ID")
		return
	}

	sessions, err := h.interviews.ListByCandidate(r.Context(), candidateID)
	if err != nil {
		logError(r, "ListSessions", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{"sessions": sessions})
}

func (h *InterviewHandler) generateQuestion(_ *http.Request, dim int, _ []*model.InterviewMessage) string {
	dimName := getDimName(dim)

	prompt := fmt.Sprintf("You are an interview coach for university admissions. Generate ONE probing behavioral interview question targeting: %s. Ask about a specific past experience. Be direct, warm, professional. Just the question.", dimName)

	if h.aiClient != nil {
		resp, err := h.aiClient.Complete(nil, prompt)
		if err == nil && resp != "" {
			return resp
		}
	}

	fallbacks := map[int]string{
		1:  "Tell me about a time when you witnessed something unfair but chose not to act. What held you back?",
		2:  "Describe a situation where you had to learn something completely new under pressure.",
		3:  "What's the most meaningful contribution you've made to your community?",
		4:  "Tell me about a conflict within a team. How did you handle it?",
		5:  "Describe a time you saw a problem nobody else was addressing. What did you do?",
		6:  "Have you ever faced pressure to compromise your values? What happened?",
		7:  "Tell me about your biggest failure. How did you recover?",
		8:  "Describe a time you influenced a group without having formal authority.",
		9:  "How have you connected ideas from different fields to solve a problem?",
		10: "What barriers to education have you observed in your community? What did you do about them?",
	}

	if q, ok := fallbacks[dim]; ok {
		return q
	}
	return "Tell me about a challenging situation you faced and how you handled it."
}

func (h *InterviewHandler) generateFollowUp(r *http.Request, sessionID uuid.UUID, messages []*model.InterviewMessage, dim int) string {
	dimName := getDimName(dim)

	var convo string
	for _, m := range messages {
		role := "Interviewer"
		if m.Role == "candidate" {
			role = "Candidate"
		}
		convo += role + ": " + m.Content + "\n\n"
	}

	prompt := fmt.Sprintf("You are probing '%s'. Conversation:\n\n%s\nAsk ONE brief follow-up digging into reasoning, self-awareness, or specific actions.", dimName, convo)

	if h.aiClient != nil {
		resp, err := h.aiClient.Complete(r.Context(), prompt)
		if err == nil && resp != "" {
			return resp
		}
	}

	return "Can you tell me more about what specifically you did and what you learned?"
}

func getDimName(dim int) string {
	if dim >= 1 && dim <= len(dimNames) {
		return dimNames[dim-1]
	}
	return "Leadership"
}

func findWeakestDimensions(scores map[string]int, n int) []int {
	if len(scores) == 0 {
		return []int{1, 2, 3}
	}

	type ds struct {
		dim, score int
	}
	var list []ds
	for i := 1; i <= 10; i++ {
		list = append(list, ds{dim: i, score: scores[strconv.Itoa(i)]})
	}

	for i := 0; i < n && i < len(list); i++ {
		minIdx := i
		for j := i + 1; j < len(list); j++ {
			if list[j].score < list[minIdx].score {
				minIdx = j
			}
		}
		list[i], list[minIdx] = list[minIdx], list[i]
	}

	result := make([]int, 0, n)
	for i := 0; i < n && i < len(list); i++ {
		result = append(result, list[i].dim)
	}
	return result
}
