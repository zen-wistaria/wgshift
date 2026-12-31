package daemon

import "errors"

// Error codes emitted by the daemon (PRD §10). Errors from config, pool,
// state, and runner keep their own coded error types and are returned as-is.
const (
	CodeInterfaceMissing   = "interface_missing"
	CodeRouteAddFailed     = "route_add_failed"
	CodeDomainLookupFailed = "domain_lookup_failed"
	CodeDomainNoAAAA       = "domain_no_aaaa"
	CodeRouteRemoveFailed  = "route_remove_failed"
	CodeAddrAddFailed      = "addr_add_failed"
	CodeHostBlockFailed    = "host_block_failed"
	CodeCleanupFailed      = "cleanup_failed"
	CodeNotRunning         = "not_running"
	CodeRotateInProgress   = "rotate_in_progress"
	CodeShuttingDown       = "shutting_down"
	CodeTokenStatsFailed   = "token_stats_failed"
	CodeStartFailed        = "start_failed"
)

// Error is a domain error carrying a stable error code (PRD §10).
type Error struct {
	Code    string
	Message string
	// Domain is for the transient start result only. Error() must stay log-safe.
	Domain string
}

func (e *Error) Error() string { return e.Message }

// ErrorCode returns the error's stable code.
func (e *Error) ErrorCode() string { return e.Code }

// ErrorCode returns the stable code of err, or "" when err does not carry one.
// It understands errors from daemon, config, pool, state, and runner through
// their ErrorCode() string method.
func ErrorCode(err error) string {
	var coded interface{ ErrorCode() string }
	if errors.As(err, &coded) {
		return coded.ErrorCode()
	}
	return ""
}
