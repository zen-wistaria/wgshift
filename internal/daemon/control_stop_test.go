package daemon

import (
	"testing"
	"time"

	"wgshift/internal/state"
)

// FR-015: a stop control request cleans up the session, releases the lock,
// and writes an ok response for the stop client.
func TestControl_FR015_StopRequest(t *testing.T) {
	cfg := testConfig(testRoute("::/0"))
	f := newFixture(t, cfg)
	h := newServeHarness(t, f)
	h.start()
	h.waitEvent(EventSessionReady)

	req, err := state.NewStopRequest(h.fc.Now())
	if err != nil {
		t.Fatalf("NewStopRequest: %v", err)
	}
	if err := state.WriteControlRequest(state.ControlRequestPath(f.dir), req); err != nil {
		t.Fatalf("WriteControlRequest: %v", err)
	}
	resp := waitTestResponse(t, f.dir, req.ID)
	if resp.OK == nil || !*resp.OK || resp.Action != state.ActionStop || resp.ActiveAddress != "" {
		t.Fatalf("response = %+v", resp)
	}
	select {
	case err := <-h.done:
		h.stopped = true
		if err != nil {
			t.Fatalf("Serve: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Serve did not exit after stop request")
	}
	f.assertNoSession()
	f.assertLockFree()
	if err := state.CleanupControl(state.ControlRequestPath(f.dir), state.ControlResponsePath(f.dir)); err != nil {
		t.Fatalf("CleanupControl: %v", err)
	}
}
