package state

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func testSession() RunSession {
	s := NewRunSession(4821, testNow)
	_ = s.SetActiveAddress("2001:db8:abcd:1200::1/64")
	_ = s.AddOwnedRoute(OwnedRoute{Dst: "::/0", Dev: "wg0", Via: "fe80::1", Metric: 100})
	_ = s.AddOwnedRoute(OwnedRoute{Dst: "2001:db8:ffff::/48", Dev: "wg0"})
	s.State = SessionRunning
	s.LastRotationAt = FormatTime(testNow.Add(time.Minute))
	s.LastRotationReason = RotationAuto
	s.LastError = "pool_exhausted"
	return s
}

// E-04 JSON round-trip.
func TestSession_E04_RoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), SessionFileName)
	want := testSession()

	if err := SaveRunSession(path, want); err != nil {
		t.Fatalf("SaveRunSession: %v", err)
	}
	got, err := LoadRunSession(path)
	if err != nil {
		t.Fatalf("LoadRunSession: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Loaded = %+v, want %+v", got, want)
	}

	// NewRunSession marshals owned_routes as [] rather than null.
	fresh := NewRunSession(99, testNow)
	rawPath := filepath.Join(t.TempDir(), SessionFileName)
	if err := SaveRunSession(rawPath, fresh); err != nil {
		t.Fatalf("SaveRunSession(fresh): %v", err)
	}
	raw, err := os.ReadFile(rawPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if !strings.Contains(string(raw), `"owned_routes": []`) {
		t.Fatalf("session.json owned_routes not an array: %s", raw)
	}
}

func TestSession_E04_LoadErrors(t *testing.T) {
	dir := t.TempDir()
	if _, err := LoadRunSession(filepath.Join(dir, "missing.json")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing session err = %v, want fs.ErrNotExist", err)
	}
	path := filepath.Join(dir, SessionFileName)
	writeRaw(t, path, `{"pid":`)
	if got := ErrorCode(func() error { _, err := LoadRunSession(path); return err }()); got != CodeInvalidState {
		t.Fatalf("malformed session code = %q, want %q", got, CodeInvalidState)
	}

	// A valid JSON file failing validation is also invalid_state.
	writeRaw(t, path, `{"pid":0,"started_at":"2026-12-29T10:00:00Z","state":"starting","owned_routes":[]}`)
	if _, err := LoadRunSession(path); ErrorCode(err) != CodeInvalidState {
		t.Fatalf("invalid session err = %v, want %q", err, CodeInvalidState)
	}
}

// E-04 validation of all fields and owned route constraints.
func TestSession_E04_Validation(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*RunSession)
		want   string
	}{
		{"pid zero", func(s *RunSession) { s.PID = 0 }, CodeInvalidState},
		{"pid negative", func(s *RunSession) { s.PID = -1 }, CodeInvalidState},
		{"started_at offset", func(s *RunSession) { s.StartedAt = "2026-12-29T10:00:00+07:00" }, CodeInvalidState},
		{"unknown state", func(s *RunSession) { s.State = "paused" }, CodeInvalidState},
		{"empty state", func(s *RunSession) { s.State = "" }, CodeInvalidState},
		{"bad active address", func(s *RunSession) { v := "not-a-cidr"; s.ActiveAddress = &v }, CodeInvalidState},
		{"bad last_rotation_at", func(s *RunSession) { s.LastRotationAt = "2026-12-29 10:00:00" }, CodeInvalidState},
		{"bad last_rotation_reason", func(s *RunSession) { s.LastRotationReason = "manual2" }, CodeInvalidState},
		{"duplicate routes", func(s *RunSession) {
			s.OwnedRoutes = append(s.OwnedRoutes, s.OwnedRoutes[0])
		}, CodeInvalidState},
		{"route dst host bits", func(s *RunSession) { s.OwnedRoutes[0].Dst = "::1/0" }, CodeInvalidState},
		{"route dst ipv4", func(s *RunSession) { s.OwnedRoutes[0].Dst = "192.0.2.0/24" }, CodeInvalidState},
		{"route dev empty", func(s *RunSession) { s.OwnedRoutes[0].Dev = "" }, CodeInvalidState},
		{"route dev too long", func(s *RunSession) { s.OwnedRoutes[0].Dev = strings.Repeat("a", 256) }, CodeInvalidState},
		{"route dev control char", func(s *RunSession) { s.OwnedRoutes[0].Dev = "wg0\n" }, CodeInvalidState},
		{"route via multicast", func(s *RunSession) { s.OwnedRoutes[0].Via = "ff02::1" }, CodeInvalidState},
		{"route via unspecified", func(s *RunSession) { s.OwnedRoutes[0].Via = "::" }, CodeInvalidState},
		{"route via ipv4", func(s *RunSession) { s.OwnedRoutes[0].Via = "192.0.2.1" }, CodeInvalidState},
		{"route metric over 9999", func(s *RunSession) { s.OwnedRoutes[0].Metric = 10000 }, CodeInvalidState},
		{"route metric negative", func(s *RunSession) { s.OwnedRoutes[0].Metric = -1 }, CodeInvalidState},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := testSession()
			tt.mutate(&s)
			err := s.Validate()
			if got := ErrorCode(err); got != tt.want {
				t.Fatalf("Validate code = %q, want %q (err=%v)", got, tt.want, err)
			}
		})
	}

	t.Run("more than 64 routes", func(t *testing.T) {
		s := NewRunSession(1, testNow)
		for i := 1; i <= MaxOwnedRoutes+1; i++ {
			r := OwnedRoute{Dst: fmt.Sprintf("2001:db8:%x::/48", i), Dev: "wg0"}
			s.OwnedRoutes = append(s.OwnedRoutes, r)
		}
		if got := ErrorCode(s.Validate()); got != CodeRouteLimit {
			t.Fatalf("Validate code = %q, want %q", got, CodeRouteLimit)
		}
	})
}

