package domain

import (
	"time"
	"uuid"
)

const (
	MembershipStatusActive   = "active"
	MembershipStatusInactive = "inactive"
)

// User stores the global identity of a person who can belong to one or more tenants.
type User struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Email        string     `gorm:"not null" json:"email"`
	FullName     string     `gorm:"not null" json:"full_name"`
	PasswordHash string     `gorm:"not null" json:"-"` // Never serialize bcrypt hashes into JSON responses
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at,omitempty"`
}

// TenantMembership links a global User to a specific Tenant with tenant-level status and soft-delete.
type TenantMembership struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID  uuid.UUID  `gorm:"type:uuid;not null" json:"tenant_id"`
	UserID    uuid.UUID  `gorm:"type:uuid;not null" json:"user_id"`
	Status    string     `gorm:"not null;default:'active'" json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

// IsActive checks that the user's membership in this tenant is active and not soft-deleted.
func (m TenantMembership) IsActive() bool {
	return m.Status == MembershipStatusActive && m.DeletedAt == nil
}
