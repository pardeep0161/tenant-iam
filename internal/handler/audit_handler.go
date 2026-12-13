package handler

import (
	"net/http"

	"github.com/pardeep0161/tenant-iam/internal/middleware"
	"github.com/pardeep0161/tenant-iam/internal/repository"
)

type AuditHandler struct {
	auditRepo *repository.AuditRepository
}

func NewAuditHandler(auditRepo *repository.AuditRepository) *AuditHandler {
	return &AuditHandler{auditRepo: auditRepo}
}

// List handles GET /api/v1/audit-logs (requires audit:read)
func (h *AuditHandler) List(w http.ResponseWriter, r *http.Request) {
	ac, ok := middleware.GetAuthContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	limit, offset := parsePagination(r)
	logs, total, err := h.auditRepo.ListByTenant(r.Context(), ac.TenantID, limit, offset)
	if err != nil {
		HandleDomainError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, map[string]any{
		"data":   logs,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}
