package state

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

const (
	// Supported session control actions (E-05).
	ActionLookup = "lookup"
	ActionRules  = "rules"
	ActionRotate = "rotate"
	ActionStop   = "stop"
	// MaxControlSize caps request and response files at 4 KiB (E-05, FR-008).
	MaxControlSize = 4 * 1024
)

// ControlMessage is E-05: the control/request.json and control/response.json
// payload. Response-only fields are omitted in requests.
type ControlMessage struct {
	ID            string `json:"id"`
	Action        string `json:"action"`
	CreatedAt     string `json:"created_at"`
	OK            *bool  `json:"ok,omitempty"`
	ErrorCode     string `json:"error_code,omitempty"`
	ActiveAddress string `json:"active_address,omitempty"`
	CompletedAt   string `json:"completed_at,omitempty"`
}

// NewControlID returns a random 32-character lowercase hex id (E-05, FR-008).
func NewControlID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("create control id: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}

// NewControlRequest builds a rotate request with a fresh id (FR-008).
func NewControlRequest(now time.Time) (ControlMessage, error) {
	return newControlRequest(ActionRotate, now)
}

// NewStopRequest builds a stop request with a fresh id (FR-015).
func NewStopRequest(now time.Time) (ControlMessage, error) {
	return newControlRequest(ActionStop, now)
}

func NewLookupRequest(now time.Time) (ControlMessage, error) {
	return newControlRequest(ActionLookup, now)
}

// FR-029: stage candidate lists separately to keep the E-05 size limit.
func NewRulesRequest(now time.Time) (ControlMessage, error) {
	return newControlRequest(ActionRules, now)
}

// RulesDir is used only with generated or validated control IDs.
func RulesDir(dir, id string) string { return filepath.Join(dir, "rules-"+id) }

func newControlRequest(action string, now time.Time) (ControlMessage, error) {
	id, err := NewControlID()
	if err != nil {
		return ControlMessage{}, err
	}
	return ControlMessage{
		ID:        id,
		Action:    action,
		CreatedAt: FormatTime(now),
	}, nil
}

// NewControlResponse builds and validates a response matching req (FR-008).
// On success activeAddress must be a valid CIDR and errorCode empty; on
// failure errorCode must be non-empty.
func NewControlResponse(req ControlMessage, ok bool, activeAddress, errorCode string, now time.Time) (ControlMessage, error) {
	okCopy := ok
	resp := ControlMessage{
		ID:            req.ID,
		Action:        req.Action,
		CreatedAt:     req.CreatedAt,
		OK:            &okCopy,
		ErrorCode:     errorCode,
		ActiveAddress: activeAddress,
		CompletedAt:   FormatTime(now),
	}
	if err := resp.ValidateResponse(); err != nil {
		return ControlMessage{}, err
	}
	return resp, nil
}

// ValidateRequest checks required request fields and rejects response-only
// fields (E-05).
func (m ControlMessage) ValidateRequest() error {
	if err := validateControlCommon(m); err != nil {
		return err
	}
	if m.OK != nil || m.ErrorCode != "" || m.ActiveAddress != "" || m.CompletedAt != "" {
		return errf(CodeInvalidControl, "control request contains response fields")
	}
	return nil
}

// ValidateResponse checks required response fields and their consistency
// (E-05).
func (m ControlMessage) ValidateResponse() error {
	if err := validateControlCommon(m); err != nil {
		return err
	}
	if m.OK == nil {
		return errf(CodeInvalidControl, "control response must contain ok")
	}
	if !validTimestamp(m.CompletedAt) {
		return errf(CodeInvalidControl, "completed_at must be RFC 3339 UTC: %q", m.CompletedAt)
	}
	if *m.OK {
		if m.ErrorCode != "" {
			return errf(CodeInvalidControl, "successful response must not contain error_code")
		}
		if m.Action == ActionRotate {
			if m.ActiveAddress == "" || !validActiveAddress(m.ActiveAddress) {
				return errf(CodeInvalidControl, "successful response must contain a valid IPv6 active_address")
			}
		} else if m.ActiveAddress != "" && !validActiveAddress(m.ActiveAddress) {
			return errf(CodeInvalidControl, "invalid response active_address: %q", m.ActiveAddress)
		}
		return nil
	}
	if m.ErrorCode == "" {
		return errf(CodeInvalidControl, "failed response must contain error_code")
	}
	if m.ActiveAddress != "" && !validActiveAddress(m.ActiveAddress) {
		return errf(CodeInvalidControl, "invalid response active_address: %q", m.ActiveAddress)
	}
	return nil
}

// WriteControlRequest validates msg, enforces the 4 KiB cap, and writes path
// atomically.
func WriteControlRequest(path string, msg ControlMessage) error {
	return writeControlJSON(path, msg, msg.ValidateRequest)
}

// ReadControlRequest reads path with the 4 KiB cap and validates it as a
// request. Missing files preserve fs.ErrNotExist.
func ReadControlRequest(path string) (ControlMessage, error) {
	var m ControlMessage
	if err := readControlJSON(path, &m); err != nil {
		return ControlMessage{}, err
	}
	if err := m.ValidateRequest(); err != nil {
		return ControlMessage{}, err
	}
	return m, nil
}

// WriteControlResponse validates msg, enforces the 4 KiB cap, and writes path
// atomically.
func WriteControlResponse(path string, msg ControlMessage) error {
	return writeControlJSON(path, msg, msg.ValidateResponse)
}

// ReadControlResponse reads path with the 4 KiB cap and validates it as a
// response. Missing files preserve fs.ErrNotExist.
func ReadControlResponse(path string) (ControlMessage, error) {
	var m ControlMessage
	if err := readControlJSON(path, &m); err != nil {
		return ControlMessage{}, err
	}
	if err := m.ValidateResponse(); err != nil {
		return ControlMessage{}, err
	}
	return m, nil
}

// MatchControlID returns error[invalid_control] when msg.ID differs from
// expected (E-05 spoofing mitigation).
func MatchControlID(expected string, msg ControlMessage) error {
	if msg.ID != expected {
		return errf(CodeInvalidControl, "control message id does not match")
	}
	return nil
}

// ReadControlResponseFor reads a response and requires its id to match
// requestID.
func ReadControlResponseFor(path, requestID string) (ControlMessage, error) {
	resp, err := ReadControlResponse(path)
	if err != nil {
		return ControlMessage{}, err
	}
	if err := MatchControlID(requestID, resp); err != nil {
		return ControlMessage{}, err
	}
	return resp, nil
}

// CleanupControl removes the request and response files, ignoring files that
// do not exist (FR-008).
func CleanupControl(reqPath, respPath string) error {
	var firstErr error
	for _, path := range []string{reqPath, respPath} {
		if path == "" {
			continue
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) && firstErr == nil {
			firstErr = fmt.Errorf("remove %s: %w", path, err)
		}
	}
	return firstErr
}

func validateControlCommon(m ControlMessage) error {
	if !validControlID(m.ID) {
		return errf(CodeInvalidControl, "control id must be 32 hex characters")
	}
	if m.Action != ActionRotate && m.Action != ActionStop && m.Action != ActionRules && m.Action != ActionRoutes && m.Action != ActionLookup {
		return errf(CodeInvalidControl, "unknown control action: %q", m.Action)
	}
	if !validTimestamp(m.CreatedAt) {
		return errf(CodeInvalidControl, "created_at must be RFC 3339 UTC: %q", m.CreatedAt)
	}
	return nil
}

func validControlID(id string) bool {
	if len(id) != 32 {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
			return false
		}
	}
	return true
}

func writeControlJSON(path string, msg ControlMessage, validate func() error) error {
	if err := validate(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(msg, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal %s: %w", filepath.Base(path), err)
	}
	data = append(data, '\n')
	if len(data) > MaxControlSize {
		return errf(CodeInvalidControl, "control message exceeds %d bytes", MaxControlSize)
	}
	return writeFileAtomic(path, data)
}

func readControlJSON(path string, v *ControlMessage) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, MaxControlSize+1))
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if len(data) > MaxControlSize {
		return errf(CodeInvalidControl, "control message exceeds %d bytes", MaxControlSize)
	}
	if err := json.Unmarshal(data, v); err != nil {
		return errf(CodeInvalidControl, "control message is not valid JSON: %v", err)
	}
	return nil
}
