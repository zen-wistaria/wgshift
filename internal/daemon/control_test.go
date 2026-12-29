package daemon

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"wg-out-change/internal/pool"
	"wg-out-change/internal/runner"
	"wg-out-change/internal/state"
)

func writeTestRequest(t *testing.T, f *fixture, at time.Time) state.ControlMessage {
	t.Helper()
	req, err := state.NewControlRequest(at)
	if err != nil {
		t.Fatalf("NewControlRequest: %v", err)
	}
	if err := state.WriteControlRequest(state.ControlRequestPath(f.dir), req); err != nil {
		t.Fatalf("WriteControlRequest: %v", err)
	}
	return req
}

func waitTestResponse(t *testing.T, dir, id string) state.ControlMessage {
	t.Helper()
	var resp state.ControlMessage
	waitFor(t, "response kontrol "+id, func() bool {
		got, err := state.ReadControlResponseFor(state.ControlResponsePath(dir), id)
		if err != nil {
			return false
		}
		resp = got
		return true
	})
	return resp
}

func waitTestGone(t *testing.T, path string) {
	t.Helper()
	waitFor(t, "file hilang "+path, func() bool {
		_, err := os.Stat(path)
		return errors.Is(err, fs.ErrNotExist)
	})
}

// FR-008 AC1: rotate control request succeeds repeatedly and leaves no
// request/response files after the client cleans up.
func TestControl_FR008_RotateRepeated(t *testing.T) {
	cfg := testConfig(testRoute("::/0", "wg0"))
	f := newFixture(t, cfg)
	h := newServeHarness(t, f)
	h.start()
	h.waitEvent(EventSessionReady)

	reqPath := state.ControlRequestPath(f.dir)
	respPath := state.ControlResponsePath(f.dir)
	for i := uint64(0); i < 2; i++ {
		req := writeTestRequest(t, f, h.fc.Now())
		resp := waitTestResponse(t, f.dir, req.ID)
		if resp.OK == nil || !*resp.OK {
			t.Fatalf("response %d = %+v, want ok", i, resp)
		}
		want, err := f.p.Address(i + 1)
		if err != nil {
			t.Fatalf("Address(%d): %v", i+1, err)
		}
		if resp.ActiveAddress != want.String() {
			t.Fatalf("response %d active_address = %q, want %q", i, resp.ActiveAddress, want)
		}
		if resp.ErrorCode != "" || resp.CompletedAt == "" {
			t.Fatalf("response %d = %+v", i, resp)
		}
		if err := state.CleanupControl(reqPath, respPath); err != nil {
			t.Fatalf("CleanupControl: %v", err)
		}
		waitTestGone(t, reqPath)
		waitTestGone(t, respPath)
	}

	ps := f.loadState()
	if ps.NextIndex != 3 {
		t.Fatalf("next_index = %d, want 3", ps.NextIndex)
	}
	sess := f.loadSession()
	if sess.LastRotationReason != state.RotationManual || sess.State != state.SessionRunning {
		t.Fatalf("session = %+v", sess)
	}
	h.stop()
	if _, err := os.Stat(reqPath); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("request tertinggal: %v", err)
	}
	if _, err := os.Stat(respPath); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("response tertinggal: %v", err)
	}
	f.assertNoSession()
	f.assertLockFree()
}

// FR-008 AC3 / E-05: pool exhaustion response carries error_code and keeps
// the active address; session stays running.
func TestControl_FR008_PoolExhaustedResponse(t *testing.T) {
	cfg := testConfig(testRoute("::/0", "wg0"))
	f := newFixture(t, cfg)
	f.saveState(f.p.Size()-1, "")
	h := newServeHarness(t, f)
	h.start()
	h.waitEvent(EventSessionReady)
	active := *f.loadState().ActiveAddress

	req := writeTestRequest(t, f, h.fc.Now())
	resp := waitTestResponse(t, f.dir, req.ID)
	if resp.OK == nil || *resp.OK || resp.ErrorCode != pool.CodePoolExhausted || resp.ActiveAddress != "" {
		t.Fatalf("response = %+v", resp)
	}
	if ps := f.loadState(); ps.ActiveAddress == nil || *ps.ActiveAddress != active || ps.NextIndex != f.p.Size() {
		t.Fatalf("state berubah: %+v", ps)
	}
	if sess := f.loadSession(); sess.State != state.SessionRunning {
		t.Fatalf("session state = %s", sess.State)
	}
	_ = state.CleanupControl(state.ControlRequestPath(f.dir), state.ControlResponsePath(f.dir))
	h.stop()
}

