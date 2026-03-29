package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/invisionu/sjt-api/internal/auth"
	"github.com/invisionu/sjt-api/internal/model"
)

const testSecret = "test-secret-32-chars-minimum-ok12"

func TestAuthMiddlewareMissingToken(t *testing.T) {
	mw := AuthMiddleware(testSecret)
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rr.Code)
	}
}

func TestAuthMiddlewareInvalidToken(t *testing.T) {
	mw := AuthMiddleware(testSecret)
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer not.a.valid.jwt")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rr.Code)
	}
}

func TestAuthMiddlewareValidToken(t *testing.T) {
	userID := uuid.New()
	pair, err := auth.GenerateTokenPair(userID, model.RoleAdmin, testSecret, time.Hour, 7*24*time.Hour)
	if err != nil {
		t.Fatalf("GenerateTokenPair: %v", err)
	}

	mw := AuthMiddleware(testSecret)
	var capturedID uuid.UUID
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedID, _ = r.Context().Value(UserIDKey).(uuid.UUID)
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+pair.AccessToken)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rr.Code)
	}
	if capturedID != userID {
		t.Errorf("context userID = %v, want %v", capturedID, userID)
	}
}

func TestRequireRoleAllowed(t *testing.T) {
	userID := uuid.New()
	pair, _ := auth.GenerateTokenPair(userID, model.RoleAdmin, testSecret, time.Hour, 7*24*time.Hour)

	chain := AuthMiddleware(testSecret)(
		RequireRole(model.RoleAdmin)(
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			}),
		),
	)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+pair.AccessToken)
	rr := httptest.NewRecorder()
	chain.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("admin role should be allowed; status = %d", rr.Code)
	}
}

func TestRequireRoleForbidden(t *testing.T) {
	userID := uuid.New()
	pair, _ := auth.GenerateTokenPair(userID, model.RoleCandidate, testSecret, time.Hour, 7*24*time.Hour)

	chain := AuthMiddleware(testSecret)(
		RequireRole(model.RoleAdmin)(
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			}),
		),
	)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+pair.AccessToken)
	rr := httptest.NewRecorder()
	chain.ServeHTTP(rr, req)

	if rr.Code != http.StatusForbidden {
		t.Errorf("candidate accessing admin route: status = %d, want 403", rr.Code)
	}
}

func TestExtractTokenFromCookie(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: "access_token", Value: "cookietoken"})

	got := extractToken(req)
	if got != "cookietoken" {
		t.Errorf("extractToken from cookie = %q, want cookietoken", got)
	}
}

func TestExtractTokenBearer(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer headertoken")

	got := extractToken(req)
	if got != "headertoken" {
		t.Errorf("extractToken from header = %q, want headertoken", got)
	}
}
