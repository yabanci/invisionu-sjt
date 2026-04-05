package handler

import (
	"encoding/json"
	"fmt"
	"html"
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
	audit    *store.AuditStore
}

func NewCandidatesHandler(users *store.UserStore, attempts *store.AttemptStore, analysis *store.AnalysisStore, essays *store.EssayStore, audit *store.AuditStore) *CandidatesHandler {
	return &CandidatesHandler{users: users, attempts: attempts, analysis: analysis, essays: essays, audit: audit}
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

		// Include analysis summary for sorting/display
		entry := map[string]interface{}{
			"user":     u,
			"attempts": attempts,
		}
		for _, a := range attempts {
			if a.CompletedAt != nil {
				an, err := h.analysis.GetByAttemptID(r.Context(), a.ID)
				if err == nil && an != nil && an.Status == "done" {
					entry["analysis_summary"] = map[string]interface{}{
						"dimension_scores":  an.DimensionScores,
						"consistency_score": an.ConsistencyScore,
						"essay_scores":      an.EssayScores,
					}
					break
				}
			}
		}

		result = append(result, entry)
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
				ea, err := h.essays.GetAnswers(r.Context(), a.ID)
				if err != nil {
					logError(r, "GetByID.GetEssayAnswers", err)
				} else if len(ea) > 0 {
					essayAnswers = ea
				}
				break // Only break when we found a completed attempt WITH analysis
			}
			// No analysis for this completed attempt — check next one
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
	var adjScores map[string]int
	var consistency *int
	var frictionScore *float64
	var essayScores json.RawMessage
	var redFlags json.RawMessage
	var interviewRecs json.RawMessage

	for _, a := range attempts {
		if a.CompletedAt != nil {
			raw, err := h.analysis.GetByAttemptID(r.Context(), a.ID)
			if err != nil {
				logError(r, "GetPDF.GetByAttemptID", err)
				continue
			}
			if raw != nil {
				if raw.DimensionScores != nil {
					json.Unmarshal(raw.DimensionScores, &dimScores) //nolint:errcheck
				}
				if raw.AdjustedScores != nil {
					json.Unmarshal(raw.AdjustedScores, &adjScores) //nolint:errcheck
				}
				consistency = raw.ConsistencyScore
				frictionScore = raw.FrictionScore
				essayScores = raw.EssayScores
				redFlags = raw.RedFlags
				interviewRecs = raw.InterviewRecs
				break
			}
		}
	}

	dimNames := []string{
		"Challenge Injustice", "Growth Mindset", "Community Impact", "Teamwork",
		"Initiative", "Integrity", "Resilience", "Leadership w/o Status",
		"Interdisciplinary Thinking", "Access & Equity",
	}

	// Generate HTML report
	var sb strings.Builder
	sb.WriteString(`<!DOCTYPE html><html><head><meta charset="utf-8"><title>Candidate Report</title>
<style>
body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif; max-width: 800px; margin: 0 auto; padding: 40px 20px; color: #1a1a1a; }
h1 { color: #166534; font-size: 24px; border-bottom: 2px solid #166534; padding-bottom: 8px; }
h2 { color: #166534; font-size: 18px; margin-top: 30px; }
.meta { color: #666; font-size: 14px; margin-bottom: 20px; }
table { width: 100%; border-collapse: collapse; margin: 15px 0; }
th, td { text-align: left; padding: 10px 12px; border-bottom: 1px solid #e5e7eb; font-size: 14px; }
th { background: #f9fafb; color: #666; font-weight: 600; text-transform: uppercase; font-size: 11px; letter-spacing: 0.5px; }
.bar { height: 12px; border-radius: 6px; display: inline-block; }
.bar-bg { background: #f3f4f6; width: 200px; height: 12px; border-radius: 6px; display: inline-block; position: relative; }
.bar-fill { height: 12px; border-radius: 6px; position: absolute; top: 0; left: 0; }
.green { background: #22c55e; }
.amber { background: #f59e0b; }
.red { background: #ef4444; }
.badge { display: inline-block; padding: 3px 10px; border-radius: 12px; font-size: 12px; font-weight: 600; }
.badge-green { background: #dcfce7; color: #166534; }
.badge-amber { background: #fef3c7; color: #92400e; }
.badge-red { background: #fef2f2; color: #991b1b; }
.badge-gray { background: #f3f4f6; color: #6b7280; }
.section { background: #f9fafb; border: 1px solid #e5e7eb; border-radius: 12px; padding: 20px; margin: 15px 0; }
.footer { margin-top: 40px; padding-top: 20px; border-top: 1px solid #e5e7eb; color: #999; font-size: 12px; }
@media print { body { padding: 0; } .section { break-inside: avoid; } }
</style></head><body>`)

	sb.WriteString(`<h1>inVision U — Candidate Profile Report</h1>`)
	sb.WriteString(fmt.Sprintf(`<div class="meta">Generated: %s</div>`, time.Now().Format("January 2, 2006 at 15:04")))

	// Candidate info
	sb.WriteString(`<div class="section">`)
	sb.WriteString(fmt.Sprintf(`<strong>Name:</strong> %s<br>`, html.EscapeString(safeStr(user.Name))))
	sb.WriteString(fmt.Sprintf(`<strong>Email:</strong> %s<br>`, html.EscapeString(safeStr(user.Email))))
	if user.SchoolName != nil {
		sb.WriteString(fmt.Sprintf(`<strong>School:</strong> %s`, html.EscapeString(safeStr(user.SchoolName))))
		if user.SchoolType != nil {
			sb.WriteString(fmt.Sprintf(` <span class="badge badge-gray">%s</span>`, safeStr(user.SchoolType)))
		}
		sb.WriteString(`<br>`)
	}
	if user.City != nil {
		sb.WriteString(fmt.Sprintf(`<strong>City:</strong> %s`, html.EscapeString(safeStr(user.City))))
		if user.RegionType != nil {
			sb.WriteString(fmt.Sprintf(` <span class="badge badge-gray">%s</span>`, safeStr(user.RegionType)))
		}
		sb.WriteString(`<br>`)
	}
	if frictionScore != nil {
		badgeClass := "badge-green"
		if *frictionScore > 0.6 {
			badgeClass = "badge-red"
		} else if *frictionScore > 0.3 {
			badgeClass = "badge-amber"
		}
		sb.WriteString(fmt.Sprintf(`<strong>Educational Friction:</strong> <span class="badge %s">%.2f / 1.0</span><br>`, badgeClass, *frictionScore))
	}
	if consistency != nil {
		sb.WriteString(fmt.Sprintf(`<strong>Consistency:</strong> %d%%<br>`, *consistency))
	}
	sb.WriteString(`</div>`)

	// Dimension scores
	sb.WriteString(`<h2>Leadership Dimension Scores</h2>`)
	sb.WriteString(`<table><tr><th>Dimension</th><th>Raw</th><th>Adjusted</th><th>Visual</th></tr>`)
	for i, name := range dimNames {
		key := strconv.Itoa(i + 1)
		raw := dimScores[key]
		adj := adjScores[key]
		barColor := "green"
		if raw < 50 {
			barColor = "red"
		} else if raw < 75 {
			barColor = "amber"
		}
		adjStr := "—"
		if adj > 0 {
			adjStr = strconv.Itoa(adj)
		}
		sb.WriteString(fmt.Sprintf(`<tr><td>%s</td><td>%d</td><td>%s</td><td><div class="bar-bg"><div class="bar-fill %s" style="width:%d%%"></div></div></td></tr>`,
			name, raw, adjStr, barColor, raw))
	}
	sb.WriteString(`</table>`)

	// Essay scores
	if len(essayScores) > 0 {
		var es struct {
			PerEssay []struct {
				Score            int    `json:"score"`
				CriticalThinking int    `json:"critical_thinking"`
				Argumentation    int    `json:"argumentation"`
				SelfReflection   int    `json:"self_reflection"`
				Specificity      int    `json:"specificity"`
				Feedback         string `json:"feedback"`
			} `json:"per_essay"`
			Overall int `json:"overall"`
		}
		if json.Unmarshal(essayScores, &es) == nil && len(es.PerEssay) > 0 {
			sb.WriteString(fmt.Sprintf(`<h2>Essay Assessment — Overall: %d/100</h2>`, es.Overall))
			sb.WriteString(`<table><tr><th>#</th><th>Score</th><th>Critical Thinking</th><th>Argumentation</th><th>Self-Reflection</th><th>Specificity</th></tr>`)
			for i, e := range es.PerEssay {
				sb.WriteString(fmt.Sprintf(`<tr><td>%d</td><td><strong>%d</strong></td><td>%d</td><td>%d</td><td>%d</td><td>%d</td></tr>`,
					i+1, e.Score, e.CriticalThinking, e.Argumentation, e.SelfReflection, e.Specificity))
			}
			sb.WriteString(`</table>`)
		}
	}

	// Red flags
	if len(redFlags) > 0 {
		var flags []struct {
			Dim      int    `json:"dim"`
			Severity string `json:"severity"`
			Note     string `json:"note"`
		}
		if json.Unmarshal(redFlags, &flags) == nil && len(flags) > 0 {
			sb.WriteString(`<h2>Red Flags</h2>`)
			for _, f := range flags {
				badgeClass := "badge-amber"
				if f.Severity == "high" {
					badgeClass = "badge-red"
				}
				dimName := "Unknown"
				if f.Dim >= 1 && f.Dim <= len(dimNames) {
					dimName = dimNames[f.Dim-1]
				}
				sb.WriteString(fmt.Sprintf(`<div class="section"><span class="badge %s">%s</span> <strong>%s</strong><br>%s</div>`,
					badgeClass, f.Severity, dimName, f.Note))
			}
		}
	}

	// Interview recs
	if len(interviewRecs) > 0 {
		var recs []struct {
			Dim      int    `json:"dim"`
			Question string `json:"question"`
			Why      string `json:"why"`
		}
		if json.Unmarshal(interviewRecs, &recs) == nil && len(recs) > 0 {
			sb.WriteString(`<h2>Suggested Interview Questions</h2>`)
			for i, rec := range recs {
				dimName := "Unknown"
				if rec.Dim >= 1 && rec.Dim <= len(dimNames) {
					dimName = dimNames[rec.Dim-1]
				}
				sb.WriteString(fmt.Sprintf(`<div class="section"><strong>%d. [%s]</strong> %s<br><em>Rationale: %s</em></div>`,
					i+1, dimName, rec.Question, rec.Why))
			}
		}
	}

	sb.WriteString(`<div class="footer">inVision University — Candidate Assessment Platform<br>This report is confidential and intended for committee use only.</div>`)
	sb.WriteString(`</body></html>`)

	fname := fmt.Sprintf("candidate-%s-%s.html", id.String()[:8], time.Now().Format("20060102"))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fname))
	if _, err := w.Write([]byte(sb.String())); err != nil {
		logError(r, "GetPDF.Write", err)
	}
}

