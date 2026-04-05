package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"invisionu-sjt/api/internal/ai"
	"invisionu-sjt/api/internal/distance"
	"invisionu-sjt/api/internal/model"
	"invisionu-sjt/api/internal/store"
	"github.com/redis/go-redis/v9"
)

const (
	streamKey     = "analysis:queue"
	consumerGroup = "workers"
	consumerName  = "worker-1"
)

type Worker struct {
	rdb       *redis.Client
	attempts  *store.AttemptStore
	analysis  *store.AnalysisStore
	questions *store.QuestionStore
	users     *store.UserStore
	essays    *store.EssayStore
	scoring   *scoringEngine
}

type FallbackConfig struct {
	Name     string
	Provider string
	APIKey   string
	Model    string
	BaseURL  string
}

func New(rdb *redis.Client, attempts *store.AttemptStore, analysis *store.AnalysisStore, questions *store.QuestionStore, users *store.UserStore, essays *store.EssayStore, aiProvider, aiAPIKey, aiModel, aiBaseURL string, fallbacks []FallbackConfig) (*Worker, error) {
	primary, err := ai.New(aiProvider, aiAPIKey, aiModel, aiBaseURL)
	if err != nil {
		return nil, fmt.Errorf("worker.New: %w", err)
	}

	// Wrap with failover if fallbacks exist
	var provider ai.Provider
	if len(fallbacks) > 0 {
		fbConfigs := make([]struct{ Name, Provider, APIKey, Model, BaseURL string }, len(fallbacks))
		for i, fb := range fallbacks {
			fbConfigs[i] = struct{ Name, Provider, APIKey, Model, BaseURL string }{
				Name: fb.Name, Provider: fb.Provider, APIKey: fb.APIKey, Model: fb.Model, BaseURL: fb.BaseURL,
			}
		}
		provider = ai.NewFailover(primary, aiProvider, fbConfigs)
	} else {
		provider = primary
	}

	return &Worker{
		rdb:       rdb,
		attempts:  attempts,
		analysis:  analysis,
		questions: questions,
		users:     users,
		essays:    essays,
		scoring:   newScoringEngine(provider),
	}, nil
}

func (w *Worker) Start(ctx context.Context) {
	w.rdb.XGroupCreateMkStream(ctx, streamKey, consumerGroup, "0") //nolint:errcheck

	log.Println("worker: started, listening on", streamKey)

	for {
		select {
		case <-ctx.Done():
			log.Println("worker: shutting down")
			return
		default:
		}

		msgs, err := w.rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    consumerGroup,
			Consumer: consumerName,
			Streams:  []string{streamKey, ">"},
			Count:    1,
			Block:    5 * time.Second,
		}).Result()

		if err == redis.Nil || err == context.Canceled {
			continue
		}
		if err != nil {
			log.Printf("worker: xreadgroup error: %v", err)
			time.Sleep(time.Second)
			continue
		}

		for _, stream := range msgs {
			for _, msg := range stream.Messages {
				if err := w.processMessage(ctx, msg); err != nil {
					log.Printf("worker: process error for msg %s: %v", msg.ID, err)
				}
				w.rdb.XAck(ctx, streamKey, consumerGroup, msg.ID) //nolint:errcheck
			}
		}
	}
}

func (w *Worker) processMessage(ctx context.Context, msg redis.XMessage) error {
	attemptIDStr, ok := msg.Values["attempt_id"].(string)
	if !ok {
		return fmt.Errorf("worker.processMessage: missing attempt_id")
	}

	attemptID, err := uuid.Parse(attemptIDStr)
	if err != nil {
		return fmt.Errorf("worker.processMessage: invalid attempt_id: %w", err)
	}

	log.Printf("worker: processing attempt %s", attemptID)

	_ = w.analysis.MarkProcessingStart(ctx, attemptID)

	if err := w.runAnalysis(ctx, attemptID); err != nil {
		log.Printf("worker: analysis failed for %s: %v", attemptID, err)
		_ = w.analysis.MarkFailed(ctx, attemptID, err.Error())
		return err
	}

	return nil
}

