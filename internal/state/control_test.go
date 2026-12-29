package state

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// E-05 / FR-008: control request and response round-trip, id matching, cleanup.
func TestControl_FR008_RoundTrip(t *testing.T) {
	dir := t.TempDir()
	reqPath := ControlRequestPath(dir)
	respPath := ControlResponsePath(dir)
	if reqPath != filepath.Join(dir, "control", "request.json") ||
		respPath != filepath.Join(dir, "control", "response.json") {
		t.Fatalf("control paths = %q, %q", reqPath, respPath)
	}

	req, err := NewControlRequest(testNow)
	if err != nil {
		t.Fatalf("NewControlRequest: %v", err)
	}
	if len(req.ID) != 32 {
		t.Fatalf("id len = %d, want 32", len(req.ID))
	}
	if _, err := hex.DecodeString(req.ID); err != nil {
		t.Fatalf("id %q is not hex: %v", req.ID, err)
	}
	if req.Action != ActionRotate || req.CreatedAt != "2026-12-29T10:00:00Z" {
		t.Fatalf("request = %+v", req)
	}
	if req.OK != nil || req.CompletedAt != "" {
		t.Fatalf("request has response fields: %+v", req)
	}
	otherID, err := NewControlID()
	if err != nil {
		t.Fatalf("NewControlID: %v", err)
	}
	if otherID == req.ID || len(otherID) != 32 {
		t.Fatalf("second id = %q (first %q)", otherID, req.ID)
	}

	if err := WriteControlRequest(reqPath, req); err != nil {
		t.Fatalf("WriteControlRequest: %v", err)
	}
	gotReq, err := ReadControlRequest(reqPath)
	if err != nil {
		t.Fatalf("ReadControlRequest: %v", err)
	}
	if gotReq.ID != req.ID || gotReq.Action != req.Action || gotReq.CreatedAt != req.CreatedAt || gotReq.OK != nil {
		t.Fatalf("request round-trip = %+v, want %+v", gotReq, req)
	}

	success, err := NewControlResponse(req, true, "2001:db8:abcd:1201::1/64", "", testNow.Add(2*time.Second))
	if err != nil {
		t.Fatalf("NewControlResponse(success): %v", err)
	}
	if success.OK == nil || !*success.OK || success.CompletedAt != "2026-12-29T10:00:02Z" {
		t.Fatalf("success response = %+v", success)
	}
	if err := WriteControlResponse(respPath, success); err != nil {
		t.Fatalf("WriteControlResponse: %v", err)
	}
	gotResp, err := ReadControlResponse(respPath)
	if err != nil {
		t.Fatalf("ReadControlResponse: %v", err)
	}
	if gotResp.ID != req.ID || gotResp.OK == nil || !*gotResp.OK ||
		gotResp.ActiveAddress != "2001:db8:abcd:1201::1/64" || gotResp.ErrorCode != "" {
		t.Fatalf("response round-trip = %+v", gotResp)
	}
	if _, err := ReadControlResponseFor(respPath, req.ID); err != nil {
		t.Fatalf("ReadControlResponseFor matching id: %v", err)
	}
	if err := MatchControlID(req.ID, gotResp); err != nil {
		t.Fatalf("MatchControlID: %v", err)
	}
	if err := MatchControlID(otherID, gotResp); ErrorCode(err) != CodeInvalidControl {
		t.Fatalf("MatchControlID mismatch err = %v, want %q", err, CodeInvalidControl)
	}
	if _, err := ReadControlResponseFor(respPath, otherID); ErrorCode(err) != CodeInvalidControl {
		t.Fatalf("ReadControlResponseFor mismatch err = %v, want %q", err, CodeInvalidControl)
	}

	failure, err := NewControlResponse(req, false, "", "pool_exhausted", testNow.Add(3*time.Second))
	if err != nil {
		t.Fatalf("NewControlResponse(failure): %v", err)
	}
	if err := WriteControlResponse(respPath, failure); err != nil {
		t.Fatalf("WriteControlResponse(failure): %v", err)
	}
	raw, err := os.ReadFile(respPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if !strings.Contains(string(raw), `"ok": false`) {
		t.Fatalf("failure response must encode ok=false: %s", raw)
	}
	gotFailure, err := ReadControlResponse(respPath)
	if err != nil {
		t.Fatalf("ReadControlResponse(failure): %v", err)
	}
	if gotFailure.OK == nil || *gotFailure.OK || gotFailure.ErrorCode != "pool_exhausted" || gotFailure.ActiveAddress != "" {
		t.Fatalf("failure round-trip = %+v", gotFailure)
	}

	if err := CleanupControl(reqPath, respPath); err != nil {
		t.Fatalf("CleanupControl: %v", err)
	}
	for _, path := range []string{reqPath, respPath} {
		if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("%s still exists after cleanup: %v", path, err)
		}
	}
	if err := CleanupControl(reqPath, respPath); err != nil {
		t.Fatalf("second CleanupControl: %v", err)
	}
}

