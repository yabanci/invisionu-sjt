package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"invisionu-sjt/api/internal/store"
)

type CandidatesHandler struct {
	users    *store.UserStore
	attempts *store.AttemptStore
	analysis *store.AnalysisStore
	essays   *store.EssayStore
}

func NewCandidatesHandler(users *store.UserStore, attempts *store.AttemptStore, analysis *store.AnalysisStore, essays *store.EssayStore) *CandidatesHandler {
	return &CandidatesHandler{users: users, attempts: attempts, analysis: analysis, essays: essays}
}

func (h *CandidatesHandler) List(w http.ResponseWriter, r *http.Request) {
	candidates, err := h.users.ListCandidates(r.Context())
	if err != nil {
		logError(r, "List.ListCandidates", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	result := make([]map[string]interface{}, 0, len(candidates))
	for _, u := range candidates {
		attempts, err := h.attempts.ListByUserID(r.Context(), u.ID)
		if err != nil {
			logError(r, "List.ListByUserID", err)
			attempts = nil
		}
		result = append(result, map[string]interface{}{
			"user":     u,
			"attempts": attempts,
		})
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"candidates": result,
		"total":      len(result),
	})
}

func (h *CandidatesHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id", "INVALID_ID")
		return
	}

	user, err := h.users.GetByID(r.Context(), id)
	if err != nil {
		logError(r, "GetByID.GetByID", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}
	if user == nil {
		writeError(w, http.StatusNotFound, "candidate not found", "NOT_FOUND")
		return
	}

	attempts, err := h.attempts.ListByUserID(r.Context(), id)
	if err != nil {
		logError(r, "GetByID.ListByUserID", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	var latestAnalysis interface{}
	var essayAnswers interface{}
	var essayQuestions interface{}
	for _, a := range attempts {
		if a.CompletedAt != nil {
			an, err := h.analysis.GetByAttemptID(r.Context(), a.ID)
			if err != nil {
				logError(r, "GetByID.GetByAttemptID", err)
				continue
			}
			if an != nil {
				latestAnalysis = an
			}
			ea, err := h.essays.GetAnswers(r.Context(), a.ID)
			if err != nil {
				logError(r, "GetByID.GetEssayAnswers", err)
			} else if len(ea) > 0 {
				essayAnswers = ea
			}
			break
		}
	}

	eq, err := h.essays.ListQuestions(r.Context())
	if err != nil {
		logError(r, "GetByID.ListEssayQuestions", err)
	} else if len(eq) > 0 {
		essayQuestions = eq
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"user":            user,
		"attempts":        attempts,
		"analysis":        latestAnalysis,
		"essay_answers":   essayAnswers,
		"essay_questions": essayQuestions,
	})
}

func (h *CandidatesHandler) GetPDF(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id", "INVALID_ID")
		return
	}

	user, err := h.users.GetByID(r.Context(), id)
	if err != nil {
		logError(r, "GetPDF.GetByID", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}
	if user == nil {
		writeError(w, http.StatusNotFound, "candidate not found", "NOT_FOUND")
		return
	}

	attempts, err := h.attempts.ListByUserID(r.Context(), id)
	if err != nil {
		logError(r, "GetPDF.ListByUserID", err)
	}

	var dimScores map[string]int
	var consistency *int

	for _, a := range attempts {
		if a.CompletedAt != nil {
			raw, err := h.analysis.GetByAttemptID(r.Context(), a.ID)
			if err != nil {
				logError(r, "GetPDF.GetByAttemptID", err)
				continue
			}
			if raw != nil {
				if raw.DimensionScores != nil {
					if err := json.Unmarshal(raw.DimensionScores, &dimScores); err != nil {
						logError(r, "GetPDF.UnmarshalScores", err)
					}
				}
				consistency = raw.ConsistencyScore
				break
			}
		}
	}

	dimNames := []string{
		"Challenge Injustice", "Growth Mindset", "Community Impact", "Teamwork",
		"Initiative", "Integrity", "Resilience", "Leadership w/o Status",
		"Interdisciplinary Thinking", "Access & Equity",
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("CANDIDATE PROFILE REPORT\nGenerated: %s\n\n", time.Now().Format("2006-01-02 15:04:05")))
	sb.WriteString(fmt.Sprintf("Name:  %s\n", safeStr(user.Name)))
	sb.WriteString(fmt.Sprintf("Email: %s\n", safeStr(user.Email)))
	if consistency != nil {
		sb.WriteString(fmt.Sprintf("Consistency Score: %d%%\n", *consistency))
	}
	sb.WriteString("\nDIMENSION SCORES\n")
	sb.WriteString(strings.Repeat("-", 40) + "\n")
	for i, name := range dimNames {
		score := dimScores[strconv.Itoa(i+1)]
		bar := strings.Repeat("█", score/5) + strings.Repeat("░", 20-score/5)
		sb.WriteString(fmt.Sprintf("%-30s %s %d\n", name, bar, score))
	}

	fname := fmt.Sprintf("candidate-%s-%s.txt", id.String()[:8], time.Now().Format("20060102"))
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fname))
	if _, err := w.Write([]byte(sb.String())); err != nil {
		logError(r, "GetPDF.Write", err)
	}
}
