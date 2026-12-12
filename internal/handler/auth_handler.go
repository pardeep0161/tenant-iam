package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/pardeep0161/tenant-iam/internal/middleware"
	"github.com/pardeep0161/tenant-iam/internal/service"
)

type AuthHandler struct {
	authSvc *service.AuthService
}

func NewAuthHandler(authSvc *service.AuthService) *AuthHandler {
	return &AuthHandler{authSvc: authSvc}
}

type loginRequest struct {
	TenantCode string `json:"tenant_code"`
	Email      string `json:"email"`
	Password   string `json:"password"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// Login handles POST /api/v1/auth/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.TenantCode = strings.TrimSpace(req.TenantCode)
	req.Email = strings.TrimSpace(req.Email)
	if req.TenantCode == "" || req.Email == "" || req.Password == "" {
		WriteError(w, http.StatusBadRequest, "tenant_code, email, and password are required")
		return
	}

	resp, err := h.authSvc.Login(r.Context(), req.TenantCode, req.Email, req.Password)
	if err != nil {
		HandleDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, resp)
}

// Refresh handles POST /api/v1/auth/refresh
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.RefreshToken) == "" {
		WriteError(w, http.StatusBadRequest, "refresh_token is required")
		return
	}

	resp, err := h.authSvc.Refresh(r.Context(), strings.TrimSpace(req.RefreshToken))
	if err != nil {
		HandleDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, resp)
}

// Logout handles POST /api/v1/auth/logout (protected by Authenticate middleware)
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	ac, ok := middleware.GetAuthContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.RefreshToken) == "" {
		WriteError(w, http.StatusBadRequest, "refresh_token is required")
		return
	}

	if err := h.authSvc.Logout(r.Context(), ac.TenantID, ac.UserID, strings.TrimSpace(req.RefreshToken)); err != nil {
		HandleDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{"status": "logged_out"})
}

// Me handles GET /api/v1/auth/me (protected by Authenticate middleware)
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	ac, ok := middleware.GetAuthContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	resp, err := h.authSvc.GetMe(r.Context(), ac.TenantID, ac.UserID)
	if err != nil {
		HandleDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, resp)
}
