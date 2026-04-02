package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Role string

const (
	RoleCandidate  Role = "candidate"
	RoleCommittee  Role = "committee"
	RoleAdmin      Role = "admin"
)

type User struct {
	ID               uuid.UUID  `json:"id"`
	Email            *string    `json:"email,omitempty"`
	Password         *string    `json:"-"`
	TelegramID       *int64     `json:"telegram_id,omitempty"`
	Role             Role       `json:"role"`
	Locale           string     `json:"locale"`
	Name             *string    `json:"name,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	// Distance Traveled profile fields
	SchoolName       *string    `json:"school_name,omitempty"`
	City             *string    `json:"city,omitempty"`
	SchoolType       *string    `json:"school_type,omitempty"`
	HomeLanguage     *string    `json:"home_language,omitempty"`
	RegionType       *string    `json:"region_type,omitempty"`
	FrictionScore    *float64   `json:"friction_score,omitempty"`
	ProfileCompleted bool       `json:"profile_completed"`
}

type Session struct {
	ID           uuid.UUID `json:"id"`
	Token        string    `json:"token"`
	RefreshToken *string   `json:"refresh_token,omitempty"`
	UserID       uuid.UUID `json:"user_id"`
	ExpiresAt    time.Time `json:"expires_at"`
	CreatedAt    time.Time `json:"created_at"`
}

type Option struct {
	Label string `json:"label"`
	Text  string `json:"text"`
}

type Question struct {
	ID        uuid.UUID       `json:"id"`
	Number    int             `json:"number"`
	Technique string          `json:"technique"`
	Dimension int             `json:"dimension"`
	Body      string          `json:"body"`
	Context   *string         `json:"context,omitempty"`
	Options   json.RawMessage `json:"options"`
	Active    bool            `json:"active"`
	CreatedAt time.Time       `json:"created_at"`
}

type Attempt struct {
	ID          uuid.UUID  `json:"id"`
	UserID      *uuid.UUID `json:"user_id,omitempty"`
	InviteToken *string    `json:"invite_token,omitempty"`
	StartedAt   time.Time  `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	Channel     string     `json:"channel"`
	Locale      string     `json:"locale"`
}

type Answer struct {
	ID         uuid.UUID       `json:"id"`
	AttemptID  uuid.UUID       `json:"attempt_id"`
	QuestionID uuid.UUID       `json:"question_id"`
	Rankings   json.RawMessage `json:"rankings"`
	AnsweredAt time.Time       `json:"answered_at"`
}

type AnalysisStatus string

const (
	StatusPending    AnalysisStatus = "pending"
	StatusProcessing AnalysisStatus = "processing"
	StatusDone       AnalysisStatus = "done"
	StatusFailed     AnalysisStatus = "failed"
)

type Analysis struct {
	ID               uuid.UUID       `json:"id"`
	AttemptID        uuid.UUID       `json:"attempt_id"`
	Status           AnalysisStatus  `json:"status"`
	DimensionScores  json.RawMessage `json:"dimension_scores,omitempty"`
	RedFlags         json.RawMessage `json:"red_flags,omitempty"`
	InterviewRecs    json.RawMessage `json:"interview_recs,omitempty"`
	ConsistencyScore *int            `json:"consistency_score,omitempty"`
	RawResponse      *string         `json:"-"`
	TokensUsed       *int            `json:"tokens_used,omitempty"`
	CreatedAt        time.Time       `json:"created_at"`
	// Distance Traveled fields
	FrictionScore    *float64        `json:"friction_score,omitempty"`
	AdjustedScores   json.RawMessage `json:"adjusted_scores,omitempty"`
	FrictionBreakdown json.RawMessage `json:"friction_breakdown,omitempty"`
	// Essay scores
	EssayScores      json.RawMessage `json:"essay_scores,omitempty"`
}

type EssayQuestion struct {
	ID        uuid.UUID `json:"id"`
	Number    int       `json:"number"`
	Body      string    `json:"body"`
	Dimension int       `json:"dimension"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
}

type EssayAnswer struct {
	ID              uuid.UUID `json:"id"`
	AttemptID       uuid.UUID `json:"attempt_id"`
	EssayQuestionID uuid.UUID `json:"essay_question_id"`
	Response        string    `json:"response"`
	CreatedAt       time.Time `json:"created_at"`
}

type Invite struct {
	ID        uuid.UUID  `json:"id"`
	Token     string     `json:"token"`
	CreatedBy *uuid.UUID `json:"created_by,omitempty"`
	UsedBy    *uuid.UUID `json:"used_by,omitempty"`
	UsedAt    *time.Time `json:"used_at,omitempty"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

// CompactAnswer for Claude API payload
type CompactAnswer struct {
	N int               `json:"n"`
	T string            `json:"t"`
	D int               `json:"d"`
	R map[string]int    `json:"r"`
}

type DimensionScore struct {
	Dimension int    `json:"dimension"`
	Name      string `json:"name"`
	Score     int    `json:"score"`
}

type RedFlag struct {
	Dim      int    `json:"dim"`
	Severity string `json:"severity"`
	Note     string `json:"note"`
}

type InterviewRec struct {
	Dim      int    `json:"dim"`
	Question string `json:"question"`
	Why      string `json:"why"`
}

type ScoringResult struct {
	Scores      map[string]int   `json:"scores"`
	Consistency int              `json:"consistency"`
	PairFlags   []PairFlag       `json:"pair_flags"`
}

type PairFlag struct {
	Pair  int `json:"pair"`
	Delta int `json:"delta"`
}

type InsightResult struct {
	RedFlags      []RedFlag      `json:"red_flags"`
	InterviewRecs []InterviewRec `json:"interview_recs"`
}

type EssayScoreResult struct {
	PerEssay []PerEssayScore `json:"per_essay"`
	Overall  int             `json:"overall"`
}

type PerEssayScore struct {
	EssayQuestionID  string `json:"essay_question_id"`
	CriticalThinking int    `json:"critical_thinking"`
	Argumentation    int    `json:"argumentation"`
	SelfReflection   int    `json:"self_reflection"`
	Specificity      int    `json:"specificity"`
	Score            int    `json:"score"`
	Feedback         string `json:"feedback"`
}
