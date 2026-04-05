package handler

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode"

	"invisionu-sjt/api/internal/auth"
	"invisionu-sjt/api/internal/config"
	"invisionu-sjt/api/internal/model"
	"invisionu-sjt/api/internal/store"
	"golang.org/x/crypto/bcrypt"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

type AuthHandler struct {
	users *store.UserStore
	cfg   *config.Config
}

func NewAuthHandler(users *store.UserStore, cfg *config.Config) *AuthHandler {
	return &AuthHandler{users: users, cfg: cfg}
}

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body", "INVALID_BODY")
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Name = strings.TrimSpace(req.Name)

	if req.Email == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "email and password required", "VALIDATION_ERROR")
		return
	}

	if !emailRegex.MatchString(req.Email) || len(req.Email) > 254 {
		writeError(w, http.StatusBadRequest, "invalid email format", "VALIDATION_ERROR")
		return
	}

	if len(req.Name) > 200 {
		writeError(w, http.StatusBadRequest, "name too long", "VALIDATION_ERROR")
		return
	}

	if msg := validatePassword(req.Password); msg != "" {
		writeError(w, http.StatusBadRequest, msg, "VALIDATION_ERROR")
		return
	}

	existing, err := h.users.GetByEmail(r.Context(), req.Email)
	if err != nil {
		logError(r, "Register.GetByEmail", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}
	if existing != nil {
		writeError(w, http.StatusConflict, "email already registered", "EMAIL_EXISTS")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		logError(r, "Register.bcrypt", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	// All self-registrations are candidates; role elevation requires admin action
	user, err := h.users.Create(r.Context(), req.Email, string(hash), req.Name, model.RoleCandidate)
	if err != nil {
		logError(r, "Register.Create", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	tokens, err := h.generateAndSaveTokens(r, user)
	if err != nil {
		logError(r, "Register.generateTokens", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"user":   user,
		"tokens": tokens,
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body", "INVALID_BODY")
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	user, err := h.users.GetByEmail(r.Context(), req.Email)
	if err != nil {
		logError(r, "Login.GetByEmail", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	if user == nil || user.Password == nil {
		log.Printf("SECURITY: failed login attempt for email=%s (user not found) from %s", req.Email, r.RemoteAddr)
		writeError(w, http.StatusUnauthorized, "invalid credentials", "INVALID_CREDENTIALS")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(*user.Password), []byte(req.Password)); err != nil {
		log.Printf("SECURITY: failed login attempt for email=%s (wrong password) from %s", req.Email, r.RemoteAddr)
		writeError(w, http.StatusUnauthorized, "invalid credentials", "INVALID_CREDENTIALS")
		return
	}

	tokens, err := h.generateAndSaveTokens(r, user)
	if err != nil {
		logError(r, "Login.generateTokens", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"user":   user,
		"tokens": tokens,
	})
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body", "INVALID_BODY")
		return
	}

	claims, err := auth.ParseToken(req.RefreshToken, h.cfg.JWTSecret)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid refresh token", "INVALID_TOKEN")
		return
	}

	user, err := h.users.GetByID(r.Context(), claims.UserID)
	if err != nil {
		logError(r, "Refresh.GetByID", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}
	if user == nil {
		writeError(w, http.StatusUnauthorized, "invalid token", "INVALID_TOKEN")
		return
	}

	tokens, err := h.generateAndSaveTokens(r, user)
	if err != nil {
		logError(r, "Refresh.generateTokens", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"tokens": tokens,
	})
}

type registerTelegramRequest struct {
	TelegramID int64  `json:"telegram_id"`
	Name       string `json:"name"`
	Locale     string `json:"locale"`
}

func (h *AuthHandler) RegisterTelegram(w http.ResponseWriter, r *http.Request) {
	var req registerTelegramRequest
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body", "INVALID_BODY")
		return
	}

	if req.TelegramID == 0 {
		writeError(w, http.StatusBadRequest, "telegram_id required", "VALIDATION_ERROR")
		return
	}

	locale := req.Locale
	if locale == "" {
		locale = "en"
	}

	user, err := h.users.CreateTelegramUser(r.Context(), req.TelegramID, req.Name, locale)
	if err != nil {
		logError(r, "RegisterTelegram.CreateTelegramUser", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	tokens, err := h.generateAndSaveTokens(r, user)
	if err != nil {
		logError(r, "RegisterTelegram.generateTokens", err)
		writeError(w, http.StatusInternalServerError, "internal error", "INTERNAL")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"user":   user,
		"tokens": tokens,
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	token := extractBearerToken(r)
	if token != "" {
		if err := h.users.DeleteSession(r.Context(), token); err != nil {
			logError(r, "Logout.DeleteSession", err)
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "logged out"})
}

func (h *AuthHandler) generateAndSaveTokens(r *http.Request, user *model.User) (*auth.TokenPair, error) {
	tokens, err := auth.GenerateTokenPair(user.ID, user.Role, h.cfg.JWTSecret, h.cfg.JWTExpiry, h.cfg.RefreshExpiry)
	if err != nil {
		return nil, err
	}

	expiresAt := time.Now().Add(h.cfg.RefreshExpiry)
	if _, err = h.users.CreateSession(r.Context(), user.ID, tokens.AccessToken, tokens.RefreshToken, expiresAt, expiresAt); err != nil {
		return nil, err
	}

	return tokens, nil
}

func extractBearerToken(r *http.Request) string {
	bearer := r.Header.Get("Authorization")
	if strings.HasPrefix(bearer, "Bearer ") {
		return strings.TrimPrefix(bearer, "Bearer ")
	}
	return ""
}

func generateSecureToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// validatePassword enforces password policy: min 8 chars, at least 1 uppercase, 1 digit.
func validatePassword(pw string) string {
	if len(pw) < 8 {
		return "password must be at least 8 characters"
	}
	if len(pw) > 128 {
		return "password too long"
	}
	var hasUpper, hasDigit bool
	for _, c := range pw {
		if unicode.IsUpper(c) {
			hasUpper = true
		}
		if unicode.IsDigit(c) {
			hasDigit = true
		}
	}
	if !hasUpper {
		return "password must contain at least one uppercase letter"
	}
	if !hasDigit {
		return "password must contain at least one digit"
	}
	return ""
}