// E-04 session state transitions.
func TestSession_E04_Transitions(t *testing.T) {
	s := NewRunSession(42, testNow)
	if s.State != SessionStarting {
		t.Fatalf("initial state = %q, want starting", s.State)
	}
	for _, next := range []SessionState{SessionRunning, SessionStopping, SessionCleanupFailed} {
		t.Run("starting to "+string(next), func(t *testing.T) {
			cp := s
			if err := cp.Transition(next); err != nil {
				t.Fatalf("Transition(%s): %v", next, err)
			}
			if cp.State != next {
				t.Fatalf("state = %q, want %q", cp.State, next)
			}
		})
	}

	flow := s
	if err := flow.Transition(SessionRunning); err != nil {
		t.Fatalf("starting->running: %v", err)
	}
	if err := flow.Transition(SessionRunning); err != nil {
		t.Fatalf("same-state transition should be a no-op: %v", err)
	}
	if err := flow.Transition(SessionStopping); err != nil {
		t.Fatalf("running->stopping: %v", err)
	}
	if err := flow.Transition(SessionRunning); ErrorCode(err) != CodeInvalidState {
		t.Fatalf("stopping->running err = %v, want %q", err, CodeInvalidState)
	}
	if flow.State != SessionStopping {
		t.Fatalf("state changed after invalid transition: %q", flow.State)
	}
	if err := flow.Transition(SessionCleanupFailed); err != nil {
		t.Fatalf("stopping->cleanup_failed: %v", err)
	}
	for _, next := range []SessionState{SessionStarting, SessionRunning, SessionStopping} {
		if err := flow.Transition(next); ErrorCode(err) != CodeInvalidState {
			t.Fatalf("cleanup_failed->%s err = %v, want %q", next, err, CodeInvalidState)
		}
	}

	running := s
	if err := running.Transition(SessionRunning); err != nil {
		t.Fatalf("starting->running: %v", err)
	}
	if err := running.Transition(SessionStarting); ErrorCode(err) != CodeInvalidState {
		t.Fatalf("running->starting err = %v, want %q", err, CodeInvalidState)
	}
	if err := running.Transition("bogus"); ErrorCode(err) != CodeInvalidState {
		t.Fatalf("unknown transition target err = %v, want %q", err, CodeInvalidState)
	}
	if running.State.CanTransitionTo("bogus") {
		t.Fatalf("CanTransitionTo(bogus) = true")
	}
}

