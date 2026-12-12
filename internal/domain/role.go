package domain

import (
	"time"
	"uuid"
)

// Role is a tenant-scoped collection of permissions (e.g., "admin", "viewer").
type Role struct {
	ID          uuid.UUID    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID    uuid.UUID    `gorm:"type:uuid;not null" json:"tenant_id"`
	Name        string       `gorm:"not null" json:"name"`
	Description string       `gorm:"not null;default:''" json:"description"`
	CreatedAt   time.Time    `json:"created_at"`
	Permissions []Permission `gorm:"many2many:role_permissions;" json:"permissions,omitempty"`
}

// UserTenantRole assigns a tenant-scoped Role to a User within that specific Tenant.
type UserTenantRole struct {
	TenantID   uuid.UUID `gorm:"type:uuid;primaryKey" json:"tenant_id"`
	UserID     uuid.UUID `gorm:"type:uuid;primaryKey" json:"user_id"`
	RoleID     uuid.UUID `gorm:"type:uuid;primaryKey" json:"role_id"`
	AssignedAt time.Time `json:"assigned_at"`
}
