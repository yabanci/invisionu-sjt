package handler

import (
	"encoding/json"
	"math"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"invisionu-sjt/api/internal/model"
	"invisionu-sjt/api/internal/store"
)

type HeatmapHandler struct {
	attempts *store.AttemptStore
	questions *store.QuestionStore
}

func NewHeatmapHandler(attempts *store.AttemptStore, questions *store.QuestionStore) *HeatmapHandler {
	return &HeatmapHandler{attempts: attempts, questions: questions}
}

// GetBehavioralTags computes behavioral tags from ranking patterns.
// GET /api/v1/candidates/{id}/behavioral
func (h *HeatmapHandler) GetBehavioralTags(w http.ResponseWriter, r *http.Request) {
	candidateID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id", "INVALID_ID")
		return
	}

	attempts, err := h.attempts.ListByUserID(r.Context(), candidateID)
	if err != nil {
		logError(r, "Heatmap.ListByUserID", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	var completedAttemptID uuid.UUID
	for _, a := range attempts {
		if a.CompletedAt != nil {
			completedAttemptID = a.ID
			break
		}
	}

	if completedAttemptID == uuid.Nil {
		writeJSON(w, http.StatusOK, map[string]interface{}{"tags": []model.BehavioralTag{}, "patterns": map[string]interface{}{}})
		return
	}

	answers, err := h.attempts.GetAnswers(r.Context(), completedAttemptID)
	if err != nil {
		logError(r, "Heatmap.GetAnswers", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	questions, err := h.questions.List(r.Context())
	if err != nil {
		logError(r, "Heatmap.ListQuestions", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	qMap := make(map[uuid.UUID]*model.Question)
	for _, q := range questions {
		qMap[q.ID] = q
	}

	tags, patterns := computeBehavioralProfile(answers, qMap)

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"tags":     tags,
		"patterns": patterns,
	})
}

func computeBehavioralProfile(answers []*model.Answer, questions map[uuid.UUID]*model.Question) ([]model.BehavioralTag, map[string]float64) {
	// Analyze ranking patterns across all answers
	patterns := map[string]float64{
		"collaborative":  0,
		"action_oriented": 0,
		"reflective":     0,
		"diplomatic":     0,
		"risk_taking":    0,
		"systematic":     0,
	}

	totalAnswers := float64(len(answers))
	if totalAnswers == 0 {
		return nil, patterns
	}

	for _, ans := range answers {
		q := questions[ans.QuestionID]
		if q == nil {
			continue
		}

		var rankings map[string]int
		if err := json.Unmarshal(ans.Rankings, &rankings); err != nil {
			continue
		}

		var opts []model.Option
		if err := json.Unmarshal(q.Options, &opts); err != nil {
			continue
		}

		// Analyze which options are ranked highest (rank 1 = most effective)
		for _, opt := range opts {
			rank, ok := rankings[opt.Label]
			if !ok {
				continue
			}

			text := opt.Text
			weight := float64(5-rank) / 4.0 // rank 1 → 1.0, rank 4 → 0.25

			// Simple keyword-based pattern detection
			if containsAny(text, "team", "together", "collaborate", "group", "collective") {
				patterns["collaborative"] += weight
			}
			if containsAny(text, "immediately", "act", "take charge", "step up", "initiative") {
				patterns["action_oriented"] += weight
			}
			if containsAny(text, "think", "consider", "analyze", "reflect", "understand") {
				patterns["reflective"] += weight
			}
			if containsAny(text, "discuss", "compromise", "negotiate", "mediate", "listen") {
				patterns["diplomatic"] += weight
			}
			if containsAny(text, "risk", "new", "challenge", "experiment", "change") {
				patterns["risk_taking"] += weight
			}
			if containsAny(text, "plan", "organize", "structure", "systematic", "process") {
				patterns["systematic"] += weight
			}
		}
	}

	// Normalize
	for k, v := range patterns {
		patterns[k] = math.Round(v/totalAnswers*100) / 100
	}

	// Generate tags for strong patterns (above threshold)
	var tags []model.BehavioralTag
	tagDefs := map[string]struct{ tag, desc string }{
		"collaborative":   {"Consensus-Seeker", "Consistently prioritizes collaborative and team-based approaches"},
		"action_oriented": {"Action-Oriented", "Tends to favor immediate action and taking initiative"},
		"reflective":      {"Reflective Decision-Maker", "Prefers to analyze and understand before acting"},
		"diplomatic":      {"Diplomatic", "Inclined toward negotiation, mediation, and finding common ground"},
		"risk_taking":     {"Risk-Tolerant", "Comfortable with uncertainty and willing to try new approaches"},
		"systematic":      {"Systematic Thinker", "Prefers structured, organized approaches to problems"},
	}

	// Find top patterns
	type patternScore struct {
		key   string
		score float64
	}
	var sorted []patternScore
	for k, v := range patterns {
		sorted = append(sorted, patternScore{k, v})
	}
	// Simple sort
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j].score > sorted[i].score {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	for i := 0; i < len(sorted) && i < 3; i++ {
		if sorted[i].score > 0.1 {
			def := tagDefs[sorted[i].key]
			tags = append(tags, model.BehavioralTag{
				Tag:         def.tag,
				Description: def.desc,
				Strength:    sorted[i].score,
			})
		}
	}

	return tags, patterns
}

func containsAny(text string, keywords ...string) bool {
	lower := strings.ToLower(text)
	for _, kw := range keywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}