// E-05: malformed and oversized requests are rejected and removed without
// crashing the session; a later valid request still succeeds.
func TestControl_FR008_MalformedOversizedRejected(t *testing.T) {
	cfg := testConfig(testRoute("::/0", "wg0"))
	f := newFixture(t, cfg)
	h := newServeHarness(t, f)
	h.start()
	h.waitEvent(EventSessionReady)
	reqPath := state.ControlRequestPath(f.dir)

	if err := os.MkdirAll(filepath.Join(f.dir, state.ControlDirName), 0o700); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(reqPath, []byte("{bukan json"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	waitTestGone(t, reqPath)

	big := bytes.Repeat([]byte("x"), state.MaxControlSize+128)
	if err := os.WriteFile(reqPath, big, 0o600); err != nil {
		t.Fatalf("WriteFile besar: %v", err)
	}
	waitTestGone(t, reqPath)

	bad := []byte(`{"id":"pendek","action":"rotate","created_at":"2026-12-29T10:00:00Z"}`)
	if err := os.WriteFile(reqPath, bad, 0o600); err != nil {
		t.Fatalf("WriteFile invalid: %v", err)
	}
	waitTestGone(t, reqPath)

	sess := f.loadSession()
	if sess.State != state.SessionRunning {
		t.Fatalf("session state = %s, want running", sess.State)
	}
	if evs := f.eventsWithName(EventRotationSucceeded); len(evs) != 0 {
		t.Fatalf("malformed request triggered rotation: %v", evs)
	}

	req := writeTestRequest(t, f, h.fc.Now())
	resp := waitTestResponse(t, f.dir, req.ID)
	if resp.OK == nil || !*resp.OK {
		t.Fatalf("valid request after malformed = %+v", resp)
	}
	_ = state.CleanupControl(reqPath, state.ControlResponsePath(f.dir))
	h.stop()
}

// FR-008 AC4: a second request while one rotate is in progress is rejected
// with rotate_in_progress; the first request still completes.
func TestControl_FR008_RotateInProgressRejected(t *testing.T) {
	cfg := testConfig(testRoute("::/0", "wg0"))
	f := newFixture(t, cfg)
	h := newServeHarness(t, f)
	h.start()
	h.waitEvent(EventSessionReady)

	entered := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	f.fake.ErrFunc = func(op runner.Op, n int) error {
		if op == runner.OpDeleteAddress {
			once.Do(func() { close(entered) })
			<-release
		}
		return nil
	}
	req1 := writeTestRequest(t, f, h.fc.Now())
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("rotasi pertama tidak memulai DeleteAddress")
	}

	req2 := writeTestRequest(t, f, h.fc.Now())
	resp2 := waitTestResponse(t, f.dir, req2.ID)
	if resp2.OK == nil || *resp2.OK || resp2.ErrorCode != CodeRotateInProgress {
		t.Fatalf("response kedua = %+v, want rotate_in_progress", resp2)
	}
	_ = state.CleanupControl(state.ControlRequestPath(f.dir), state.ControlResponsePath(f.dir))

	close(release)
	resp1 := waitTestResponse(t, f.dir, req1.ID)
	if resp1.OK == nil || !*resp1.OK || resp1.ErrorCode != "" {
		t.Fatalf("response pertama = %+v, want sukses", resp1)
	}
	if resp1.ActiveAddress != "2001:db8:abcd:1210::1/64" {
		t.Fatalf("response pertama active = %q", resp1.ActiveAddress)
	}
	if ps := f.loadState(); ps.NextIndex != 2 {
		t.Fatalf("next_index = %d, want 2", ps.NextIndex)
	}
	f.fake.ErrFunc = nil
	_ = state.CleanupControl(state.ControlRequestPath(f.dir), state.ControlResponsePath(f.dir))
	h.stop()
}

// FR-008: shutting_down error is produced for a pending request during stop
// and clean shutdown removes any request/response files.
func TestControl_FR008_ShuttingDownAndCleanup(t *testing.T) {
	cfg := testConfig(testRoute("::/0", "wg0"))
	f := newFixture(t, cfg)
	h := newServeHarness(t, f)
	h.opts.ControlPollInterval = time.Hour
	h.start()
	h.waitEvent(EventSessionReady)
	reqPath := state.ControlRequestPath(f.dir)
	respPath := state.ControlResponsePath(f.dir)

	req := writeTestRequest(t, f, h.fc.Now())
	h.d.rejectShuttingDown()
	resp := waitTestResponse(t, f.dir, req.ID)
	if resp.OK == nil || *resp.OK || resp.ErrorCode != CodeShuttingDown {
		t.Fatalf("response shutting_down = %+v", resp)
	}
	_ = state.CleanupControl(reqPath, respPath)

	// Leave a request behind before stopping; Stop must clean it up.
	_ = writeTestRequest(t, f, h.fc.Now())
	h.stop()
	for _, path := range []string{reqPath, respPath, controlClaimPath(f.dir)} {
		if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("%s tertinggal setelah stop: %v", path, err)
		}
	}
	f.assertNoSession()
	f.assertLockFree()
}
