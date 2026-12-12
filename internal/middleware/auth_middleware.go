package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"uuid"

	"github.com/pardeep0161/tenant-iam/internal/auth"
	"github.com/pardeep0161/tenant-iam/internal/cache"
	"github.com/pardeep0161/tenant-iam/internal/repository"
)

type contextKey string

const ctxAuthKey contextKey = "auth_context"

// AuthContext holds the verified user and tenant IDs extracted from the JWT.
type AuthContext struct {
	UserID   uuid.UUID
	TenantID uuid.UUID
}

// GetAuthContext retrieves the verified (UserID, TenantID) pair injected by Authenticate middleware.
func GetAuthContext(ctx context.Context) (AuthContext, bool) {
	ac, ok := ctx.Value(ctxAuthKey).(AuthContext)
	return ac, ok
}

type AuthMiddleware struct {
	tokens    *auth.TokenManager
	authRepo  *repository.AuthRepository
	permCache *cache.PermissionCache
}

func NewAuthMiddleware(
	tokens *auth.TokenManager,
	authRepo *repository.AuthRepository,
	permCache *cache.PermissionCache,
) *AuthMiddleware {
	return &AuthMiddleware{
		tokens:    tokens,
		authRepo:  authRepo,
		permCache: permCache,
	}
}

// Authenticate validates the Bearer JWT and injects UserID + TenantID into request context.
// Returns 401 Unauthorized when the token is missing, malformed, or expired.
func (m *AuthMiddleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			writeJSONError(w, http.StatusUnauthorized, "missing or invalid authorization header")
			return
		}

		claims, err := m.tokens.ParseAccessToken(strings.TrimSpace(parts[1]))
		if err != nil {
			writeJSONError(w, http.StatusUnauthorized, "invalid or expired access token")
			return
		}

		ctx := context.WithValue(r.Context(), ctxAuthKey, AuthContext{
			UserID:   claims.UserID,
			TenantID: claims.TenantID,
		})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequirePermission enforces RBAC on protected routes using the in-memory permission cache.
// Returns 403 Forbidden if the authenticated user lacks the required permission code.
func (m *AuthMiddleware) RequirePermission(permissionCode string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ac, ok := GetAuthContext(r.Context())
			if !ok {
				writeJSONError(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			permSet, hit := m.permCache.Get(ac.TenantID, ac.UserID)
			if !hit {
				codes, err := m.authRepo.GetUserPermissions(r.Context(), ac.TenantID, ac.UserID)
				if err != nil {
					writeJSONError(w, http.StatusInternalServerError, "failed to resolve permissions")
					return
				}
				m.permCache.Set(ac.TenantID, ac.UserID, codes)
				permSet, _ = m.permCache.Get(ac.TenantID, ac.UserID)
			}

			if _, allowed := permSet[permissionCode]; !allowed {
				writeJSONError(w, http.StatusForbidden, "missing required permission: "+permissionCode)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
