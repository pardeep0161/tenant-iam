package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"uuid"

	"github.com/pardeep0161/tenant-iam/internal/auth"
	"github.com/pardeep0161/tenant-iam/internal/cache"
	"github.com/pardeep0161/tenant-iam/internal/middleware"
)

func TestAuthMiddleware_401And403Enforcement(t *testing.T) {
	tm := auth.NewTokenManager("test-secret", 15*time.Minute, 24*time.Hour)
	permCache := cache.NewPermissionCache(5 * time.Minute)
	mw := middleware.NewAuthMiddleware(tm, nil, permCache)

	tenantID := uuid.New()
	userID := uuid.New()
	permCache.Set(tenantID, userID, []string{"user:read"})

	protected := mw.Authenticate(
		mw.RequirePermission("user:delete")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})),
	)

	// 1. Missing Authorization header -> 401 Unauthorized
	reqNoAuth := httptest.NewRequest(http.MethodDelete, "/api/v1/users/123", nil)
	recNoAuth := httptest.NewRecorder()
	protected.ServeHTTP(recNoAuth, reqNoAuth)
	if recNoAuth.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized, got %d", recNoAuth.Code)
	}

	// 2. Valid JWT but missing "user:delete" permission -> 403 Forbidden
	token, _ := tm.GenerateAccessToken(userID, tenantID, "alice@acme.com")
	reqForbidden := httptest.NewRequest(http.MethodDelete, "/api/v1/users/123", nil)
	reqForbidden.Header.Set("Authorization", "Bearer "+token)
	recForbidden := httptest.NewRecorder()
	protected.ServeHTTP(recForbidden, reqForbidden)
	if recForbidden.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden, got %d", recForbidden.Code)
	}
}
