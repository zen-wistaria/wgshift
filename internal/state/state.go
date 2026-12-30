package state

import (
	"errors"
	"time"

	"wgshift/internal/pool"
)

// StateVersion is the E-03 PoolState schema version.
const StateVersion = 1

// PoolState is E-03: persisted pool cursor and last applied address.
// NextIndex counts used subnets in the current cycle (FR-021).
type PoolState struct {
	Draws             []uint64   `json:"draws,omitempty"`
	History           []Rotation `json:"history,omitempty"`
	Version           int        `json:"version"`
	ConfigFingerprint string     `json:"config_fingerprint"`
	NextIndex         uint64     `json:"next_index"`
	ActiveAddress     *string    `json:"active_address"`
	TokenDay          string     `json:"token_day,omitempty"`
	TokenTier         *uint64    `json:"token_tier,omitempty"`
	UpdatedAt         string     `json:"updated_at"`
}

// NewPoolState creates an empty PoolState for the given fingerprint (E-03).
func NewPoolState(fingerprint string, now time.Time) PoolState {
	return PoolState{
		Version:           StateVersion,
		ConfigFingerprint: fingerprint,
		UpdatedAt:         FormatTime(now),
	}
}

// Validate checks the E-03 schema fields that do not depend on config.
func (s PoolState) Validate() error {
	if s.Version != StateVersion {
		return errf(CodeInvalidState,
			"unsupported state version: %d; upgrade wgshift", s.Version)
	}
	if !isSHA256Hex(s.ConfigFingerprint) {
		return errf(CodeInvalidState,
			"config_fingerprint must be 64 hex characters (SHA-256)")
	}
	if s.ActiveAddress != nil && !validActiveAddress(*s.ActiveAddress) {
		return errf(CodeInvalidState, "invalid active_address: %q", *s.ActiveAddress)
	}
	if s.TokenDay != "" {
		if _, err := time.Parse("2006-01-02", s.TokenDay); err != nil {
			return errf(CodeInvalidState, "token_day must be YYYY-MM-DD: %q", s.TokenDay)
		}
	}
	if !validTimestamp(s.UpdatedAt) {
		return errf(CodeInvalidState, "updated_at must be RFC 3339 UTC: %q", s.UpdatedAt)
	}
	return nil
}

// CheckFingerprint returns error[state_mismatch] when next_index > 0 and the
// stored fingerprint differs from the current config fingerprint (E-03,
// FR-011). A mismatch with next_index == 0 is allowed.
func (s PoolState) CheckFingerprint(expected string) error {
	if s.NextIndex == 0 {
		return nil
	}
	if s.ConfigFingerprint != expected {
		return errf(CodeStateMismatch,
			"pool state does not match config; run reset")
	}
	return nil
}

// ValidateFor validates s against the current pool config: schema, fingerprint
// (state_mismatch), and next_index bounds (0..pool_size).
func (s PoolState) ValidateFor(p pool.Pool) error {
	if err := s.Validate(); err != nil {
		return err
	}
	if err := s.CheckFingerprint(p.Fingerprint()); err != nil {
		return err
	}
	if uint64(len(s.Draws)) > s.NextIndex {
		return errf(CodeInvalidState, "invalid allocation count")
	}
	legacy := s.NextIndex - uint64(len(s.Draws))
	seen := map[uint64]bool{}
	for _, index := range s.Draws {
		if index < legacy || index >= p.Size() || seen[index] {
			return errf(CodeInvalidState, "invalid or repeated subnet")
		}
		seen[index] = true
	}
	for _, item := range s.History {
		if !validTimestamp(item.At) || !validActiveAddress(item.Address) || !validRotationReason(RotationReason(item.Reason)) {
			return errf(CodeInvalidState, "invalid rotation history")
		}
	}
	if s.NextIndex > p.Size() {
		return errf(CodeInvalidState,
			"next_index %d exceeds pool size %d", s.NextIndex, p.Size())
	}
	return nil
}

// LoadPoolState reads and structurally validates state.json. I/O errors keep
// their cause (use errors.Is(err, fs.ErrNotExist)); malformed JSON or invalid
// fields return error[invalid_state].
func LoadPoolState(path string) (PoolState, error) {
	var s PoolState
	if err := readJSONFile(path, &s); err != nil {
		if errors.Is(err, errInvalidJSON) {
			return PoolState{}, errf(CodeInvalidState, "invalid state: %v", err)
		}
		return PoolState{}, err
	}
	if err := s.Validate(); err != nil {
		return PoolState{}, err
	}
	return s, nil
}

// LoadPoolStateFor reads state.json and validates it against p: schema,
// fingerprint mismatch (state_mismatch), and next_index bounds.
func LoadPoolStateFor(path string, p pool.Pool) (PoolState, error) {
	s, err := LoadPoolState(path)
	if err != nil {
		return PoolState{}, err
	}
	if err := s.ValidateFor(p); err != nil {
		return PoolState{}, err
	}
	return s, nil
}

// SavePoolState validates s and writes it atomically to path.
func SavePoolState(path string, s PoolState) error {
	if err := s.Validate(); err != nil {
		return err
	}
	return writeJSONAtomic(path, s)
}

func isSHA256Hex(s string) bool {
	if len(s) != 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}
