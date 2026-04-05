package handler

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"invisionu-sjt/api/internal/middleware"
	"invisionu-sjt/api/internal/store"
)

type AdminHandler struct {
	invites   *store.InviteStore
	users     *store.UserStore
	attempts  *store.AttemptStore
	analysis  *store.AnalysisStore
	questions *store.QuestionStore
	cohorts   *store.CohortStore
	audit     *store.AuditStore
}

func NewAdminHandler(invites *store.InviteStore, users *store.UserStore, attempts *store.AttemptStore, analysis *store.AnalysisStore, questions *store.QuestionStore, cohorts *store.CohortStore, audit *store.AuditStore) *AdminHandler {
	return &AdminHandler{invites: invites, users: users, attempts: attempts, analysis: analysis, questions: questions, cohorts: cohorts, audit: audit}
}

func (h *AdminHandler) CreateInvite(w http.ResponseWriter, r *http.Request) {
	adminID, ok := r.Context().Value(middleware.UserIDKey).(uuid.UUID)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "AUTH_REQUIRED")
		return
	}

	var req struct {
		Count     int    `json:"count"`
		ExpiresIn string `json:"expires_in"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body", "INVALID_BODY")
		return
	}

	if req.Count <= 0 {
		req.Count = 1
	}
	if req.Count > 100 {
		req.Count = 100
	}

	expiresIn := 7 * 24 * time.Hour
	if req.ExpiresIn != "" {
		if d, err := time.ParseDuration(req.ExpiresIn); err == nil {
			expiresIn = d
		}
	}

	invites := make([]interface{}, 0, req.Count)
	for i := 0; i < req.Count; i++ {
		inv, err := h.invites.Create(r.Context(), adminID, expiresIn)
		if err != nil {
			logError(r, "CreateInvite.Create", err)
			writeError(w, http.StatusInternalServerError, "failed to create invite", "INTERNAL")
			return
		}
		invites = append(invites, inv)
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"invites": invites,
	})
}

func (h *AdminHandler) ListInvites(w http.ResponseWriter, r *http.Request) {
	invites, err := h.invites.List(r.Context())
	if err != nil {
		logError(r, "ListInvites.List", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"invites": invites,
		"total":   len(invites),
	})
}

func (h *AdminHandler) DeleteInvite(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid invite id", "INVALID_ID")
		return
	}

	if err := h.invites.Delete(r.Context(), id); err != nil {
		logError(r, "DeleteInvite.Delete", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "deleted"})
}

func (h *AdminHandler) ExportCSV(w http.ResponseWriter, r *http.Request) {
	candidates, err := h.users.ListCandidates(r.Context())
	if err != nil {
		logError(r, "ExportCSV.ListCandidates", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"sjt-export-%s.csv\"", time.Now().Format("2006-01-02")))

	writer := csv.NewWriter(w)
	defer writer.Flush()

	if err := writer.Write([]string{
		"User ID", "Email", "Name", "Created At",
		"School Name", "School Type", "City", "Region Type", "Home Language", "Friction Score",
		"Attempt ID", "Started At", "Completed At",
		"Analysis Status", "Dim1", "Dim2", "Dim3", "Dim4", "Dim5",
		"Dim6", "Dim7", "Dim8", "Dim9", "Dim10", "Consistency",
		"AdjDim1", "AdjDim2", "AdjDim3", "AdjDim4", "AdjDim5",
		"AdjDim6", "AdjDim7", "AdjDim8", "AdjDim9", "AdjDim10",
	}); err != nil {
		logError(r, "ExportCSV.WriteHeader", err)
		return
	}

	for _, u := range candidates {
		attempts, err := h.attempts.ListByUserID(r.Context(), u.ID)
		if err != nil {
			logError(r, "ExportCSV.ListByUserID", err)
			continue
		}
		for _, a := range attempts {
			frictionStr := ""
			if u.FrictionScore != nil {
				frictionStr = fmt.Sprintf("%.3f", *u.FrictionScore)
			}
			row := []string{
				u.ID.String(),
				sanitizeCSV(safeStr(u.Email)),
				sanitizeCSV(safeStr(u.Name)),
				u.CreatedAt.Format(time.RFC3339),
				sanitizeCSV(safeStr(u.SchoolName)),
				safeStr(u.SchoolType),
				sanitizeCSV(safeStr(u.City)),
				safeStr(u.RegionType),
				safeStr(u.HomeLanguage),
				frictionStr,
				a.ID.String(),
				a.StartedAt.Format(time.RFC3339),
			}
			if a.CompletedAt != nil {
				row = append(row, a.CompletedAt.Format(time.RFC3339))
			} else {
				row = append(row, "")
			}

			an, err := h.analysis.GetByAttemptID(r.Context(), a.ID)
			if err != nil {
				logError(r, "ExportCSV.GetByAttemptID", err)
			}
			if an != nil {
				row = append(row, string(an.Status))
				scores := make(map[string]int)
				if an.DimensionScores != nil {
					if err := json.Unmarshal(an.DimensionScores, &scores); err != nil {
						logError(r, "ExportCSV.UnmarshalScores", err)
					}
				}
				for i := 1; i <= 10; i++ {
					row = append(row, strconv.Itoa(scores[strconv.Itoa(i)]))
				}
				if an.ConsistencyScore != nil {
					row = append(row, strconv.Itoa(*an.ConsistencyScore))
				} else {
					row = append(row, "")
				}
				// Adjusted scores
				adjScores := make(map[string]int)
				if an.AdjustedScores != nil {
					if err := json.Unmarshal(an.AdjustedScores, &adjScores); err != nil {
						logError(r, "ExportCSV.UnmarshalAdjScores", err)
					}
				}
				for i := 1; i <= 10; i++ {
					row = append(row, strconv.Itoa(adjScores[strconv.Itoa(i)]))
				}
			} else {
				row = append(row, "no_analysis")
				for i := 0; i < 21; i++ {
					row = append(row, "")
				}
			}
			if err := writer.Write(row); err != nil {
				logError(r, "ExportCSV.WriteRow", err)
			}
		}
	}
}

func (h *AdminHandler) Stats(w http.ResponseWriter, r *http.Request) {
	candidates, err := h.users.ListCandidates(r.Context())
	if err != nil {
		logError(r, "Stats.ListCandidates", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	qCount, err := h.questions.Count(r.Context())
	if err != nil {
		logError(r, "Stats.Count", err)
	}

	invites, err := h.invites.List(r.Context())
	if err != nil {
		logError(r, "Stats.ListInvites", err)
	}

	usedInvites := 0
	for _, inv := range invites {
		if inv.UsedAt != nil {
			usedInvites++
		}
	}

	// Completion count
	completed := 0
	pending := 0
	statusBreakdown := map[string]int{
		"pending":     0,
		"shortlisted": 0,
		"waitlisted":  0,
		"rejected":    0,
	}
	// Dimension averages
	dimTotals := make(map[string]int)
	dimCounts := make(map[string]int)

	for _, c := range candidates {
		statusBreakdown[c.CandidateStatus]++
		attempts, _ := h.attempts.ListByUserID(r.Context(), c.ID)
		hasCompleted := false
		for _, a := range attempts {
			if a.CompletedAt != nil {
				hasCompleted = true
				an, err := h.analysis.GetByAttemptID(r.Context(), a.ID)
				if err == nil && an != nil && an.DimensionScores != nil {
					var scores map[string]int
					if json.Unmarshal(an.DimensionScores, &scores) == nil {
						for dim, score := range scores {
							dimTotals[dim] += score
							dimCounts[dim]++
						}
					}
				}
			}
		}
		if hasCompleted {
			completed++
		} else {
			pending++
		}
	}

	dimAverages := make(map[string]int)
	for dim, total := range dimTotals {
		if dimCounts[dim] > 0 {
			dimAverages[dim] = total / dimCounts[dim]
		}
	}

	// Automation metrics: calculate average processing time
	var totalProcessingMs int64
	var processedCount int
	for _, c := range candidates {
		attempts, _ := h.attempts.ListByUserID(r.Context(), c.ID)
		for _, a := range attempts {
			if a.CompletedAt != nil {
				an, err := h.analysis.GetByAttemptID(r.Context(), a.ID)
				if err == nil && an != nil && an.ProcessingStartedAt != nil && an.ProcessingFinishedAt != nil {
					dur := an.ProcessingFinishedAt.Sub(*an.ProcessingStartedAt).Milliseconds()
					totalProcessingMs += dur
					processedCount++
				}
			}
		}
	}

	avgProcessingMs := 0
	if processedCount > 0 {
		avgProcessingMs = int(totalProcessingMs / int64(processedCount))
	}

	manualMinutesPerCandidate := 40 // industry average
	manualTotalHours := float64(len(candidates)*manualMinutesPerCandidate) / 60.0
	aiTotalMinutes := float64(totalProcessingMs) / 60000.0

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"total_candidates":   len(candidates),
		"completed":          completed,
		"pending":            pending,
		"total_questions":    qCount,
		"total_invites":      len(invites),
		"used_invites":       usedInvites,
		"status_breakdown":   statusBreakdown,
		"dimension_averages": dimAverages,
		"automation": map[string]interface{}{
			"avg_processing_ms":           avgProcessingMs,
			"total_processed":             processedCount,
			"manual_hours_equivalent":     manualTotalHours,
			"ai_minutes_total":            aiTotalMinutes,
			"time_saved_percent":          fmt.Sprintf("%.1f", 100.0*(1.0-aiTotalMinutes/(manualTotalHours*60.0+0.001))),
			"manual_minutes_per_candidate": manualMinutesPerCandidate,
		},
	})
}

// Cohort endpoints

func (h *AdminHandler) CreateCohort(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string     `json:"name"`
		Description string     `json:"description"`
		StartsAt    *time.Time `json:"starts_at"`
		EndsAt      *time.Time `json:"ends_at"`
	}
	if err := decode(r, &req); err != nil || req.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required", "INVALID_BODY")
		return
	}

	cohort, err := h.cohorts.Create(r.Context(), req.Name, req.Description, req.StartsAt, req.EndsAt)
	if err != nil {
		logError(r, "CreateCohort", err)
		writeError(w, http.StatusInternalServerError, "failed to create cohort", "INTERNAL")
		return
	}

	writeJSON(w, http.StatusCreated, cohort)
}

func (h *AdminHandler) ListCohorts(w http.ResponseWriter, r *http.Request) {
	cohorts, err := h.cohorts.List(r.Context())
	if err != nil {
		logError(r, "ListCohorts", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"cohorts": cohorts,
	})
}

func (h *AdminHandler) DeleteCohort(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid cohort id", "INVALID_ID")
		return
	}
	if err := h.cohorts.Delete(r.Context(), id); err != nil {
		logError(r, "DeleteCohort", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "deleted"})
}

// Audit log endpoint

func (h *AdminHandler) AuditLog(w http.ResponseWriter, r *http.Request) {
	entries, err := h.audit.List(r.Context(), 100, 0)
	if err != nil {
		logError(r, "AuditLog", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"entries": entries,
	})
}

func safeStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// sanitizeCSV prevents CSV injection by prefixing dangerous characters
func sanitizeCSV(s string) string {
	if len(s) == 0 {
		return s
	}
	dangerous := []string{"=", "+", "-", "@", "\t", "\r"}
	for _, d := range dangerous {
		if strings.HasPrefix(s, d) {
			return "'" + s
		}
	}
	return s
}
