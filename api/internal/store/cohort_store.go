package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"invisionu-sjt/api/internal/model"
)

type CohortStore struct {
	db *sql.DB
}

func NewCohortStore(db *sql.DB) *CohortStore {
	return &CohortStore{db: db}
}

func (s *CohortStore) Create(ctx context.Context, name, description string, startsAt, endsAt *time.Time) (*model.Cohort, error) {
	c := &model.Cohort{}
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO cohorts (name, description, starts_at, ends_at) VALUES ($1, $2, $3, $4)
		 RETURNING id, name, description, starts_at, ends_at, active, created_at`,
		name, nilStr(description), startsAt, endsAt,
	).Scan(&c.ID, &c.Name, &c.Description, &c.StartsAt, &c.EndsAt, &c.Active, &c.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("CohortStore.Create: %w", err)
	}
	return c, nil
}

func (s *CohortStore) List(ctx context.Context) ([]*model.Cohort, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, name, description, starts_at, ends_at, active, created_at
		 FROM cohorts ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("CohortStore.List: %w", err)
	}
	defer rows.Close()

	var cohorts []*model.Cohort
	for rows.Next() {
		c := &model.Cohort{}
		if err := rows.Scan(&c.ID, &c.Name, &c.Description, &c.StartsAt, &c.EndsAt, &c.Active, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("CohortStore.List.Scan: %w", err)
		}
		cohorts = append(cohorts, c)
	}
	return cohorts, nil
}

func (s *CohortStore) GetByID(ctx context.Context, id uuid.UUID) (*model.Cohort, error) {
	c := &model.Cohort{}
	err := s.db.QueryRowContext(ctx,
		`SELECT id, name, description, starts_at, ends_at, active, created_at FROM cohorts WHERE id = $1`, id,
	).Scan(&c.ID, &c.Name, &c.Description, &c.StartsAt, &c.EndsAt, &c.Active, &c.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("CohortStore.GetByID: %w", err)
	}
	return c, nil
}

func (s *CohortStore) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM cohorts WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("CohortStore.Delete: %w", err)
	}
	return nil
}

func nilStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
