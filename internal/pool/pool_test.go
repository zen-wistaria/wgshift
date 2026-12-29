package pool

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"
)

func mustPool(t *testing.T, prefix string, loopbackPrefixLen int) Pool {
	t.Helper()
	p, err := New(prefix, loopbackPrefixLen)
	if err != nil {
		t.Fatalf("New(%q, %d): %v", prefix, loopbackPrefixLen, err)
	}
	return p
}

// FR-003 AC1/AC2.
func TestPool_AllocateSequence(t *testing.T) {
	tests := []struct {
		name       string
		prefix     string
		loopback   int
		wantSize   uint64
		wantSeq    []string
		wantSubnet []string
		wantThird  string
	}{
		{
			name:     "loopback /64",
			prefix:   "2001:db8:abcd:1200::/60",
			loopback: 64,
			wantSize: 16,
			wantSeq: []string{
				"2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64",
				"2001:db8:abcd:1201:e65c:5c0b:6632:77e4/64",
			},
			wantSubnet: []string{
				"2001:db8:abcd:1200::/64",
				"2001:db8:abcd:1201::/64",
			},
			wantThird: "2001:db8:abcd:1202:3e55:5ac4:51e3:8a5b/64",
		},
		{
			name:     "loopback /62",
			prefix:   "2001:db8:abcd:1200::/60",
			loopback: 62,
			wantSize: 4,
			wantSeq: []string{
				"2001:db8:abcd:1200:f022:a886:2fec:741/62",
				"2001:db8:abcd:1205:a312:15f8:1297:ca15/62",
			},
			wantSubnet: []string{
				"2001:db8:abcd:1200::/62",
				"2001:db8:abcd:1204::/62",
			},
			wantThird: "2001:db8:abcd:1208:44da:1f25:2750:67de/62",
		},
		{
			name:     "site /60 pool",
			prefix:   "2600:70ff:a472::/60",
			loopback: 64,
			wantSize: 16,
			wantSeq: []string{
				"2600:70ff:a472:0:4278:cfc1:88c8:a820/64",
				"2600:70ff:a472:1:453b:7b8d:1c80:d9fb/64",
			},
			wantSubnet: []string{
				"2600:70ff:a472::/64",
				"2600:70ff:a472:1::/64",
			},
			wantThird: "2600:70ff:a472:2:d287:542d:4ed7:403a/64",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := mustPool(t, tt.prefix, tt.loopback)
			if p.Size() != tt.wantSize {
				t.Fatalf("Size() = %d, want %d", p.Size(), tt.wantSize)
			}
			if p.PrefixLen() != p.Prefix().Bits() || p.LoopbackPrefixLen() != tt.loopback {
				t.Fatalf("prefix lengths = /%d /%d", p.PrefixLen(), p.LoopbackPrefixLen())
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
			if got := third.Address.String(); got != tt.wantThird {
				t.Errorf("Allocate(2).Address = %q, want %q", got, tt.wantThird)
			}
		})
	}
}

// FR-003: addresses use a deterministic full-width host variant per subnet,
// not subnet::1, and repeat identically for the same index.
func TestPool_AddressFullVariant(t *testing.T) {
	p := mustPool(t, "2600:70ff:a472::/60", 64)
	a2, err := p.Address(2)
	if err != nil {
		t.Fatalf("Address(2): %v", err)
	}
	again, err := p.Address(2)
	if err != nil || again != a2 {
		t.Fatalf("Address(2) not deterministic: %v vs %v (err=%v)", a2, again, err)
	}
	subnet2, _ := p.Subnet(2)
	if !subnet2.Contains(a2.Addr()) {
		t.Fatalf("Address(2) %v outside subnet %v", a2, subnet2)
	}
	raw := a2.Addr().As16()
	if raw[8] == 0 && raw[9] == 0 && raw[10] == 0 && raw[11] == 0 &&
		raw[12] == 0 && raw[13] == 0 && raw[14] == 0 && raw[15] == 1 {
		t.Fatalf("Address(2) is still flat subnet::1: %v", a2)
	}
	a3, err := p.Address(3)
	if err != nil {
		t.Fatalf("Address(3): %v", err)
	}
	raw3 := a3.Addr().As16()
	if string(raw[8:]) == string(raw3[8:]) {
		t.Fatalf("Address(2) and Address(3) share host bits: %v %v", a2, a3)
	}
}

