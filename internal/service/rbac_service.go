package service

import (
	"context"
	"uuid"

	"github.com/pardeep0161/tenant-iam/internal/cache"
	"github.com/pardeep0161/tenant-iam/internal/domain"
	"github.com/pardeep0161/tenant-iam/internal/repository"
)

type RBACService struct {
	rbacRepo  *repository.RBACRepository
	auditRepo *repository.AuditRepository
	permCache *cache.PermissionCache
}

func NewRBACService(
	rbacRepo *repository.RBACRepository,
	auditRepo *repository.AuditRepository,
	permCache *cache.PermissionCache,
) *RBACService {
	return &RBACService{
		rbacRepo:  rbacRepo,
		auditRepo: auditRepo,
		permCache: permCache,
	}
}

func (s *RBACService) ListPermissions(ctx context.Context) ([]domain.Permission, error) {
	return s.rbacRepo.ListPermissions(ctx)
}

func (s *RBACService) ListRoles(ctx context.Context, tenantID uuid.UUID) ([]repository.RoleWithPermissions, error) {
	return s.rbacRepo.ListRolesByTenant(ctx, tenantID)
}

func (s *RBACService) CreateRole(
	ctx context.Context,
	tenantID, actorID uuid.UUID,
	name, description string,
	permissions []string,
) (*repository.RoleWithPermissions, error) {
	role, err := s.rbacRepo.CreateRole(ctx, tenantID, name, description, permissions)
	if err != nil {
		return nil, err
	}

	_ = s.auditRepo.Log(ctx, tenantID, &actorID, domain.AuditActionRoleCreated, "role", role.ID.String(), map[string]any{
		"name": role.Name,
	})
	return role, nil
}

func (s *RBACService) AssignRole(ctx context.Context, tenantID, actorID, userID, roleID uuid.UUID) error {
	if err := s.rbacRepo.AssignRoleToUser(ctx, tenantID, userID, roleID); err != nil {
		return err
	}

	// Evict stale cached permissions immediately so new role takes effect on next request
	s.permCache.InvalidateUser(tenantID, userID)
	_ = s.auditRepo.Log(ctx, tenantID, &actorID, domain.AuditActionRoleAssigned, "user", userID.String(), map[string]any{
		"role_id": roleID.String(),
	})
	return nil
}

func (s *RBACService) RevokeRole(ctx context.Context, tenantID, actorID, userID, roleID uuid.UUID) error {
	if err := s.rbacRepo.RevokeRoleFromUser(ctx, tenantID, userID, roleID); err != nil {
		return err
	}

	// Evict stale cached permissions immediately so revoked access is blocked on next request
	s.permCache.InvalidateUser(tenantID, userID)
	_ = s.auditRepo.Log(ctx, tenantID, &actorID, domain.AuditActionRoleRevoked, "user", userID.String(), map[string]any{
		"role_id": roleID.String(),
	})
	return nil
}
