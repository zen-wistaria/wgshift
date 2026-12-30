package config

import (
	"errors"
	"fmt"
)

// Error codes used by the config package (PRD §10).
const (
	// CodeInvalidConfig marks invalid config values or malformed config files.
	CodeInvalidConfig = "invalid_config"
	// CodeInvalidRoute marks invalid route input (FR-002).
	CodeInvalidRoute = "invalid_route"
	// CodeRouteExists is returned when (dst, dev) already exists (FR-002 AC3).
	CodeRouteExists = "route_exists"
	// CodeRouteNotFound is returned when remove targets a missing route (FR-002 AC3).
	CodeRouteNotFound = "route_not_found"
	// CodeRouteLimit is returned when routes already hold 64 entries (FR-002 AC4).
	CodeRouteLimit = "route_limit"
	// CodePoolInUse is returned when address-space fields change while
	// PoolState.next_index > 0 (FR-001 AC3).
	CodePoolInUse = "pool_in_use"
	// CodeConfigMissing is returned when config.json does not exist.
	CodeConfigMissing = "config_missing"
	// CodeProfileRequired is returned when no profile is selected or passed
	// explicitly (FR-017).
	CodeProfileRequired = "profile_required"
	// CodePermissionDenied is returned when admin/root rights or file
	// permissions are missing (FR-006).
	CodePermissionDenied = "permission_denied"
	// CodeInvalidHost marks invalid blocked host input (FR-012).
	CodeInvalidHost = "invalid_host"
	// CodeHostExists is returned when the host is already in blocked_hosts (FR-012).
	CodeHostExists = "host_exists"
	// CodeHostNotFound is returned when remove targets a missing blocked host (FR-012).
	CodeHostNotFound = "host_not_found"
	// CodeHostLimit is returned when blocked_hosts already holds 64 entries (FR-012).
	CodeHostLimit = "host_limit"
)

// Error is a domain error carrying a stable error code (PRD §10).
type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Message }

// ErrorCode returns the error's stable code.
func (e *Error) ErrorCode() string { return e.Code }

// ErrorCode returns the domain error code of err, or "" if err does not carry one.
func ErrorCode(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

func errf(code, format string, args ...any) error {
	return &Error{Code: code, Message: fmt.Sprintf(format, args...)}
}
