package state

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSession_OwnedHosts_RoundTrip_FR012(t *testing.T) {
	s := NewRunSession(4821, testNow)
	if err := s.SetActiveAddress("2001:db8:abcd:1200::1/64"); err != nil {
		t.Fatalf("SetActiveAddress: %v", err)
	}
	if err := s.AddOwnedHost("fb.com"); err != nil {
		t.Fatalf("AddOwnedHost: %v", err)
	}
	if err := s.AddOwnedHost("www.example.com"); err != nil {
		t.Fatalf("AddOwnedHost second: %v", err)
	}
	if err := s.AddOwnedHost("fb.com"); ErrorCode(err) != CodeInvalidState {
		t.Fatalf("duplicate AddOwnedHost err = %v, want %s", err, CodeInvalidState)
	}
	if err := s.AddOwnedHost("FB.com"); ErrorCode(err) != CodeInvalidState {
		t.Fatalf("invalid AddOwnedHost err = %v, want %s", err, CodeInvalidState)
	}
	if !s.RemoveOwnedHost("fb.com") || s.RemoveOwnedHost("fb.com") {
		t.Fatalf("RemoveOwnedHost results wrong: %v", s.OwnedHosts)
	}

	path := filepath.Join(t.TempDir(), SessionFileName)
	if err := SaveRunSession(path, s); err != nil {
		t.Fatalf("SaveRunSession: %v", err)
	}
	got, err := LoadRunSession(path)
	if err != nil {
		t.Fatalf("LoadRunSession: %v", err)
	}
	if !reflect.DeepEqual(got.OwnedHosts, []string{"www.example.com"}) {
		t.Fatalf("OwnedHosts = %v", got.OwnedHosts)
	}
}

func TestSession_LegacyMissingOwnedHosts_FR012(t *testing.T) {
	path := filepath.Join(t.TempDir(), SessionFileName)
	raw := `{"pid":1,"started_at":"2026-12-29T10:00:00Z","state":"running","active_address":null,"owned_routes":[]}`
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	s, err := LoadRunSession(path)
	if err != nil {
		t.Fatalf("LoadRunSession legacy: %v", err)
	}
	if s.OwnedHosts == nil || len(s.OwnedHosts) != 0 {
		t.Fatalf("legacy OwnedHosts = %#v", s.OwnedHosts)
	}
}

func TestSession_OwnedHostsLimitAndValidate_FR012(t *testing.T) {
	s := NewRunSession(1, testNow)
	for i := 0; i < MaxOwnedHosts; i++ {
		if err := s.AddOwnedHost("h" + string(rune('a'+i%26)) + string(rune('a'+i/26)) + ".example"); err != nil {
			t.Fatalf("AddOwnedHost %d: %v", i, err)
		}
	}
	if err := s.AddOwnedHost("overflow.example"); ErrorCode(err) != CodeHostLimit {
		t.Fatalf("limit err = %v, want %s", err, CodeHostLimit)
	}
	bad := NewRunSession(1, testNow)
	bad.OwnedHosts = []string{"fb.com", "fb.com"}
	if err := bad.Validate(); ErrorCode(err) != CodeInvalidState {
		t.Errorf("duplicate Validate err = %v, want %s", err, CodeInvalidState)
	}
	bad.OwnedHosts = []string{"bad host"}
	if err := bad.Validate(); ErrorCode(err) != CodeInvalidState {
		t.Errorf("invalid Validate err = %v, want %s", err, CodeInvalidState)
	}
}
