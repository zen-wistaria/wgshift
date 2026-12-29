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
	// ActionRotate is the only supported control action (E-05).
	ActionRotate = "rotate"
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
		return "", fmt.Errorf("buat id kontrol: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}

// NewControlRequest builds a rotate request with a fresh id (FR-008).
func NewControlRequest(now time.Time) (ControlMessage, error) {
	id, err := NewControlID()
	if err != nil {
		return ControlMessage{}, err
	}
	return ControlMessage{
		ID:        id,
		Action:    ActionRotate,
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
		return errf(CodeInvalidControl, "request kontrol memuat field response")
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
		return errf(CodeInvalidControl, "response kontrol wajib memuat ok")
	}
	if !validTimestamp(m.CompletedAt) {
		return errf(CodeInvalidControl, "completed_at bukan RFC 3339 UTC: %q", m.CompletedAt)
	}
	if *m.OK {
		if m.ErrorCode != "" {
			return errf(CodeInvalidControl, "response sukses tidak boleh memuat error_code")
		}
		if m.ActiveAddress == "" || !validActiveAddress(m.ActiveAddress) {
			return errf(CodeInvalidControl, "response sukses wajib memuat active_address IPv6 valid")
		}
		return nil
	}
	if m.ErrorCode == "" {
		return errf(CodeInvalidControl, "response gagal wajib memuat error_code")
	}
	if m.ActiveAddress != "" && !validActiveAddress(m.ActiveAddress) {
		return errf(CodeInvalidControl, "active_address response tidak valid: %q", m.ActiveAddress)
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
		return errf(CodeInvalidControl, "id pesan kontrol tidak cocok")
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
			firstErr = fmt.Errorf("hapus %s: %w", path, err)
		}
	}
	return firstErr
}

func validateControlCommon(m ControlMessage) error {
	if !validControlID(m.ID) {
		return errf(CodeInvalidControl, "id kontrol harus 32 karakter heksadesimal")
	}
	if m.Action != ActionRotate {
		return errf(CodeInvalidControl, "action kontrol tidak dikenal: %q", m.Action)
	}
	if !validTimestamp(m.CreatedAt) {
		return errf(CodeInvalidControl, "created_at bukan RFC 3339 UTC: %q", m.CreatedAt)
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
		return errf(CodeInvalidControl, "pesan kontrol melebihi %d byte", MaxControlSize)
	}
	return writeFileAtomic(path, data)
}

func readControlJSON(path string, v *ControlMessage) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("baca %s: %w", path, err)
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, MaxControlSize+1))
	if err != nil {
		return fmt.Errorf("baca %s: %w", path, err)
	}
	if len(data) > MaxControlSize {
		return errf(CodeInvalidControl, "pesan kontrol melebihi %d byte", MaxControlSize)
	}
	if err := json.Unmarshal(data, v); err != nil {
		return errf(CodeInvalidControl, "pesan kontrol bukan JSON valid: %v", err)
	}
	return nil
}
