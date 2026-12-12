package repository

import (
	"context"
	"encoding/json"

	"uuid"

	"github.com/pardeep0161/tenant-iam/internal/domain"

	"gorm.io/gorm"
)

type AuditRepository struct {
	db *gorm.DB
}

func NewAuditRepository(db *gorm.DB) *AuditRepository {
	return &AuditRepository{db: db}
}

// Log records an immutable audit event scoped to tenantID.
func (r *AuditRepository) Log(
	ctx context.Context,
	tenantID uuid.UUID,
	actorUserID *uuid.UUID,
	action, targetType, targetID string,
	meta map[string]any,
) error {
	rawMeta := []byte("{}")
	if len(meta) > 0 {
		if b, err := json.Marshal(meta); err == nil {
			rawMeta = b
		}
	}

	entry := domain.AuditLog{
		TenantID:    tenantID,
		ActorUserID: actorUserID,
		Action:      action,
		TargetType:  targetType,
		TargetID:    targetID,
		Metadata:    rawMeta,
	}

	return r.db.WithContext(ctx).Create(&entry).Error
}
