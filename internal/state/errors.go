package state

import (
	"errors"
	"fmt"
)

// Error codes used by the state package (PRD §10).
const (
	// CodeStateMismatch means PoolState was produced for a different address
	// space and next_index > 0 (E-03).
	CodeStateMismatch = "state_mismatch"
	// CodeInvalidState marks malformed, unsupported-version, or tampered
	// state/session files.
	CodeInvalidState = "invalid_state"
	// CodeInvalidControl marks malformed, oversized, or mismatched control
	// messages (E-05).
	CodeInvalidControl = "invalid_control"
	// CodeRunActive is returned when the session lock is already held
	// (FR-004 AC3).
	CodeRunActive = "run_active"
	// CodeRouteLimit is returned when owned_routes would exceed 64 routes.
	CodeRouteLimit = "route_limit"
	// CodeHostLimit is returned when owned_hosts would exceed 64 hosts (FR-012).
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

// ErrorCode returns the domain error code of err, or "" if err is not a
// *Error.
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
