package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"invisionu-sjt/api/internal/model"
)

type NotificationStore struct {
	db *sql.DB
}

func NewNotificationStore(db *sql.DB) *NotificationStore {
	return &NotificationStore{db: db}
}

func (s *NotificationStore) Create(ctx context.Context, userID uuid.UUID, typ, title, body, targetURL string) (*model.Notification, error) {
	n := &model.Notification{}
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO notifications (user_id, type, title, body, target_url)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, user_id, type, title, body, target_url, read, created_at`,
		userID, typ, title, nilStr(body), nilStr(targetURL),
	).Scan(&n.ID, &n.UserID, &n.Type, &n.Title, &n.Body, &n.TargetURL, &n.Read, &n.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("NotificationStore.Create: %w", err)
	}
	return n, nil
}

func (s *NotificationStore) ListByUser(ctx context.Context, userID uuid.UUID, limit int) ([]*model.Notification, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, user_id, type, title, body, target_url, read, created_at
		 FROM notifications WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2`,
		userID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("NotificationStore.ListByUser: %w", err)
	}
	defer rows.Close()

	var notifs []*model.Notification
	for rows.Next() {
		n := &model.Notification{}
		if err := rows.Scan(&n.ID, &n.UserID, &n.Type, &n.Title, &n.Body, &n.TargetURL, &n.Read, &n.CreatedAt); err != nil {
			return nil, fmt.Errorf("NotificationStore.ListByUser.Scan: %w", err)
		}
		notifs = append(notifs, n)
	}
	return notifs, nil
}

func (s *NotificationStore) UnreadCount(ctx context.Context, userID uuid.UUID) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND read = FALSE`, userID,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("NotificationStore.UnreadCount: %w", err)
	}
	return count, nil
}

func (s *NotificationStore) MarkRead(ctx context.Context, id, userID uuid.UUID) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE notifications SET read = TRUE WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return fmt.Errorf("NotificationStore.MarkRead: %w", err)
	}
	return nil
}

func (s *NotificationStore) MarkAllRead(ctx context.Context, userID uuid.UUID) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE notifications SET read = TRUE WHERE user_id = $1 AND read = FALSE`, userID)
	if err != nil {
		return fmt.Errorf("NotificationStore.MarkAllRead: %w", err)
	}
	return nil
}
