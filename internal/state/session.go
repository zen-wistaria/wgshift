package state

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"time"
)

// MaxOwnedRoutes is the maximum number of routes a session may own (E-01/E-04).
const MaxOwnedRoutes = 64

// MaxOwnedHosts is the maximum number of blocked hosts a session may own (E-04).
const MaxOwnedHosts = 64

// SessionState is the E-04 RunSession lifecycle state.
type SessionState string

const (
	SessionStarting      SessionState = "starting"
	SessionRunning       SessionState = "running"
	SessionStopping      SessionState = "stopping"
	SessionCleanupFailed SessionState = "cleanup_failed"
)

// RotationReason is the E-04 last_rotation_reason value.
type RotationReason string

const (
	RotationStartup  RotationReason = "startup"
	RotationAuto     RotationReason = "auto"
	RotationManual   RotationReason = "manual"
	RotationToken    RotationReason = "token"
	RotationFailure  RotationReason = "failure"
	RotationSchedule RotationReason = "schedule"
)

// OwnedRoute is an E-02 route recorded in RunSession. It is written before
// the OS add command runs (write-ahead, FR-004).
type OwnedRoute struct {
	Dst    string `json:"dst"`
	Dev    string `json:"dev"`
	Via    string `json:"via,omitempty"`
	Metric int    `json:"metric,omitempty"`
}

// Validate checks an OwnedRoute against the E-02 rules.
func (r OwnedRoute) Validate() error {
	if !validRouteDestination(r.Dst) {
		return errf(CodeInvalidState, "invalid route dst: %q", r.Dst)
	}
	if !validInterfaceName(r.Dev) {
		return errf(CodeInvalidState, "invalid route dev: %q", r.Dev)
	}
	if r.Via != "" && !validRouteGateway(r.Via) {
		return errf(CodeInvalidState, "invalid route via: %q", r.Via)
	}
	if r.Metric < 0 || r.Metric > 9999 {
		return errf(CodeInvalidState, "route metric outside 1..9999: %d", r.Metric)
	}
	return nil
}

// RunSession is E-04: the active session record, kept for rollback and stale
// session reconciliation (FR-004, FR-011). The session lock, not this file,
// determines whether a session is active.
type RunSession struct {
	GuardID            string         `json:"guard_id,omitempty"`
	Protected          []string       `json:"protected,omitempty"`
	PID                int            `json:"pid"`
	StartedAt          string         `json:"started_at"`
	State              SessionState   `json:"state"`
	ActiveAddress      *string        `json:"active_address"`
	ActiveAddressDev   string         `json:"active_address_dev,omitempty"`
	OwnedDNS           string         `json:"owned_dns,omitempty"`
	OwnedTunnel        string         `json:"owned_tunnel,omitempty"`
	OwnedRoutes        []OwnedRoute   `json:"owned_routes"`
	OwnedHosts         []string       `json:"owned_hosts"`
	LastRotationAt     string         `json:"last_rotation_at,omitempty"`
	LastRotationReason RotationReason `json:"last_rotation_reason,omitempty"`
	LastError          string         `json:"last_error,omitempty"`
}

var dnsOwner = regexp.MustCompile("^wgshift-[A-Z2-7]{26}$")

var sessionTransitions = map[SessionState][]SessionState{
	SessionStarting:      {SessionRunning, SessionStopping, SessionCleanupFailed},
	SessionRunning:       {SessionStopping, SessionCleanupFailed},
	SessionStopping:      {SessionCleanupFailed},
	SessionCleanupFailed: nil,
}

// NewRunSession creates a RunSession in the starting state (E-04).
func NewRunSession(pid int, now time.Time) RunSession {
	return RunSession{
		PID:         pid,
		StartedAt:   FormatTime(now),
		State:       SessionStarting,
		OwnedRoutes: []OwnedRoute{},
		OwnedHosts:  []string{},
	}
}

// CanTransitionTo reports whether s may transition to next. Same-state is
// allowed as an idempotent no-op.
func (s SessionState) CanTransitionTo(next SessionState) bool {
	if !validSessionState(s) || !validSessionState(next) {
		return false
	}
	if s == next {
		return true
	}
	for _, allowed := range sessionTransitions[s] {
		if allowed == next {
			return true
		}
	}
	return false
}

// Transition moves the session to next if the transition is valid.
func (s *RunSession) Transition(next SessionState) error {
	if !validSessionState(next) {
		return errf(CodeInvalidState, "unknown session state: %q", next)
	}
	if !s.State.CanTransitionTo(next) {
		return errf(CodeInvalidState, "invalid session transition: %s -> %s", s.State, next)
	}
	s.State = next
	return nil
}

