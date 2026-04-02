package state

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	StateTTL  = 72 * time.Hour
	keyPrefix = "attempt:"
)

type Status string

const (
	StatusIdle       Status = "idle"
	StatusStarted    Status = "started"
	StatusProfiling  Status = "profiling"  // collecting background profile
	StatusInProgress Status = "in_progress"
	StatusPaused     Status = "paused"
	StatusCompleted  Status = "completed"
)

// ProfileStep tracks which profile question is being collected.
type ProfileStep string

const (
	ProfileStepSchool   ProfileStep = "school"
	ProfileStepCity     ProfileStep = "city"
	ProfileStepLanguage ProfileStep = "language"
)

type AttemptState struct {
	TelegramID    int64                    `json:"telegram_id"`
	AttemptID     string                   `json:"attempt_id"`
	CurrentQ      int                      `json:"current_q"`
	TotalQ        int                      `json:"total_q"`
	Answers       map[string]map[string]int `json:"answers"`
	Status        Status                   `json:"status"`
	Locale        string                   `json:"locale"`
	UpdatedAt     time.Time                `json:"updated_at"`
	Token         string                   `json:"token,omitempty"`
	// Profile collection fields
	ProfileStep     ProfileStep `json:"profile_step,omitempty"`
	ProfileSchool   string      `json:"profile_school,omitempty"`
	ProfileCity     string      `json:"profile_city,omitempty"`
	ProfileLanguage string      `json:"profile_language,omitempty"`
	// Essay phase fields
	EssayPhase   bool              `json:"essay_phase,omitempty"`
	CurrentEssay int               `json:"current_essay,omitempty"`
	TotalEssays  int               `json:"total_essays,omitempty"`
	EssayAnswers map[string]string `json:"essay_answers,omitempty"`
}

type Store struct {
	rdb *redis.Client
}

func NewStore(rdb *redis.Client) *Store {
	return &Store{rdb: rdb}
}

func (s *Store) key(telegramID int64) string {
	return fmt.Sprintf("%s%d", keyPrefix, telegramID)
}

func (s *Store) Get(ctx context.Context, telegramID int64) (*AttemptState, error) {
	val, err := s.rdb.Get(ctx, s.key(telegramID)).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("state.Get: %w", err)
	}

	var st AttemptState
	if err := json.Unmarshal([]byte(val), &st); err != nil {
		return nil, fmt.Errorf("state.Get: unmarshal: %w", err)
	}
	return &st, nil
}

func (s *Store) Save(ctx context.Context, st *AttemptState) error {
	st.UpdatedAt = time.Now()
	data, err := json.Marshal(st)
	if err != nil {
		return fmt.Errorf("state.Save: marshal: %w", err)
	}

	if err := s.rdb.Set(ctx, s.key(st.TelegramID), data, StateTTL).Err(); err != nil {
		return fmt.Errorf("state.Save: %w", err)
	}
	return nil
}

func (s *Store) Delete(ctx context.Context, telegramID int64) error {
	if err := s.rdb.Del(ctx, s.key(telegramID)).Err(); err != nil {
		return fmt.Errorf("state.Delete: %w", err)
	}
	return nil
}

func (s *Store) SetStatus(ctx context.Context, telegramID int64, status Status) error {
	st, err := s.Get(ctx, telegramID)
	if err != nil {
		return err
	}
	if st == nil {
		st = &AttemptState{TelegramID: telegramID}
	}
	st.Status = status
	return s.Save(ctx, st)
}