func (w *Worker) runAnalysis(ctx context.Context, attemptID uuid.UUID) error {
	answers, err := w.attempts.GetAnswers(ctx, attemptID)
	if err != nil {
		return fmt.Errorf("runAnalysis: get answers: %w", err)
	}
	if len(answers) == 0 {
		return fmt.Errorf("runAnalysis: no answers found")
	}

	allQuestions, err := w.questions.List(ctx)
	if err != nil {
		return fmt.Errorf("runAnalysis: load questions: %w", err)
	}

	questionByID := make(map[uuid.UUID]*model.Question, len(allQuestions))
	questionByNumber := make(map[int]*model.Question, len(allQuestions))
	for _, q := range allQuestions {
		questionByID[q.ID] = q
		questionByNumber[q.Number] = q
	}

	// Phase 1: Deterministic scoring using answer keys (ground truth)
	dimScoresFromKeys, consistencyFromKeys := scoreFromAnswerKeys(answers, questionByID)
	hasAnswerKeys := dimScoresFromKeys != nil

	compactAnswers := make([]model.CompactAnswer, 0, len(answers))
	for _, ans := range answers {
		q, ok := questionByID[ans.QuestionID]
		if !ok {
			continue
		}
		var rankings map[string]int
		if err := json.Unmarshal(ans.Rankings, &rankings); err != nil {
			continue
		}
		compactAnswers = append(compactAnswers, model.CompactAnswer{
			N: q.Number,
			T: q.Technique,
			D: q.Dimension,
			R: rankings,
		})
	}

	var result *model.ScoringResult
	var totalTokens int
	var rawResponse string

	if hasAnswerKeys {
		// Use deterministic scoring from answer keys — no AI needed for scores
		result = &model.ScoringResult{
			Scores:      dimScoresFromKeys,
			Consistency: consistencyFromKeys,
		}
		rawResponse = "scored-from-answer-keys"
		log.Printf("worker: %s scored deterministically from answer keys", attemptID)
	} else {
		// Fallback: AI-based scoring (no answer keys available)
		var rawResp1 string
		var tokens1 int
		var err error
		result, rawResp1, tokens1, err = w.scoring.pass1Score(compactAnswers)
		if err != nil {
			return fmt.Errorf("runAnalysis: pass1: %w", err)
		}
		totalTokens = tokens1
		rawResponse = rawResp1
	}

	flaggedDims := getDimsBelow(result.Scores, 60)
	var flags []model.RedFlag
	var recs []model.InterviewRec

	if len(flaggedDims) > 0 {
		insights, rawResp2, tokens2, err := w.scoring.pass2Insights(compactAnswers, questionByNumber, flaggedDims)
		if err != nil {
			log.Printf("runAnalysis: pass2 failed (non-fatal): %v", err)
		} else {
			flags = insights.RedFlags
			recs = insights.InterviewRecs
			totalTokens += tokens2
			rawResponse += "\n---PASS2---\n" + rawResp2
		}
	}

	if err := w.analysis.SaveResult(ctx, attemptID, result.Scores, result.Consistency, flags, recs, rawResponse, totalTokens); err != nil {
		return fmt.Errorf("runAnalysis: save result: %w", err)
	}

	w.applyFrictionAdjustment(ctx, attemptID, result.Scores)
	w.scoreEssays(ctx, attemptID)
	w.generateExplanations(ctx, attemptID, result.Scores, compactAnswers)
	_ = w.analysis.MarkProcessingEnd(ctx, attemptID)

	log.Printf("worker: analysis done for %s (%d tokens)", attemptID, totalTokens)
	return nil
}

