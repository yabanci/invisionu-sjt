package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"invisionu-sjt/api/internal/model"
)

type QuestionStore struct {
	db *sql.DB
}

func NewQuestionStore(db *sql.DB) *QuestionStore {
	return &QuestionStore{db: db}
}

func (s *QuestionStore) List(ctx context.Context) ([]*model.Question, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, number, technique, dimension, body, context, options, ideal_ranking, active, created_at
		 FROM questions WHERE active = TRUE ORDER BY number`)
	if err != nil {
		return nil, fmt.Errorf("QuestionStore.List: %w", err)
	}
	defer rows.Close()

	var questions []*model.Question
	for rows.Next() {
		q := &model.Question{}
		var idealRanking []byte
		if err := rows.Scan(&q.ID, &q.Number, &q.Technique, &q.Dimension,
			&q.Body, &q.Context, &q.Options, &idealRanking, &q.Active, &q.CreatedAt); err != nil {
			return nil, fmt.Errorf("QuestionStore.List: scan: %w", err)
		}
		if idealRanking != nil {
			q.IdealRanking = json.RawMessage(idealRanking)
		}
		questions = append(questions, q)
	}
	return questions, nil
}

func (s *QuestionStore) GetByID(ctx context.Context, id uuid.UUID) (*model.Question, error) {
	q := &model.Question{}
	var idealRanking []byte
	err := s.db.QueryRowContext(ctx,
		`SELECT id, number, technique, dimension, body, context, options, ideal_ranking, active, created_at
		 FROM questions WHERE id = $1`, id,
	).Scan(&q.ID, &q.Number, &q.Technique, &q.Dimension,
		&q.Body, &q.Context, &q.Options, &idealRanking, &q.Active, &q.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("QuestionStore.GetByID: %w", err)
	}
	if idealRanking != nil {
		q.IdealRanking = json.RawMessage(idealRanking)
	}
	return q, nil
}

func (s *QuestionStore) Count(ctx context.Context) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM questions WHERE active = TRUE`).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("QuestionStore.Count: %w", err)
	}
	return count, nil
}

func (s *QuestionStore) BulkInsert(ctx context.Context, questions []model.Question) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("QuestionStore.BulkInsert: begin: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck

	stmt, err := tx.PrepareContext(ctx,
		`INSERT INTO questions (number, technique, dimension, body, context, options)
		 VALUES ($1,$2,$3,$4,$5,$6)
		 ON CONFLICT DO NOTHING`)
	if err != nil {
		return fmt.Errorf("QuestionStore.BulkInsert: prepare: %w", err)
	}
	defer stmt.Close()

	for _, q := range questions {
		_, err := stmt.ExecContext(ctx, q.Number, q.Technique, q.Dimension,
			q.Body, q.Context, q.Options)
		if err != nil {
			return fmt.Errorf("QuestionStore.BulkInsert: exec q%d: %w", q.Number, err)
		}
	}

	return tx.Commit()
}

// Create inserts a single question and returns it.
func (s *QuestionStore) Create(ctx context.Context, number int, technique string, dimension int, body string, context2 *string, options []byte) (*model.Question, error) {
	q := &model.Question{}
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO questions (number, technique, dimension, body, context, options)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, number, technique, dimension, body, context, options, active, created_at`,
		number, technique, dimension, body, context2, options,
	).Scan(&q.ID, &q.Number, &q.Technique, &q.Dimension, &q.Body, &q.Context, &q.Options, &q.Active, &q.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("QuestionStore.Create: %w", err)
	}
	return q, nil
}

// Update modifies question fields atomically (only non-nil values are updated).
func (s *QuestionStore) Update(ctx context.Context, id uuid.UUID, body, context2 *string, options []map[string]string, active *bool, technique *string, dimension *int) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("QuestionStore.Update: begin: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck

	// Lock the row to prevent concurrent modifications
	q := &model.Question{}
	var idealRanking []byte
	err = tx.QueryRowContext(ctx,
		`SELECT id, number, technique, dimension, body, context, options, ideal_ranking, active, created_at
		 FROM questions WHERE id = $1 FOR UPDATE`, id,
	).Scan(&q.ID, &q.Number, &q.Technique, &q.Dimension, &q.Body, &q.Context, &q.Options, &idealRanking, &q.Active, &q.CreatedAt)
	if err != nil {
		return fmt.Errorf("QuestionStore.Update: question not found")
	}

	newBody := q.Body
	if body != nil {
		newBody = *body
	}
	newContext := q.Context
	if context2 != nil {
		newContext = context2
	}
	newOptions := q.Options
	if options != nil {
		newOptions, _ = json.Marshal(options)
	}
	newActive := q.Active
	if active != nil {
		newActive = *active
	}
	newTechnique := q.Technique
	if technique != nil {
		newTechnique = *technique
	}
	newDimension := q.Dimension
	if dimension != nil {
		newDimension = *dimension
	}

	_, err = tx.ExecContext(ctx,
		`UPDATE questions SET body=$2, context=$3, options=$4, active=$5, technique=$6, dimension=$7 WHERE id=$1`,
		id, newBody, newContext, newOptions, newActive, newTechnique, newDimension,
	)
	if err != nil {
		return fmt.Errorf("QuestionStore.Update: %w", err)
	}
	return tx.Commit()
}

// ListAll returns all questions including inactive ones (for builder).
func (s *QuestionStore) ListAll(ctx context.Context) ([]*model.Question, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, number, technique, dimension, body, context, options, ideal_ranking, active, created_at
		 FROM questions ORDER BY number`)
	if err != nil {
		return nil, fmt.Errorf("QuestionStore.ListAll: %w", err)
	}
	defer rows.Close()

	var questions []*model.Question
	for rows.Next() {
		q := &model.Question{}
		var idealRanking []byte
		if err := rows.Scan(&q.ID, &q.Number, &q.Technique, &q.Dimension,
			&q.Body, &q.Context, &q.Options, &idealRanking, &q.Active, &q.CreatedAt); err != nil {
			return nil, fmt.Errorf("QuestionStore.ListAll: scan: %w", err)
		}
		if idealRanking != nil {
			q.IdealRanking = json.RawMessage(idealRanking)
		}
		questions = append(questions, q)
	}
	return questions, nil
}
