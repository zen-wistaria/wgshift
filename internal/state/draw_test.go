package state

import (
	"testing"
	"time"
	"wgshift/internal/pool"
)

func TestRandom_FR021(t *testing.T) {
	p, _ := pool.New("2001:db8::/60", 64)
	s := NewPoolState(p.Fingerprint(), time.Now())
	s.NextIndex = 3
	seen := map[uint64]bool{0: true, 1: true, 2: true, 4: true}
	for i := 0; i < 12; i++ {
		a, cycle, err := s.Draw(p, []string{"2001:db8:0:4::/64"}, false, nil)
		if err != nil || cycle || seen[a.Index] {
			t.Fatal(a, cycle, err)
		}
		seen[a.Index] = true
		s.Record(a, cycle, "manual", time.Now())
		if err := s.ValidateFor(p); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := s.Draw(p, []string{"2001:db8:0:4::/64"}, false, nil); pool.ErrorCode(err) != pool.CodePoolExhausted {
		t.Fatal(err)
	}
	a, cycle, err := s.Draw(p, []string{"2001:db8:0:4::/64"}, true, nil)
	if err != nil || !cycle || a.Index == s.ActiveIndex() || a.Index == 4 {
		t.Fatal(a, cycle, err)
	}
	s.Record(a, true, "manual", time.Now())
	if s.NextIndex != 1 || len(s.History) != 13 {
		t.Fatal(s)
	}
}
func TestLargePool_FR021(t *testing.T) {
	p, _ := pool.New("2001:db8::/32", 64)
	s := NewPoolState(p.Fingerprint(), time.Now())
	s.NextIndex = p.Size() - 2
	a, _, err := s.Draw(p, nil, false, func(n uint64) uint64 { return n - 1 })
	if err != nil || a.Index != p.Size()-1 {
		t.Fatal(a, err)
	}
}