// FR-003 AC3.
func TestPool_Exhausted(t *testing.T) {
	p := mustPool(t, "2001:db8:abcd:1200::/60", 64)

	last, err := p.Allocate(p.Size() - 1)
	if err != nil {
		t.Fatalf("Allocate(last): %v", err)
	}
	if got, want := last.Address.String(), "2001:db8:abcd:120f:ef3e:ad12:3b47:d48b/64"; got != want {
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
	p := mustPool(t, "2000::/32", 64)
	const wantSize = uint64(1) << 32
	if p.Size() != wantSize {
		t.Fatalf("Size() = %d, want %d", p.Size(), wantSize)
	}

	first, err := p.Allocate(0)
	if err != nil {
		t.Fatalf("Allocate(0): %v", err)
	}
	if got, want := first.Address.String(), "2000::9bd1:72e:b59f:785e/64"; got != want {
		t.Errorf("Allocate(0).Address = %q, want %q", got, want)
	}

	mid, err := p.Allocate(0x12345678)
	if err != nil {
		t.Fatalf("Allocate(mid): %v", err)
	}
	if got, want := mid.Address.String(), "2000:0:1234:5678:9c00:21ea:c45c:7778/64"; got != want {
		t.Errorf("Allocate(mid).Address = %q, want %q", got, want)
	}

	last, err := p.Allocate(wantSize - 1)
	if err != nil {
		t.Fatalf("Allocate(last): %v", err)
	}
	if got, want := last.Address.String(), "2000:0:ffff:ffff:dedb:7706:1c9c:4e71/64"; got != want {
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
		loopback int
	}{
		{"loopback equals prefix", "2001:db8:abcd:1200::/60", 60},
		{"loopback smaller than prefix", "2001:db8:abcd:1200::/60", 59},
		{"loopback over 128", "2001:db8:abcd:1200::/60", 129},
		{"spread over 32", "2001:db8::/32", 65},
		{"negative loopback length", "2001:db8:abcd:1200::/60", -1},
		{"host bits set", "2001:db8:abcd:1200::1/60", 64},
		{"non-canonical long form", "2001:0db8:abcd:1200::/60", 64},
		{"uppercase", "2001:DB8:abcd:1200::/60", 64},
		{"ipv4 prefix", "192.0.2.0/24", 64},
		{"ipv4-mapped", "::ffff:192.0.2.0/120", 128},
		{"multicast", "ff00::/8", 64},
		{"unspecified", "::/0", 64},
		{"link-local", "fe80::/10", 64},
		{"malformed", "bukan-prefix", 64},
		{"bits over 128", "2001:db8::/129", 64},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New(tt.prefix, tt.loopback)
			if err == nil {
				t.Fatalf("New(%q, %d) succeeded, want error", tt.prefix, tt.loopback)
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

// E-03 fingerprint input is the canonical "prefix|loopback_prefix_len".
func TestPool_Fingerprint(t *testing.T) {
	p := mustPool(t, "2001:db8:abcd:1200::/60", 64)
	wantInput := "2001:db8:abcd:1200::/60|64"
	if got := p.FingerprintInput(); got != wantInput {
		t.Fatalf("FingerprintInput() = %q, want %q", got, wantInput)
	}
	sum := sha256.Sum256([]byte(wantInput))
	want := hex.EncodeToString(sum[:])
	if got := p.Fingerprint(); got != want {
		t.Fatalf("Fingerprint() = %q, want %q", got, want)
	}
	if p.Prefix().String() != "2001:db8:abcd:1200::/60" {
		t.Fatalf("Prefix() = %q", p.Prefix())
	}

	other := mustPool(t, "2001:db8:abcd:1200::/60", 62)
	if other.Fingerprint() == p.Fingerprint() {
		t.Fatalf("fingerprint must change with loopback_prefix_len")
	}
}
