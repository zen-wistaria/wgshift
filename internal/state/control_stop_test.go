package state

import (
	"testing"
	"time"
)

// FR-015: stop requests and responses validate without an active_address.
func TestControl_FR015_StopRoundTrip(t *testing.T) {
	req, err := NewStopRequest(testNow)
	if err != nil {
		t.Fatalf("NewStopRequest: %v", err)
	}
	if req.Action != ActionStop || req.OK != nil {
		t.Fatalf("request = %+v", req)
	}
	if err := req.ValidateRequest(); err != nil {
		t.Fatalf("ValidateRequest: %v", err)
	}
	resp, err := NewControlResponse(req, true, "", "", testNow.Add(time.Second))
	if err != nil {
		t.Fatalf("NewControlResponse(stop success): %v", err)
	}
	if resp.Action != ActionStop || resp.OK == nil || !*resp.OK || resp.ActiveAddress != "" {
		t.Fatalf("response = %+v", resp)
	}
	if err := resp.ValidateResponse(); err != nil {
		t.Fatalf("ValidateResponse: %v", err)
	}
}
