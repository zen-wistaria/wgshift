// Package pool implements IPv6 prefix arithmetic and forward-cursor subnet
// allocation for the routed prefix pool (FR-003, NFR-010). It uses net/netip
// only and never enumerates the pool.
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
	// CodeInvalidConfig is returned for invalid routed prefixes or prefix
	// length constraints (PRD §10).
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

// Pool is a validated routed prefix and its subnet/loopback view (E-01, E-03).
type Pool struct {
	prefix            netip.Prefix
	poolPrefixLen     int
	loopbackPrefixLen int
	size              uint64
}

// Allocation is the result of allocating the next unused subnet.
type Allocation struct {
	Index   uint64
	Subnet  netip.Prefix
	Address netip.Prefix
}

// New validates the routed prefix and prefix lengths and builds a Pool.
// Constraints (E-01, FR-001): canonical unicast IPv6 prefix,
// prefix_len < pool_prefix_len <= loopback_prefix_len <= 128,
// pool_prefix_len - prefix_len <= 32.
func New(prefix string, poolPrefixLen, loopbackPrefixLen int) (Pool, error) {
	p, err := netip.ParsePrefix(prefix)
	if err != nil {
		return Pool{}, errf(CodeInvalidConfig, "prefix routed tidak valid: %q", prefix)
	}
	if !p.Addr().Is6() || p.Addr().Is4In6() {
		return Pool{}, errf(CodeInvalidConfig, "prefix routed harus IPv6: %q", prefix)
	}
	if p.Masked().String() != prefix {
		return Pool{}, errf(CodeInvalidConfig, "prefix routed harus kanonik dan tanpa bit host: %q", prefix)
	}
	addr := p.Addr()
	if addr.IsUnspecified() || addr.IsMulticast() || addr.IsLoopback() ||
		addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() ||
		addr.IsInterfaceLocalMulticast() {
		return Pool{}, errf(CodeInvalidConfig, "prefix routed harus unicast: %q", prefix)
	}

	routedLen := p.Bits()
	if poolPrefixLen <= routedLen || poolPrefixLen > loopbackPrefixLen || loopbackPrefixLen > 128 {
		return Pool{}, errf(CodeInvalidConfig,
			"panjang prefix tidak valid: routed /%d, pool /%d, loopback /%d",
			routedLen, poolPrefixLen, loopbackPrefixLen)
	}
	spread := poolPrefixLen - routedLen
	if spread > maxPrefixSpread {
		return Pool{}, errf(CodeInvalidConfig,
			"selisih pool_prefix_len - prefix_len %d melebihi %d", spread, maxPrefixSpread)
	}

	return Pool{
		prefix:            p,
		poolPrefixLen:     poolPrefixLen,
		loopbackPrefixLen: loopbackPrefixLen,
		size:              uint64(1) << uint(spread),
	}, nil
}

// Prefix returns the canonical routed prefix.
func (p Pool) Prefix() netip.Prefix { return p.prefix }

// RoutedPrefixLen returns the routed prefix length.
func (p Pool) RoutedPrefixLen() int { return p.prefix.Bits() }

// PoolPrefixLen returns the pool subnet prefix length.
func (p Pool) PoolPrefixLen() int { return p.poolPrefixLen }

// LoopbackPrefixLen returns the loopback address prefix length.
func (p Pool) LoopbackPrefixLen() int { return p.loopbackPrefixLen }

// Size returns the number of subnets in the pool, up to 2^32 (NFR-010).
func (p Pool) Size() uint64 { return p.size }

// FingerprintInput returns the canonical fingerprint input
// "prefix|pool_prefix_len|loopback_prefix_len" (E-03).
func (p Pool) FingerprintInput() string {
	return fmt.Sprintf("%s|%d|%d", p.prefix.String(), p.poolPrefixLen, p.loopbackPrefixLen)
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
			"pool habis: next_index %d dari %d subnet", nextIndex, p.size)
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

// Subnet returns the /pool_prefix_len subnet at index in O(1).
func (p Pool) Subnet(index uint64) (netip.Prefix, error) {
	if index >= p.size {
		return netip.Prefix{}, errf(CodePoolExhausted,
			"indeks subnet %d di luar pool %d", index, p.size)
	}

	raw := p.prefix.Addr().As16()
	hi := binary.BigEndian.Uint64(raw[:8])
	lo := binary.BigEndian.Uint64(raw[8:])
	shift := uint(128 - p.poolPrefixLen)
	if shift >= 64 {
		hi |= index << (shift - 64)
	} else {
		lo |= index << shift
		hi |= index >> (64 - shift)
	}
	binary.BigEndian.PutUint64(raw[:8], hi)
	binary.BigEndian.PutUint64(raw[8:], lo)
	return netip.PrefixFrom(netip.AddrFrom16(raw), p.poolPrefixLen), nil
}

// Address returns subnet::1 with the loopback prefix length in O(1).
func (p Pool) Address(index uint64) (netip.Prefix, error) {
	subnet, err := p.Subnet(index)
	if err != nil {
		return netip.Prefix{}, err
	}
	raw := subnet.Addr().As16()
	raw[15] |= 1
	return netip.PrefixFrom(netip.AddrFrom16(raw), p.loopbackPrefixLen), nil
}
