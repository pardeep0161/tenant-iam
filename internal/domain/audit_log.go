package domain

import (
	"time"
	"uuid"
)

// Standardized audit event action names for consistent querying and reporting.
const (
	AuditActionAuthLogin          = "auth.login"
	AuditActionAuthRefresh        = "auth.refresh"
	AuditActionAuthLogout         = "auth.logout"
	AuditActionUserCreated        = "user.created"
	AuditActionUserUpdated        = "user.updated"
	AuditActionUserDeleted        = "user.deleted"
	AuditActionRoleCreated        = "role.created"
	AuditActionRoleAssigned       = "role.assigned"
	AuditActionRoleRevoked        = "role.revoked"
	AuditActionPermissionsUpdated = "role.permissions_updated"
)

// AuditLog records an immutable trail of security and administrative actions within a tenant.
type AuditLog struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID    uuid.UUID  `gorm:"type:uuid;not null" json:"tenant_id"`
	ActorUserID *uuid.UUID `gorm:"type:uuid" json:"actor_user_id,omitempty"` // Nullable if actor user is later hard-deleted
	Action      string     `gorm:"not null" json:"action"`
	TargetType  string     `gorm:"not null" json:"target_type"`
	TargetID    string     `gorm:"not null" json:"target_id"`
	Metadata    []byte     `gorm:"type:jsonb;not null;default:'{}'" json:"metadata"`
	CreatedAt   time.Time  `json:"created_at"`
}