func (w *Worker) generateExplanations(ctx context.Context, attemptID uuid.UUID, scores map[string]int, answers []model.CompactAnswer) {
	dimNames := []string{
		"Challenge Injustice", "Growth Mindset", "Community Impact", "Teamwork",
		"Initiative", "Integrity", "Resilience", "Leadership w/o Status",
		"Interdisciplinary Thinking", "Access & Equity",
	}

	dimDescriptions := []string{
		"willingness to speak up against unfairness and advocate for others, even at personal cost",
		"belief that abilities develop through effort, embracing feedback and viewing failure as a learning opportunity",
		"orientation toward collective benefit over individual gain, commitment to improving the lives of others",
		"ability to collaborate effectively, resolve interpersonal conflict, and elevate group performance",
		"taking proactive action without being asked, identifying and solving problems independently",
		"consistency between stated values and actions, maintaining honesty and transparency under pressure",
		"capacity to recover from setbacks, maintain focus under stress, and regulate emotions constructively",
		"ability to influence and inspire others through competence and character rather than title or authority",
		"connecting ideas across disciplines, demonstrating intellectual curiosity beyond one's primary field",
		"commitment to identifying and removing systemic barriers, ensuring fair opportunity for all",
	}

	explanations := make(map[string]string, 10)
	for i := 1; i <= 10; i++ {
		dimKey := fmt.Sprintf("%d", i)
		score := scores[dimKey]
		dimName := dimNames[i-1]
		dimDesc := dimDescriptions[i-1]

		qCount := 0
		techniques := make(map[string]int)
		for _, a := range answers {
			if a.D == i {
				qCount++
				techniques[a.T]++
			}
		}

		var techList []string
		for t, c := range techniques {
			techList = append(techList, fmt.Sprintf("%d %s", c, t))
		}
		techSummary := strings.Join(techList, ", ")

		level := "below average"
		pattern := "The candidate frequently ranked less effective options higher, suggesting a gap in this area."
		if score >= 85 {
			level = "excellent"
			pattern = "The candidate consistently identified and prioritized the most effective responses, demonstrating strong alignment with this competency."
		} else if score >= 70 {
			level = "good"
			pattern = "The candidate generally selected effective responses, with occasional deviations that may reflect situational interpretation rather than a values gap."
		} else if score >= 50 {
			level = "moderate"
			pattern = "The candidate showed mixed patterns — effective choices on some scenarios but less aligned rankings on others, suggesting developing competency."
		} else if score >= 35 {
			level = "below average"
			pattern = "The candidate ranked less effective options higher on most scenarios, which may indicate a different value framework or misunderstanding of the scenarios."
		} else {
			level = "low"
			pattern = "The candidate's rankings were largely misaligned with effective responses across scenarios, warranting further exploration in an interview."
		}

		explanations[dimKey] = fmt.Sprintf(
			"%s (%s): Score %d/100 (%s). This dimension measures %s. "+
				"Assessed across %d scenario(s) (%s). %s",
			dimName, dimKey, score, level, dimDesc, qCount, techSummary, pattern,
		)
	}

	explJSON, err := json.Marshal(explanations)
	if err != nil {
		log.Printf("generateExplanations: marshal: %v", err)
		return
	}

	if err := w.analysis.SaveExplanations(ctx, attemptID, explJSON); err != nil {
		log.Printf("generateExplanations: save: %v", err)
	}
}

func (w *Worker) scoreEssays(ctx context.Context, attemptID uuid.UUID) {
	essayAnswers, err := w.essays.GetAnswers(ctx, attemptID)
	if err != nil {
		log.Printf("scoreEssays: get answers: %v", err)
		return
	}
	if len(essayAnswers) == 0 {
		return
	}

	essayQuestions, err := w.essays.ListQuestions(ctx)
	if err != nil {
		log.Printf("scoreEssays: list questions: %v", err)
		return
	}
	eqByID := make(map[uuid.UUID]*model.EssayQuestion, len(essayQuestions))
	for _, eq := range essayQuestions {
		eqByID[eq.ID] = eq
	}

	var forScoring []*essayForScoring
	for _, ea := range essayAnswers {
		eq, ok := eqByID[ea.EssayQuestionID]
		if !ok {
			continue
		}
		forScoring = append(forScoring, &essayForScoring{
			QuestionID:   ea.EssayQuestionID.String(),
			QuestionBody: eq.Body,
			Response:     ea.Response,
		})
	}

	essayResult, _, _, err := w.scoring.pass3EssayScoring(forScoring)
	if err != nil {
		log.Printf("scoreEssays: pass3 failed (non-fatal): %v", err)
		return
	}

	essayJSON, err := json.Marshal(essayResult)
	if err != nil {
		log.Printf("scoreEssays: marshal: %v", err)
		return
	}

	if err := w.analysis.SaveEssayScores(ctx, attemptID, essayJSON); err != nil {
		log.Printf("scoreEssays: save: %v", err)
	}
}

