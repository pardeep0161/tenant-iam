package repository

import (
	"context"
	"errors"
	"time"

	"uuid"

	"github.com/pardeep0161/tenant-iam/internal/domain"

	"gorm.io/gorm"
)

// TenantUserView combines global user identity with tenant-specific membership status.
type TenantUserView struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	FullName  string    `json:"full_name"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// ListByTenant returns active (non-deleted) members belonging strictly to tenantID.
func (r *UserRepository) ListByTenant(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]TenantUserView, int64, error) {
	var total int64
	base := r.db.WithContext(ctx).
		Table("users u").
		Joins("JOIN tenant_memberships tm ON tm.user_id = u.id").
		Where("tm.tenant_id = ? AND tm.deleted_at IS NULL AND u.deleted_at IS NULL", tenantID)

	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var users []TenantUserView
	err := base.
		Select("u.id, u.email, u.full_name, tm.status, tm.created_at").
		Order("tm.created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&users).Error

	return users, total, err
}

// GetByTenantAndID fetches a single user only if they have an active membership in tenantID.
func (r *UserRepository) GetByTenantAndID(ctx context.Context, tenantID, userID uuid.UUID) (*TenantUserView, error) {
	var view TenantUserView
	res := r.db.WithContext(ctx).
		Table("users u").
		Select("u.id, u.email, u.full_name, tm.status, tm.created_at").
		Joins("JOIN tenant_memberships tm ON tm.user_id = u.id").
		Where("tm.tenant_id = ? AND u.id = ? AND tm.deleted_at IS NULL AND u.deleted_at IS NULL", tenantID, userID).
		Scan(&view)

	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, domain.ErrNotFound
	}
	return &view, nil
}

// CreateOrAttachUser creates a global user (if email doesn't exist yet) and attaches an active membership in tenantID.
// Returns domain.ErrConflict if the user already has an active membership in this tenant.
func (r *UserRepository) CreateOrAttachUser(
	ctx context.Context,
	tenantID uuid.UUID,
	email, fullName, passwordHash string,
) (*TenantUserView, error) {
	var result TenantUserView

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user domain.User
		err := tx.Where("LOWER(email) = LOWER(?) AND deleted_at IS NULL", email).First(&user).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			user = domain.User{
				Email:        email,
				FullName:     fullName,
				PasswordHash: passwordHash,
			}
			if err := tx.Create(&user).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}

		// Ensure user is not already an active member of this tenant
		var existingCount int64
		if err := tx.Model(&domain.TenantMembership{}).
			Where("tenant_id = ? AND user_id = ? AND deleted_at IS NULL", tenantID, user.ID).
			Count(&existingCount).Error; err != nil {
			return err
		}
		if existingCount > 0 {
			return domain.ErrConflict
		}

		membership := domain.TenantMembership{
			TenantID: tenantID,
			UserID:   user.ID,
			Status:   domain.MembershipStatusActive,
		}
		if err := tx.Create(&membership).Error; err != nil {
			return err
		}

		result = TenantUserView{
			ID:        user.ID,
			Email:     user.Email,
			FullName:  user.FullName,
			Status:    membership.Status,
			CreatedAt: membership.CreatedAt,
		}
		return nil
	})

	if err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateTenantUser updates full_name and/or membership status strictly within tenantID.
func (r *UserRepository) UpdateTenantUser(
	ctx context.Context,
	tenantID, userID uuid.UUID,
	fullName, status *string,
) (*TenantUserView, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Verify membership in this tenant first (returns ErrNotFound for cross-tenant IDs)
		var m domain.TenantMembership
		if err := tx.Where("tenant_id = ? AND user_id = ? AND deleted_at IS NULL", tenantID, userID).
			First(&m).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrNotFound
			}
			return err
		}

		if status != nil {
			if err := tx.Model(&domain.TenantMembership{}).
				Where("id = ? AND tenant_id = ?", m.ID, tenantID).
				Update("status", *status).Error; err != nil {
				return err
			}
		}

		if fullName != nil {
			if err := tx.Model(&domain.User{}).
				Where("id = ? AND deleted_at IS NULL", userID).
				Update("full_name", *fullName).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.GetByTenantAndID(ctx, tenantID, userID)
}

// SoftDeleteMembership revokes a user's access to tenantID without deleting their global identity or other tenants.
func (r *UserRepository) SoftDeleteMembership(ctx context.Context, tenantID, userID uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now().UTC()
		res := tx.Model(&domain.TenantMembership{}).
			Where("tenant_id = ? AND user_id = ? AND deleted_at IS NULL", tenantID, userID).
			Updates(map[string]any{
				"deleted_at": now,
				"status":     domain.MembershipStatusInactive,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return domain.ErrNotFound
		}

		// Clean up tenant-scoped role assignments and revoke active refresh tokens for this tenant
		if err := tx.Where("tenant_id = ? AND user_id = ?", tenantID, userID).
			Delete(&domain.UserTenantRole{}).Error; err != nil {
			return err
		}

		return tx.Model(&domain.RefreshToken{}).
			Where("tenant_id = ? AND user_id = ? AND revoked_at IS NULL", tenantID, userID).
			Update("revoked_at", now).Error
	})
}
