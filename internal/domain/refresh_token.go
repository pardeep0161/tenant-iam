package domain

import (
	"time"
	"uuid"
)

// RefreshToken stores SHA-256 hashes of opaque refresh tokens scoped to a single (user, tenant) session.
type RefreshToken struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    uuid.UUID  `gorm:"type:uuid;not null"`
	TenantID  uuid.UUID  `gorm:"type:uuid;not null"`
	TokenHash string     `gorm:"uniqueIndex;not null"` // Raw token is never stored in DB
	ExpiresAt time.Time  `gorm:"not null"`
	RevokedAt *time.Time // Set during token rotation or logout to prevent replay attacks
	CreatedAt time.Time
}

// IsValid checks that the refresh token has not been revoked and has not expired.
func (rt RefreshToken) IsValid(now time.Time) bool {
	return rt.RevokedAt == nil && now.Before(rt.ExpiresAt)
}
