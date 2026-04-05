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
	// Shortlist workflow
	CandidateStatus  string     `json:"candidate_status,omitempty"`
	StatusNote       *string    `json:"status_note,omitempty"`
	StatusChangedAt  *time.Time `json:"status_changed_at,omitempty"`
	StatusChangedBy  *uuid.UUID `json:"status_changed_by,omitempty"`
	EmailNotifications bool     `json:"email_notifications"`
	BlindMode          bool     `json:"blind_mode"`
	OnboardingSeen     bool     `json:"onboarding_seen"`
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
	ID           uuid.UUID       `json:"id"`
	Number       int             `json:"number"`
	Technique    string          `json:"technique"`
	Dimension    int             `json:"dimension"`
	Body         string          `json:"body"`
	Context      *string         `json:"context,omitempty"`
	Options      json.RawMessage `json:"options"`
	IdealRanking json.RawMessage `json:"ideal_ranking,omitempty"` // answer key: {"A":1,"B":2,"C":3,"D":4}
	Active       bool            `json:"active"`
	CreatedAt    time.Time       `json:"created_at"`
}

type Attempt struct {
	ID          uuid.UUID  `json:"id"`
	UserID      *uuid.UUID `json:"user_id,omitempty"`
	InviteToken *string    `json:"invite_token,omitempty"`
	StartedAt   time.Time  `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	Channel         string          `json:"channel"`
	Locale          string          `json:"locale"`
	CohortID        *uuid.UUID      `json:"cohort_id,omitempty"`
	TimeSpentSeconds *int           `json:"time_spent_seconds,omitempty"`
	ProctoringFlags json.RawMessage `json:"proctoring_flags,omitempty"`
}

type Cohort struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	Description *string    `json:"description,omitempty"`
	StartsAt    *time.Time `json:"starts_at,omitempty"`
	EndsAt      *time.Time `json:"ends_at,omitempty"`
	Active      bool       `json:"active"`
	CreatedAt   time.Time  `json:"created_at"`
}

type AuditEntry struct {
	ID         uuid.UUID       `json:"id"`
	ActorID    uuid.UUID       `json:"actor_id"`
	Action     string          `json:"action"`
	TargetType string          `json:"target_type"`
	TargetID   *uuid.UUID      `json:"target_id,omitempty"`
	Metadata   json.RawMessage `json:"metadata,omitempty"`
	CreatedAt  time.Time       `json:"created_at"`
	ActorName  *string         `json:"actor_name,omitempty"`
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
	// Growth + behavioral analysis
	GrowthAreas           json.RawMessage `json:"growth_areas,omitempty"`
	BehavioralTags        json.RawMessage `json:"behavioral_tags,omitempty"`
	// Explainability
	DimensionExplanations json.RawMessage `json:"dimension_explanations,omitempty"`
	ProcessingStartedAt   *time.Time      `json:"processing_started_at,omitempty"`
	ProcessingFinishedAt  *time.Time      `json:"processing_finished_at,omitempty"`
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

// Interview Simulator

type InterviewSession struct {
	ID               uuid.UUID  `json:"id"`
	CandidateID      uuid.UUID  `json:"candidate_id"`
	AttemptID        uuid.UUID  `json:"attempt_id"`
	Status           string     `json:"status"`
	TargetDimensions []int      `json:"target_dimensions"`
	CreatedAt        time.Time  `json:"created_at"`
	CompletedAt      *time.Time `json:"completed_at,omitempty"`
}

type InterviewMessage struct {
	ID        uuid.UUID `json:"id"`
	SessionID uuid.UUID `json:"session_id"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	Dimension *int      `json:"dimension,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// Notifications

type Notification struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	Body      *string   `json:"body,omitempty"`
	TargetURL *string   `json:"target_url,omitempty"`
	Read      bool      `json:"read"`
	CreatedAt time.Time `json:"created_at"`
}

// Webhooks

type Webhook struct {
	ID        uuid.UUID `json:"id"`
	URL       string    `json:"url"`
	Events    []string  `json:"events"`
	Secret    *string   `json:"secret,omitempty"`
	Active    bool      `json:"active"`
	CreatedBy *uuid.UUID `json:"created_by,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// Growth + Behavioral

type GrowthArea struct {
	Dimension  int    `json:"dimension"`
	Name       string `json:"name"`
	Potential  string `json:"potential"`
	Confidence string `json:"confidence"`
	Reasoning  string `json:"reasoning"`
}

type BehavioralTag struct {
	Tag         string  `json:"tag"`
	Description string  `json:"description"`
	Strength    float64 `json:"strength"`
}
