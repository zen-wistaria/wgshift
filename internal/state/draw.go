package state

import (
	"cmp"
	"math/rand/v2"
	"net/netip"
	"slices"
	"time"
	"wgshift/internal/pool"
)

// FR-021. Older states implicitly used the first NextIndex subnets.
// Draws stores only the additional allocations, in commit order.
type Rotation struct {
	Address string `json:"address"`
	At      string `json:"at"`
	Reason  string `json:"reason"`
}

func (s PoolState) ActiveIndex() uint64 {
	if n := len(s.Draws); n > 0 {
		return s.Draws[n-1]
	}
	return s.NextIndex - 1
}

type span struct{ lo, hi uint64 }

// Draw picks a uniform rank in the gaps between excluded half-open ranges.
// Memory depends on allocations and rules, never on the size of the prefix.
func (s PoolState) Draw(p pool.Pool, deny []string, recycle bool, pick func(uint64) uint64) (pool.Allocation, bool, error) {
	if pick == nil {
		pick = rand.Uint64N
	}
	ranges := make([]span, 0, len(deny)+len(s.Draws)+1)
	for _, raw := range deny {
		prefix, err := netip.ParsePrefix(raw)
		if err != nil {
			ip, e := netip.ParseAddr(raw)
			if e != nil {
				return pool.Allocation{}, false, errf(CodeInvalidState, "invalid blacklist entry")
			}
			prefix = netip.PrefixFrom(ip, 128)
		}
		if !prefix.Overlaps(p.Prefix()) {
			continue
		}
		bits := max(p.PrefixLen(), min(prefix.Bits(), p.LoopbackPrefixLen()))
		raw := prefix.Masked().Addr().As16()
		var lo uint64
		for i := p.PrefixLen(); i < p.LoopbackPrefixLen(); i++ {
			lo = lo<<1 | uint64((raw[i/8]>>uint(7-i%8))&1)
		}
		ranges = append(ranges, span{lo, lo + 1<<uint(p.LoopbackPrefixLen()-bits)})
	}
	selectGap := func(excluded []span) (uint64, bool) {
		slices.SortFunc(excluded, func(a, b span) int { return cmp.Compare(a.lo, b.lo) })
		var pos, count uint64
		for _, v := range excluded {
			if v.lo > pos {
				count += v.lo - pos
			}
			pos = max(v.hi, pos)
		}
		count += p.Size() - pos
		if count == 0 {
			return 0, false
		}
		rank := pick(count)
		pos = 0
		for _, v := range excluded {
			if v.lo > pos {
				if rank < v.lo-pos {
					return pos + rank, true
				}
				rank -= v.lo - pos
			}
			pos = max(v.hi, pos)
		}
		return pos + rank, true
	}
	all := append(slices.Clone(ranges), span{0, s.NextIndex - uint64(len(s.Draws))})
	for _, v := range s.Draws {
		all = append(all, span{v, v + 1})
	}
	index, ok := selectGap(all)
	cycle := false
	if !ok && recycle && s.NextIndex > 0 {
		last := s.ActiveIndex()
		index, ok = selectGap(append(ranges, span{last, last + 1}))
		cycle = true
	}
	if !ok {
		index = p.Size()
	}
	a, err := p.Allocate(index)
	return a, cycle, err
}
func (s *PoolState) Record(a pool.Allocation, cycle bool, reason string, now time.Time) {
	if cycle {
		s.NextIndex = 0
		s.Draws = nil
	}
	s.Draws = append(s.Draws, a.Index)
	s.NextIndex++
	addr := a.Address.String()
	s.ActiveAddress = &addr
	s.UpdatedAt = FormatTime(now)
	s.History = append(s.History, Rotation{addr, s.UpdatedAt, reason})
	if len(s.History) > 1000 {
		s.History = s.History[len(s.History)-1000:]
	}
}
