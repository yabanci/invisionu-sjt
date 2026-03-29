package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/invisionu/sjt-api/internal/model"
)

const testSecret = "test-secret-32-chars-minimum-ok12"

func TestGenerateTokenPairUniqJTI(t *testing.T) {
	// Bug fix: tokens generated in the same second used to have identical JTIs,
	// causing UNIQUE constraint violations in sessions table.
	userID := uuid.New()
	pair1, err := GenerateTokenPair(userID, model.RoleAdmin, testSecret, time.Hour, 7*24*time.Hour)
	if err != nil {
		t.Fatalf("GenerateTokenPair: %v", err)
	}
	pair2, err := GenerateTokenPair(userID, model.RoleAdmin, testSecret, time.Hour, 7*24*time.Hour)
	if err != nil {
		t.Fatalf("GenerateTokenPair: %v", err)
	}

	if pair1.AccessToken == pair2.AccessToken {
		t.Error("access tokens for same user should be unique across calls (unique JTI)")
	}
	if pair1.RefreshToken == pair2.RefreshToken {
		t.Error("refresh tokens for same user should be unique across calls (unique JTI)")
	}
	if pair1.AccessToken == pair1.RefreshToken {
		t.Error("access and refresh tokens in the same pair must differ")
	}
}

func TestParseToken(t *testing.T) {
	userID := uuid.New()
	pair, err := GenerateTokenPair(userID, model.RoleCandidate, testSecret, time.Hour, 7*24*time.Hour)
	if err != nil {
		t.Fatalf("GenerateTokenPair: %v", err)
	}

	claims, err := ParseToken(pair.AccessToken, testSecret)
	if err != nil {
		t.Fatalf("ParseToken: %v", err)
	}
	if claims.UserID != userID {
		t.Errorf("UserID = %v, want %v", claims.UserID, userID)
	}
	if claims.Role != model.RoleCandidate {
		t.Errorf("Role = %v, want candidate", claims.Role)
	}
	if !strings.HasPrefix(claims.ID, "access:") {
		t.Errorf("JTI = %q, want prefix 'access:'", claims.ID)
	}
}

func TestParseTokenWrongSecret(t *testing.T) {
	userID := uuid.New()
	pair, _ := GenerateTokenPair(userID, model.RoleCandidate, testSecret, time.Hour, 7*24*time.Hour)

	_, err := ParseToken(pair.AccessToken, "wrong-secret-32-chars-minimum-ok")
	if err == nil {
		t.Error("expected error parsing token with wrong secret")
	}
}

func TestParseTokenExpired(t *testing.T) {
	userID := uuid.New()
	pair, _ := GenerateTokenPair(userID, model.RoleCandidate, testSecret, -time.Second, 7*24*time.Hour)

	_, err := ParseToken(pair.AccessToken, testSecret)
	if err == nil {
		t.Error("expected error parsing expired token")
	}
}

func TestRefreshTokenJTIPrefix(t *testing.T) {
	userID := uuid.New()
	pair, err := GenerateTokenPair(userID, model.RoleAdmin, testSecret, time.Hour, 7*24*time.Hour)
	if err != nil {
		t.Fatalf("GenerateTokenPair: %v", err)
	}

	refreshClaims, err := ParseToken(pair.RefreshToken, testSecret)
	if err != nil {
		t.Fatalf("ParseToken(refresh): %v", err)
	}
	if !strings.HasPrefix(refreshClaims.ID, "refresh:") {
		t.Errorf("refresh JTI = %q, want prefix 'refresh:'", refreshClaims.ID)
	}
}
