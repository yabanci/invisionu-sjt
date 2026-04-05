package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"invisionu-sjt/api/internal/model"
)

type WebhookStore struct {
	db *sql.DB
}

func NewWebhookStore(db *sql.DB) *WebhookStore {
	return &WebhookStore{db: db}
}

func (s *WebhookStore) Create(ctx context.Context, url string, events []string, secret string, createdBy uuid.UUID) (*model.Webhook, error) {
	w := &model.Webhook{}
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO webhooks (url, events, secret, created_by)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, url, events, secret, active, created_by, created_at`,
		url, pq.Array(events), nilStr(secret), createdBy,
	).Scan(&w.ID, &w.URL, pq.Array(&w.Events), &w.Secret, &w.Active, &w.CreatedBy, &w.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("WebhookStore.Create: %w", err)
	}
	return w, nil
}

func (s *WebhookStore) List(ctx context.Context) ([]*model.Webhook, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, url, events, active, created_by, created_at FROM webhooks ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("WebhookStore.List: %w", err)
	}
	defer rows.Close()

	var webhooks []*model.Webhook
	for rows.Next() {
		w := &model.Webhook{}
		if err := rows.Scan(&w.ID, &w.URL, pq.Array(&w.Events), &w.Active, &w.CreatedBy, &w.CreatedAt); err != nil {
			return nil, fmt.Errorf("WebhookStore.List.Scan: %w", err)
		}
		webhooks = append(webhooks, w)
	}
	return webhooks, nil
}

func (s *WebhookStore) ListByEvent(ctx context.Context, event string) ([]*model.Webhook, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, url, events, secret, active, created_by, created_at
		 FROM webhooks WHERE active = TRUE AND $1 = ANY(events)`, event,
	)
	if err != nil {
		return nil, fmt.Errorf("WebhookStore.ListByEvent: %w", err)
	}
	defer rows.Close()

	var webhooks []*model.Webhook
	for rows.Next() {
		w := &model.Webhook{}
		if err := rows.Scan(&w.ID, &w.URL, pq.Array(&w.Events), &w.Secret, &w.Active, &w.CreatedBy, &w.CreatedAt); err != nil {
			return nil, fmt.Errorf("WebhookStore.ListByEvent.Scan: %w", err)
		}
		webhooks = append(webhooks, w)
	}
	return webhooks, nil
}

func (s *WebhookStore) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM webhooks WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("WebhookStore.Delete: %w", err)
	}
	return nil
}
