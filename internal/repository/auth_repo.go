package repository

import (
	"context"
	"errors"
	"time"

	"uuid"

	"github.com/pardeep0161/tenant-iam/internal/domain"

	"gorm.io/gorm"
)

type AuthRepository struct {
	db *gorm.DB
}

func NewAuthRepository(db *gorm.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) FindTenantByCode(ctx context.Context, code string) (*domain.Tenant, error) {
	var tenant domain.Tenant
	err := r.db.WithContext(ctx).Where("code = ?", code).First(&tenant).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	return &tenant, err
}

func (r *AuthRepository) FindTenantByID(ctx context.Context, id uuid.UUID) (*domain.Tenant, error) {
	var tenant domain.Tenant
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&tenant).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	return &tenant, err
}

// FindActiveUserByEmail looks up a global user whose soft-delete timestamp is NULL.
func (r *AuthRepository) FindActiveUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User
	err := r.db.WithContext(ctx).
		Where("LOWER(email) = LOWER(?) AND deleted_at IS NULL", email).
		First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	return &user, err
}

func (r *AuthRepository) FindActiveUserByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	var user domain.User
	err := r.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id).
		First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	return &user, err
}

// FindMembership retrieves a user's membership in a specific tenant (explicitly tenant-scoped).
func (r *AuthRepository) FindMembership(ctx context.Context, tenantID, userID uuid.UUID) (*domain.TenantMembership, error) {
	var m domain.TenantMembership
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ? AND deleted_at IS NULL", tenantID, userID).
		First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	return &m, err
}

func (r *AuthRepository) CreateRefreshToken(ctx context.Context, rt *domain.RefreshToken) error {
	return r.db.WithContext(ctx).Create(rt).Error
}

func (r *AuthRepository) FindRefreshTokenByHash(ctx context.Context, tokenHash string) (*domain.RefreshToken, error) {
	var rt domain.RefreshToken
	err := r.db.WithContext(ctx).
		Where("token_hash = ?", tokenHash).
		First(&rt).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrInvalidRefreshToken
	}
	return &rt, err
}

// RotateRefreshToken atomically revokes the old refresh token and inserts the replacement token.
func (r *AuthRepository) RotateRefreshToken(ctx context.Context, oldTokenID uuid.UUID, newToken *domain.RefreshToken) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now().UTC()
		res := tx.Model(&domain.RefreshToken{}).
			Where("id = ? AND revoked_at IS NULL", oldTokenID).
			Update("revoked_at", now)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			// Concurrent replay detected: old token was already revoked
			return domain.ErrInvalidRefreshToken
		}
		return tx.Create(newToken).Error
	})
}

// RevokeRefreshToken marks a refresh token revoked on logout (tenant-scoped).
func (r *AuthRepository) RevokeRefreshToken(ctx context.Context, tenantID uuid.UUID, tokenHash string) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).
		Model(&domain.RefreshToken{}).
		Where("tenant_id = ? AND token_hash = ? AND revoked_at IS NULL", tenantID, tokenHash).
		Update("revoked_at", now).Error
}

// GetUserPermissions resolves distinct permission codes granted to a user within a single tenant.
func (r *AuthRepository) GetUserPermissions(ctx context.Context, tenantID, userID uuid.UUID) ([]string, error) {
	var codes []string
	err := r.db.WithContext(ctx).
		Table("permissions p").
		Select("DISTINCT p.code").
		Joins("JOIN role_permissions rp ON rp.permission_id = p.id").
		Joins("JOIN roles r ON r.id = rp.role_id").
		Joins("JOIN user_tenant_roles utr ON utr.role_id = r.id").
		Where("utr.tenant_id = ? AND utr.user_id = ? AND r.tenant_id = ?", tenantID, userID, tenantID).
		Pluck("p.code", &codes).Error
	return codes, err
}

// GetUserRoles returns the role names assigned to a user within a tenant (used by GET /auth/me).
func (r *AuthRepository) GetUserRoles(ctx context.Context, tenantID, userID uuid.UUID) ([]string, error) {
	var roles []string
	err := r.db.WithContext(ctx).
		Table("roles r").
		Select("r.name").
		Joins("JOIN user_tenant_roles utr ON utr.role_id = r.id").
		Where("utr.tenant_id = ? AND utr.user_id = ? AND r.tenant_id = ?", tenantID, userID, tenantID).
		Pluck("r.name", &roles).Error
	return roles, err
}
