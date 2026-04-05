package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"invisionu-sjt/api/internal/model"
)

type AnalysisStore struct {
	db *sql.DB
}

func NewAnalysisStore(db *sql.DB) *AnalysisStore {
	return &AnalysisStore{db: db}
}

func (s *AnalysisStore) Create(ctx context.Context, attemptID uuid.UUID) (*model.Analysis, error) {
	a := &model.Analysis{}
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO analyses (attempt_id, status) VALUES ($1, 'pending')
		 ON CONFLICT (attempt_id) DO UPDATE SET status = 'pending'
		 RETURNING id, attempt_id, status, created_at`,
		attemptID,
	).Scan(&a.ID, &a.AttemptID, &a.Status, &a.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("AnalysisStore.Create: %w", err)
	}
	return a, nil
}

func (s *AnalysisStore) GetByAttemptID(ctx context.Context, attemptID uuid.UUID) (*model.Analysis, error) {
	a := &model.Analysis{}
	// pq cannot scan NULL JSONB into *json.RawMessage (named []byte type); use plain []byte.
	// pq cannot scan NULL INT into **int; use sql.NullInt64.
	var dimScores, redFlags, interviewRecs, adjustedScores, frictionBreakdown, essayScores, growthAreas, behavioralTags, dimExplanations []byte
	var consistency, tokensUsed sql.NullInt64
	var frictionScore sql.NullFloat64
	err := s.db.QueryRowContext(ctx,
		`SELECT id, attempt_id, status, dimension_scores, red_flags, interview_recs,
		        consistency_score, tokens_used, created_at,
		        friction_score, adjusted_scores, friction_breakdown, essay_scores,
		        growth_areas, behavioral_tags, dimension_explanations,
		        processing_started_at, processing_finished_at
		 FROM analyses WHERE attempt_id = $1`, attemptID,
	).Scan(&a.ID, &a.AttemptID, &a.Status, &dimScores, &redFlags,
		&interviewRecs, &consistency, &tokensUsed, &a.CreatedAt,
		&frictionScore, &adjustedScores, &frictionBreakdown, &essayScores,
		&growthAreas, &behavioralTags, &dimExplanations,
		&a.ProcessingStartedAt, &a.ProcessingFinishedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("AnalysisStore.GetByAttemptID: %w", err)
	}
	a.DimensionScores = json.RawMessage(dimScores)
	a.RedFlags = json.RawMessage(redFlags)
	a.InterviewRecs = json.RawMessage(interviewRecs)
	a.AdjustedScores = json.RawMessage(adjustedScores)
	a.FrictionBreakdown = json.RawMessage(frictionBreakdown)
	if consistency.Valid {
		v := int(consistency.Int64)
		a.ConsistencyScore = &v
	}
	if tokensUsed.Valid {
		v := int(tokensUsed.Int64)
		a.TokensUsed = &v
	}
	if frictionScore.Valid {
		a.FrictionScore = &frictionScore.Float64
	}
	a.EssayScores = json.RawMessage(essayScores)
	a.GrowthAreas = json.RawMessage(growthAreas)
	a.BehavioralTags = json.RawMessage(behavioralTags)
	a.DimensionExplanations = json.RawMessage(dimExplanations)
	return a, nil
}

// SaveExplanations saves dimension explanations and processing timestamps.
func (s *AnalysisStore) SaveExplanations(ctx context.Context, attemptID uuid.UUID, explanations json.RawMessage) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE analyses SET dimension_explanations = $2 WHERE attempt_id = $1`,
		attemptID, explanations)
	if err != nil {
		return fmt.Errorf("AnalysisStore.SaveExplanations: %w", err)
	}
	return nil
}

// MarkProcessingStart records when AI processing begins.
func (s *AnalysisStore) MarkProcessingStart(ctx context.Context, attemptID uuid.UUID) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE analyses SET processing_started_at = NOW(), status = 'processing' WHERE attempt_id = $1`,
		attemptID)
	return err
}

// MarkProcessingEnd records when AI processing finishes.
func (s *AnalysisStore) MarkProcessingEnd(ctx context.Context, attemptID uuid.UUID) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE analyses SET processing_finished_at = NOW() WHERE attempt_id = $1`,
		attemptID)
	return err
}

func (s *AnalysisStore) SaveEssayScores(ctx context.Context, attemptID uuid.UUID, essayScores json.RawMessage) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE analyses SET essay_scores = $2 WHERE attempt_id = $1`,
		attemptID, essayScores)
	if err != nil {
		return fmt.Errorf("AnalysisStore.SaveEssayScores: %w", err)
	}
	return nil
}


func (s *AnalysisStore) UpdateStatus(ctx context.Context, attemptID uuid.UUID, status model.AnalysisStatus) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE analyses SET status = $1 WHERE attempt_id = $2`, status, attemptID)
	if err != nil {
		return fmt.Errorf("AnalysisStore.UpdateStatus: %w", err)
	}
	return nil
}

func (s *AnalysisStore) SaveResult(ctx context.Context, attemptID uuid.UUID, scores map[string]int,
	consistency int, flags []model.RedFlag, recs []model.InterviewRec,
	rawResponse string, tokensUsed int) error {

	scoresJSON, err := json.Marshal(scores)
	if err != nil {
		return fmt.Errorf("AnalysisStore.SaveResult: marshal scores: %w", err)
	}

	flagsJSON, err := json.Marshal(flags)
	if err != nil {
		return fmt.Errorf("AnalysisStore.SaveResult: marshal flags: %w", err)
	}

	recsJSON, err := json.Marshal(recs)
	if err != nil {
		return fmt.Errorf("AnalysisStore.SaveResult: marshal recs: %w", err)
	}

	_, err = s.db.ExecContext(ctx,
		`UPDATE analyses SET status = 'done', dimension_scores = $1, red_flags = $2,
		 interview_recs = $3, consistency_score = $4, raw_response = $5, tokens_used = $6
		 WHERE attempt_id = $7`,
		scoresJSON, flagsJSON, recsJSON, consistency, rawResponse, tokensUsed, attemptID,
	)
	if err != nil {
		return fmt.Errorf("AnalysisStore.SaveResult: %w", err)
	}
	return nil
}

// SaveAdjustedScores writes the distance-traveled adjustment results to an existing analysis row.
func (s *AnalysisStore) SaveAdjustedScores(ctx context.Context, attemptID uuid.UUID, frictionScore float64, adjustedScores map[string]int, breakdown []byte) error {
	scoresJSON, err := json.Marshal(adjustedScores)
	if err != nil {
		return fmt.Errorf("AnalysisStore.SaveAdjustedScores: marshal: %w", err)
	}
	_, err = s.db.ExecContext(ctx,
		`UPDATE analyses
		 SET friction_score = $2, adjusted_scores = $3, friction_breakdown = $4
		 WHERE attempt_id = $1`,
		attemptID, frictionScore, scoresJSON, breakdown,
	)
	if err != nil {
		return fmt.Errorf("AnalysisStore.SaveAdjustedScores: %w", err)
	}
	return nil
}

func (s *AnalysisStore) MarkFailed(ctx context.Context, attemptID uuid.UUID, errMsg string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE analyses SET status = 'failed', raw_response = $1 WHERE attempt_id = $2`,
		errMsg, attemptID,
	)
	if err != nil {
		return fmt.Errorf("AnalysisStore.MarkFailed: %w", err)
	}
	return nil
}
