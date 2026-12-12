package domain

import "errors"

// Sentinel domain errors translated into consistent HTTP status codes by the handler layer:
// - ErrUnauthorized / ErrInvalidCredentials / ErrInvalidRefreshToken -> 401 Unauthorized
// - ErrForbidden / ErrTenantSuspended / ErrMembershipInactive          -> 403 Forbidden
// - ErrNotFound                                                      -> 404 Not Found
// - ErrConflict                                                      -> 409 Conflict
var (
	ErrNotFound            = errors.New("resource not found")
	ErrUnauthorized        = errors.New("unauthorized")
	ErrForbidden           = errors.New("forbidden")
	ErrConflict            = errors.New("resource conflict")
	ErrTenantSuspended     = errors.New("tenant is suspended")
	ErrMembershipInactive  = errors.New("user membership is inactive")
	ErrInvalidCredentials  = errors.New("invalid email or password")
	ErrInvalidRefreshToken = errors.New("invalid or expired refresh token")
)
