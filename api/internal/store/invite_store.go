package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/invisionu/sjt-api/internal/model"
)

type InviteStore struct {
	db *sql.DB
}

func NewInviteStore(db *sql.DB) *InviteStore {
	return &InviteStore{db: db}
}

func (s *InviteStore) Create(ctx context.Context, createdBy uuid.UUID, expiresIn time.Duration) (*model.Invite, error) {
	inv := &model.Invite{}
	expiresAt := time.Now().Add(expiresIn)
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO invites (created_by, expires_at)
		 VALUES ($1, $2)
		 RETURNING id, token, created_by, used_by, used_at, expires_at, created_at`,
		createdBy, expiresAt,
	).Scan(&inv.ID, &inv.Token, &inv.CreatedBy, &inv.UsedBy, &inv.UsedAt, &inv.ExpiresAt, &inv.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("InviteStore.Create: %w", err)
	}
	return inv, nil
}

func (s *InviteStore) GetByToken(ctx context.Context, token string) (*model.Invite, error) {
	inv := &model.Invite{}
	err := s.db.QueryRowContext(ctx,
		`SELECT id, token, created_by, used_by, used_at, expires_at, created_at
		 FROM invites WHERE token = $1`, token,
	).Scan(&inv.ID, &inv.Token, &inv.CreatedBy, &inv.UsedBy, &inv.UsedAt, &inv.ExpiresAt, &inv.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("InviteStore.GetByToken: %w", err)
	}
	return inv, nil
}

func (s *InviteStore) MarkUsed(ctx context.Context, token string, usedBy uuid.UUID) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE invites SET used_by = $1, used_at = NOW() WHERE token = $2`,
		usedBy, token,
	)
	if err != nil {
		return fmt.Errorf("InviteStore.MarkUsed: %w", err)
	}
	return nil
}

func (s *InviteStore) List(ctx context.Context) ([]*model.Invite, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, token, created_by, used_by, used_at, expires_at, created_at
		 FROM invites ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("InviteStore.List: %w", err)
	}
	defer rows.Close()

	var invites []*model.Invite
	for rows.Next() {
		inv := &model.Invite{}
		if err := rows.Scan(&inv.ID, &inv.Token, &inv.CreatedBy, &inv.UsedBy, &inv.UsedAt, &inv.ExpiresAt, &inv.CreatedAt); err != nil {
			return nil, fmt.Errorf("InviteStore.List: scan: %w", err)
		}
		invites = append(invites, inv)
	}
	return invites, nil
}

func (s *InviteStore) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM invites WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("InviteStore.Delete: %w", err)
	}
	return nil
}