// AddOwnedRoute records a route in memory for write-ahead persistence. The
// caller must SaveRunSession before running the OS add command (FR-004).
func (s *RunSession) AddOwnedRoute(r OwnedRoute) error {
	if err := r.Validate(); err != nil {
		return err
	}
	for _, existing := range s.OwnedRoutes {
		if existing.Dst == r.Dst && existing.Dev == r.Dev {
			return errf(CodeInvalidState,
				"route %s dev %s is already recorded", r.Dst, r.Dev)
		}
	}
	if len(s.OwnedRoutes) >= MaxOwnedRoutes {
		return errf(CodeRouteLimit, "owned_routes may contain at most %d routes", MaxOwnedRoutes)
	}
	s.OwnedRoutes = append(s.OwnedRoutes, r)
	return nil
}

// RemoveOwnedRoute removes the route identified by (dst, dev) after it has
// been removed from the OS (or its add failed). It reports whether it existed.
func (s *RunSession) RemoveOwnedRoute(dst, dev string) bool {
	for i, r := range s.OwnedRoutes {
		if r.Dst == dst && r.Dev == dev {
			s.OwnedRoutes = append(s.OwnedRoutes[:i], s.OwnedRoutes[i+1:]...)
			return true
		}
	}
	return false
}

// AddOwnedHost records a blocked host in memory for write-ahead persistence.
// The caller must SaveRunSession before modifying the OS hosts file (FR-012).
func (s *RunSession) AddOwnedHost(host string) error {
	if !validHost(host) {
		return errf(CodeInvalidState, "invalid owned host: %q", host)
	}
	for _, existing := range s.OwnedHosts {
		if existing == host {
			return errf(CodeInvalidState, "owned host %s is already recorded", host)
		}
	}
	if len(s.OwnedHosts) >= MaxOwnedHosts {
		return errf(CodeHostLimit, "owned_hosts may contain at most %d hosts", MaxOwnedHosts)
	}
	s.OwnedHosts = append(s.OwnedHosts, host)
	return nil
}

// RemoveOwnedHost removes host after its OS hosts entry was removed (or its
// add failed). It reports whether it existed.
func (s *RunSession) RemoveOwnedHost(host string) bool {
	for i, existing := range s.OwnedHosts {
		if existing == host {
			s.OwnedHosts = append(s.OwnedHosts[:i], s.OwnedHosts[i+1:]...)
			return true
		}
	}
	return false
}

// SetActiveAddress records the address being applied or already applied.
// Existing callers leave ActiveAddressDev empty; reconciliation treats that as
// a legacy loopback session (FR-011).
func (s *RunSession) SetActiveAddress(cidr string) error {
	if !validActiveAddress(cidr) {
		return errf(CodeInvalidState, "invalid active_address: %q", cidr)
	}
	addr := cidr
	s.ActiveAddress = &addr
	return nil
}

// SetActiveAddressOn records the address and the interface it is applied to
// (FR-004).
func (s *RunSession) SetActiveAddressOn(cidr, dev string) error {
	if !validActiveAddress(cidr) {
		return errf(CodeInvalidState, "invalid active_address: %q", cidr)
	}
	if !validInterfaceName(dev) {
		return errf(CodeInvalidState, "invalid active_address_dev: %q", dev)
	}
	addr := cidr
	s.ActiveAddress = &addr
	s.ActiveAddressDev = dev
	return nil
}

// ClearActiveAddress clears the recorded active address.
func (s *RunSession) ClearActiveAddress() {
	s.ActiveAddress = nil
	s.ActiveAddressDev = ""
}

