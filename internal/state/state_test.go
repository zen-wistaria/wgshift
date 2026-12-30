package state

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"wgshift/internal/pool"
)

var testNow = time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)

func testPool(t *testing.T) pool.Pool {
	t.Helper()
	p, err := pool.New("2001:db8:abcd:1200::/60", 64)
	if err != nil {
		t.Fatalf("pool.New: %v", err)
	}
	return p
}

func writeRaw(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile(%s): %v", path, err)
	}
}

// E-03 JSON round-trip.
func TestState_E03_RoundTrip(t *testing.T) {
	p := testPool(t)
	path := filepath.Join(t.TempDir(), StateFileName)
	addr := "2001:db8:abcd:1200::1/64"

	s := NewPoolState(p.Fingerprint(), testNow)
	if s.Version != StateVersion || s.NextIndex != 0 || s.ActiveAddress != nil {
		t.Fatalf("NewPoolState = %+v", s)
	}
	s.NextIndex = 1
	s.ActiveAddress = &addr

	if err := SavePoolState(path, s); err != nil {
		t.Fatalf("SavePoolState: %v", err)
	}
	got, err := LoadPoolState(path)
	if err != nil {
		t.Fatalf("LoadPoolState: %v", err)
	}
	if got.Version != s.Version || got.ConfigFingerprint != s.ConfigFingerprint ||
		got.NextIndex != s.NextIndex || got.UpdatedAt != s.UpdatedAt {
		t.Fatalf("Loaded = %+v, want %+v", got, s)
	}
	if got.ActiveAddress == nil || *got.ActiveAddress != addr {
		t.Fatalf("ActiveAddress = %v, want %q", got.ActiveAddress, addr)
	}
	if err := got.ValidateFor(p); err != nil {
		t.Fatalf("ValidateFor: %v", err)
	}

	// Absent active_address is encoded as null and round-trips as nil.
	s.ActiveAddress = nil
	if err := SavePoolState(path, s); err != nil {
		t.Fatalf("SavePoolState(nil active): %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if !strings.Contains(string(raw), `"active_address": null`) {
		t.Fatalf("state.json missing null active_address: %s", raw)
	}
	got, err = LoadPoolState(path)
	if err != nil {
		t.Fatalf("LoadPoolState(nil active): %v", err)
	}
	if got.ActiveAddress != nil {
		t.Fatalf("ActiveAddress = %q, want nil", *got.ActiveAddress)
	}
}

// FR-003 AC3 / E-03: fingerprint mismatch with next_index > 0 fails with
// error[state_mismatch]; next_index bounds are enforced.
func TestState_FR003_FingerprintMismatch(t *testing.T) {
	p := testPool(t)
	other, err := pool.New("2001:db8:aaaa::/60", 64)
	if err != nil {
		t.Fatalf("pool.New(other): %v", err)
	}

	s := NewPoolState(other.Fingerprint(), testNow)
	if err := s.CheckFingerprint(p.Fingerprint()); err != nil {
		t.Fatalf("mismatch with next_index=0 must be allowed, got %v", err)
	}
	if err := s.ValidateFor(p); err != nil {
		t.Fatalf("ValidateFor with next_index=0 must be allowed, got %v", err)
	}

	s.NextIndex = 3
	err = s.CheckFingerprint(p.Fingerprint())
	if got := ErrorCode(err); got != CodeStateMismatch {
		t.Fatalf("CheckFingerprint code = %q, want %q (err=%v)", got, CodeStateMismatch, err)
	}
	if got := ErrorCode(s.ValidateFor(p)); got != CodeStateMismatch {
		t.Fatalf("ValidateFor code = %q, want %q", got, CodeStateMismatch)
	}

	s.ConfigFingerprint = p.Fingerprint()
	if err := s.ValidateFor(p); err != nil {
		t.Fatalf("matching fingerprint: %v", err)
	}

	s.NextIndex = p.Size()
	if err := s.ValidateFor(p); err != nil {
		t.Fatalf("next_index == pool_size must be valid: %v", err)
	}
	s.NextIndex = p.Size() + 1
	if got := ErrorCode(s.ValidateFor(p)); got != CodeInvalidState {
		t.Fatalf("next_index > pool_size code = %q, want %q", got, CodeInvalidState)
	}

	path := filepath.Join(t.TempDir(), StateFileName)
	stale := NewPoolState(other.Fingerprint(), testNow)
	stale.NextIndex = 3
	if err := SavePoolState(path, stale); err != nil {
		t.Fatalf("SavePoolState(stale): %v", err)
	}
	if got := ErrorCode(func() error { _, err := LoadPoolStateFor(path, p); return err }()); got != CodeStateMismatch {
		t.Fatalf("LoadPoolStateFor stale code = %q, want %q", got, CodeStateMismatch)
	}
	current := NewPoolState(p.Fingerprint(), testNow)
	current.NextIndex = 3
	if err := SavePoolState(path, current); err != nil {
		t.Fatalf("SavePoolState(current): %v", err)
	}
	if _, err := LoadPoolStateFor(path, p); err != nil {
		t.Fatalf("LoadPoolStateFor current: %v", err)
	}
}

// E-03 validation on load: version, fields, and malformed JSON.
func TestState_ValidationOnLoad(t *testing.T) {
	p := testPool(t)
	dir := t.TempDir()
	valid := NewPoolState(p.Fingerprint(), testNow)
	valid.NextIndex = 1

	tests := []struct {
		name    string
		content string
		wantSub string
	}{
		{
			name:    "unknown version",
			content: `{"version":2,"config_fingerprint":"` + valid.ConfigFingerprint + `","next_index":1,"active_address":null,"updated_at":"2026-12-29T10:00:00Z"}`,
			wantSub: "upgrade",
		},
		{
			name:    "missing version",
			content: `{"config_fingerprint":"` + valid.ConfigFingerprint + `","next_index":1,"updated_at":"2026-12-29T10:00:00Z"}`,
		},
		{
			name:    "bad fingerprint",
			content: `{"version":1,"config_fingerprint":"abc","next_index":0,"active_address":null,"updated_at":"2026-12-29T10:00:00Z"}`,
		},
		{
			name:    "uppercase fingerprint",
			content: `{"version":1,"config_fingerprint":"` + strings.ToUpper(valid.ConfigFingerprint) + `","next_index":0,"active_address":null,"updated_at":"2026-12-29T10:00:00Z"}`,
		},
		{
			name:    "bad timestamp offset",
			content: `{"version":1,"config_fingerprint":"` + valid.ConfigFingerprint + `","next_index":0,"active_address":null,"updated_at":"2026-12-29T10:00:00+07:00"}`,
		},
		{
			name:    "bad active address",
			content: `{"version":1,"config_fingerprint":"` + valid.ConfigFingerprint + `","next_index":1,"active_address":"2001:db8::1","updated_at":"2026-12-29T10:00:00Z"}`,
		},
		{
			name:    "ipv4 active address",
			content: `{"version":1,"config_fingerprint":"` + valid.ConfigFingerprint + `","next_index":1,"active_address":"192.0.2.1/24","updated_at":"2026-12-29T10:00:00Z"}`,
		},
		{
			name:    "negative next_index",
			content: `{"version":1,"config_fingerprint":"` + valid.ConfigFingerprint + `","next_index":-1,"active_address":null,"updated_at":"2026-12-29T10:00:00Z"}`,
		},
		{
			name:    "bad token day",
			content: `{"version":1,"config_fingerprint":"` + valid.ConfigFingerprint + `","next_index":0,"active_address":null,"token_day":"29-12-2026","updated_at":"2026-12-29T10:00:00Z"}`,
		},
		{
			name:    "malformed json",
			content: `{"version":1,`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(dir, strings.ReplaceAll(tt.name, " ", "_")+".json")
			writeRaw(t, path, tt.content)
			_, err := LoadPoolState(path)
			if got := ErrorCode(err); got != CodeInvalidState {
				t.Fatalf("LoadPoolState error code = %q, want %q (err=%v)", got, CodeInvalidState, err)
			}
			if tt.wantSub != "" && !strings.Contains(err.Error(), tt.wantSub) {
				t.Fatalf("error %q does not contain %q", err, tt.wantSub)
			}
		})
	}

	t.Run("missing file keeps not-exist", func(t *testing.T) {
		_, err := LoadPoolState(filepath.Join(dir, "absent.json"))
		if !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("err = %v, want fs.ErrNotExist", err)
		}
	})
}

