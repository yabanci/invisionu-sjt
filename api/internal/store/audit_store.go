package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"invisionu-sjt/api/internal/model"
)

type AuditStore struct {
	db *sql.DB
}

func NewAuditStore(db *sql.DB) *AuditStore {
	return &AuditStore{db: db}
}

func (s *AuditStore) Log(ctx context.Context, actorID uuid.UUID, action, targetType string, targetID *uuid.UUID, metadata interface{}) error {
	var metaJSON []byte
	if metadata != nil {
		var err error
		metaJSON, err = json.Marshal(metadata)
		if err != nil {
			return fmt.Errorf("AuditStore.Log: marshal: %w", err)
		}
	}

	_, err := s.db.ExecContext(ctx,
		`INSERT INTO audit_log (actor_id, action, target_type, target_id, metadata) VALUES ($1, $2, $3, $4, $5)`,
		actorID, action, targetType, targetID, metaJSON,
	)
	if err != nil {
		return fmt.Errorf("AuditStore.Log: %w", err)
	}
	return nil
}

func (s *AuditStore) List(ctx context.Context, limit, offset int) ([]*model.AuditEntry, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT a.id, a.actor_id, a.action, a.target_type, a.target_id, a.metadata, a.created_at, u.name
		 FROM audit_log a
		 LEFT JOIN users u ON u.id = a.actor_id
		 ORDER BY a.created_at DESC
		 LIMIT $1 OFFSET $2`, limit, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("AuditStore.List: %w", err)
	}
	defer rows.Close()

	var entries []*model.AuditEntry
	for rows.Next() {
		e := &model.AuditEntry{}
		var meta []byte
		if err := rows.Scan(&e.ID, &e.ActorID, &e.Action, &e.TargetType, &e.TargetID, &meta, &e.CreatedAt, &e.ActorName); err != nil {
			return nil, fmt.Errorf("AuditStore.List.Scan: %w", err)
		}
		if meta != nil {
			e.Metadata = json.RawMessage(meta)
		}
		entries = append(entries, e)
	}
	return entries, nil
}
