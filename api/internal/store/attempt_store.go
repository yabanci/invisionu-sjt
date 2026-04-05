package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"invisionu-sjt/api/internal/model"
)

type AttemptStore struct {
	db *sql.DB
}

func NewAttemptStore(db *sql.DB) *AttemptStore {
	return &AttemptStore{db: db}
}

func (s *AttemptStore) Create(ctx context.Context, userID *uuid.UUID, inviteToken, channel, locale string) (*model.Attempt, error) {
	a := &model.Attempt{}
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO attempts (user_id, invite_token, channel, locale)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, user_id, invite_token, started_at, completed_at, channel, locale`,
		userID, nullableString(inviteToken), channel, locale,
	).Scan(&a.ID, &a.UserID, &a.InviteToken, &a.StartedAt, &a.CompletedAt, &a.Channel, &a.Locale)
	if err != nil {
		return nil, fmt.Errorf("AttemptStore.Create: %w", err)
	}
	return a, nil
}

func (s *AttemptStore) GetByID(ctx context.Context, id uuid.UUID) (*model.Attempt, error) {
	a := &model.Attempt{}
	err := s.db.QueryRowContext(ctx,
		`SELECT id, user_id, invite_token, started_at, completed_at, channel, locale
		 FROM attempts WHERE id = $1`, id,
	).Scan(&a.ID, &a.UserID, &a.InviteToken, &a.StartedAt, &a.CompletedAt, &a.Channel, &a.Locale)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("AttemptStore.GetByID: %w", err)
	}
	return a, nil
}

func (s *AttemptStore) Complete(ctx context.Context, id uuid.UUID) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE attempts SET completed_at = NOW() WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("AttemptStore.Complete: %w", err)
	}
	return nil
}

func (s *AttemptStore) SaveAnswer(ctx context.Context, attemptID, questionID uuid.UUID, rankings []byte) (*model.Answer, error) {
	ans := &model.Answer{}
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO answers (attempt_id, question_id, rankings) VALUES ($1, $2, $3)
		 ON CONFLICT (attempt_id, question_id) DO UPDATE SET rankings = EXCLUDED.rankings, answered_at = NOW()
		 RETURNING id, attempt_id, question_id, rankings, answered_at`,
		attemptID, questionID, rankings,
	).Scan(&ans.ID, &ans.AttemptID, &ans.QuestionID, &ans.Rankings, &ans.AnsweredAt)
	if err != nil {
		return nil, fmt.Errorf("AttemptStore.SaveAnswer: %w", err)
	}
	return ans, nil
}

func (s *AttemptStore) GetAnswers(ctx context.Context, attemptID uuid.UUID) ([]*model.Answer, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT ans.id, ans.attempt_id, ans.question_id, ans.rankings, ans.answered_at
		 FROM answers ans WHERE ans.attempt_id = $1 ORDER BY ans.answered_at`, attemptID)
	if err != nil {
		return nil, fmt.Errorf("AttemptStore.GetAnswers: %w", err)
	}
	defer rows.Close()

	var answers []*model.Answer
	for rows.Next() {
		a := &model.Answer{}
		if err := rows.Scan(&a.ID, &a.AttemptID, &a.QuestionID, &a.Rankings, &a.AnsweredAt); err != nil {
			return nil, fmt.Errorf("AttemptStore.GetAnswers: scan: %w", err)
		}
		answers = append(answers, a)
	}
	return answers, nil
}

func (s *AttemptStore) ListByUserID(ctx context.Context, userID uuid.UUID) ([]*model.Attempt, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, user_id, invite_token, started_at, completed_at, channel, locale
		 FROM attempts WHERE user_id = $1 ORDER BY started_at DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("AttemptStore.ListByUserID: %w", err)
	}
	defer rows.Close()

	var attempts []*model.Attempt
	for rows.Next() {
		a := &model.Attempt{}
		if err := rows.Scan(&a.ID, &a.UserID, &a.InviteToken, &a.StartedAt, &a.CompletedAt, &a.Channel, &a.Locale); err != nil {
			return nil, fmt.Errorf("AttemptStore.ListByUserID: scan: %w", err)
		}
		attempts = append(attempts, a)
	}
	return attempts, nil
}

// GetActiveAttempt returns the most recent uncompleted attempt for a user, or nil if none.
func (s *AttemptStore) GetActiveAttempt(ctx context.Context, userID uuid.UUID) (*model.Attempt, error) {
	a := &model.Attempt{}
	err := s.db.QueryRowContext(ctx,
		`SELECT id, user_id, invite_token, started_at, completed_at, channel, locale
		 FROM attempts WHERE user_id = $1 AND completed_at IS NULL
		 ORDER BY started_at DESC LIMIT 1`, userID,
	).Scan(&a.ID, &a.UserID, &a.InviteToken, &a.StartedAt, &a.CompletedAt, &a.Channel, &a.Locale)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("AttemptStore.GetActiveAttempt: %w", err)
	}
	return a, nil
}

func nullableString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// SaveTimeAndProctoring updates the attempt with time spent and proctoring flags.
func (s *AttemptStore) SaveTimeAndProctoring(ctx context.Context, attemptID uuid.UUID, timeSpent int, proctoringFlags []byte) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE attempts SET time_spent_seconds = $2, proctoring_flags = $3 WHERE id = $1`,
		attemptID, timeSpent, proctoringFlags,
	)
	if err != nil {
		return fmt.Errorf("AttemptStore.SaveTimeAndProctoring: %w", err)
	}
	return nil
}