// E-03/NFR-002: atomic write replaces the file, leaves no temp files, and
// validates before writing.
func TestState_NFR002_AtomicWrite(t *testing.T) {
	p := testPool(t)
	dir := t.TempDir()
	path := filepath.Join(dir, StateFileName)

	s := NewPoolState(p.Fingerprint(), testNow)
	s.NextIndex = 1
	if err := SavePoolState(path, s); err != nil {
		t.Fatalf("first SavePoolState: %v", err)
	}
	s.NextIndex = 2
	if err := SavePoolState(path, s); err != nil {
		t.Fatalf("second SavePoolState: %v", err)
	}

	got, err := LoadPoolState(path)
	if err != nil {
		t.Fatalf("LoadPoolState: %v", err)
	}
	if got.NextIndex != 2 {
		t.Fatalf("NextIndex = %d, want 2", got.NextIndex)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != StateFileName {
		t.Fatalf("directory entries = %v, want only %s", entries, StateFileName)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("Stat: %v", err)
		}
		if perm := info.Mode().Perm(); perm != 0o600 {
			t.Fatalf("file mode = %o, want 600", perm)
		}
	}

	badPath := filepath.Join(dir, "bad.json")
	if err := SavePoolState(badPath, PoolState{Version: StateVersion}); err == nil {
		t.Fatalf("SavePoolState invalid succeeded")
	}
	if _, err := os.Stat(badPath); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("invalid SavePoolState created file: %v", err)
	}

	// Nested path: parent directory is created for state/control files.
	nested := filepath.Join(dir, "nested", StateFileName)
	if err := SavePoolState(nested, s); err != nil {
		t.Fatalf("SavePoolState nested: %v", err)
	}
}
