package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"uuid"

	"github.com/go-chi/chi/v5"
	"github.com/pardeep0161/tenant-iam/internal/middleware"
	"github.com/pardeep0161/tenant-iam/internal/service"
)

type RBACHandler struct {
	rbacSvc *service.RBACService
}

func NewRBACHandler(rbacSvc *service.RBACService) *RBACHandler {
	return &RBACHandler{rbacSvc: rbacSvc}
}

type createRoleRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

// ListPermissions handles GET /api/v1/permissions (requires role:read)
func (h *RBACHandler) ListPermissions(w http.ResponseWriter, r *http.Request) {
	perms, err := h.rbacSvc.ListPermissions(r.Context())
	if err != nil {
		HandleDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"data": perms})
}

// ListRoles handles GET /api/v1/roles (requires role:read)
func (h *RBACHandler) ListRoles(w http.ResponseWriter, r *http.Request) {
	ac, ok := middleware.GetAuthContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	roles, err := h.rbacSvc.ListRoles(r.Context(), ac.TenantID)
	if err != nil {
		HandleDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"data": roles})
}

// CreateRole handles POST /api/v1/roles (requires role:create)
func (h *RBACHandler) CreateRole(w http.ResponseWriter, r *http.Request) {
	ac, ok := middleware.GetAuthContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req createRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		WriteError(w, http.StatusBadRequest, "role name is required")
		return
	}

	role, err := h.rbacSvc.CreateRole(r.Context(), ac.TenantID, ac.UserID, req.Name, strings.TrimSpace(req.Description), req.Permissions)
	if err != nil {
		HandleDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, role)
}

// AssignRole handles POST /api/v1/users/{id}/roles/{roleId} (requires role:assign)
func (h *RBACHandler) AssignRole(w http.ResponseWriter, r *http.Request) {
	ac, ok := middleware.GetAuthContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	userID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	roleID, err := uuid.Parse(chi.URLParam(r, "roleId"))
	if err != nil {
		WriteError(w, http.StatusBadRequest, "invalid role id")
		return
	}

	if err := h.rbacSvc.AssignRole(r.Context(), ac.TenantID, ac.UserID, userID, roleID); err != nil {
		HandleDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{"status": "role_assigned"})
}

// RevokeRole handles DELETE /api/v1/users/{id}/roles/{roleId} (requires role:assign)
func (h *RBACHandler) RevokeRole(w http.ResponseWriter, r *http.Request) {
	ac, ok := middleware.GetAuthContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	userID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	roleID, err := uuid.Parse(chi.URLParam(r, "roleId"))
	if err != nil {
		WriteError(w, http.StatusBadRequest, "invalid role id")
		return
	}

	if err := h.rbacSvc.RevokeRole(r.Context(), ac.TenantID, ac.UserID, userID, roleID); err != nil {
		HandleDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{"status": "role_revoked"})
}
