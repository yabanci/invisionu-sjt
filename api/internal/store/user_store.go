package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"invisionu-sjt/api/internal/model"
)

type UserStore struct {
	db *sql.DB
}

func NewUserStore(db *sql.DB) *UserStore {
	return &UserStore{db: db}
}

func (s *UserStore) Create(ctx context.Context, email, password, name string, role model.Role) (*model.User, error) {
	u := &model.User{}
	var namePtr *string
	if name != "" {
		namePtr = &name
	}
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO users (email, password, name, role, locale) VALUES ($1, $2, $3, $4, 'en')
		 RETURNING id, email, name, role, locale, created_at`,
		email, password, namePtr, role,
	).Scan(&u.ID, &u.Email, &u.Name, &u.Role, &u.Locale, &u.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("UserStore.Create: %w", err)
	}
	return u, nil
}

func (s *UserStore) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	u := &model.User{}
	err := s.db.QueryRowContext(ctx,
		`SELECT id, email, password, role, locale, name, created_at FROM users WHERE email = $1`,
		email,
	).Scan(&u.ID, &u.Email, &u.Password, &u.Role, &u.Locale, &u.Name, &u.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("UserStore.GetByEmail: %w", err)
	}
	return u, nil
}

func (s *UserStore) GetByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	u := &model.User{}
	var frictionScore sql.NullFloat64
	err := s.db.QueryRowContext(ctx,
		`SELECT id, email, telegram_id, role, locale, name,
		        school_name, city, school_type, home_language, region_type,
		        friction_score, profile_completed, created_at,
		        candidate_status, status_note, status_changed_at,
		        blind_mode, onboarding_seen
		 FROM users WHERE id = $1`, id,
	).Scan(&u.ID, &u.Email, &u.TelegramID, &u.Role, &u.Locale, &u.Name,
		&u.SchoolName, &u.City, &u.SchoolType, &u.HomeLanguage, &u.RegionType,
		&frictionScore, &u.ProfileCompleted, &u.CreatedAt,
		&u.CandidateStatus, &u.StatusNote, &u.StatusChangedAt,
		&u.BlindMode, &u.OnboardingSeen)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("UserStore.GetByID: %w", err)
	}
	if frictionScore.Valid {
		u.FrictionScore = &frictionScore.Float64
	}
	return u, nil
}

func (s *UserStore) GetByTelegramID(ctx context.Context, telegramID int64) (*model.User, error) {
	u := &model.User{}
	var frictionScore sql.NullFloat64
	err := s.db.QueryRowContext(ctx,
		`SELECT id, email, telegram_id, role, locale, name,
		        school_name, city, school_type, home_language, region_type,
		        friction_score, profile_completed, created_at,
		        candidate_status, status_note, status_changed_at,
		        blind_mode, onboarding_seen
		 FROM users WHERE telegram_id = $1`, telegramID,
	).Scan(&u.ID, &u.Email, &u.TelegramID, &u.Role, &u.Locale, &u.Name,
		&u.SchoolName, &u.City, &u.SchoolType, &u.HomeLanguage, &u.RegionType,
		&frictionScore, &u.ProfileCompleted, &u.CreatedAt,
		&u.CandidateStatus, &u.StatusNote, &u.StatusChangedAt,
		&u.BlindMode, &u.OnboardingSeen)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("UserStore.GetByTelegramID: %w", err)
	}
	if frictionScore.Valid {
		u.FrictionScore = &frictionScore.Float64
	}
	return u, nil
}

func (s *UserStore) CreateTelegramUser(ctx context.Context, telegramID int64, name, locale string) (*model.User, error) {
	u := &model.User{}
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO users (telegram_id, name, role, locale) VALUES ($1, $2, 'candidate', $3)
		 ON CONFLICT (telegram_id) DO UPDATE SET name = EXCLUDED.name
		 RETURNING id, telegram_id, role, locale, name, created_at`,
		telegramID, name, locale,
	).Scan(&u.ID, &u.TelegramID, &u.Role, &u.Locale, &u.Name, &u.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("UserStore.CreateTelegramUser: %w", err)
	}
	return u, nil
}

