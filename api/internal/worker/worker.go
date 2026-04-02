package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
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

func New(rdb *redis.Client, attempts *store.AttemptStore, analysis *store.AnalysisStore, questions *store.QuestionStore, users *store.UserStore, essays *store.EssayStore, aiProvider, aiAPIKey, aiModel, aiBaseURL string) (*Worker, error) {
	provider, err := ai.New(aiProvider, aiAPIKey, aiModel, aiBaseURL)
	if err != nil {
		return nil, fmt.Errorf("worker.New: %w", err)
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

	if err := w.analysis.UpdateStatus(ctx, attemptID, model.StatusProcessing); err != nil {
		return fmt.Errorf("worker.processMessage: update status: %w", err)
	}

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

	result, rawResp1, tokens1, err := w.scoring.pass1Score(compactAnswers)
	if err != nil {
		return fmt.Errorf("runAnalysis: pass1: %w", err)
	}

	totalTokens := tokens1
	rawResponse := rawResp1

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

	log.Printf("worker: analysis done for %s (%d tokens)", attemptID, totalTokens)
	return nil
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