// E-05: validation of request/response shapes.
func TestControl_E05_Validation(t *testing.T) {
	req, err := NewControlRequest(testNow)
	if err != nil {
		t.Fatalf("NewControlRequest: %v", err)
	}
	okTrue := true
	okFalse := false

	if err := req.ValidateRequest(); err != nil {
		t.Fatalf("valid request: %v", err)
	}
	if err := req.ValidateResponse(); ErrorCode(err) != CodeInvalidControl {
		t.Fatalf("request as response err = %v", err)
	}

	tests := []struct {
		name   string
		mutate func(*ControlMessage)
		check  func(ControlMessage) error
	}{
		{"short id", func(m *ControlMessage) { m.ID = "abc" }, ControlMessage.ValidateRequest},
		{"non-hex id", func(m *ControlMessage) { m.ID = strings.Repeat("z", 32) }, ControlMessage.ValidateRequest},
		{"bad action", func(m *ControlMessage) { m.Action = "reset" }, ControlMessage.ValidateRequest},
		{"bad created_at", func(m *ControlMessage) { m.CreatedAt = "2026-12-29T10:00:00+07:00" }, ControlMessage.ValidateRequest},
		{"request with ok", func(m *ControlMessage) { m.OK = &okTrue }, ControlMessage.ValidateRequest},
		{"request with error_code", func(m *ControlMessage) { m.ErrorCode = "x" }, ControlMessage.ValidateRequest},
		{"request with active_address", func(m *ControlMessage) { m.ActiveAddress = "2001:db8::1/64" }, ControlMessage.ValidateRequest},
		{"request with completed_at", func(m *ControlMessage) { m.CompletedAt = "2026-12-29T10:00:00Z" }, ControlMessage.ValidateRequest},
		{"response without ok", func(m *ControlMessage) { m.OK = nil }, ControlMessage.ValidateResponse},
		{"response bad completed_at", func(m *ControlMessage) { m.OK = &okTrue; m.ActiveAddress = "2001:db8::1/64"; m.CompletedAt = "x" }, ControlMessage.ValidateResponse},
		{"success without address", func(m *ControlMessage) { m.OK = &okTrue; m.CompletedAt = "2026-12-29T10:00:00Z" }, ControlMessage.ValidateResponse},
		{"success with error_code", func(m *ControlMessage) {
			m.OK = &okTrue
			m.ActiveAddress = "2001:db8::1/64"
			m.ErrorCode = "pool_exhausted"
			m.CompletedAt = "2026-12-29T10:00:00Z"
		}, ControlMessage.ValidateResponse},
		{"failure without error_code", func(m *ControlMessage) { m.OK = &okFalse; m.CompletedAt = "2026-12-29T10:00:00Z" }, ControlMessage.ValidateResponse},
		{"failure bad address", func(m *ControlMessage) {
			m.OK = &okFalse
			m.ErrorCode = "pool_exhausted"
			m.ActiveAddress = "not-cidr"
			m.CompletedAt = "2026-12-29T10:00:00Z"
		}, ControlMessage.ValidateResponse},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := req
			tt.mutate(&m)
			err := tt.check(m)
			if got := ErrorCode(err); got != CodeInvalidControl {
				t.Fatalf("error code = %q, want %q (err=%v)", got, CodeInvalidControl, err)
			}
		})
	}

	if _, err := NewControlResponse(req, true, "", "", testNow); ErrorCode(err) != CodeInvalidControl {
		t.Fatalf("NewControlResponse success without address err = %v", err)
	}
	if _, err := NewControlResponse(req, false, "", "", testNow); ErrorCode(err) != CodeInvalidControl {
		t.Fatalf("NewControlResponse failure without code err = %v", err)
	}
	if _, err := NewControlResponse(ControlMessage{ID: "bad"}, false, "", "x", testNow); ErrorCode(err) != CodeInvalidControl {
		t.Fatalf("NewControlResponse invalid request err = %v", err)
	}
}

// E-05: 4 KiB cap, malformed JSON, and write size cap.
func TestControl_E05_SizeAndJSON(t *testing.T) {
	dir := t.TempDir()
	reqPath := ControlRequestPath(dir)
	respPath := ControlResponsePath(dir)

	if _, err := ReadControlRequest(reqPath); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing request err = %v, want fs.ErrNotExist", err)
	}
	if _, err := ReadControlResponse(respPath); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing response err = %v, want fs.ErrNotExist", err)
	}

	req, err := NewControlRequest(testNow)
	if err != nil {
		t.Fatalf("NewControlRequest: %v", err)
	}
	base, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if len(base) >= MaxControlSize {
		t.Fatalf("base request unexpectedly large: %d", len(base))
	}

	// Exactly 4 KiB with trailing whitespace is accepted.
	exact := append(append([]byte{}, base...), bytes.Repeat([]byte(" "), MaxControlSize-len(base))...)
	writeRaw(t, reqPath, string(exact))
	if _, err := ReadControlRequest(reqPath); err != nil {
		t.Fatalf("exactly 4 KiB request rejected: %v", err)
	}

	// One byte over 4 KiB is rejected with invalid_control.
	over := append(exact, ' ')
	writeRaw(t, reqPath, string(over))
	if _, err := ReadControlRequest(reqPath); ErrorCode(err) != CodeInvalidControl {
		t.Fatalf("oversize request err = %v, want %q", err, CodeInvalidControl)
	}

	writeRaw(t, reqPath, `{"id":`)
	if _, err := ReadControlRequest(reqPath); ErrorCode(err) != CodeInvalidControl {
		t.Fatalf("invalid JSON request err = %v, want %q", err, CodeInvalidControl)
	}

	// Write helpers reject a message whose serialized form exceeds 4 KiB.
	huge := req
	huge.OK = new(bool) // failure response with an oversized error_code
	huge.ErrorCode = strings.Repeat("x", MaxControlSize)
	huge.CompletedAt = FormatTime(testNow)
	if err := WriteControlResponse(respPath, huge); ErrorCode(err) != CodeInvalidControl {
		t.Fatalf("oversize response write err = %v, want %q", err, CodeInvalidControl)
	}
	if _, err := os.Stat(respPath); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("oversize response write created file: %v", err)
	}

	// Invalid messages are rejected before writing.
	badReq := req
	badReq.ID = "xyz"
	if err := WriteControlRequest(reqPath, badReq); ErrorCode(err) != CodeInvalidControl {
		t.Fatalf("invalid request write err = %v, want %q", err, CodeInvalidControl)
	}
}
