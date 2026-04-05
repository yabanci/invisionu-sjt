package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"invisionu-sjt/api/internal/model"
)

type InterviewStore struct {
	db *sql.DB
}

func NewInterviewStore(db *sql.DB) *InterviewStore {
	return &InterviewStore{db: db}
}

func int64ArrayToInt(a pq.Int64Array) []int {
	result := make([]int, len(a))
	for i, v := range a {
		result[i] = int(v)
	}
	return result
}

func intToInt64Array(a []int) pq.Int64Array {
	result := make(pq.Int64Array, len(a))
	for i, v := range a {
		result[i] = int64(v)
	}
	return result
}

func (s *InterviewStore) CreateSession(ctx context.Context, candidateID, attemptID uuid.UUID, targetDims []int) (*model.InterviewSession, error) {
	sess := &model.InterviewSession{}
	var dims pq.Int64Array
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO interview_sessions (candidate_id, attempt_id, target_dimensions)
		 VALUES ($1, $2, $3)
		 RETURNING id, candidate_id, attempt_id, status, target_dimensions, created_at`,
		candidateID, attemptID, intToInt64Array(targetDims),
	).Scan(&sess.ID, &sess.CandidateID, &sess.AttemptID, &sess.Status, &dims, &sess.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("InterviewStore.CreateSession: %w", err)
	}
	sess.TargetDimensions = int64ArrayToInt(dims)
	return sess, nil
}

func (s *InterviewStore) GetSession(ctx context.Context, id uuid.UUID) (*model.InterviewSession, error) {
	sess := &model.InterviewSession{}
	var dims pq.Int64Array
	err := s.db.QueryRowContext(ctx,
		`SELECT id, candidate_id, attempt_id, status, target_dimensions, created_at, completed_at
		 FROM interview_sessions WHERE id = $1`, id,
	).Scan(&sess.ID, &sess.CandidateID, &sess.AttemptID, &sess.Status, &dims, &sess.CreatedAt, &sess.CompletedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("InterviewStore.GetSession: %w", err)
	}
	sess.TargetDimensions = int64ArrayToInt(dims)
	return sess, nil
}

func (s *InterviewStore) ListByCandidate(ctx context.Context, candidateID uuid.UUID) ([]*model.InterviewSession, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, candidate_id, attempt_id, status, target_dimensions, created_at, completed_at
		 FROM interview_sessions WHERE candidate_id = $1 ORDER BY created_at DESC`, candidateID,
	)
	if err != nil {
		return nil, fmt.Errorf("InterviewStore.ListByCandidate: %w", err)
	}
	defer rows.Close()

	var sessions []*model.InterviewSession
	for rows.Next() {
		s := &model.InterviewSession{}
		var dims pq.Int64Array
		if err := rows.Scan(&s.ID, &s.CandidateID, &s.AttemptID, &s.Status, &dims, &s.CreatedAt, &s.CompletedAt); err != nil {
			return nil, fmt.Errorf("InterviewStore.ListByCandidate.Scan: %w", err)
		}
		s.TargetDimensions = int64ArrayToInt(dims)
		sessions = append(sessions, s)
	}
	return sessions, nil
}

func (s *InterviewStore) CompleteSession(ctx context.Context, id uuid.UUID) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE interview_sessions SET status = 'completed', completed_at = NOW() WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("InterviewStore.CompleteSession: %w", err)
	}
	return nil
}

func (s *InterviewStore) AddMessage(ctx context.Context, sessionID uuid.UUID, role, content string, dimension *int) (*model.InterviewMessage, error) {
	msg := &model.InterviewMessage{}
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO interview_messages (session_id, role, content, dimension)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, session_id, role, content, dimension, created_at`,
		sessionID, role, content, dimension,
	).Scan(&msg.ID, &msg.SessionID, &msg.Role, &msg.Content, &msg.Dimension, &msg.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("InterviewStore.AddMessage: %w", err)
	}
	return msg, nil
}

func (s *InterviewStore) GetMessages(ctx context.Context, sessionID uuid.UUID) ([]*model.InterviewMessage, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, session_id, role, content, dimension, created_at
		 FROM interview_messages WHERE session_id = $1 ORDER BY created_at ASC`, sessionID,
	)
	if err != nil {
		return nil, fmt.Errorf("InterviewStore.GetMessages: %w", err)
	}
	defer rows.Close()

	var msgs []*model.InterviewMessage
	for rows.Next() {
		m := &model.InterviewMessage{}
		if err := rows.Scan(&m.ID, &m.SessionID, &m.Role, &m.Content, &m.Dimension, &m.CreatedAt); err != nil {
			return nil, fmt.Errorf("InterviewStore.GetMessages.Scan: %w", err)
		}
		msgs = append(msgs, m)
	}
	return msgs, nil
}
