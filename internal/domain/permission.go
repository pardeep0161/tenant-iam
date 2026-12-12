package domain

import "uuid"

// Permission represents an atomic resource:action capability (e.g., "user:create").
type Permission struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"`
	Description string    `gorm:"not null;default:''" json:"description"`
}

// RolePermission is the join model mapping Permissions to a Role.
type RolePermission struct {
	RoleID       uuid.UUID `gorm:"type:uuid;primaryKey" json:"role_id"`
	PermissionID uuid.UUID `gorm:"type:uuid;primaryKey" json:"permission_id"`
}
