// Package pool implements IPv6 prefix arithmetic and forward-cursor /64
// allocation inside the configured pool prefix (FR-003, NFR-010). It uses
// net/netip only and never enumerates the pool.
package pool

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net/netip"
)

const (
	// CodeInvalidConfig is returned for invalid prefixes or prefix lengths
	// (PRD §10).
	CodeInvalidConfig = "invalid_config"
	// CodePoolExhausted is returned when next_index equals pool_size.
	CodePoolExhausted = "pool_exhausted"

	maxPrefixSpread = 32
)

// Error is a domain error carrying a stable error code (PRD §10).
type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Message }

// ErrorCode returns the error's stable code.
func (e *Error) ErrorCode() string { return e.Code }

// ErrorCode returns the domain error code of err, or "" if err is not a
// *Error.
func ErrorCode(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

func errf(code, format string, args ...any) error {
	return &Error{Code: code, Message: fmt.Sprintf(format, args...)}
}

// Pool is a validated pool prefix and its loopback subnet view (E-01, E-03).
type Pool struct {
	prefix            netip.Prefix
	loopbackPrefixLen int
	size              uint64
}

// Allocation is the result of allocating the next unused loopback subnet.
type Allocation struct {
	Index   uint64
	Subnet  netip.Prefix
	Address netip.Prefix
}

// New validates the pool prefix and loopback prefix length and builds a Pool.
// Constraints (E-01, FR-001): canonical unicast IPv6 prefix,
// prefix_len < loopback_prefix_len <= 128,
// loopback_prefix_len - prefix_len <= 32. The pool size is the number of
// /loopback_prefix_len subnets inside the prefix (for example /60 to /64 = 16).
func New(prefix string, loopbackPrefixLen int) (Pool, error) {
	p, err := netip.ParsePrefix(prefix)
	if err != nil {
		return Pool{}, errf(CodeInvalidConfig, "invalid prefix: %q", prefix)
	}
	if !p.Addr().Is6() || p.Addr().Is4In6() {
		return Pool{}, errf(CodeInvalidConfig, "prefix must be IPv6: %q", prefix)
	}
	if p.Masked().String() != prefix {
		return Pool{}, errf(CodeInvalidConfig, "prefix must be canonical without host bits: %q", prefix)
	}
	addr := p.Addr()
	if addr.IsUnspecified() || addr.IsMulticast() || addr.IsLoopback() ||
		addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() || addr.IsInterfaceLocalMulticast() {
		return Pool{}, errf(CodeInvalidConfig, "prefix must be unicast: %q", prefix)
	}

	prefixLen := p.Bits()
	if prefixLen >= loopbackPrefixLen || loopbackPrefixLen > 128 {
		return Pool{}, errf(CodeInvalidConfig,
			"invalid prefix lengths: pool /%d, loopback /%d",
			prefixLen, loopbackPrefixLen)
	}
	spread := loopbackPrefixLen - prefixLen
	if spread > maxPrefixSpread {
		return Pool{}, errf(CodeInvalidConfig,
			"loopback_prefix_len - prefix_len %d exceeds %d", spread, maxPrefixSpread)
	}

	return Pool{
		prefix:            p,
		loopbackPrefixLen: loopbackPrefixLen,
		size:              uint64(1) << uint(spread),
	}, nil
}

// Prefix returns the canonical pool prefix.
func (p Pool) Prefix() netip.Prefix { return p.prefix }

// PrefixLen returns the pool prefix length.
func (p Pool) PrefixLen() int { return p.prefix.Bits() }

// LoopbackPrefixLen returns the loopback address prefix length.
func (p Pool) LoopbackPrefixLen() int { return p.loopbackPrefixLen }

// Size returns the number of subnets in the pool, up to 2^32 (NFR-010).
func (p Pool) Size() uint64 { return p.size }

// FingerprintInput returns the canonical fingerprint input
// "prefix|loopback_prefix_len" (E-03).
func (p Pool) FingerprintInput() string {
	return fmt.Sprintf("%s|%d", p.prefix.String(), p.loopbackPrefixLen)
}

// Fingerprint returns the SHA-256 hex digest of FingerprintInput (E-03).
func (p Pool) Fingerprint() string {
	sum := sha256.Sum256([]byte(p.FingerprintInput()))
	return hex.EncodeToString(sum[:])
}

// Allocate returns the subnet and loopback address for nextIndex without
// mutating persisted state. Used subnets are 0..nextIndex-1, so the lowest
// unused subnet is nextIndex; callers persist nextIndex+1 only after the
// address is applied in the OS (FR-003 AC4).
func (p Pool) Allocate(nextIndex uint64) (Allocation, error) {
	if nextIndex >= p.size {
		return Allocation{}, errf(CodePoolExhausted,
			"pool exhausted: next_index %d of %d subnets", nextIndex, p.size)
	}
	subnet, err := p.Subnet(nextIndex)
	if err != nil {
		return Allocation{}, err
	}
	address, err := p.Address(nextIndex)
	if err != nil {
		return Allocation{}, err
	}
	return Allocation{Index: nextIndex, Subnet: subnet, Address: address}, nil
}

// Subnet returns the /loopback_prefix_len subnet at index in O(1).
func (p Pool) Subnet(index uint64) (netip.Prefix, error) {
	if index >= p.size {
		return netip.Prefix{}, errf(CodePoolExhausted,
			"subnet index %d outside pool of %d", index, p.size)
	}

	raw := p.prefix.Addr().As16()
	hi := binary.BigEndian.Uint64(raw[:8])
	lo := binary.BigEndian.Uint64(raw[8:])
	shift := uint(128 - p.loopbackPrefixLen)
	if shift >= 64 {
		hi |= index << (shift - 64)
	} else {
		lo |= index << shift
		hi |= index >> (64 - shift)
	}
	binary.BigEndian.PutUint64(raw[:8], hi)
	binary.BigEndian.PutUint64(raw[8:], lo)
	return netip.PrefixFrom(netip.AddrFrom16(raw), p.loopbackPrefixLen), nil
}

// Address returns the subnet address with a deterministic full-width host
// variant derived from the pool prefix, loopback length, and index (FR-003).
func (p Pool) Address(index uint64) (netip.Prefix, error) {
	subnet, err := p.Subnet(index)
	if err != nil {
		return netip.Prefix{}, err
	}
	raw := subnet.Addr().As16()
	hostBits := 128 - p.loopbackPrefixLen
	if hostBits == 0 {
		return netip.PrefixFrom(netip.AddrFrom16(raw), p.loopbackPrefixLen), nil
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("wgshift-address-v1|%s|%d", p.FingerprintInput(), index)))
	anySet := false
	for i := 0; i < hostBits; i++ {
		bit := (sum[i/8] >> uint(7-i%8)) & 1
		if bit == 0 {
			continue
		}
		pos := p.loopbackPrefixLen + i
		raw[pos/8] |= 1 << uint(7-pos%8)
		anySet = true
	}
	if !anySet {
		// Avoid the all-zero (subnet-router anycast) host identifier.
		raw[15] |= 1
	}
	return netip.PrefixFrom(netip.AddrFrom16(raw), p.loopbackPrefixLen), nil
}
