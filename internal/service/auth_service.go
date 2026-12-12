package service

import (
	"context"
	"errors"
	"time"

	"uuid"

	"github.com/pardeep0161/tenant-iam/internal/auth"
	"github.com/pardeep0161/tenant-iam/internal/cache"
	"github.com/pardeep0161/tenant-iam/internal/domain"
	"github.com/pardeep0161/tenant-iam/internal/repository"
)

type AuthTokensResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
}

type MeResponse struct {
	User        *domain.User   `json:"user"`
	Tenant      *domain.Tenant `json:"tenant"`
	Roles       []string       `json:"roles"`
	Permissions []string       `json:"permissions"`
}

type AuthService struct {
	authRepo  *repository.AuthRepository
	auditRepo *repository.AuditRepository
	tokens    *auth.TokenManager
	permCache *cache.PermissionCache
}

func NewAuthService(
	authRepo *repository.AuthRepository,
	auditRepo *repository.AuditRepository,
	tokens *auth.TokenManager,
	permCache *cache.PermissionCache,
) *AuthService {
	return &AuthService{
		authRepo:  authRepo,
		auditRepo: auditRepo,
		tokens:    tokens,
		permCache: permCache,
	}
}

// Login authenticates a user against a specific tenant code and issues an access + refresh token pair.
func (s *AuthService) Login(ctx context.Context, tenantCode, email, password string) (*AuthTokensResponse, error) {
	// 1. Verify tenant exists and is active (suspended tenants are blocked with 403).
	tenant, err := s.authRepo.FindTenantByCode(ctx, tenantCode)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrInvalidCredentials
		}
		return nil, err
	}
	if !tenant.IsActive() {
		return nil, domain.ErrTenantSuspended
	}

	// 2. Verify user exists and password matches bcrypt hash.
	user, err := s.authRepo.FindActiveUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrInvalidCredentials
		}
		return nil, err
	}
	if err := auth.VerifyPassword(user.PasswordHash, password); err != nil {
		return nil, domain.ErrInvalidCredentials
	}

	// 3. Verify user has an active membership in this specific tenant.
	membership, err := s.authRepo.FindMembership(ctx, tenant.ID, user.ID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrInvalidCredentials
		}
		return nil, err
	}
	if !membership.IsActive() {
		return nil, domain.ErrMembershipInactive
	}

	// 4. Issue JWT access token + opaque refresh token.
	accessToken, err := s.tokens.GenerateAccessToken(user.ID, tenant.ID, user.Email)
	if err != nil {
		return nil, err
	}
	rawRefresh, refreshHash, expiresAt, err := s.tokens.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	rt := &domain.RefreshToken{
		UserID:    user.ID,
		TenantID:  tenant.ID,
		TokenHash: refreshHash,
		ExpiresAt: expiresAt,
	}
	if err := s.authRepo.CreateRefreshToken(ctx, rt); err != nil {
		return nil, err
	}

	_ = s.auditRepo.Log(ctx, tenant.ID, &user.ID, domain.AuditActionAuthLogin, "user", user.ID.String(), nil)

	return &AuthTokensResponse{
		AccessToken:  accessToken,
		RefreshToken: rawRefresh,
		TokenType:    "Bearer",
	}, nil
}

// Refresh rotates a valid refresh token: revokes the old token and issues a fresh access + refresh pair.
func (s *AuthService) Refresh(ctx context.Context, rawRefreshToken string) (*AuthTokensResponse, error) {
	hash := auth.HashToken(rawRefreshToken)
	existing, err := s.authRepo.FindRefreshTokenByHash(ctx, hash)
	if err != nil {
		return nil, domain.ErrInvalidRefreshToken
	}

	if !existing.IsValid(time.Now().UTC()) {
		return nil, domain.ErrInvalidRefreshToken
	}

	// Re-check tenant, user, and membership status before issuing fresh tokens.
	tenant, err := s.authRepo.FindTenantByID(ctx, existing.TenantID)
	if err != nil || !tenant.IsActive() {
		return nil, domain.ErrTenantSuspended
	}
	user, err := s.authRepo.FindActiveUserByID(ctx, existing.UserID)
	if err != nil {
		return nil, domain.ErrInvalidRefreshToken
	}
	membership, err := s.authRepo.FindMembership(ctx, existing.TenantID, existing.UserID)
	if err != nil || !membership.IsActive() {
		return nil, domain.ErrMembershipInactive
	}

	accessToken, err := s.tokens.GenerateAccessToken(user.ID, tenant.ID, user.Email)
	if err != nil {
		return nil, err
	}
	newRaw, newHash, expiresAt, err := s.tokens.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	replacement := &domain.RefreshToken{
		UserID:    user.ID,
		TenantID:  tenant.ID,
		TokenHash: newHash,
		ExpiresAt: expiresAt,
	}
	if err := s.authRepo.RotateRefreshToken(ctx, existing.ID, replacement); err != nil {
		return nil, err
	}

	_ = s.auditRepo.Log(ctx, tenant.ID, &user.ID, domain.AuditActionAuthRefresh, "refresh_token", existing.ID.String(), nil)

	return &AuthTokensResponse{
		AccessToken:  accessToken,
		RefreshToken: newRaw,
		TokenType:    "Bearer",
	}, nil
}

// Logout revokes the supplied refresh token within the authenticated tenant scope.
func (s *AuthService) Logout(ctx context.Context, tenantID, userID uuid.UUID, rawRefreshToken string) error {
	hash := auth.HashToken(rawRefreshToken)
	if err := s.authRepo.RevokeRefreshToken(ctx, tenantID, hash); err != nil {
		return err
	}
	_ = s.auditRepo.Log(ctx, tenantID, &userID, domain.AuditActionAuthLogout, "user", userID.String(), nil)
	return nil
}

// GetMe returns the authenticated user's profile, active tenant, assigned roles, and effective permissions.
func (s *AuthService) GetMe(ctx context.Context, tenantID, userID uuid.UUID) (*MeResponse, error) {
	user, err := s.authRepo.FindActiveUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	tenant, err := s.authRepo.FindTenantByID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	roles, err := s.authRepo.GetUserRoles(ctx, tenantID, userID)
	if err != nil {
		return nil, err
	}
	perms, err := s.ResolveUserPermissions(ctx, tenantID, userID)
	if err != nil {
		return nil, err
	}

	return &MeResponse{
		User:        user,
		Tenant:      tenant,
		Roles:       roles,
		Permissions: perms,
	}, nil
}

// ResolveUserPermissions fetches effective permission codes using the in-memory TTL cache with DB fallback.
func (s *AuthService) ResolveUserPermissions(ctx context.Context, tenantID, userID uuid.UUID) ([]string, error) {
	if cached, ok := s.permCache.Get(tenantID, userID); ok {
		codes := make([]string, 0, len(cached))
		for code := range cached {
			codes = append(codes, code)
		}
		return codes, nil
	}

	codes, err := s.authRepo.GetUserPermissions(ctx, tenantID, userID)
	if err != nil {
		return nil, err
	}
	s.permCache.Set(tenantID, userID, codes)
	return codes, nil
}