// FR-004: ActiveAddress/OwnedRoutes write-ahead model and max 64 routes.
func TestSession_FR004_WriteAhead(t *testing.T) {
	s := NewRunSession(7, testNow)
	if s.OwnedRoutes == nil || len(s.OwnedRoutes) != 0 {
		t.Fatalf("fresh session OwnedRoutes = %#v, want empty slice", s.OwnedRoutes)
	}

	for i := 1; i <= MaxOwnedRoutes; i++ {
		r := OwnedRoute{Dst: fmt.Sprintf("2001:db8:%x::/48", i), Dev: "wg0"}
		if err := s.AddOwnedRoute(r); err != nil {
			t.Fatalf("AddOwnedRoute(%d): %v", i, err)
		}
	}
	if len(s.OwnedRoutes) != MaxOwnedRoutes {
		t.Fatalf("len(OwnedRoutes) = %d, want %d", len(s.OwnedRoutes), MaxOwnedRoutes)
	}
	err := s.AddOwnedRoute(OwnedRoute{Dst: "2001:db8:41::/48", Dev: "wg0"})
	if ErrorCode(err) != CodeRouteLimit {
		t.Fatalf("65th route err = %v, want %q", err, CodeRouteLimit)
	}
	err = s.AddOwnedRoute(s.OwnedRoutes[0])
	if ErrorCode(err) != CodeInvalidState {
		t.Fatalf("duplicate route err = %v, want %q", err, CodeInvalidState)
	}
	if err := s.AddOwnedRoute(OwnedRoute{Dst: "2001:db8:99::/48", Dev: "wg0\n"}); ErrorCode(err) != CodeInvalidState {
		t.Fatalf("invalid route err = %v, want %q", err, CodeInvalidState)
	}

	if !s.RemoveOwnedRoute(s.OwnedRoutes[10].Dst, "wg0") {
		t.Fatalf("RemoveOwnedRoute existing = false")
	}
	if len(s.OwnedRoutes) != MaxOwnedRoutes-1 {
		t.Fatalf("len after remove = %d, want %d", len(s.OwnedRoutes), MaxOwnedRoutes-1)
	}
	if s.RemoveOwnedRoute("2001:db8:dead::/48", "wg0") {
		t.Fatalf("RemoveOwnedRoute absent = true")
	}

	if err := s.SetActiveAddress("2001:db8:abcd:1200::1/64"); err != nil {
		t.Fatalf("SetActiveAddress: %v", err)
	}
	if s.ActiveAddress == nil || *s.ActiveAddress != "2001:db8:abcd:1200::1/64" {
		t.Fatalf("ActiveAddress = %v", s.ActiveAddress)
	}
	if err := s.SetActiveAddress("bukan-cidr"); ErrorCode(err) != CodeInvalidState {
		t.Fatalf("invalid SetActiveAddress err = %v, want %q", err, CodeInvalidState)
	}
	if s.ActiveAddress == nil || *s.ActiveAddress != "2001:db8:abcd:1200::1/64" {
		t.Fatalf("invalid SetActiveAddress clobbered value: %v", s.ActiveAddress)
	}
	if err := s.SetActiveAddressOn("2001:db8:abcd:1200::1/64", "wg0"); err != nil {
		t.Fatalf("SetActiveAddressOn: %v", err)
	}
	if s.ActiveAddressDev != "wg0" {
		t.Fatalf("ActiveAddressDev = %q, want wg0", s.ActiveAddressDev)
	}
	if err := s.SetActiveAddressOn("2001:db8:abcd:1200::1/64", "bad\tiface"); ErrorCode(err) != CodeInvalidState {
		t.Fatalf("invalid SetActiveAddressOn dev err = %v, want %q", err, CodeInvalidState)
	}
	s.ClearActiveAddress()
	if s.ActiveAddress != nil || s.ActiveAddressDev != "" {
		t.Fatalf("ClearActiveAddress left %v dev %q", s.ActiveAddress, s.ActiveAddressDev)
	}

	// The pre-recorded route and address persist before OS apply.
	if err := s.SetActiveAddress("2001:db8:abcd:1200::1/64"); err != nil {
		t.Fatalf("SetActiveAddress: %v", err)
	}
	path := filepath.Join(t.TempDir(), SessionFileName)
	if err := SaveRunSession(path, s); err != nil {
		t.Fatalf("SaveRunSession: %v", err)
	}
	got, err := LoadRunSession(path)
	if err != nil {
		t.Fatalf("LoadRunSession: %v", err)
	}
	if len(got.OwnedRoutes) != len(s.OwnedRoutes) || got.ActiveAddress == nil ||
		*got.ActiveAddress != "2001:db8:abcd:1200::1/64" {
		t.Fatalf("persisted session = %+v, want write-ahead state", got)
	}
}

func TestSession_Delete(t *testing.T) {
	path := filepath.Join(t.TempDir(), SessionFileName)
	if err := SaveRunSession(path, testSession()); err != nil {
		t.Fatalf("SaveRunSession: %v", err)
	}
	if err := DeleteRunSession(path); err != nil {
		t.Fatalf("DeleteRunSession: %v", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("session file still exists: %v", err)
	}
	if err := DeleteRunSession(path); err != nil {
		t.Fatalf("second DeleteRunSession: %v", err)
	}
}