func (s *UserStore) ListCandidates(ctx context.Context) ([]*model.User, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, email, telegram_id, role, locale, name,
		        school_name, city, school_type, home_language, region_type,
		        friction_score, profile_completed, created_at,
		        candidate_status, status_note, status_changed_at
		 FROM users WHERE role = 'candidate' ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("UserStore.ListCandidates: %w", err)
	}
	defer rows.Close()

	var users []*model.User
	for rows.Next() {
		u := &model.User{}
		var frictionScore sql.NullFloat64
		if err := rows.Scan(&u.ID, &u.Email, &u.TelegramID, &u.Role, &u.Locale, &u.Name,
			&u.SchoolName, &u.City, &u.SchoolType, &u.HomeLanguage, &u.RegionType,
			&frictionScore, &u.ProfileCompleted, &u.CreatedAt,
			&u.CandidateStatus, &u.StatusNote, &u.StatusChangedAt); err != nil {
			return nil, fmt.Errorf("UserStore.ListCandidates: scan: %w", err)
		}
		if frictionScore.Valid {
			u.FrictionScore = &frictionScore.Float64
		}
		users = append(users, u)
	}
	return users, nil
}

// UpdateCandidateStatus changes a candidate's shortlist status.
func (s *UserStore) UpdateCandidateStatus(ctx context.Context, userID, changedBy uuid.UUID, status, note string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE users SET candidate_status = $2, status_note = $3, status_changed_at = NOW(), status_changed_by = $4
		 WHERE id = $1`,
		userID, status, note, changedBy,
	)
	if err != nil {
		return fmt.Errorf("UserStore.UpdateCandidateStatus: %w", err)
	}
	return nil
}

// UpdatePreference updates a boolean user preference (blind_mode, onboarding_seen).
func (s *UserStore) UpdatePreference(ctx context.Context, userID uuid.UUID, field string, value bool) error {
	allowed := map[string]bool{"blind_mode": true, "onboarding_seen": true}
	if !allowed[field] {
		return fmt.Errorf("UserStore.UpdatePreference: invalid field: %s", field)
	}
	_, err := s.db.ExecContext(ctx,
		fmt.Sprintf(`UPDATE users SET %s = $2 WHERE id = $1`, field),
		userID, value,
	)
	if err != nil {
		return fmt.Errorf("UserStore.UpdatePreference: %w", err)
	}
	return nil
}

// GetAggregateStats returns aggregate statistics for admin dashboard.
func (s *UserStore) GetAggregateStats(ctx context.Context) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Status breakdown
	rows, err := s.db.QueryContext(ctx,
		`SELECT candidate_status, COUNT(*) FROM users WHERE role = 'candidate' GROUP BY candidate_status`)
	if err != nil {
		return nil, fmt.Errorf("UserStore.GetAggregateStats: %w", err)
	}
	defer rows.Close()

	statusCounts := make(map[string]int)
	for rows.Next() {
		var status string
		var count int
		rows.Scan(&status, &count)
		statusCounts[status] = count
	}
	stats["status_breakdown"] = statusCounts

	return stats, nil
}

// SaveProfile saves the candidate's background profile and computed friction score.
func (s *UserStore) SaveProfile(ctx context.Context, userID uuid.UUID, schoolName, city, homeLanguage, schoolType, regionType string, frictionScore float64) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE users
		 SET school_name = $2, city = $3, home_language = $4,
		     school_type = $5, region_type = $6,
		     friction_score = $7, profile_completed = TRUE
		 WHERE id = $1`,
		userID, schoolName, city, homeLanguage, schoolType, regionType, frictionScore,
	)
	if err != nil {
		return fmt.Errorf("UserStore.SaveProfile: %w", err)
	}
	return nil
}

func (s *UserStore) CreateSession(ctx context.Context, userID uuid.UUID, token, refreshToken string, expiresAt, refreshExpiresAt interface{}) (*model.Session, error) {
	sess := &model.Session{}
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO sessions (user_id, token, refresh_token, expires_at) VALUES ($1, $2, $3, $4)
		 RETURNING id, token, refresh_token, user_id, expires_at, created_at`,
		userID, token, refreshToken, expiresAt,
	).Scan(&sess.ID, &sess.Token, &sess.RefreshToken, &sess.UserID, &sess.ExpiresAt, &sess.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("UserStore.CreateSession: %w", err)
	}
	return sess, nil
}

func (s *UserStore) GetSessionByRefreshToken(ctx context.Context, refreshToken string) (*model.Session, error) {
	sess := &model.Session{}
	err := s.db.QueryRowContext(ctx,
		`SELECT id, token, refresh_token, user_id, expires_at, created_at FROM sessions WHERE refresh_token = $1 AND expires_at > NOW()`,
		refreshToken,
	).Scan(&sess.ID, &sess.Token, &sess.RefreshToken, &sess.UserID, &sess.ExpiresAt, &sess.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("UserStore.GetSessionByRefreshToken: %w", err)
	}
	return sess, nil
}

func (s *UserStore) DeleteSession(ctx context.Context, token string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token = $1`, token)
	if err != nil {
		return fmt.Errorf("UserStore.DeleteSession: %w", err)
	}
	return nil
}
