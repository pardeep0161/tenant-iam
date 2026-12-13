package service

import (
	"context"
	"uuid"

	"github.com/pardeep0161/tenant-iam/internal/auth"
	"github.com/pardeep0161/tenant-iam/internal/cache"
	"github.com/pardeep0161/tenant-iam/internal/domain"
	"github.com/pardeep0161/tenant-iam/internal/repository"
)

type UserService struct {
	userRepo  *repository.UserRepository
	auditRepo *repository.AuditRepository
	permCache *cache.PermissionCache
}

func NewUserService(
	userRepo *repository.UserRepository,
	auditRepo *repository.AuditRepository,
	permCache *cache.PermissionCache,
) *UserService {
	return &UserService{
		userRepo:  userRepo,
		auditRepo: auditRepo,
		permCache: permCache,
	}
}

func (s *UserService) ListUsers(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]repository.TenantUserView, int64, error) {
	return s.userRepo.ListByTenant(ctx, tenantID, limit, offset)
}

func (s *UserService) GetUser(ctx context.Context, tenantID, userID uuid.UUID) (*repository.TenantUserView, error) {
	return s.userRepo.GetByTenantAndID(ctx, tenantID, userID)
}

func (s *UserService) CreateUser(
	ctx context.Context,
	tenantID, actorID uuid.UUID,
	email, fullName, password string,
) (*repository.TenantUserView, error) {
	hash, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}

	created, err := s.userRepo.CreateOrAttachUser(ctx, tenantID, email, fullName, hash)
	if err != nil {
		return nil, err
	}

	_ = s.auditRepo.Log(ctx, tenantID, &actorID, domain.AuditActionUserCreated, "user", created.ID.String(), map[string]any{
		"email": created.Email,
	})
	return created, nil
}

func (s *UserService) UpdateUser(
	ctx context.Context,
	tenantID, actorID, targetUserID uuid.UUID,
	fullName, status *string,
) (*repository.TenantUserView, error) {
	updated, err := s.userRepo.UpdateTenantUser(ctx, tenantID, targetUserID, fullName, status)
	if err != nil {
		return nil, err
	}

	_ = s.auditRepo.Log(ctx, tenantID, &actorID, domain.AuditActionUserUpdated, "user", targetUserID.String(), nil)
	return updated, nil
}

func (s *UserService) DeleteUser(ctx context.Context, tenantID, actorID, targetUserID uuid.UUID) error {
	if err := s.userRepo.SoftDeleteMembership(ctx, tenantID, targetUserID); err != nil {
		return err
	}

	s.permCache.InvalidateUser(tenantID, targetUserID)
	_ = s.auditRepo.Log(ctx, tenantID, &actorID, domain.AuditActionUserDeleted, "user", targetUserID.String(), nil)
	return nil
}
