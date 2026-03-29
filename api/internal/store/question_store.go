package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/invisionu/sjt-api/internal/model"
)

type QuestionStore struct {
	db *sql.DB
}

func NewQuestionStore(db *sql.DB) *QuestionStore {
	return &QuestionStore{db: db}
}

func (s *QuestionStore) List(ctx context.Context) ([]*model.Question, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, number, technique, dimension, body_ru, body_en, body_kk,
		        context_ru, context_en, context_kk, options, active, created_at
		 FROM questions WHERE active = TRUE ORDER BY number`)
	if err != nil {
		return nil, fmt.Errorf("QuestionStore.List: %w", err)
	}
	defer rows.Close()

	var questions []*model.Question
	for rows.Next() {
		q := &model.Question{}
		if err := rows.Scan(&q.ID, &q.Number, &q.Technique, &q.Dimension,
			&q.BodyRu, &q.BodyEn, &q.BodyKk, &q.ContextRu, &q.ContextEn, &q.ContextKk,
			&q.Options, &q.Active, &q.CreatedAt); err != nil {
			return nil, fmt.Errorf("QuestionStore.List: scan: %w", err)
		}
		questions = append(questions, q)
	}
	return questions, nil
}

func (s *QuestionStore) GetByID(ctx context.Context, id uuid.UUID) (*model.Question, error) {
	q := &model.Question{}
	err := s.db.QueryRowContext(ctx,
		`SELECT id, number, technique, dimension, body_ru, body_en, body_kk,
		        context_ru, context_en, context_kk, options, active, created_at
		 FROM questions WHERE id = $1`, id,
	).Scan(&q.ID, &q.Number, &q.Technique, &q.Dimension,
		&q.BodyRu, &q.BodyEn, &q.BodyKk, &q.ContextRu, &q.ContextEn, &q.ContextKk,
		&q.Options, &q.Active, &q.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("QuestionStore.GetByID: %w", err)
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
		`INSERT INTO questions (number, technique, dimension, body_ru, body_en, body_kk,
		 context_ru, context_en, context_kk, options)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		 ON CONFLICT DO NOTHING`)
	if err != nil {
		return fmt.Errorf("QuestionStore.BulkInsert: prepare: %w", err)
	}
	defer stmt.Close()

	for _, q := range questions {
		_, err := stmt.ExecContext(ctx, q.Number, q.Technique, q.Dimension,
			q.BodyRu, q.BodyEn, q.BodyKk, q.ContextRu, q.ContextEn, q.ContextKk, q.Options)
		if err != nil {
			return fmt.Errorf("QuestionStore.BulkInsert: exec q%d: %w", q.Number, err)
		}
	}

	return tx.Commit()
}
