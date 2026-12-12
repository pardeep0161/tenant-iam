package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/pardeep0161/tenant-iam/internal/domain"
)

func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func WriteError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, map[string]string{"error": message})
}

// HandleDomainError translates sentinel errors from internal/domain/errors.go into HTTP status codes.
func HandleDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrUnauthorized),
		errors.Is(err, domain.ErrInvalidCredentials),
		errors.Is(err, domain.ErrInvalidRefreshToken):
		WriteError(w, http.StatusUnauthorized, err.Error())

	case errors.Is(err, domain.ErrForbidden),
		errors.Is(err, domain.ErrTenantSuspended),
		errors.Is(err, domain.ErrMembershipInactive):
		WriteError(w, http.StatusForbidden, err.Error())

	case errors.Is(err, domain.ErrNotFound):
		WriteError(w, http.StatusNotFound, err.Error())

	case errors.Is(err, domain.ErrConflict):
		WriteError(w, http.StatusConflict, err.Error())

	default:
		WriteError(w, http.StatusInternalServerError, "internal server error")
	}
}
