package auth_test

import (
	"testing"
	"time"

	"uuid"

	"github.com/pardeep0161/tenant-iam/internal/auth"
)

func TestTokenManager_AccessAndRefreshTokens(t *testing.T) {
	tm := auth.NewTokenManager("super-secret-test-key", 15*time.Minute, 24*time.Hour)
	userID := uuid.New()
	tenantID := uuid.New()

	// 1. Valid access token round-trip
	token, err := tm.GenerateAccessToken(userID, tenantID, "alice@acme.com")
	if err != nil {
		t.Fatalf("expected no error generating access token, got %v", err)
	}

	claims, err := tm.ParseAccessToken(token)
	if err != nil {
		t.Fatalf("expected valid claims, got %v", err)
	}
	if claims.UserID != userID || claims.TenantID != tenantID {
		t.Fatalf("claims mismatch: got (%v, %v), want (%v, %v)", claims.UserID, claims.TenantID, userID, tenantID)
	}

	// 2. Tampered signature must fail
	if _, err := tm.ParseAccessToken(token + "tampered"); err == nil {
		t.Fatal("expected tampered token to be rejected")
	}

	// 3. Refresh token hash determinism
	raw, hash, exp, err := tm.GenerateRefreshToken()
	if err != nil {
		t.Fatalf("expected no error generating refresh token, got %v", err)
	}
	if raw == hash || auth.HashToken(raw) != hash {
		t.Fatal("refresh token hash mismatch")
	}
	if !exp.After(time.Now().UTC()) {
		t.Fatal("expected refresh expiry in the future")
	}
}
