package repository

import (
	"context"
	"errors"
	"uuid"

	"github.com/pardeep0161/tenant-iam/internal/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RoleWithPermissions struct {
	domain.Role
	Permissions []string `json:"permissions"`
}

type RBACRepository struct {
	db *gorm.DB
}

func NewRBACRepository(db *gorm.DB) *RBACRepository {
	return &RBACRepository{db: db}
}

// ListPermissions returns the global catalog of permission definitions.
func (r *RBACRepository) ListPermissions(ctx context.Context) ([]domain.Permission, error) {
	var perms []domain.Permission
	err := r.db.WithContext(ctx).Order("code ASC").Find(&perms).Error
	return perms, err
}

// ListRolesByTenant returns all roles defined inside tenantID along with their assigned permission codes.
func (r *RBACRepository) ListRolesByTenant(ctx context.Context, tenantID uuid.UUID) ([]RoleWithPermissions, error) {
	var roles []domain.Role
	if err := r.db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		Order("name ASC").
		Find(&roles).Error; err != nil {
		return nil, err
	}

	out := make([]RoleWithPermissions, 0, len(roles))
	for _, role := range roles {
		var codes []string
		err := r.db.WithContext(ctx).
			Table("permissions p").
			Select("p.code").
			Joins("JOIN role_permissions rp ON rp.permission_id = p.id").
			Where("rp.role_id = ?", role.ID).
			Order("p.code ASC").
			Pluck("p.code", &codes).Error
		if err != nil {
			return nil, err
		}
		out = append(out, RoleWithPermissions{
			Role:        role,
			Permissions: codes,
		})
	}
	return out, nil
}

// CreateRole creates a custom role inside tenantID and attaches the requested permission codes.
func (r *RBACRepository) CreateRole(
	ctx context.Context,
	tenantID uuid.UUID,
	name, description string,
	permissionCodes []string,
) (*RoleWithPermissions, error) {
	var created RoleWithPermissions

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Prevent duplicate role name inside the same tenant
		var count int64
		if err := tx.Model(&domain.Role{}).
			Where("tenant_id = ? AND LOWER(name) = LOWER(?)", tenantID, name).
			Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return domain.ErrConflict
		}

		role := domain.Role{
			TenantID:    tenantID,
			Name:        name,
			Description: description,
		}
		if err := tx.Create(&role).Error; err != nil {
			return err
		}

		if len(permissionCodes) > 0 {
			var perms []domain.Permission
			if err := tx.Where("code IN ?", permissionCodes).Find(&perms).Error; err != nil {
				return err
			}
			if len(perms) != len(permissionCodes) {
				return domain.ErrNotFound
			}

			links := make([]domain.RolePermission, 0, len(perms))
			for _, p := range perms {
				links = append(links, domain.RolePermission{
					RoleID:       role.ID,
					PermissionID: p.ID,
				})
			}
			if err := tx.Create(&links).Error; err != nil {
				return err
			}
		}

		created = RoleWithPermissions{
			Role:        role,
			Permissions: permissionCodes,
		}
		return nil
	})

	if err != nil {
		return nil, err
	}
	return &created, nil
}

// AssignRoleToUser verifies both user membership and role belong to tenantID, then assigns the role idempotently.
func (r *RBACRepository) AssignRoleToUser(ctx context.Context, tenantID, userID, roleID uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Verify target user belongs to this tenant
		var memberCount int64
		if err := tx.Model(&domain.TenantMembership{}).
			Where("tenant_id = ? AND user_id = ? AND deleted_at IS NULL", tenantID, userID).
			Count(&memberCount).Error; err != nil {
			return err
		}
		if memberCount == 0 {
			return domain.ErrNotFound
		}

		// 2. Verify target role belongs to this tenant
		var role domain.Role
		if err := tx.Where("id = ? AND tenant_id = ?", roleID, tenantID).First(&role).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrNotFound
			}
			return err
		}

		// 3. Insert assignment idempotently
		assignment := domain.UserTenantRole{
			TenantID: tenantID,
			UserID:   userID,
			RoleID:   roleID,
		}
		return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&assignment).Error
	})
}

// RevokeRoleFromUser removes a role assignment strictly within tenantID.
func (r *RBACRepository) RevokeRoleFromUser(ctx context.Context, tenantID, userID, roleID uuid.UUID) error {
	res := r.db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ? AND role_id = ?", tenantID, userID, roleID).
		Delete(&domain.UserTenantRole{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