func (w *Worker) applyFrictionAdjustment(ctx context.Context, attemptID uuid.UUID, rawScores map[string]int) {
	attempt, err := w.attempts.GetByID(ctx, attemptID)
	if err != nil || attempt == nil || attempt.UserID == nil {
		return
	}

	user, err := w.users.GetByID(ctx, *attempt.UserID)
	if err != nil || user == nil || !user.ProfileCompleted || user.FrictionScore == nil {
		return
	}

	schoolName := ""
	city := ""
	if user.SchoolName != nil {
		schoolName = *user.SchoolName
	}
	if user.City != nil {
		city = *user.City
	}

	frictionResult := distance.Calculate(distance.Profile{
		SchoolName: schoolName,
		City:       city,
	})

	adjusted := distance.AdjustScores(rawScores, *user.FrictionScore)

	breakdownJSON, err := json.Marshal(frictionResult)
	if err != nil {
		log.Printf("applyFrictionAdjustment: marshal breakdown: %v", err)
		return
	}

	if err := w.analysis.SaveAdjustedScores(ctx, attemptID, *user.FrictionScore, adjusted, breakdownJSON); err != nil {
		log.Printf("applyFrictionAdjustment: save: %v", err)
	}
}

// scoreFromAnswerKeys computes dimension scores deterministically using answer keys.
// Returns nil if no questions have answer keys.
//
// Scoring method per question:
//   Match candidate's ranking against ideal ranking.
//   Score = sum of (4 - |candidate_rank - ideal_rank|) for each option / max_possible
//   Perfect match = 100%, total opposite = 0%
//
// Technique weights applied:
//   FC=1.2, RS=1.3, PB=1.1, FR=0.9, TF=1.0, DT=1.0
func scoreFromAnswerKeys(answers []*model.Answer, questions map[uuid.UUID]*model.Question) (map[string]int, int) {
	techniqueWeights := map[string]float64{
		"FC": 1.2, "RS": 1.3, "PB": 1.1, "FR": 0.9, "TF": 1.0, "DT": 1.0,
	}

	type dimAccum struct {
		totalWeighted float64
		totalWeight   float64
	}

	dims := make(map[int]*dimAccum)
	hasKeys := false
	var matchScores []float64

	for _, ans := range answers {
		q, ok := questions[ans.QuestionID]
		if !ok || len(q.IdealRanking) == 0 {
			continue
		}

		var ideal map[string]int
		if err := json.Unmarshal(q.IdealRanking, &ideal); err != nil || len(ideal) == 0 {
			continue
		}
		hasKeys = true

		var candidateRankings map[string]int
		if err := json.Unmarshal(ans.Rankings, &candidateRankings); err != nil {
			continue
		}

		// Calculate match score: for each option, compare candidate rank to ideal rank
		// Perfect match on all 4 options = 12 points (3+3+3+3), worst = 0
		totalMatch := 0.0
		maxMatch := 0.0
		for label, idealRank := range ideal {
			candidateRank, ok := candidateRankings[label]
			if !ok {
				continue
			}
			diff := idealRank - candidateRank
			if diff < 0 {
				diff = -diff
			}
			totalMatch += float64(3 - diff) // 3=perfect, 0=worst (max diff is 3)
			maxMatch += 3.0
		}

		questionScore := 0.0
		if maxMatch > 0 {
			questionScore = (totalMatch / maxMatch) * 100.0
		}

		matchScores = append(matchScores, questionScore)

		// Apply technique weight
		weight := techniqueWeights[q.Technique]
		if weight == 0 {
			weight = 1.0
		}

		if dims[q.Dimension] == nil {
			dims[q.Dimension] = &dimAccum{}
		}
		dims[q.Dimension].totalWeighted += questionScore * weight
		dims[q.Dimension].totalWeight += weight
	}

	if !hasKeys {
		return nil, 0
	}

	// Calculate per-dimension scores
	scores := make(map[string]int, 10)
	for dim := 1; dim <= 10; dim++ {
		key := fmt.Sprintf("%d", dim)
		if acc, ok := dims[dim]; ok && acc.totalWeight > 0 {
			scores[key] = int(math.Round(acc.totalWeighted / acc.totalWeight))
		} else {
			scores[key] = 50 // neutral default for untested dimensions
		}
	}

	// Calculate consistency: standard deviation of per-question scores within each dimension
	// Low std dev = high consistency, high std dev = low consistency
	consistency := 75 // default
	if len(matchScores) >= 5 {
		mean := 0.0
		for _, s := range matchScores {
			mean += s
		}
		mean /= float64(len(matchScores))

		variance := 0.0
		for _, s := range matchScores {
			d := s - mean
			variance += d * d
		}
		variance /= float64(len(matchScores))
		stdDev := math.Sqrt(variance)

		// Map stdDev to consistency: stdDev=0 → 100%, stdDev=50 → 0%
		consistency = int(math.Round(math.Max(0, math.Min(100, 100-stdDev*2))))
	}

	return scores, consistency
}
