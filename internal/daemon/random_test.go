package daemon

import (
	"testing"
	"wgshift/internal/pool"
	"wgshift/internal/state"
)

func TestRandomRestart_FR021(t *testing.T) {
	cfg := testConfig()
	f := newFixture(t, cfg)
	opts := f.options()
	opts.Pick = nil
	seen := map[string]bool{}
	var previous string
	for pass := 0; pass < 2; pass++ {
		d, err := New(opts)
		if err != nil {
			t.Fatal(err)
		}
		if err := d.Start(t.Context()); err != nil {
			t.Fatal(err)
		}
		if pass == 1 && d.active.String() != previous {
			t.Fatal("restart changed address")
		}
		for i := 0; i < 8; i++ {
			if pass != 0 || i != 0 {
				if err := d.Rotate(t.Context(), state.RotationManual); err != nil {
					t.Fatal(err)
				}
			}
			previous = d.active.String()
			if seen[previous] {
				t.Fatal("address reused", previous)
			}
			seen[previous] = true
		}
		if pass == 1 {
			if err := d.Rotate(t.Context(), state.RotationManual); ErrorCode(err) != pool.CodePoolExhausted {
				t.Fatal(err)
			}
			if previous != d.active.String() {
				t.Fatal("exhaustion changed active address")
			}
		}
		if err := d.Stop(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	opts.Config.Features.Recycle = true
	d, err := New(opts)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := d.Rotate(t.Context(), state.RotationAuto); err != nil {
		t.Fatal(err)
	}
	if d.active.String() == previous || !seen[d.active.String()] || d.poolState.NextIndex != 1 {
		t.Fatal(d.poolState)
	}
	if err := d.Stop(t.Context()); err != nil {
		t.Fatal(err)
	}
}
