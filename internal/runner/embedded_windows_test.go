//go:build load_wgnt_from_rsrc && integration

package runner

import "testing"

func TestEmbeddedDriver_FR020(t *testing.T) {
	if err := checkDriver(); err != nil {
		t.Fatal(err)
	}
}