// Validate checks all E-04 fields and owned route rules.
func (s RunSession) Validate() error {
	if (s.GuardID != "") != (len(s.Protected) > 0) || s.GuardID != "" && (!dnsOwner.MatchString(s.GuardID) || s.OwnedTunnel == "") {
		return errf(CodeInvalidState, "invalid guard ownership")
	}
	for _, prefix := range s.Protected {
		if !validRouteDestination(prefix) {
			return errf(CodeInvalidState, "invalid protected route")
		}
	}
	if s.OwnedDNS != "" && (!dnsOwner.MatchString(s.OwnedDNS) || s.OwnedTunnel == "") {
		return errf(CodeInvalidState, "invalid DNS ownership")
	}
	if s.OwnedTunnel != "" && !validInterfaceName(s.OwnedTunnel) {
		return errf(CodeInvalidState, "invalid owned tunnel")
	}
	if s.PID <= 0 {
		return errf(CodeInvalidState, "invalid session pid: %d", s.PID)
	}
	if !validTimestamp(s.StartedAt) {
		return errf(CodeInvalidState, "started_at must be RFC 3339 UTC: %q", s.StartedAt)
	}
	if !validSessionState(s.State) {
		return errf(CodeInvalidState, "unknown session state: %q", s.State)
	}
	if s.ActiveAddress != nil && !validActiveAddress(*s.ActiveAddress) {
		return errf(CodeInvalidState, "invalid active_address: %q", *s.ActiveAddress)
	}
	if s.ActiveAddressDev != "" {
		if s.ActiveAddress == nil {
			return errf(CodeInvalidState, "active_address_dev present without active_address")
		}
		if !validInterfaceName(s.ActiveAddressDev) {
			return errf(CodeInvalidState, "invalid active_address_dev: %q", s.ActiveAddressDev)
		}
	}
	if len(s.OwnedRoutes) > MaxOwnedRoutes {
		return errf(CodeRouteLimit, "owned_routes may contain at most %d routes", MaxOwnedRoutes)
	}
	seen := make(map[[2]string]struct{}, len(s.OwnedRoutes))
	for i, r := range s.OwnedRoutes {
		if err := r.Validate(); err != nil {
			return errf(CodeInvalidState, "owned_routes[%d] invalid: %v", i, err)
		}
		key := [2]string{r.Dst, r.Dev}
		if _, dup := seen[key]; dup {
			return errf(CodeInvalidState,
				"owned_routes[%d] duplicate: %s dev %s", i, r.Dst, r.Dev)
		}
		seen[key] = struct{}{}
	}
	if len(s.OwnedHosts) > MaxOwnedHosts {
		return errf(CodeHostLimit, "owned_hosts may contain at most %d hosts", MaxOwnedHosts)
	}
	seenHosts := make(map[string]struct{}, len(s.OwnedHosts))
	for i, host := range s.OwnedHosts {
		if !validHost(host) {
			return errf(CodeInvalidState, "owned_hosts[%d] invalid: %q", i, host)
		}
		if _, dup := seenHosts[host]; dup {
			return errf(CodeInvalidState, "owned_hosts[%d] duplicate: %s", i, host)
		}
		seenHosts[host] = struct{}{}
	}
	if s.LastRotationAt != "" && !validTimestamp(s.LastRotationAt) {
		return errf(CodeInvalidState, "last_rotation_at must be RFC 3339 UTC: %q", s.LastRotationAt)
	}
	if s.LastRotationReason != "" && !validRotationReason(s.LastRotationReason) {
		return errf(CodeInvalidState,
			"unknown last_rotation_reason: %q", s.LastRotationReason)
	}
	return nil
}

// LoadRunSession reads and validates the session file. Missing files preserve
// fs.ErrNotExist; malformed JSON or invalid fields return
// error[invalid_state].
func LoadRunSession(path string) (RunSession, error) {
	var s RunSession
	if err := readJSONFile(path, &s); err != nil {
		if errors.Is(err, errInvalidJSON) {
			return RunSession{}, errf(CodeInvalidState, "invalid session: %v", err)
		}
		return RunSession{}, err
	}
	if err := s.Validate(); err != nil {
		return RunSession{}, err
	}
	if s.OwnedRoutes == nil {
		s.OwnedRoutes = []OwnedRoute{}
	}
	if s.OwnedHosts == nil {
		s.OwnedHosts = []string{}
	}
	return s, nil
}

// SaveRunSession validates s and writes it atomically to path.
func SaveRunSession(path string, s RunSession) error {
	if err := s.Validate(); err != nil {
		return err
	}
	if s.OwnedRoutes == nil {
		s.OwnedRoutes = []OwnedRoute{}
	}
	if s.OwnedHosts == nil {
		s.OwnedHosts = []string{}
	}
	return writeJSONAtomic(path, s)
}

// DeleteRunSession removes the session file after a clean stop. A missing file
// is not an error.
func DeleteRunSession(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove %s: %w", path, err)
	}
	return nil
}

func validSessionState(s SessionState) bool {
	switch s {
	case SessionStarting, SessionRunning, SessionStopping, SessionCleanupFailed:
		return true
	default:
		return false
	}
}

func validRotationReason(r RotationReason) bool {
	switch r {
	case RotationStartup, RotationAuto, RotationManual, RotationToken, RotationSchedule, RotationFailure:
		return true
	default:
		return false
	}
}
