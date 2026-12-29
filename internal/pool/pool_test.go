package pool

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"testing"
)

func mustPool(t *testing.T, prefix string, poolPrefixLen, loopbackPrefixLen int) Pool {
	t.Helper()
	p, err := New(prefix, poolPrefixLen, loopbackPrefixLen)
	if err != nil {
		t.Fatalf("New(%q, %d, %d): %v", prefix, poolPrefixLen, loopbackPrefixLen, err)
	}
	return p
}

// FR-003 AC1/AC2.
func TestPool_AllocateSequence(t *testing.T) {
	tests := []struct {
		name       string
		loopback   int
		wantSeq    []string
		wantSubnet []string
	}{
		{
			name:     "loopback /64",
			loopback: 64,
			wantSeq: []string{
				"2001:db8:abcd:1200::1/64",
				"2001:db8:abcd:1210::1/64",
			},
			wantSubnet: []string{
				"2001:db8:abcd:1200::/60",
				"2001:db8:abcd:1210::/60",
			},
		},
		{
			name:     "loopback /62",
			loopback: 62,
			wantSeq: []string{
				"2001:db8:abcd:1200::1/62",
				"2001:db8:abcd:1210::1/62",
			},
			wantSubnet: []string{
				"2001:db8:abcd:1200::/60",
				"2001:db8:abcd:1210::/60",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := mustPool(t, "2001:db8:abcd:1200::/56", 60, tt.loopback)
			if p.Size() != 16 {
				t.Fatalf("Size() = %d, want 16", p.Size())
			}
			if p.RoutedPrefixLen() != 56 || p.PoolPrefixLen() != 60 || p.LoopbackPrefixLen() != tt.loopback {
				t.Fatalf("prefix lengths = %d/%d/%d", p.RoutedPrefixLen(), p.PoolPrefixLen(), p.LoopbackPrefixLen())
			}
			for i, want := range tt.wantSeq {
				alloc, err := p.Allocate(uint64(i))
				if err != nil {
					t.Fatalf("Allocate(%d): %v", i, err)
				}
				if alloc.Index != uint64(i) {
					t.Errorf("Allocate(%d).Index = %d", i, alloc.Index)
				}
				if got := alloc.Address.String(); got != want {
					t.Errorf("Allocate(%d).Address = %q, want %q", i, got, want)
				}
				if got := alloc.Address.Bits(); got != tt.loopback {
					t.Errorf("Allocate(%d).Address bits = %d, want %d", i, got, tt.loopback)
				}
				if got := alloc.Subnet.String(); got != tt.wantSubnet[i] {
					t.Errorf("Allocate(%d).Subnet = %q, want %q", i, got, tt.wantSubnet[i])
				}
			}
			third, err := p.Allocate(2)
			if err != nil {
				t.Fatalf("Allocate(2): %v", err)
			}
			if got, want := third.Address.String(), "2001:db8:abcd:1220::1/"+strconv.Itoa(tt.loopback); got != want {
				t.Errorf("Allocate(2).Address = %q, want %q", got, want)
			}
		})
	}
}

// FR-003 AC3.
func TestPool_Exhausted(t *testing.T) {
	p := mustPool(t, "2001:db8:abcd:1200::/56", 60, 64)

	last, err := p.Allocate(p.Size() - 1)
	if err != nil {
		t.Fatalf("Allocate(last): %v", err)
	}
	if got, want := last.Address.String(), "2001:db8:abcd:12f0::1/64"; got != want {
		t.Fatalf("last address = %q, want %q", got, want)
	}

	if _, err := p.Allocate(p.Size()); ErrorCode(err) != CodePoolExhausted {
		t.Fatalf("Allocate(size) error code = %q, want %q (err=%v)", ErrorCode(err), CodePoolExhausted, err)
	}
	var perr *Error
	if _, err := p.Address(p.Size()); !errors.As(err, &perr) || perr.Code != CodePoolExhausted {
		t.Fatalf("Address(size) error = %v, want *Error{%s}", err, CodePoolExhausted)
	}
}

