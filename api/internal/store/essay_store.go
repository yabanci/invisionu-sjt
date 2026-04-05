package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"invisionu-sjt/api/internal/model"
)

type EssayStore struct {
	db *sql.DB
}

func NewEssayStore(db *sql.DB) *EssayStore {
	return &EssayStore{db: db}
}

func (s *EssayStore) ListQuestions(ctx context.Context) ([]*model.EssayQuestion, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, number, body, dimension, active, created_at
		 FROM essay_questions WHERE active = TRUE ORDER BY number`)
	if err != nil {
		return nil, fmt.Errorf("EssayStore.ListQuestions: %w", err)
	}
	defer rows.Close()

	var questions []*model.EssayQuestion
	for rows.Next() {
		q := &model.EssayQuestion{}
		if err := rows.Scan(&q.ID, &q.Number, &q.Body, &q.Dimension, &q.Active, &q.CreatedAt); err != nil {
			return nil, fmt.Errorf("EssayStore.ListQuestions: scan: %w", err)
		}
		questions = append(questions, q)
	}
	return questions, nil
}

func (s *EssayStore) SaveAnswer(ctx context.Context, attemptID, essayQuestionID uuid.UUID, response string) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO essay_answers (attempt_id, essay_question_id, response)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (attempt_id, essay_question_id) DO UPDATE SET response = EXCLUDED.response`,
		attemptID, essayQuestionID, response)
	if err != nil {
		return fmt.Errorf("EssayStore.SaveAnswer: %w", err)
	}
	return nil
}

func (s *EssayStore) GetAnswers(ctx context.Context, attemptID uuid.UUID) ([]*model.EssayAnswer, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, attempt_id, essay_question_id, response, created_at
		 FROM essay_answers WHERE attempt_id = $1 ORDER BY created_at`, attemptID)
	if err != nil {
		return nil, fmt.Errorf("EssayStore.GetAnswers: %w", err)
	}
	defer rows.Close()

	var answers []*model.EssayAnswer
	for rows.Next() {
		a := &model.EssayAnswer{}
		if err := rows.Scan(&a.ID, &a.AttemptID, &a.EssayQuestionID, &a.Response, &a.CreatedAt); err != nil {
			return nil, fmt.Errorf("EssayStore.GetAnswers: scan: %w", err)
		}
		answers = append(answers, a)
	}
	return answers, nil
}

func (s *EssayStore) BulkInsert(ctx context.Context, questions []model.EssayQuestion) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("EssayStore.BulkInsert: begin: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck

	stmt, err := tx.PrepareContext(ctx,
		`INSERT INTO essay_questions (number, body, dimension)
		 VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`)
	if err != nil {
		return fmt.Errorf("EssayStore.BulkInsert: prepare: %w", err)
	}
	defer stmt.Close()

	for _, q := range questions {
		if _, err := stmt.ExecContext(ctx, q.Number, q.Body, q.Dimension); err != nil {
			return fmt.Errorf("EssayStore.BulkInsert: exec q%d: %w", q.Number, err)
		}
	}
	return tx.Commit()
}

// CreateQuestion creates a single essay question.
func (s *EssayStore) CreateQuestion(ctx context.Context, number int, body string, dimension int) (*model.EssayQuestion, error) {
	eq := &model.EssayQuestion{}
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO essay_questions (number, body, dimension)
		 VALUES ($1, $2, $3)
		 RETURNING id, number, body, dimension, active, created_at`,
		number, body, dimension,
	).Scan(&eq.ID, &eq.Number, &eq.Body, &eq.Dimension, &eq.Active, &eq.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("EssayStore.CreateQuestion: %w", err)
	}
	return eq, nil
}