// UpdateStatus handles PUT /api/v1/candidates/{id}/status
func (h *CandidatesHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id", "INVALID_ID")
		return
	}

	actorID, ok := getUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "AUTH_REQUIRED")
		return
	}

	var req struct {
		Status string `json:"status"`
		Note   string `json:"note"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body", "INVALID_BODY")
		return
	}

	valid := map[string]bool{"pending": true, "shortlisted": true, "waitlisted": true, "rejected": true}
	if !valid[req.Status] {
		writeError(w, http.StatusBadRequest, "status must be pending, shortlisted, waitlisted, or rejected", "INVALID_STATUS")
		return
	}

	if err := h.users.UpdateCandidateStatus(r.Context(), id, actorID, req.Status, req.Note); err != nil {
		logError(r, "UpdateStatus", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	// Audit log
	if h.audit != nil {
		_ = h.audit.Log(r.Context(), actorID, "status_change", "candidate", &id, map[string]string{
			"new_status": req.Status,
			"note":       req.Note,
		})
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": req.Status})
}

// SaveProctoring handles POST /api/v1/attempts/{id}/proctoring
func (h *CandidatesHandler) SaveProctoring(w http.ResponseWriter, r *http.Request) {
	userID, _ := getUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid attempt id", "INVALID_ID")
		return
	}

	// Ownership check
	attempt, err := h.attempts.GetByID(r.Context(), id)
	if err != nil || attempt == nil {
		writeError(w, http.StatusNotFound, "attempt not found", "NOT_FOUND")
		return
	}
	if attempt.UserID == nil || *attempt.UserID != userID {
		writeError(w, http.StatusForbidden, "access denied", "FORBIDDEN")
		return
	}

	var req struct {
		TimeSpent       int                    `json:"time_spent_seconds"`
		ProctoringFlags map[string]interface{} `json:"proctoring_flags"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body", "INVALID_BODY")
		return
	}

	flagsJSON, err := json.Marshal(req.ProctoringFlags)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid proctoring data", "INVALID_BODY")
		return
	}
	if err := h.attempts.SaveTimeAndProctoring(r.Context(), id, req.TimeSpent, flagsJSON); err != nil {
		logError(r, "SaveProctoring", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "saved"})
}