// NFR-010: 2^32 subnets are handled with O(1) arithmetic.
func TestPool_NFR010_MaxPool32(t *testing.T) {
	p := mustPool(t, "2001:db8::/32", 64, 64)
	const wantSize = uint64(1) << 32
	if p.Size() != wantSize {
		t.Fatalf("Size() = %d, want %d", p.Size(), wantSize)
	}

	first, err := p.Allocate(0)
	if err != nil {
		t.Fatalf("Allocate(0): %v", err)
	}
	if got, want := first.Address.String(), "2001:db8::1/64"; got != want {
		t.Errorf("Allocate(0).Address = %q, want %q", got, want)
	}

	mid, err := p.Allocate(0x12345678)
	if err != nil {
		t.Fatalf("Allocate(mid): %v", err)
	}
	if got, want := mid.Address.String(), "2001:db8:1234:5678::1/64"; got != want {
		t.Errorf("Allocate(mid).Address = %q, want %q", got, want)
	}

	last, err := p.Allocate(wantSize - 1)
	if err != nil {
		t.Fatalf("Allocate(last): %v", err)
	}
	if got, want := last.Address.String(), "2001:db8:ffff:ffff::1/64"; got != want {
		t.Errorf("Allocate(last).Address = %q, want %q", got, want)
	}

	if _, err := p.Allocate(wantSize); ErrorCode(err) != CodePoolExhausted {
		t.Fatalf("Allocate(size) error code = %q, want %q", ErrorCode(err), CodePoolExhausted)
	}
}

// FR-001 validation rules reused by FR-003.
func TestPool_InvalidConfig(t *testing.T) {
	tests := []struct {
		name     string
		prefix   string
		poolLen  int
		loopback int
	}{
		{"pool equals routed", "2001:db8:abcd:1200::/56", 56, 64},
		{"pool greater than loopback", "2001:db8:abcd:1200::/56", 66, 64},
		{"loopback over 128", "2001:db8:abcd:1200::/56", 64, 129},
		{"spread over 32", "2001:db8::/48", 81, 96},
		{"negative pool length", "2001:db8:abcd:1200::/56", -1, 64},
		{"negative loopback length", "2001:db8:abcd:1200::/56", 60, -1},
		{"host bits set", "2001:db8:abcd:1200::1/56", 60, 64},
		{"non-canonical long form", "2001:0db8:abcd:1200::/56", 60, 64},
		{"uppercase", "2001:DB8:abcd:1200::/56", 60, 64},
		{"ipv4 prefix", "192.0.2.0/24", 32, 64},
		{"ipv4-mapped", "::ffff:192.0.2.0/120", 124, 128},
		{"multicast", "ff00::/8", 16, 64},
		{"unspecified", "::/0", 32, 64},
		{"link-local", "fe80::/10", 16, 64},
		{"malformed", "bukan-prefix", 60, 64},
		{"bits over 128", "2001:db8::/129", 60, 64},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New(tt.prefix, tt.poolLen, tt.loopback)
			if err == nil {
				t.Fatalf("New(%q, %d, %d) succeeded, want error", tt.prefix, tt.poolLen, tt.loopback)
			}
			if got := ErrorCode(err); got != CodeInvalidConfig {
				t.Fatalf("error code = %q, want %q (err=%v)", got, CodeInvalidConfig, err)
			}
			var perr *Error
			if !errors.As(err, &perr) {
				t.Fatalf("error type = %T, want *Error", err)
			}
		})
	}
}

// E-03 fingerprint input is the canonical "prefix|pool_prefix_len|loopback_prefix_len".
func TestPool_Fingerprint(t *testing.T) {
	p := mustPool(t, "2001:db8:abcd:1200::/56", 60, 64)
	wantInput := "2001:db8:abcd:1200::/56|60|64"
	if got := p.FingerprintInput(); got != wantInput {
		t.Fatalf("FingerprintInput() = %q, want %q", got, wantInput)
	}
	sum := sha256.Sum256([]byte(wantInput))
	want := hex.EncodeToString(sum[:])
	if got := p.Fingerprint(); got != want {
		t.Fatalf("Fingerprint() = %q, want %q", got, want)
	}
	if p.Prefix().String() != "2001:db8:abcd:1200::/56" {
		t.Fatalf("Prefix() = %q", p.Prefix())
	}

	other := mustPool(t, "2001:db8:abcd:1200::/56", 60, 62)
	if other.Fingerprint() == p.Fingerprint() {
		t.Fatalf("fingerprint must change with loopback_prefix_len")
	}
}
